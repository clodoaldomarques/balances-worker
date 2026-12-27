package sqs

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/aws/aws-sdk-go-v2/service/sqs/types"
	"github.com/clodoaldomarques/balances-worker/internal/core/daily/domain"
	"github.com/clodoaldomarques/balances-worker/internal/core/daily/ports"
	"github.com/clodoaldomarques/core-sdk/pkg/zap/logger"
)

var (
	_ ports.BalanceEventQueue = (*Handler)(nil)
	_ ports.HealthChecker     = (*Handler)(nil)
)

type Handler struct {
	ctx       context.Context
	sqsClient *sqs.Client
	queueUrl  string
	// maxMessages e waitTime permanecem sem uso: o comportamento do ReceiveMessage
	// deste adapter está congelado pelas specs 001-005 (ver decisions.md).
	maxMessages int32
	waitTime    int32
}

func NewHandler(ctx context.Context, sqsClient *sqs.Client, queueURL string, maxMessages, waitTime int32) *Handler {
	return &Handler{
		ctx:       ctx,
		sqsClient: sqsClient,
		queueUrl:  queueURL,
	}
}

func (c Handler) Retrieve(ctx context.Context) (map[string]domain.Event, error) {
	result, err := c.sqsClient.ReceiveMessage(ctx, &sqs.ReceiveMessageInput{
		QueueUrl:            aws.String(c.queueUrl),
		MaxNumberOfMessages: c.maxMessages,
		WaitTimeSeconds:     c.waitTime,
	})
	if err != nil {
		logger.Error(ctx, "Couldn't get messages from queue.", logger.Fields{
			"queue": c.queueUrl,
			"error": err.Error(),
		})
		return map[string]domain.Event{}, err
	}

	return messageToEvent(result.Messages)
}

func (c Handler) DeleteMessages(receiptHandles []string) error {
	entries := make([]types.DeleteMessageBatchRequestEntry, len(receiptHandles))
	for msgIndex, rh := range receiptHandles {
		entries[msgIndex].Id = aws.String(fmt.Sprintf("%v", msgIndex))
		entries[msgIndex].ReceiptHandle = &rh
	}
	_, err := c.sqsClient.DeleteMessageBatch(c.ctx, &sqs.DeleteMessageBatchInput{
		Entries:  entries,
		QueueUrl: aws.String(c.queueUrl),
	})
	if err != nil {
		logger.Error(c.ctx, "Couldn't delete messages from queue.", logger.Fields{
			"queue": c.queueUrl,
			"error": err.Error(),
		})
	}
	return err
}

func (c Handler) Check(ctx context.Context) error {
	_, err := c.sqsClient.GetQueueAttributes(ctx, &sqs.GetQueueAttributesInput{
		QueueUrl:       aws.String(c.queueUrl),
		AttributeNames: []types.QueueAttributeName{types.QueueAttributeNameQueueArn},
	})
	return err
}

func (c Handler) Close(ctx context.Context) {
	logger.Info(ctx, "ending queue connection", logger.Fields{})
}

type snsEnvelope struct {
	Type      string `json:"Type"`
	MessageID string `json:"MessageId"`
	TopicArn  string `json:"TopicArn"`
	Message   string `json:"Message"`
}

func messageToEvent(messages []types.Message) (map[string]domain.Event, error) {
	evts := map[string]domain.Event{}
	for _, m := range messages {
		var envelope snsEnvelope
		if err := json.Unmarshal([]byte(*m.Body), &envelope); err != nil {
			return map[string]domain.Event{}, fmt.Errorf("invalid SNS envelope: %w", err)
		}
		if envelope.Type != "Notification" {
			return map[string]domain.Event{}, fmt.Errorf("invalid SNS envelope: type must be Notification")
		}
		if strings.TrimSpace(envelope.Message) == "" {
			return map[string]domain.Event{}, fmt.Errorf("invalid SNS envelope: message is required")
		}

		var evt domain.Event
		if err := json.Unmarshal([]byte(envelope.Message), &evt); err != nil {
			return map[string]domain.Event{}, err
		}
		if err := validateEventAccountID(evt); err != nil {
			return map[string]domain.Event{}, err
		}
		evts[*m.ReceiptHandle] = evt
	}
	return evts, nil
}

func validateEventAccountID(evt domain.Event) error {
	data, ok := evt.Data.(map[string]any)
	if !ok {
		return domain.ErrInvalidAccountID
	}
	raw, ok := data["account_id"].(string)
	if !ok {
		return domain.ErrInvalidAccountID
	}
	_, err := domain.ParseAccountID(raw)
	return err
}
