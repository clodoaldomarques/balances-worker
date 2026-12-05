#!/bin/bash
# Provisiona a fila SQS (com DLQ) e o tópico SNS usados pela balances-worker.
# O tópico permite simular a balances-api publicando eventos de verdade.
# Idempotente: pode rodar novamente quando o container for reiniciado.
set -euo pipefail

TOPIC_ARN="$(awslocal sns create-topic --name balances-sns-topic --query TopicArn --output text)"

DLQ_URL="$(awslocal sqs create-queue --queue-name balances-sqs-dlq-queue --query QueueUrl --output text)"
DLQ_ARN="$(awslocal sqs get-queue-attributes \
  --queue-url "$DLQ_URL" \
  --attribute-names QueueArn \
  --query 'Attributes.QueueArn' \
  --output text)"

QUEUE_URL="$(awslocal sqs create-queue --queue-name balances-sqs-queue --query QueueUrl --output text)"
QUEUE_ARN="$(awslocal sqs get-queue-attributes \
  --queue-url "$QUEUE_URL" \
  --attribute-names QueueArn \
  --query 'Attributes.QueueArn' \
  --output text)"

awslocal sqs set-queue-attributes \
  --queue-url "$QUEUE_URL" \
  --attributes "{\"RedrivePolicy\":\"{\\\"deadLetterTargetArn\\\":\\\"$DLQ_ARN\\\",\\\"maxReceiveCount\\\":\\\"10\\\"}\"}" >/dev/null

awslocal sns subscribe \
  --topic-arn "$TOPIC_ARN" \
  --protocol sqs \
  --notification-endpoint "$QUEUE_ARN" >/dev/null

echo "localstack-init: balances-worker pronto"
