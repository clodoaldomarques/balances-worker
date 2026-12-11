package ports

import (
	"context"
	"time"

	"github.com/clodoaldomarques/balances-worker/internal/core/daily/domain"
)

// BalanceEventQueue is the port implemented by the inbound SQS adapter.
type BalanceEventQueue interface {
	Retrieve(ctx context.Context) (map[string]domain.Event, error)
	DeleteMessages(receiptHandles []string) error
}

// ProcessBalanceEventUseCase is the driving port consumed by every inbound adapter.
type ProcessBalanceEventUseCase interface {
	Process(ctx context.Context, event domain.Event) error
}

// RetrieveBalanceByPeriodUseCase is the driving port for daily balance queries.
type RetrieveBalanceByPeriodUseCase interface {
	RetrieveBalanceByPeriod(ctx context.Context, accountID int64, orgID string, initialDate, finalDate time.Time) ([]domain.Balance, error)
}
