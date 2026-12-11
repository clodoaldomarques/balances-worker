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
	"go.uber.org/mock/gomock"
)

func TestService_RetrieveBalanceByPeriod(t *testing.T) {
	t.Run("normalizes the period before querying the repository", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		repo := ports.NewMockDailyBalanceRepository(ctrl)
		wantInitial := time.Date(2024, 12, 1, 0, 0, 0, 0, time.UTC)
		wantFinal := time.Date(2024, 12, 5, 0, 0, 0, 0, time.UTC)
		want := []domain.Balance{{Date: wantFinal, AccountID: 1234, OrgID: "TN-Test"}}

		repo.EXPECT().
			RetrieveBalanceByPeriod(gomock.Any(), int64(1234), "TN-Test", wantInitial, wantFinal).
			Return(want, nil).
			Times(1)

		got, err := NewService(repo).RetrieveBalanceByPeriod(
			context.Background(),
			1234,
			"TN-Test",
			time.Date(2024, 12, 1, 18, 30, 0, 0, time.UTC),
			time.Date(2024, 12, 5, 6, 0, 0, 0, time.UTC),
		)

		require.NoError(t, err)
		assert.Equal(t, want, got)
	})

	t.Run("rejects an inverted period before querying the repository", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		repo := ports.NewMockDailyBalanceRepository(ctrl)

		got, err := NewService(repo).RetrieveBalanceByPeriod(
			context.Background(),
			1234,
			"TN-Test",
			time.Date(2024, 12, 6, 10, 0, 0, 0, time.UTC),
			time.Date(2024, 12, 5, 23, 0, 0, 0, time.UTC),
		)

		assert.Nil(t, got)
		assert.ErrorIs(t, err, domain.ErrInvalidPeriod)
	})

	t.Run("fills missing days by repeating the last stored balance", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		repo := ports.NewMockDailyBalanceRepository(ctrl)
		from := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
		to := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)

		first := domain.Balance{
			Date:      time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC),
			AccountID: 1234,
			OrgID:     "TN-Test",
			Balances:  map[string]decimal.Decimal{domain.AvailableBalance: decimal.NewFromInt(100)},
			Version:   1,
		}
		second := domain.Balance{
			Date:      time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC),
			AccountID: 1234,
			OrgID:     "TN-Test",
			Balances:  map[string]decimal.Decimal{domain.AvailableBalance: decimal.NewFromInt(200)},
			Version:   2,
		}

		repo.EXPECT().
			RetrieveBalanceByPeriod(gomock.Any(), int64(1234), "TN-Test", from, to).
			Return([]domain.Balance{second, first}, nil).
			Times(1)

		got, err := NewService(repo).RetrieveBalanceByPeriod(context.Background(), 1234, "TN-Test", from, to)

		require.NoError(t, err)
		require.Len(t, got, 6)

		wantDates := []string{
			"2026-12-05",
			"2026-12-06",
			"2026-12-07",
			"2026-12-08",
			"2026-12-09",
			"2026-12-10",
		}
		wantVersions := []int64{1, 1, 1, 1, 2, 2}
		wantAvailable := []int64{100, 100, 100, 100, 200, 200}
		for i, wantDate := range wantDates {
			assert.Equal(t, wantDate, got[i].Date.Format("2006-01-02"), "date at index %d", i)
			assert.Equal(t, wantVersions[i], got[i].Version, "version at index %d", i)
			assert.Equal(t, decimal.NewFromInt(wantAvailable[i]), got[i].Balances[domain.AvailableBalance], "balance at index %d", i)
		}
	})

	t.Run("does not synthesize days before the first stored balance", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		repo := ports.NewMockDailyBalanceRepository(ctrl)
		from := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
		to := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
		first := domain.Balance{
			Date:      time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC),
			AccountID: 1234,
			OrgID:     "TN-Test",
			Balances:  map[string]decimal.Decimal{domain.AvailableBalance: decimal.NewFromInt(100)},
			Version:   1,
		}

		repo.EXPECT().
			RetrieveBalanceByPeriod(gomock.Any(), int64(1234), "TN-Test", from, to).
			Return([]domain.Balance{first}, nil).
			Times(1)

		got, err := NewService(repo).RetrieveBalanceByPeriod(context.Background(), 1234, "TN-Test", from, to)

		require.NoError(t, err)
		require.Len(t, got, 6)
		assert.Equal(t, "2026-12-05", got[0].Date.Format("2006-01-02"))
		assert.Equal(t, "2026-12-10", got[len(got)-1].Date.Format("2006-01-02"))
	})

	t.Run("leaves an empty series empty", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		repo := ports.NewMockDailyBalanceRepository(ctrl)
		repo.EXPECT().
			RetrieveBalanceByPeriod(gomock.Any(), int64(1234), "TN-Test", gomock.Any(), gomock.Any()).
			Return([]domain.Balance{}, nil).
			Times(1)

		got, err := NewService(repo).RetrieveBalanceByPeriod(
			context.Background(),
			1234,
			"TN-Test",
			time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
			time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC),
		)

		require.NoError(t, err)
		assert.Empty(t, got)
	})

	t.Run("propagates repository errors", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		repo := ports.NewMockDailyBalanceRepository(ctrl)
		repo.EXPECT().
			RetrieveBalanceByPeriod(gomock.Any(), int64(1234), "TN-Test", gomock.Any(), gomock.Any()).
			Return(nil, errors.New("query failed")).
			Times(1)

		got, err := NewService(repo).RetrieveBalanceByPeriod(
			context.Background(),
			1234,
			"TN-Test",
			time.Date(2024, 12, 1, 0, 0, 0, 0, time.UTC),
			time.Date(2024, 12, 5, 0, 0, 0, 0, time.UTC),
		)

		assert.Nil(t, got)
		assert.EqualError(t, err, "query failed")
	})
}
