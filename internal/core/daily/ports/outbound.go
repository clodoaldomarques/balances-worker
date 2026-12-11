package ports

import (
	"context"
	"time"

	"github.com/clodoaldomarques/balances-worker/internal/core/daily/domain"
)

//go:generate mockgen -destination=mock.go -package=ports -self_package=github.com/clodoaldomarques/balances-worker/internal/core/daily/ports . BalanceEventQueue,ProcessBalanceEventUseCase,RetrieveBalanceByPeriodUseCase,DailyBalanceRepository,HealthChecker

// DailyBalanceRepository is the driven port for daily balance persistence.
type DailyBalanceRepository interface {
	SaveNewBalance(ctx context.Context, b domain.Balance) error
	UpdateExistingBalance(ctx context.Context, b domain.Balance) error
	RetrieveLastBalance(ctx context.Context, accountID int64, orgID string) (domain.Balance, error)
	// RetrieveLastBalanceBefore returns the most recent balance strictly before
	// date. The boolean is false when the account has no earlier balance.
	RetrieveLastBalanceBefore(ctx context.Context, accountID int64, orgID string, date time.Time) (domain.Balance, bool, error)
	RetrieveBalanceByPeriod(ctx context.Context, accountID int64, orgID string, initialDate, finalDate time.Time) ([]domain.Balance, error)
}

// HealthChecker is the driven port consumed by the HTTP health adapter.
type HealthChecker interface {
	Check(ctx context.Context) error
}
