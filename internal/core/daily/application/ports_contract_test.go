package application

import (
	"context"
	"errors"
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
						"account_id": "00000000-0000-4000-8000-000000000001",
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

func (r *inMemoryRepository) RetrieveLastBalance(ctx context.Context, accountID string, orgID string) (domain.Balance, error) {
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

func buildContractBalance(d string) domain.Balance {
	return domain.Balance{
		Date:      parseContractDate(d),
		AccountID: "00000000-0000-4000-8000-000000000001",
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

func TestServiceRejectsInvalidAccountIDWithoutProjection(t *testing.T) {
	cases := map[string]any{
		"missing":        nil,
		"numeric":        123,
		"numeric_string": "123",
		"nil uuid":       "00000000-0000-0000-0000-000000000000",
		"malformed":      "not-a-uuid",
	}
	for name, accountID := range cases {
		t.Run(name, func(t *testing.T) {
			repo := newInMemoryRepository()
			uc := NewService(repo)
			data := map[string]any{
				"org_id":     "TN-Test",
				"version":    int64(1),
				"created_at": "2024-12-01T10:00:00Z",
				"limits":     map[string]any{"total_limit": decimal.NewFromInt(100)},
				"balances":   map[string]any{"available": decimal.NewFromInt(20)},
			}
			if accountID != nil {
				data["account_id"] = accountID
			}
			err := uc.Process(context.Background(), domain.Event{
				EventType: string(domain.CREATE_ACCOUNT),
				Data:      data,
			})
			require.Error(t, err)
			assert.Empty(t, repo.saved)
		})
	}
}

func TestServiceNormalizesUppercaseAccountID(t *testing.T) {
	repo := newInMemoryRepository()
	uc := NewService(repo)
	err := uc.Process(context.Background(), domain.Event{
		EventType: string(domain.CREATE_ACCOUNT),
		Data: map[string]any{
			"account_id": "6F1C3A52-9D1E-4F0B-8A5C-2B7E4C1D9F30",
			"org_id":     "TN-Test",
			"version":    int64(1),
			"created_at": "2024-12-01T10:00:00Z",
			"limits":     map[string]any{"total_limit": decimal.NewFromInt(100)},
			"balances":   map[string]any{"available": decimal.NewFromInt(20)},
		},
	})
	require.NoError(t, err)
	require.Len(t, repo.saved, 1)
	assert.Equal(t, "6f1c3a52-9d1e-4f0b-8a5c-2b7e4c1d9f30", repo.saved[0].AccountID)
}
