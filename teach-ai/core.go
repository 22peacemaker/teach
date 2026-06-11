package teachai

import (
	"github.com/22peacemaker/teach/teach-ai/go-llama.cpp"
)

type LocalProvider struct {
	model *llama.Model
}
