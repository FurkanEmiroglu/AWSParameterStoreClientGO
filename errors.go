package parameterstorego

import (
	"errors"
)

var (
	ErrLoadConfig   error = errors.New("could not load config")
	ErrSSMClientNil error = errors.New("could not initialize ssm client")
	ErrGetParameter error = errors.New("could not resolve parameter")
	ErrParameterNil error = errors.New("parameter resolve response is nil")
)
