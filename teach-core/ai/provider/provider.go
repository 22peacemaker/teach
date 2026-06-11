package provider

import "context"

type LLMProvider interface {
	Complete(ctx context.Context, prompt string) (string, error)
}
