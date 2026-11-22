package sqs

import (
	"context"
	"encoding/json"

	"github.com/clodoaldomarques/balances-worker/internal/core/daily/application"
	"github.com/clodoaldomarques/balances-worker/internal/core/daily/domain"
	"github.com/clodoaldomarques/balances-worker/internal/core/daily/ports"
	"github.com/clodoaldomarques/core-sdk/pkg/zap/logger"
)

type Consumer struct {
	sqs  ports.Queue
	serv application.Service
}

func New(queue ports.Queue, serv application.Service) *Consumer {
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

var eventFunc = map[domain.Type]func(context.Context, application.Service, domain.Event) error{
	domain.CREATE_ACCOUNT: processCreateAccount,
	domain.UPDATE_ACCOUNT: processUpdateAccount,
	domain.PROCESS_ENTRY:  processProcessEntry,
}

func processCreateAccount(ctx context.Context, s application.Service, e domain.Event) error {
	var cae domain.CreateAccountEvent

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

func processUpdateAccount(ctx context.Context, s application.Service, e domain.Event) error {
	var uae domain.UpdateAccountEvent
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

func processProcessEntry(ctx context.Context, s application.Service, e domain.Event) error {
	var pee domain.ProcessEntryEvent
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

func (c Consumer) process(ctx context.Context, e domain.Event) error {
	logger.Info(ctx, "event processed", logger.Fields{
		"event_id":   e.EventID,
		"event_type": e.EventType,
		"event_data": e.Data,
		"event_date": e.EventDate,
	})

	if err := eventFunc[domain.Type(e.EventType)](ctx, c.serv, e); err != nil {
		return err
	}

	return nil
}
