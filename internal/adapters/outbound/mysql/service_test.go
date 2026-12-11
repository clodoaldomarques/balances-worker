package mysql

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/clodoaldomarques/balances-worker/internal/core/daily/domain"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRepository_RetrieveBalanceByPeriod(t *testing.T) {
	initialDate := time.Date(2024, 12, 1, 0, 0, 0, 0, time.UTC)
	finalDate := time.Date(2024, 12, 5, 0, 0, 0, 0, time.UTC)

	t.Run("maps every row to a domain balance", func(t *testing.T) {
		repo, mock := newTestRepository(t)
		rows := sqlmock.NewRows([]string{"date", "account_id", "org_id", "balances", "version"}).
			AddRow(
				time.Date(2024, 12, 1, 0, 0, 0, 0, time.UTC),
				int64(1234),
				"TN-Test",
				[]byte(`{"available_balance":120,"available_savings":30,"hold_funds":5}`),
				int64(2),
			).
			AddRow(
				time.Date(2024, 12, 5, 0, 0, 0, 0, time.UTC),
				int64(1234),
				"TN-Test",
				[]byte(`{"available_balance":80,"available_savings":10,"hold_funds":0}`),
				int64(3),
			)

		mock.ExpectQuery(regexp.QuoteMeta(SELECT_BALANCES_BY_PERIOD)).
			WithArgs(int64(1234), "TN-Test", initialDate, finalDate).
			WillReturnRows(rows)

		got, err := repo.RetrieveBalanceByPeriod(context.Background(), 1234, "TN-Test", initialDate, finalDate)

		require.NoError(t, err)
		require.Len(t, got, 2)
		assert.Equal(t, time.Date(2024, 12, 1, 0, 0, 0, 0, time.UTC), got[0].Date)
		assert.Equal(t, int64(1234), got[0].AccountID)
		assert.Equal(t, "TN-Test", got[0].OrgID)
		assert.Equal(t, int64(2), got[0].Version)
		assert.Equal(t, decimal.NewFromInt(120), got[0].Balances[domain.AvailableBalance])
		assert.Equal(t, decimal.NewFromInt(30), got[0].Balances[domain.AvailableSavings])
		assert.Equal(t, decimal.NewFromInt(5), got[0].Balances[domain.Holdfunds])
		assert.Equal(t, time.Date(2024, 12, 5, 0, 0, 0, 0, time.UTC), got[1].Date)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("returns an empty non-nil slice when there are no rows", func(t *testing.T) {
		repo, mock := newTestRepository(t)
		mock.ExpectQuery(regexp.QuoteMeta(SELECT_BALANCES_BY_PERIOD)).
			WithArgs(int64(1234), "TN-Test", initialDate, finalDate).
			WillReturnRows(sqlmock.NewRows([]string{"date", "account_id", "org_id", "balances", "version"}))

		got, err := repo.RetrieveBalanceByPeriod(context.Background(), 1234, "TN-Test", initialDate, finalDate)

		require.NoError(t, err)
		require.NotNil(t, got)
		assert.Empty(t, got)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("propagates query errors", func(t *testing.T) {
		repo, mock := newTestRepository(t)
		mock.ExpectQuery(regexp.QuoteMeta(SELECT_BALANCES_BY_PERIOD)).
			WithArgs(int64(1234), "TN-Test", initialDate, finalDate).
			WillReturnError(errors.New("database unavailable"))

		got, err := repo.RetrieveBalanceByPeriod(context.Background(), 1234, "TN-Test", initialDate, finalDate)

		assert.Nil(t, got)
		assert.EqualError(t, err, "database unavailable")
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("propagates scan errors", func(t *testing.T) {
		repo, mock := newTestRepository(t)
		rows := sqlmock.NewRows([]string{"date", "account_id", "org_id", "balances", "version"}).
			AddRow(
				time.Date(2024, 12, 1, 0, 0, 0, 0, time.UTC),
				int64(1234),
				"TN-Test",
				int64(1),
				int64(2),
			)
		mock.ExpectQuery(regexp.QuoteMeta(SELECT_BALANCES_BY_PERIOD)).
			WithArgs(int64(1234), "TN-Test", initialDate, finalDate).
			WillReturnRows(rows)

		got, err := repo.RetrieveBalanceByPeriod(context.Background(), 1234, "TN-Test", initialDate, finalDate)

		assert.Nil(t, got)
		assert.ErrorContains(t, err, "unsupported type")
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("propagates row iteration errors", func(t *testing.T) {
		repo, mock := newTestRepository(t)
		rows := sqlmock.NewRows([]string{"date", "account_id", "org_id", "balances", "version"}).
			AddRow(
				time.Date(2024, 12, 1, 0, 0, 0, 0, time.UTC),
				int64(1234),
				"TN-Test",
				[]byte(`{"available_balance":120}`),
				int64(2),
			).
			RowError(0, errors.New("row read failed"))
		mock.ExpectQuery(regexp.QuoteMeta(SELECT_BALANCES_BY_PERIOD)).
			WithArgs(int64(1234), "TN-Test", initialDate, finalDate).
			WillReturnRows(rows)

		got, err := repo.RetrieveBalanceByPeriod(context.Background(), 1234, "TN-Test", initialDate, finalDate)

		assert.Nil(t, got)
		assert.EqualError(t, err, "row read failed")
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestRepository_RetrieveLastBalanceBefore(t *testing.T) {
	before := time.Date(2024, 12, 1, 0, 0, 0, 0, time.UTC)

	t.Run("returns the most recent balance before the date", func(t *testing.T) {
		repo, mock := newTestRepository(t)
		rows := sqlmock.NewRows([]string{"date", "account_id", "org_id", "balances", "version"}).
			AddRow(
				time.Date(2024, 11, 1, 0, 0, 0, 0, time.UTC),
				int64(1234),
				"TN-Test",
				[]byte(`{"available_balance":50,"available_savings":10,"hold_funds":0}`),
				int64(7),
			)

		mock.ExpectQuery(regexp.QuoteMeta(SELECT_LAST_BALANCE_BEFORE)).
			WithArgs(int64(1234), "TN-Test", before).
			WillReturnRows(rows)

		got, found, err := repo.RetrieveLastBalanceBefore(context.Background(), 1234, "TN-Test", before)

		require.NoError(t, err)
		require.True(t, found)
		assert.Equal(t, time.Date(2024, 11, 1, 0, 0, 0, 0, time.UTC), got.Date)
		assert.Equal(t, int64(1234), got.AccountID)
		assert.Equal(t, "TN-Test", got.OrgID)
		assert.Equal(t, int64(7), got.Version)
		assert.Equal(t, decimal.NewFromInt(50), got.Balances[domain.AvailableBalance])
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("reports not found when there is no earlier balance", func(t *testing.T) {
		repo, mock := newTestRepository(t)
		mock.ExpectQuery(regexp.QuoteMeta(SELECT_LAST_BALANCE_BEFORE)).
			WithArgs(int64(1234), "TN-Test", before).
			WillReturnError(sql.ErrNoRows)

		got, found, err := repo.RetrieveLastBalanceBefore(context.Background(), 1234, "TN-Test", before)

		require.NoError(t, err)
		assert.False(t, found)
		assert.Equal(t, domain.Balance{}, got)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("propagates query errors", func(t *testing.T) {
		repo, mock := newTestRepository(t)
		mock.ExpectQuery(regexp.QuoteMeta(SELECT_LAST_BALANCE_BEFORE)).
			WithArgs(int64(1234), "TN-Test", before).
			WillReturnError(errors.New("database unavailable"))

		got, found, err := repo.RetrieveLastBalanceBefore(context.Background(), 1234, "TN-Test", before)

		assert.False(t, found)
		assert.Equal(t, domain.Balance{}, got)
		assert.EqualError(t, err, "database unavailable")
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}

func newTestRepository(t *testing.T) (*Repository, sqlmock.Sqlmock) {
	t.Helper()

	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() {
		assert.NoError(t, mock.ExpectationsWereMet())
		db.Close()
	})

	return NewRepository(context.Background(), db), mock
}
