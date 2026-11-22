package sqs

import (
	"context"

	"github.com/clodoaldomarques/balances-worker/internal/core/daily/ports"
	"github.com/clodoaldomarques/core-sdk/pkg/zap/logger"
)

// Consumer drives the use case from messages delivered by the queue port.
// It owns no adapter and creates no dependencies: everything is injected by
// the composition root.
type Consumer struct {
	queue   ports.BalanceEventQueue
	useCase ports.ProcessBalanceEventUseCase
}

func NewConsumer(queue ports.BalanceEventQueue, useCase ports.ProcessBalanceEventUseCase) *Consumer {
	return &Consumer{
		queue:   queue,
		useCase: useCase,
	}
}

func (c Consumer) Start() {
	ctx := context.Background()
	for {
		c.processBatch(ctx)
	}
}

// processBatch handles one poll cycle and is kept separate so the adapter can
// be tested with fakes, without AWS or LocalStack.
func (c Consumer) processBatch(ctx context.Context) {
	evts, err := c.queue.Retrieve(ctx)
	if err != nil {
		logger.Error(ctx, err.Error(), logger.Fields{})
	}

	receiptHandles := make([]string, 0, len(evts))
	for receiptHandle, event := range evts {
		receiptHandles = append(receiptHandles, receiptHandle)
		if err := c.useCase.Process(ctx, event); err != nil {
			logger.Error(ctx, err.Error(), logger.Fields{})
		}
	}

	if len(receiptHandles) > 0 {
		if err := c.queue.DeleteMessages(receiptHandles); err != nil {
			logger.Error(ctx, err.Error(), logger.Fields{})
		}
	}
}
