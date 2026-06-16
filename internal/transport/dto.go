package transport

type PromptRequest struct {
	Prompt string `json:"prompt"`
}

type PromptResponse struct {
	Type    string `json:"type"`
	Content string `json:"content,omitempty"`
}
