package ports

import (
	"context"
	"time"

	"github.com/clodoaldomarques/balances-worker/internal/core/daily/domain"
)

//go:generate mockgen -destination=mock.go -package=ports -self_package=github.com/clodoaldomarques/balances-worker/internal/core/daily/ports . Repository

// Repository is the driven port for daily balance persistence.
type Repository interface {
	SaveNewBalance(ctx context.Context, b domain.Balance) error
	UpdateExistingBalance(ctx context.Context, b domain.Balance) error
	RetrieveLastBalance(ctx context.Context, accountID int64, orgID string) (domain.Balance, error)
	RetrieveBalanceByPeriod(ctx context.Context, accountID int64, orgID string, initialDate, finalDate time.Time) ([]domain.Balance, error)
}
