package application

import (
	"context"
	"encoding/json"
	"math"

	"github.com/clodoaldomarques/balances-worker/internal/core/daily/domain"
	"github.com/clodoaldomarques/balances-worker/internal/core/daily/ports"
	"github.com/clodoaldomarques/core-sdk/pkg/zap/logger"
)

var _ ports.ProcessBalanceEventUseCase = (*Service)(nil)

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
	accountID, err := domain.ParseAccountID(cae.AccountID)
	if err != nil {
		return err
	}
	cae.AccountID = accountID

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
	accountID, err := domain.ParseAccountID(uae.AccountID)
	if err != nil {
		return err
	}
	uae.AccountID = accountID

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
	accountID, err := domain.ParseAccountID(pee.AccountID)
	if err != nil {
		return err
	}
	pee.AccountID = accountID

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
