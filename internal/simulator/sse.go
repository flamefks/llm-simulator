package simulator

import (
	"context"
	"strings"
	"time"
)

type Chunk struct {
	Content string
	Done    bool
}

func GenerateWords(ctx context.Context, prompt string, delay time.Duration) <-chan Chunk {
	out := make(chan Chunk)

	go func() {
		defer close(out)

		prompt = strings.TrimSpace(prompt)

		response := "Simulated LLM response for your prompt: " + prompt
		words := strings.Fields(response)

		for i, word := range words {
			content := word
			if i < len(words)-1 {
				content += " "
			}

			select {
			case <-ctx.Done():
				return
			case <-time.After(delay):
			}

			if !sendChMessage(ctx, out, Chunk{Content: content}) {
				return
			}
		}
		sendChMessage(ctx, out, Chunk{Done: true})
	}()

	return out
}

func sendChMessage(ctx context.Context, out chan<- Chunk, chunk Chunk) bool {
	select {
	case <-ctx.Done():
		return false
	case out <- chunk:
		return true
	}
}
