package sqs

import (
	"context"
	"errors"
	"testing"

	"github.com/clodoaldomarques/balances-worker/internal/core/daily/domain"
	"github.com/clodoaldomarques/balances-worker/internal/core/daily/ports"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

// The consumer is tested with fakes of both inbound ports: no AWS client,
// LocalStack or MySQL is needed (US2, US3).
func TestConsumerProcessBatchWithFakes(t *testing.T) {
	t.Run("processes every event and deletes all receipt handles", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		queue := ports.NewMockBalanceEventQueue(ctrl)
		useCase := ports.NewMockProcessBalanceEventUseCase(ctrl)
		first := domain.Event{EventType: string(domain.CREATE_ACCOUNT)}
		second := domain.Event{EventType: string(domain.PROCESS_ENTRY)}

		queue.EXPECT().Retrieve(gomock.Any()).Return(map[string]domain.Event{
			"rh-1": first,
			"rh-2": second,
		}, nil)
		useCase.EXPECT().Process(gomock.Any(), first).Return(nil)
		useCase.EXPECT().Process(gomock.Any(), second).Return(errors.New("event rejected"))
		queue.EXPECT().DeleteMessages(gomock.Any()).DoAndReturn(func(handles []string) error {
			assert.ElementsMatch(t, []string{"rh-1", "rh-2"}, handles)
			return nil
		})

		NewConsumer(queue, useCase).processBatch(context.Background())
	})

	t.Run("does not process or delete when retrieve fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		queue := ports.NewMockBalanceEventQueue(ctrl)
		useCase := ports.NewMockProcessBalanceEventUseCase(ctrl)

		queue.EXPECT().Retrieve(gomock.Any()).Return(nil, errors.New("queue unavailable"))

		NewConsumer(queue, useCase).processBatch(context.Background())
	})

	t.Run("keeps the batch contract when deletion fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		queue := ports.NewMockBalanceEventQueue(ctrl)
		useCase := ports.NewMockProcessBalanceEventUseCase(ctrl)
		event := domain.Event{EventType: string(domain.UPDATE_ACCOUNT)}

		queue.EXPECT().Retrieve(gomock.Any()).Return(map[string]domain.Event{"rh-1": event}, nil)
		useCase.EXPECT().Process(gomock.Any(), event).Return(nil)
		queue.EXPECT().DeleteMessages([]string{"rh-1"}).Return(errors.New("delete failed"))

		NewConsumer(queue, useCase).processBatch(context.Background())
	})
}
