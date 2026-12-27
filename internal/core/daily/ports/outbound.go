package ports

import (
	"context"

	"github.com/clodoaldomarques/balances-worker/internal/core/daily/domain"
)

//go:generate mockgen -destination=mock.go -package=ports -self_package=github.com/clodoaldomarques/balances-worker/internal/core/daily/ports . BalanceEventQueue,ProcessBalanceEventUseCase,DailyBalanceRepository,HealthChecker

// DailyBalanceRepository is the driven port for daily balance persistence.
type DailyBalanceRepository interface {
	SaveNewBalance(ctx context.Context, b domain.Balance) error
	UpdateExistingBalance(ctx context.Context, b domain.Balance) error
	RetrieveLastBalance(ctx context.Context, accountID string, orgID string) (domain.Balance, error)
}

// HealthChecker is the driven port consumed by the HTTP health adapter.
type HealthChecker interface {
	Check(ctx context.Context) error
}
