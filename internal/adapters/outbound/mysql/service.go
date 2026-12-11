package mysql

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/clodoaldomarques/balances-worker/internal/core/daily/domain"
	"github.com/clodoaldomarques/balances-worker/internal/core/daily/ports"
	"github.com/clodoaldomarques/core-sdk/pkg/zap/logger"
)

var (
	_ ports.DailyBalanceRepository = (*Repository)(nil)
	_ ports.HealthChecker          = (*Repository)(nil)
)

var (
	INSERT_BALANCE             = `insert into daily_balances (date, account_id, org_id, balances, version) values (?, ?, ?, ?, ?)`
	UPDATE_BALANCE             = `update daily_balances set balances = ?, version = ? where date = ? and  account_id = ? and org_id = ? and version < ?`
	SELECT_LAST_BALANCE        = `select db.date, db.account_id, db.org_id, db.balances, db.version from daily_balances db WHERE db.account_id = ? and db.org_id = ? order by db.date DESC limit 1`
	SELECT_LAST_BALANCE_BEFORE = `select db.date, db.account_id, db.org_id, db.balances, db.version from daily_balances db where db.account_id = ? and db.org_id = ? and db.date < ? order by db.date DESC limit 1`
	SELECT_BALANCES_BY_PERIOD  = `select db.date, db.account_id, db.org_id, db.balances, db.version from daily_balances db where db.account_id = ? and db.org_id = ? and db.date BETWEEN ? and ? order by db.date`
)

type Repository struct {
	ctx context.Context
	db  *sql.DB
}

func NewRepository(ctx context.Context, db *sql.DB) *Repository {
	return &Repository{ctx: ctx, db: db}
}

func (r Repository) Close() {
	r.db.Close()
}

func (r Repository) Check(ctx context.Context) error {
	return r.db.PingContext(ctx)
}

func (r Repository) SaveNewBalance(ctx context.Context, b domain.Balance) error {
	bt := buildBalanceTable(b)
	statement, err := r.db.Prepare(INSERT_BALANCE)
	if err != nil {
		logger.Error(ctx, "error on save new balance", logger.Fields{"balance": b, "error": err.Error(), "sql": INSERT_BALANCE})
		return err
	}
	defer statement.Close()
	_, err = statement.Exec(
		bt.Date,
		bt.AccountID,
		bt.OrgID,
		bt.Balances,
		bt.Version,
	)
	if err != nil {
		return err
	}
	return nil
}
func (r Repository) UpdateExistingBalance(ctx context.Context, b domain.Balance) error {
	bt := buildBalanceTable(b)
	statement, err := r.db.Prepare(UPDATE_BALANCE)
	if err != nil {
		logger.Error(ctx, "error on update existing balance", logger.Fields{"balance": b, "error": err.Error(), "sql": UPDATE_BALANCE})
		return err
	}
	defer statement.Close()
	_, err = statement.Exec(
		bt.Balances,
		bt.Version,
		bt.Date,
		bt.AccountID,
		bt.OrgID,
		bt.Version,
	)
	if err != nil {
		return err
	}
	return nil
}
func (r Repository) RetrieveLastBalance(ctx context.Context, accountID int64, orgID string) (domain.Balance, error) {
	var b Balance
	err := r.db.QueryRow(SELECT_LAST_BALANCE, accountID, orgID).Scan(
		&b.Date,
		&b.AccountID,
		&b.OrgID,
		&b.Balances,
		&b.Version,
	)
	if err != nil {
		logger.Error(ctx, "error on retrieve existing balance", logger.Fields{"account": accountID, "error": err.Error(), "sql": SELECT_LAST_BALANCE})
		return domain.Balance{}, err
	}
	return b.toEntity(), nil

}

func (r Repository) RetrieveLastBalanceBefore(ctx context.Context, accountID int64, orgID string, date time.Time) (domain.Balance, bool, error) {
	var b Balance
	err := r.db.QueryRowContext(ctx, SELECT_LAST_BALANCE_BEFORE, accountID, orgID, date).Scan(
		&b.Date,
		&b.AccountID,
		&b.OrgID,
		&b.Balances,
		&b.Version,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Balance{}, false, nil
	}
	if err != nil {
		logger.Error(ctx, "error on retrieve last balance before date", logger.Fields{
			"account": accountID,
			"org":     orgID,
			"date":    date,
			"error":   err.Error(),
			"sql":     SELECT_LAST_BALANCE_BEFORE,
		})
		return domain.Balance{}, false, err
	}

	return b.toEntity(), true, nil
}

func (r Repository) RetrieveBalanceByPeriod(ctx context.Context, accountID int64, orgID string, initialDate, finalDate time.Time) ([]domain.Balance, error) {
	rows, err := r.db.QueryContext(ctx, SELECT_BALANCES_BY_PERIOD, accountID, orgID, initialDate, finalDate)
	if err != nil {
		logger.Error(ctx, "error on retrieve balances by period", logger.Fields{
			"account":      accountID,
			"org":          orgID,
			"initial_date": initialDate,
			"final_date":   finalDate,
			"error":        err.Error(),
			"sql":          SELECT_BALANCES_BY_PERIOD,
		})
		return nil, err
	}
	defer rows.Close()

	balances := make([]domain.Balance, 0)
	for rows.Next() {
		var b Balance
		if err := rows.Scan(
			&b.Date,
			&b.AccountID,
			&b.OrgID,
			&b.Balances,
			&b.Version,
		); err != nil {
			logger.Error(ctx, "error on scan balance by period", logger.Fields{
				"account":      accountID,
				"org":          orgID,
				"initial_date": initialDate,
				"final_date":   finalDate,
				"error":        err.Error(),
				"sql":          SELECT_BALANCES_BY_PERIOD,
			})
			return nil, err
		}
		balances = append(balances, b.toEntity())
	}

	if err := rows.Err(); err != nil {
		logger.Error(ctx, "error on iterate balances by period", logger.Fields{
			"account":      accountID,
			"org":          orgID,
			"initial_date": initialDate,
			"final_date":   finalDate,
			"error":        err.Error(),
			"sql":          SELECT_BALANCES_BY_PERIOD,
		})
		return nil, err
	}

	return balances, nil
}
