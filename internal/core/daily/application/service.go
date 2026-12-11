package application

import (
	"context"
	"encoding/json"
	"math"
	"sort"
	"time"

	"github.com/clodoaldomarques/balances-worker/internal/core/daily/domain"
	"github.com/clodoaldomarques/balances-worker/internal/core/daily/ports"
	"github.com/clodoaldomarques/core-sdk/pkg/zap/logger"
)

var (
	_ ports.ProcessBalanceEventUseCase     = (*Service)(nil)
	_ ports.RetrieveBalanceByPeriodUseCase = (*Service)(nil)
)

type Service struct {
	r ports.DailyBalanceRepository
}

func NewService(r ports.DailyBalanceRepository) *Service {
	return &Service{
		r: r,
	}
}

// Process is the driving port: it converts the event payload and dispatches to
// the balance rules. The conversion stays at the boundary; the rules remain in
// this application service and in domain.
func (s Service) Process(ctx context.Context, event domain.Event) error {
	logger.Info(ctx, "event processed", logger.Fields{
		"event_id":   event.EventID,
		"event_type": event.EventType,
		"event_data": event.Data,
		"event_date": event.EventDate,
	})

	if err := eventFunc[domain.Type(event.EventType)](ctx, s, event); err != nil {
		return err
	}

	return nil
}

var eventFunc = map[domain.Type]func(context.Context, Service, domain.Event) error{
	domain.CREATE_ACCOUNT: processCreateAccount,
	domain.UPDATE_ACCOUNT: processUpdateAccount,
	domain.PROCESS_ENTRY:  processProcessEntry,
}

func processCreateAccount(ctx context.Context, s Service, e domain.Event) error {
	var cae domain.CreateAccountEvent

	jsonStr, err := json.Marshal(e.Data)
	if err != nil {
		return err
	}

	if err := json.Unmarshal(jsonStr, &cae); err != nil {
		return err
	}

	if err := s.CreateNewBalance(ctx, cae.ToDailyBalance()); err != nil {
		return err
	}
	return nil
}

func processUpdateAccount(ctx context.Context, s Service, e domain.Event) error {
	var uae domain.UpdateAccountEvent
	jsonStr, err := json.Marshal(e.Data)
	if err != nil {
		return err
	}

	if err := json.Unmarshal(jsonStr, &uae); err != nil {
		return err
	}

	if err := s.UpdateExistingBalance(ctx, uae.ToDailyBalance()); err != nil {
		return err
	}
	return nil
}

func processProcessEntry(ctx context.Context, s Service, e domain.Event) error {
	var pee domain.ProcessEntryEvent
	jsonStr, err := json.Marshal(e.Data)
	if err != nil {
		return err
	}

	if err := json.Unmarshal(jsonStr, &pee); err != nil {
		return err
	}

	if err := s.UpdateExistingBalance(ctx, pee.ToDailyBalance()); err != nil {
		return err
	}
	return nil
}

func (s Service) CreateNewBalance(ctx context.Context, b domain.Balance) error {
	return s.r.SaveNewBalance(ctx, b)
}

func (s Service) UpdateExistingBalance(ctx context.Context, b domain.Balance) error {
	old, err := s.r.RetrieveLastBalance(ctx, b.AccountID, b.OrgID)
	if err != nil {
		return err
	}

	if old.Date.Before(b.Date) {
		return s.FillMissingBalances(ctx, old, b)
	}

	return s.r.UpdateExistingBalance(ctx, b)
}

func (s Service) FillMissingBalances(ctx context.Context, old, new domain.Balance) error {
	diff := new.Date.Sub(old.Date).Hours() / 24
	for i := 1; i <= int(math.Round(diff)); i++ {
		f := buildFillBalance(i, old, new)
		if err := s.r.SaveNewBalance(ctx, f); err != nil {
			return err
		}
	}
	return nil
}

func buildFillBalance(i int, old, new domain.Balance) domain.Balance {
	fdate := old.Date.AddDate(0, 0, i)
	if fdate.Before(new.Date) {
		return domain.Balance{
			Date:      fdate,
			AccountID: old.AccountID,
			OrgID:     old.OrgID,
			Balances:  old.Balances,
			Version:   old.Version,
		}
	}
	return domain.Balance{
		Date:      new.Date,
		AccountID: new.AccountID,
		OrgID:     new.OrgID,
		Balances:  new.Balances,
		Version:   new.Version,
	}
}

// RetrieveBalanceByPeriod returns the daily balances of an account and
// organization in an inclusive calendar-day period. The period is normalized
// to the day granularity used by daily_balances, so callers may pass any time
// within the first and last days.
//
// The read model only stores rows for days that had a movement or that were
// materialized by the write path. To make the series continuous, the returned
// slice repeats the most recent balance on every day without a stored row.
//
// When the account already has a balance before initialDate, that balance is
// the seed: the series starts at initialDate, so a query whose period has no
// stored rows still returns the carried balance instead of an empty list. When
// there is no earlier balance, the series starts at the first stored row and
// days before it are not synthesized, because there is nothing to carry
// forward.
func (s Service) RetrieveBalanceByPeriod(ctx context.Context, accountID int64, orgID string, initialDate, finalDate time.Time) ([]domain.Balance, error) {
	initialDate = domain.Day(initialDate)
	finalDate = domain.Day(finalDate)

	if initialDate.After(finalDate) {
		return nil, domain.ErrInvalidPeriod
	}

	balances, err := s.r.RetrieveBalanceByPeriod(ctx, accountID, orgID, initialDate, finalDate)
	if err != nil {
		return nil, err
	}

	seed, found, err := s.r.RetrieveLastBalanceBefore(ctx, accountID, orgID, initialDate)
	if err != nil {
		return nil, err
	}

	if !found {
		return fillDailyGaps(nil, initialDate, balances, finalDate), nil
	}

	return fillDailyGaps(&seed, initialDate, balances, finalDate), nil
}

// fillDailyGaps extends the stored series to every calendar day of the period,
// repeating the most recent balance when a day has no row. When seed is not
// nil it fills from initialDate up to the first stored row (or finalDate when
// there is none). The repository already returns rows ordered by date, but the
// slice is sorted defensively before the walk.
func fillDailyGaps(seed *domain.Balance, initialDate time.Time, balances []domain.Balance, finalDate time.Time) []domain.Balance {
	rows := make([]domain.Balance, len(balances))
	copy(rows, balances)
	sort.SliceStable(rows, func(i, j int) bool {
		return rows[i].Date.Before(rows[j].Date)
	})

	if seed == nil && len(rows) == 0 {
		return balances
	}

	capacity := len(rows)
	if seed != nil {
		capacity += int(finalDate.Sub(initialDate).Hours()/24) + 1
	}

	filled := make([]domain.Balance, 0, capacity)

	if seed != nil {
		next := finalDate.AddDate(0, 0, 1)
		if len(rows) > 0 {
			next = rows[0].Date
		}
		for day := initialDate; day.Before(next); day = day.AddDate(0, 0, 1) {
			gap := *seed
			gap.Date = day
			filled = append(filled, gap)
		}
	}

	for i, row := range rows {
		filled = append(filled, row)

		next := finalDate.AddDate(0, 0, 1)
		if i+1 < len(rows) {
			next = rows[i+1].Date
		}

		for day := row.Date.AddDate(0, 0, 1); day.Before(next); day = day.AddDate(0, 0, 1) {
			gap := row
			gap.Date = day
			filled = append(filled, gap)
		}
	}

	return filled
}
