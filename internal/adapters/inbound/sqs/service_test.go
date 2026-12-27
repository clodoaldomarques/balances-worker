package sqs

import (
	"encoding/json"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sqs/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const processEntryPayload = `{
	"event_id": "3bd713ad-4ffd-93d5-9eaa-2c52f59582e0",
	"event_type": "process_entry",
	"event_data": {
		"account_id": "00000000-0000-4000-8000-000000000001",
		"org_id": "TN-1",
		"correlation_id": "cid-1",
		"processing_code": "101",
		"program_id": 200,
		"impacts": [],
		"limits": {},
		"balances": {},
		"version": 1,
		"created_at": "2026-12-19T12:00:00Z"
	},
	"event_date": "2026-12-19T12:00:00Z"
}`

func TestMessageToEventAcceptsSNSEnvelope(t *testing.T) {
	body := `{"Type":"Notification","MessageId":"sns-1","TopicArn":"arn:aws:sns:us-east-1:000000000000:balances-sns-topic","Message":` + quoteJSON(processEntryPayload) + `}`

	events, err := messageToEvent([]types.Message{{
		Body:          aws.String(body),
		ReceiptHandle: aws.String("rh-1"),
	}})
	require.NoError(t, err)
	require.Contains(t, events, "rh-1")
	assert.Equal(t, "3bd713ad-4ffd-93d5-9eaa-2c52f59582e0", events["rh-1"].EventID.String())
	assert.Equal(t, "process_entry", events["rh-1"].EventType)
}

func TestMessageToEventRejectsNonSNSEnvelopes(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{name: "invalid json", body: `{"Message":`},
		{name: "direct event envelope", body: processEntryPayload},
		{name: "missing type", body: `{"Message":"{}"}`},
		{name: "wrong type", body: `{"Type":"SubscriptionConfirmation","Message":"{}"}`},
		{name: "missing message", body: `{"Type":"Notification"}`},
		{name: "invalid nested event", body: `{"Type":"Notification","Message":"{"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := messageToEvent([]types.Message{{
				Body:          aws.String(tt.body),
				ReceiptHandle: aws.String("rh-1"),
			}})
			require.Error(t, err)
		})
	}
}

func quoteJSON(v string) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func TestMessageToEventRejectsInvalidAccountID(t *testing.T) {
	tests := []struct {
		name string
		id   string
	}{
		{name: "missing account_id", id: `"other":"x"`},
		{name: "numeric account_id", id: `"account_id":100`},
		{name: "nil uuid", id: `"account_id":"00000000-0000-0000-0000-000000000000"`},
		{name: "malformed", id: `"account_id":"abc"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			payload := `{"event_id":"3bd713ad-4ffd-93d5-9eaa-2c52f59582e0","event_type":"process_entry","event_data":{` + tt.id + `},"event_date":"2026-12-19T12:00:00Z"}`
			body := `{"Type":"Notification","MessageId":"sns-1","Message":` + quoteJSON(payload) + `}`
			_, err := messageToEvent([]types.Message{{
				Body:          aws.String(body),
				ReceiptHandle: aws.String("rh-1"),
			}})
			require.Error(t, err)
		})
	}
}
