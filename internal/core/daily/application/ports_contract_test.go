package application

import (
	"context"
	"errors"
	"sort"
	"testing"
	"time"

	"github.com/clodoaldomarques/balances-worker/internal/core/daily/domain"
	"github.com/clodoaldomarques/balances-worker/internal/core/daily/ports"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	_ ports.DailyBalanceRepository     = (*inMemoryRepository)(nil)
	_ ports.ProcessBalanceEventUseCase = (*Service)(nil)
)

// TestServiceWithInMemoryPorts runs the use-case rules against a fake driven
// port, proving that the same suite does not depend on MySQL or AWS.
func TestServiceWithInMemoryPorts(t *testing.T) {
	t.Run("creates a new balance", func(t *testing.T) {
		repo := newInMemoryRepository()
		uc := NewService(repo)

		err := uc.CreateNewBalance(context.Background(), buildContractBalance("2024-12-01"))

		require.NoError(t, err)
		require.Len(t, repo.saved, 1)
		assert.Equal(t, "2024-12-01", repo.saved[0].Date.Format("2006-01-02"))
	})

	t.Run("updates an existing balance", func(t *testing.T) {
		repo := newInMemoryRepository()
		repo.saved = append(repo.saved, buildContractBalance("2024-12-01"))
		uc := NewService(repo)

		err := uc.UpdateExistingBalance(context.Background(), buildContractBalance("2024-12-01"))

		require.NoError(t, err)
		assert.Equal(t, 1, repo.updates)
	})

	t.Run("fills missing balances between last and new date", func(t *testing.T) {
		repo := newInMemoryRepository()
		repo.saved = append(repo.saved, buildContractBalance("2024-12-01"))
		uc := NewService(repo)

		err := uc.UpdateExistingBalance(context.Background(), buildContractBalance("2024-12-10"))

		require.NoError(t, err)
		require.Len(t, repo.saved, 10)
		assert.Equal(t, "2024-12-02", repo.saved[1].Date.Format("2006-01-02"))
		assert.Equal(t, "2024-12-10", repo.saved[9].Date.Format("2006-01-02"))
		assert.Equal(t, 0, repo.updates)
	})

	t.Run("propagates repository errors", func(t *testing.T) {
		repo := newInMemoryRepository()
		repo.err = errors.New("repository unavailable")
		uc := NewService(repo)

		err := uc.UpdateExistingBalance(context.Background(), buildContractBalance("2024-12-01"))

		assert.EqualError(t, err, "repository unavailable")
	})

	t.Run("processes each event type through the use case", func(t *testing.T) {
		tests := []struct {
			name       string
			eventType  domain.Type
			updates    int
			savedCount int
		}{
			{"create account", domain.CREATE_ACCOUNT, 0, 2},
			{"update account", domain.UPDATE_ACCOUNT, 1, 1},
			{"process entry", domain.PROCESS_ENTRY, 1, 1},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				repo := newInMemoryRepository()
				repo.saved = append(repo.saved, buildContractBalance("2024-12-01"))
				uc := NewService(repo)

				err := uc.Process(context.Background(), domain.Event{
					EventType: string(tt.eventType),
					Data: map[string]any{
						"account_id": int64(1234),
						"org_id":     "TN-Test",
						"version":    int64(2),
						"created_at": "2024-12-01T10:00:00Z",
						"updated_at": "2024-12-01T10:00:00Z",
						"limits": map[string]any{
							"total_limit": decimal.NewFromInt(100),
						},
						"balances": map[string]any{
							"available": decimal.NewFromInt(20),
						},
					},
				})

				require.NoError(t, err)
				assert.Equal(t, tt.updates, repo.updates)
				require.Len(t, repo.saved, tt.savedCount)
				if tt.eventType == domain.CREATE_ACCOUNT {
					assert.Equal(t, decimal.NewFromInt(120), repo.saved[1].Balances[domain.AvailableBalance])
				}
			})
		}
	})
}

