package sqs

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/sqs"
	caws "github.com/clodoaldomarques/core-sdk/pkg/aws"
	"github.com/clodoaldomarques/core-sdk/pkg/zap/logger"
)

// NewSQSClient builds the AWS client from the configuration supplied by the
// composition root. Clients are safe for concurrent reuse.
func NewSQSClient(ctx context.Context, c caws.Config) (*sqs.Client, error) {
	cfg, err := caws.NewCustomConfig(ctx, c)
	if err != nil {
		logger.Error(ctx, "falha ao carregar configuração:", logger.Fields{
			"error":      err.Error(),
			"AwsRegion":  cfg.Region,
			"AwsAddress": cfg.BaseEndpoint,
		})
		return nil, err
	}
	return sqs.NewFromConfig(cfg), nil
}
