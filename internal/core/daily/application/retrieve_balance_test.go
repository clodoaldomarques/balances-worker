package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/clodoaldomarques/balances-worker/internal/core/daily/domain"
	"github.com/clodoaldomarques/balances-worker/internal/core/daily/ports"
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
		want := []domain.Balance{{AccountID: 1234, OrgID: "TN-Test"}}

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