func TestRetrieveBalanceByPeriodWithInMemoryPorts(t *testing.T) {
	t.Run("returns balances in the inclusive period ordered by date and fills gaps", func(t *testing.T) {
		repo := newInMemoryRepository()
		repo.saved = append(repo.saved,
			buildContractBalance("2024-12-10"),
			buildContractBalance("2024-12-05"),
			buildContractBalance("2024-12-01"),
		)
		uc := NewService(repo)

		got, err := uc.RetrieveBalanceByPeriod(
			context.Background(),
			1234,
			"TN-Test",
			parseContractDate("2024-12-01"),
			parseContractDate("2024-12-05"),
		)

		require.NoError(t, err)
		require.Len(t, got, 5)
		for i, wantDate := range []string{
			"2024-12-01",
			"2024-12-02",
			"2024-12-03",
			"2024-12-04",
			"2024-12-05",
		} {
			assert.Equal(t, wantDate, got[i].Date.Format("2006-01-02"), "date at index %d", i)
			assert.Equal(t, decimal.NewFromInt(10), got[i].Balances[domain.AvailableBalance], "balance at index %d", i)
		}
	})

	t.Run("returns an empty non-nil slice when there is no balance before or inside the period", func(t *testing.T) {
		repo := newInMemoryRepository()
		uc := NewService(repo)

		got, err := uc.RetrieveBalanceByPeriod(
			context.Background(),
			1234,
			"TN-Test",
			parseContractDate("2024-12-10"),
			parseContractDate("2024-12-20"),
		)

		require.NoError(t, err)
		require.NotNil(t, got)
		assert.Empty(t, got)
	})

	t.Run("fills the period with the last balance before it", func(t *testing.T) {
		repo := newInMemoryRepository()
		repo.saved = append(repo.saved, buildContractBalance("2024-11-01"))
		uc := NewService(repo)

		got, err := uc.RetrieveBalanceByPeriod(
			context.Background(),
			1234,
			"TN-Test",
			parseContractDate("2024-12-01"),
			parseContractDate("2024-12-10"),
		)

		require.NoError(t, err)
		require.Len(t, got, 10)
		for i, row := range got {
			assert.Equal(t, parseContractDate("2024-12-01").AddDate(0, 0, i), row.Date, "date at index %d", i)
			assert.Equal(t, decimal.NewFromInt(10), row.Balances[domain.AvailableBalance], "balance at index %d", i)
		}
	})

	t.Run("normalizes times to the calendar day", func(t *testing.T) {
		repo := newInMemoryRepository()
		repo.saved = append(repo.saved, buildContractBalance("2024-12-05"))
		uc := NewService(repo)

		got, err := uc.RetrieveBalanceByPeriod(
			context.Background(),
			1234,
			"TN-Test",
			parseContractDate("2024-12-05").Add(23*time.Hour),
			parseContractDate("2024-12-05").Add(time.Hour),
		)

		require.NoError(t, err)
		require.Len(t, got, 1)
		assert.Equal(t, "2024-12-05", got[0].Date.Format("2006-01-02"))
	})

	t.Run("rejects an inverted period without querying", func(t *testing.T) {
		repo := newInMemoryRepository()
		uc := NewService(repo)

		got, err := uc.RetrieveBalanceByPeriod(
			context.Background(),
			1234,
			"TN-Test",
			parseContractDate("2024-12-06"),
			parseContractDate("2024-12-05"),
		)

		assert.Nil(t, got)
		assert.ErrorIs(t, err, domain.ErrInvalidPeriod)
	})

	t.Run("propagates repository errors", func(t *testing.T) {
		repo := newInMemoryRepository()
		repo.err = errors.New("query failed")
		uc := NewService(repo)

		got, err := uc.RetrieveBalanceByPeriod(
			context.Background(),
			1234,
			"TN-Test",
			parseContractDate("2024-12-01"),
			parseContractDate("2024-12-05"),
		)

		assert.Nil(t, got)
		assert.EqualError(t, err, "query failed")
	})
}

type inMemoryRepository struct {
	saved   []domain.Balance
	updates int
	err     error
}

func newInMemoryRepository() *inMemoryRepository {
	return &inMemoryRepository{}
}

func (r *inMemoryRepository) SaveNewBalance(ctx context.Context, b domain.Balance) error {
	if r.err != nil {
		return r.err
	}
	r.saved = append(r.saved, b)
	return nil
}

func (r *inMemoryRepository) UpdateExistingBalance(ctx context.Context, b domain.Balance) error {
	if r.err != nil {
		return r.err
	}
	r.updates++
	return nil
}

func (r *inMemoryRepository) RetrieveLastBalance(ctx context.Context, accountID int64, orgID string) (domain.Balance, error) {
	if r.err != nil {
		return domain.Balance{}, r.err
	}
	if len(r.saved) == 0 {
		return domain.Balance{}, errors.New("balance not found")
	}
	last := r.saved[0]
	for _, b := range r.saved[1:] {
		if b.Date.After(last.Date) {
			last = b
		}
	}
	return last, nil
}

func (r *inMemoryRepository) RetrieveLastBalanceBefore(ctx context.Context, accountID int64, orgID string, date time.Time) (domain.Balance, bool, error) {
	if r.err != nil {
		return domain.Balance{}, false, r.err
	}

	var last domain.Balance
	found := false
	for _, b := range r.saved {
		if b.AccountID != accountID || b.OrgID != orgID || !b.Date.Before(date) {
			continue
		}
		if !found || b.Date.After(last.Date) {
			last = b
			found = true
		}
	}
	return last, found, nil
}

func (r *inMemoryRepository) RetrieveBalanceByPeriod(ctx context.Context, accountID int64, orgID string, initialDate, finalDate time.Time) ([]domain.Balance, error) {
	if r.err != nil {
		return nil, r.err
	}
	balances := make([]domain.Balance, 0)
	for _, b := range r.saved {
		if b.AccountID != accountID || b.OrgID != orgID {
			continue
		}
		if b.Date.Before(initialDate) || b.Date.After(finalDate) {
			continue
		}
		balances = append(balances, b)
	}
	sort.Slice(balances, func(i, j int) bool {
		return balances[i].Date.Before(balances[j].Date)
	})
	return balances, nil
}

func buildContractBalance(d string) domain.Balance {
	return domain.Balance{
		Date:      parseContractDate(d),
		AccountID: 1234,
		OrgID:     "TN-Test",
		Balances: map[string]decimal.Decimal{
			domain.AvailableBalance: decimal.NewFromInt(10),
		},
		Version: 1,
	}
}

func parseContractDate(d string) time.Time {
	date, _ := time.Parse("2006-01-02", d)
	return date
}
