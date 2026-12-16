package samples

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// OpenMission can use an open-weight model through Ollama. The adapter keeps
// model selection behind one small interface so the workflow can be tested
// without coupling every step to a vendor API.
type OllamaClient struct {
	BaseURL string
	Model   string
}

func (c OllamaClient) Generate(ctx context.Context, prompt string) (string, error) {
	body, _ := json.Marshal(map[string]any{
		"model": c.Model, "prompt": prompt, "stream": false,
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		strings.TrimRight(c.BaseURL, "/")+"/api/generate", strings.NewReader(string(body)))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("ollama status %s", resp.Status)
	}
	var result struct {
		Response string `json:"response"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}
	return result.Response, nil
}
