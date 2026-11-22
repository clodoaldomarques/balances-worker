package consumer

import (
	"context"
	"encoding/json"

	"github.com/clodoaldomarques/balances-worker/internal/worker/domain/daily"
	"github.com/clodoaldomarques/core-sdk/pkg/zap/logger"
)

type Consumer struct {
	sqs  Queue
	serv daily.Service
}

func New(queue Queue, serv daily.Service) *Consumer {
	return &Consumer{
		sqs:  queue,
		serv: serv,
	}
}

func (c Consumer) Start() {
	ctx := context.Background()
	for {
		evts, err := c.sqs.Retrieve(ctx)
		if err != nil {
			logger.Error(ctx, err.Error(), logger.Fields{})
		}
		receiptHandles := make([]string, 0, len(evts))
		for k, v := range evts {
			receiptHandles = append(receiptHandles, k)
			if err := c.process(ctx, v); err != nil {
				logger.Error(ctx, err.Error(), logger.Fields{})
			}
		}

		if len(receiptHandles) > 0 {
			if err := c.sqs.DeleteMessages(receiptHandles); err != nil {
				logger.Error(ctx, err.Error(), logger.Fields{})
			}
		}

	}
}

var eventFunc = map[daily.Type]func(context.Context, daily.Service, daily.Event) error{
	daily.CREATE_ACCOUNT: processCreateAccount,
	daily.UPDATE_ACCOUNT: processUpdateAccount,
	daily.PROCESS_ENTRY:  processProcessEntry,
}

func processCreateAccount(ctx context.Context, s daily.Service, e daily.Event) error {
	var cae daily.CreateAccountEvent

	jsonStr, err := json.Marshal(e.Data)
	if err != nil {
		return err
	}

	if err := json.Unmarshal(jsonStr, &cae); err != nil {
		return err
	}

	if err := s.CreateNewBalance(ctx, cae.ToDailyBalance()); err != nil {
		return err
	}
	return nil
}

func processUpdateAccount(ctx context.Context, s daily.Service, e daily.Event) error {
	var uae daily.UpdateAccountEvent
	jsonStr, err := json.Marshal(e.Data)
	if err != nil {
		return err
	}

	if err := json.Unmarshal(jsonStr, &uae); err != nil {
		return err
	}

	if err := s.UpdateExistingBalance(ctx, uae.ToDailyBalance()); err != nil {
		return err
	}
	return nil
}

func processProcessEntry(ctx context.Context, s daily.Service, e daily.Event) error {
	var pee daily.ProcessEntryEvent
	jsonStr, err := json.Marshal(e.Data)
	if err != nil {
		return err
	}

	if err := json.Unmarshal(jsonStr, &pee); err != nil {
		return err
	}

	if err := s.UpdateExistingBalance(ctx, pee.ToDailyBalance()); err != nil {
		return err
	}
	return nil
}

func (c Consumer) process(ctx context.Context, e daily.Event) error {
	logger.Info(ctx, "event processed", logger.Fields{
		"event_id":   e.EventID,
		"event_type": e.EventType,
		"event_data": e.Data,
		"event_date": e.EventDate,
	})

	if err := eventFunc[daily.Type(e.EventType)](ctx, c.serv, e); err != nil {
		return err
	}

	return nil
}
