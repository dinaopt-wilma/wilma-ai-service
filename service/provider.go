package service

import (
	"context"
)

type LLMProvider interface {
	Generate(ctx context.Context, messages []Message) (string, error)
}
