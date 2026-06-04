# AWS Parameter Store Client

A small Go helper for reading values from AWS Systems Manager Parameter Store.

It wraps the AWS SDK v2 `ssm.GetParameter` call with a simple `Resolve` method and optional in-memory caching.

## Install

```sh
go get github.com/FurkanEmiroglu/AWSParameterStoreClient
```

## Usage

```go
package main

import (
	"context"
	"fmt"

	parameterstorego "github.com/FurkanEmiroglu/AWSParameterStoreClient"
)

func main() {
	ctx := context.Background()

	resolver, err := parameterstorego.NewResolver(
		ctx,
		nil, // nil uses the default AWS config chain
		parameterstorego.Decryption(true),
		parameterstorego.CacheTimeout(600),
	)
	if err != nil {
		panic(err)
	}

	value, err := resolver.Resolve(ctx, "/my/service/parameter")
	if err != nil {
		panic(err)
	}

	fmt.Println(value)
}
```

You can also pass your own `aws.Config`:

```go
cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion("eu-central-1"))
if err != nil {
	panic(err)
}

resolver, err := parameterstorego.NewResolver(ctx, &cfg)
```

## Options

Options can be set when creating the resolver, and can be overridden for a single `Resolve` call.

```go
resolver, err := parameterstorego.NewResolver(
	ctx,
	nil,
	parameterstorego.Decryption(true),
	parameterstorego.Cache(true),
)

value, err := resolver.Resolve(
	ctx,
	"/my/service/public-value",
	parameterstorego.Decryption(false),
	parameterstorego.Cache(false),
)
```

Available options:

- `Decryption(true)` reads encrypted `SecureString` parameters with decryption enabled.
- `Cache(true)` keeps resolved values in memory.
- `CacheTimeout(seconds)` enables cache and refreshes values after the given number of seconds.

The cache key includes both the parameter name and the decryption setting.

## AWS Setup

When `NewResolver` receives a nil config, it calls `config.LoadDefaultConfig`, so it uses the normal AWS SDK credential and region lookup behavior.

The caller needs IAM permission for `ssm:GetParameter`. If `Decryption(true)` is used for a `SecureString`, the caller also needs permission to decrypt with the related KMS key.

## Notes

This library is intentionally small. It currently resolves one parameter at a time and keeps cache only in process memory.
