package teachai

import (
	"context"

	llama "github.com/tcpipuk/llama-go"
)

type LocalProvider struct {
	model    *llama.Model
	llamaCtx *llama.Context
}

func NewLocalProvider(modelPath string) (*LocalProvider, error) {
	model, err := llama.LoadModel(modelPath,
		llama.WithGPULayers(-1))
	if err != nil {
		return nil, err
	}
	llamaCtx, err := model.NewContext()
	if err != nil {
		model.Close()
		return nil, err
	}
	return &LocalProvider{model: model, llamaCtx: llamaCtx}, nil
}

func (l *LocalProvider) Complete(ctx context.Context, prompt string) (string, error) {
	resp, err := l.llamaCtx.Generate(prompt)
	if err != nil {
		return "", err
	}
	return resp, nil
}
