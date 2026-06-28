package anthropic

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const model = "claude-sonnet-4-6"

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type request struct {
	Model     string    `json:"model"`
	MaxTokens int       `json:"max_tokens"`
	Messages  []message `json:"messages"`
}

type response struct {
	Content []struct {
		Text string `json:"text"`
	} `json:"content"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func Complete(apiKey, prompt string) (string, error) {
	body, _ := json.Marshal(request{
		Model:     model,
		MaxTokens: 1000,
		Messages:  []message{{Role: "user", Content: prompt}},
	})

	req, err := http.NewRequest("POST", "https://api.anthropic.com/v1/messages", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	data, _ := io.ReadAll(resp.Body)
	var r response
	if err := json.Unmarshal(data, &r); err != nil {
		return "", err
	}
	if r.Error != nil {
		return "", fmt.Errorf("anthropic: %s", r.Error.Message)
	}
	if len(r.Content) == 0 {
		return "", fmt.Errorf("anthropic: empty response")
	}
	return r.Content[0].Text, nil
}

func TestKey(apiKey string) error {
	_, err := Complete(apiKey, "Say OK")
	return err
}
