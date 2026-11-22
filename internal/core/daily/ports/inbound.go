package ports

import (
	"context"

	"github.com/clodoaldomarques/balances-worker/internal/core/daily/domain"
)

// Queue is the port implemented by the inbound SQS adapter.
type Queue interface {
	Retrieve(ctx context.Context) (map[string]domain.Event, error)
	DeleteMessages(receiptHandles []string) error
}
