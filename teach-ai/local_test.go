package teachai

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"
)

func TestLocalProvider_Complete(t *testing.T) {
	modelPath := "../models/llama-2-7b-chat.Q3_K_M.gguf"
	if _, err := os.Stat(modelPath); err != nil {
		t.Skipf("Modell nicht gefunden (%s) – überspringe lokalen Modell-Test", modelPath)
	}
	text, err := os.ReadFile("../testdata/TestLocalProviderCompleteExampleTest.txt")
	if err != nil {
		t.Errorf("Cannot read promptfile %v", err)
	}

	t.Logf("Lade Modell: %s", modelPath)
	loadStart := time.Now()
	p, err := NewLocalProvider(modelPath)
	if err != nil {
		t.Fatalf("Modell laden: %v", err)
	}
	t.Logf("Modell geladen in %s", time.Since(loadStart).Round(time.Millisecond))

	prompt := fmt.Sprintf("Erstelle aus folgendem Text 3 Karteikarten als JSON-Array mit front/back: %s", text)
	t.Logf("Prompt: %s", prompt)

	genStart := time.Now()
	out, err := p.Complete(context.Background(), prompt)
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	t.Logf("Generiert in %s", time.Since(genStart).Round(time.Millisecond))
	t.Logf("Rohes Output:\n%s", out)
}
