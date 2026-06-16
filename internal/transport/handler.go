package transport

import (
	"encoding/json"
	"fmt"
	sim "llm-stream-simulator/internal/simulator"
	"log/slog"
	"net/http"
	"time"
)

type HttpHandler struct {
	logger      *slog.Logger
	LLMInterval time.Duration
}

func NewHttpHandler(logger *slog.Logger, LLMInterval time.Duration) *HttpHandler {
	return &HttpHandler{
		logger:      logger,
		LLMInterval: LLMInterval,
	}
}

func (h *HttpHandler) SSEHandler(w http.ResponseWriter, r *http.Request) {
	var req PromptRequest
	if r.Method != http.MethodPost {
		h.logger.Warn("Request with unallowed method", "method", r.Method, "address", r.RemoteAddr)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Warn("Could not decode user request", "address", r.RemoteAddr)
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	if req.Prompt == "" {
		h.logger.Warn("Empty prompt received", "address", r.RemoteAddr)
		http.Error(w, "promp can not be empty", http.StatusUnprocessableEntity)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
	}

	sessionStartTime := time.Now()
	genChannel := sim.GenerateWords(r.Context(), req.Prompt, h.LLMInterval)
	for chData := range genChannel {
		select {
		case <-r.Context().Done():
			sessionDuration := time.Since(sessionStartTime)
			h.logger.Info("Client has finished his session", "address", r.RemoteAddr,
				"seconds_duration", sessionDuration.Seconds(),
			)
			return
		default:
			var ansType string
			if chData.Done {
				ansType = "done"
			} else {
				ansType = "token"
			}

			resp := PromptResponse{
				Type:    ansType,
				Content: chData.Content,
			}

			data, err := json.Marshal(resp)
			if err != nil {
				h.logger.Warn("Failed serialized response to json", "bad_data", resp,
					"address", r.RemoteAddr,
				)
				return
			}
			h.logger.Info("Message from llm stream sending to user", "message",
				data, "address", r.RemoteAddr,
			)

			_, err = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", resp.Type, data)
			if err != nil {
				h.logger.Warn("Failed to write answer in SSE format", "bad_data", resp,
					"address", r.RemoteAddr,
				)
				return
			}

			flusher.Flush()
		}
	}

}
