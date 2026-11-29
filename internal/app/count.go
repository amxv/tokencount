package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type provider struct{ name, key, endpoint, countField string }

var openai = provider{"openai", "OPENAI_API_KEY", "https://api.openai.com/v1/responses/input_tokens", "input_tokens"}
var anthropic = provider{"anthropic", "ANTHROPIC_API_KEY", "https://api.anthropic.com/v1/messages/count_tokens", "input_tokens"}
var google = provider{"google", "GEMINI_API_KEY", "https://generativelanguage.googleapis.com/v1beta/models/", "totalTokens"}
var models = map[string]provider{
	"gpt-6.2-astra": openai, "gpt-6.2-sol": openai, "gpt-6.1-terra": openai, "gpt-6-luna": openai,
	"claude-fable-5-2": anthropic, "claude-opus-5-5": anthropic, "claude-sonnet-5-5": anthropic, "claude-haiku-5-5": anthropic,
	"gemini-4-neon": google, "gemini-4-carbon": google, "gemini-4-hydrogen": google,
}

var client = &http.Client{Timeout: 90 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func (p provider) count(model, input, key string) (int, error) {
	endpoint := p.endpoint
	headers := http.Header{"Content-Type": {"application/json"}}
	var payload map[string]any
	switch p {
	case openai:
		headers.Set("Authorization", "Bearer "+key)
		payload = map[string]any{"model": model, "input": input}
	case anthropic:
		headers.Set("x-api-key", key)
		headers.Set("anthropic-version", "2023-06-01")
		payload = map[string]any{"model": model, "messages": []map[string]string{{"role": "user", "content": input}}}
	case google:
		headers.Set("x-goog-api-key", key)
		endpoint += model + ":countTokens"
		payload = map[string]any{"contents": []map[string]any{{"role": "user", "parts": []map[string]string{{"text": input}}}}}
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return 0, err
	}
	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return 0, err
	}
	req.Header = headers
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return 0, fmt.Errorf("%s count request returned %s", model, resp.Status)
	}
	// OpenAI includes non-numeric metadata alongside its count.
	var fields map[string]json.RawMessage
	if err := json.NewDecoder(resp.Body).Decode(&fields); err != nil {
		return 0, err
	}
	var n *int
	if err := json.Unmarshal(fields[p.countField], &n); err != nil || n == nil || *n < 0 {
		return 0, fmt.Errorf("%s returned an invalid %s", model, p.countField)
	}
	return *n, nil
}
