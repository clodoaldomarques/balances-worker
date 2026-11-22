package consumer

import (
	"context"

	"github.com/clodoaldomarques/balances-worker/internal/worker/domain/daily"
)

//go:generate mockgen -source=interfaces.go -destination=mock.go -package=consumer
type Queue interface {
	Retrieve(ctx context.Context) (map[string]daily.Event, error)
	DeleteMessages(receiptHandles []string) error
}
