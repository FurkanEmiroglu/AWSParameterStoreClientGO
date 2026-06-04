package parameterstorego

import (
	"context"

	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/ssm"
)

type client struct {
	ssmClient            *ssm.Client
	vault                vault
	defaultResolveOption resolveOption
}

type ParameterStoreClient interface {
	Resolve(ctx context.Context, name string, opts ...ResolveOption) (string, error)
}

func NewResolver(ctx context.Context, cfg *aws.Config, opts ...ResolveOption) (ParameterStoreClient, error) {
	if cfg == nil {
		config, err := config.LoadDefaultConfig(ctx)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrLoadConfig, err)
		}
		cfg = &config
	}

	ssmClient := ssm.NewFromConfig(*cfg)
	if ssmClient == nil {
		return nil, ErrSSMClientNil
	}

	option := resolveOption{
		useDecryption:  false,
		useCache:       false,
		cacheTimeout:   false,
		timeoutSeconds: 60,
	}

	for _, opt := range opts {
		if opt != nil {
			opt(&option)
		}
	}

	return &client{
		ssmClient:            ssmClient,
		vault:                newVault(),
		defaultResolveOption: option,
	}, nil
}

// Resolve implements [ParameterStoreClient].
func (c *client) Resolve(ctx context.Context, name string, opts ...ResolveOption) (string, error) {
	if c == nil || c.ssmClient == nil {
		return "", ErrSSMClientNil
	}

	options := c.defaultResolveOption

	for _, opt := range opts {
		if opt != nil {
			opt(&options)
		}
	}

	if options.useCache {
		v, ok := c.vault.read(vaultKey{name: name, decryption: options.useDecryption})
		if ok {
			if options.cacheTimeout && v.IsOutdated(options.timeoutSeconds) {
				c.vault.delete(vaultKey{name: name, decryption: options.useDecryption})
			} else {
				return v.Value, nil
			}
		}
	}

	resp, err := c.ssmClient.GetParameter(ctx, &ssm.GetParameterInput{
		Name:           aws.String(name),
		WithDecryption: aws.Bool(options.useDecryption),
	})

	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrGetParameter, err)
	}

	if resp == nil || resp.Parameter == nil || resp.Parameter.Value == nil {
		return "", ErrParameterNil
	}

	if options.useCache {
		item := vaultItem{
			Key: vaultKey{
				name:       name,
				decryption: options.useDecryption,
			},
			Value:     *resp.Parameter.Value,
			Timestamp: time.Now(),
		}
		c.vault.write(item)
		return item.Value, nil
	}
	return *resp.Parameter.Value, nil
}
