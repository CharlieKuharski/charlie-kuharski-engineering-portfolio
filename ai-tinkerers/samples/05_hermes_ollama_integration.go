package samples

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// HermesOllamaClient is the small, observable boundary used by the live demo.
// Hermes owns the prompt and planning policy; Ollama remains behind Hermes as
// the model provider. Keeping both URLs explicit makes the connection easy to
// inspect and keeps the sample usable with either Docker or local services.
type HermesOllamaClient struct {
	HermesURL  string
	OllamaURL  string
	Model      string
	AgentID    string
	HTTPClient *http.Client
}

type IntegrationRequest struct {
	Prompt string
}

type IntegrationReport struct {
	HermesService    string
	HermesURL        string
	OllamaURL        string
	AgentID          string
	Prompt           string
	PolicyAction     string
	PolicyConfidence float64
	PolicyReasoning  string
	Model            string
	PromptTokens     int
	OutputTokens     int
	DurationMS       int
	Rationale        string
	Tasks            []PlannedTask
	Verification     []string
}

type HermesHealth struct {
	Status             string   `json:"status"`
	Service            string   `json:"service"`
	OllamaURL          string   `json:"ollama_url"`
	KnownVirtualAgents []string `json:"known_virtual_agents"`
}

type OllamaTags struct {
	Models []struct {
		Name string `json:"name"`
	} `json:"models"`
}

type planStoryRequest struct {
	MissionID          string   `json:"mission_id"`
	MissionSlug        string   `json:"mission_slug"`
	MissionName        string   `json:"mission_name"`
	StoryTitle         string   `json:"story_title"`
	Description        string   `json:"description"`
	AcceptanceCriteria string   `json:"acceptance_criteria"`
	Labels             []string `json:"labels"`
	HermesModel        string   `json:"hermes_model"`
}

type planStoryResponse struct {
	FirstAssignedAgent string        `json:"first_assigned_agent"`
	UsedFallback       bool          `json:"used_fallback"`
	Tasks              []PlannedTask `json:"tasks"`
	Rationale          string        `json:"rationale"`
	Model              string        `json:"model"`
	PromptTokens       int           `json:"tokens_prompt"`
	OutputTokens       int           `json:"tokens_completion"`
	DurationMS         int           `json:"duration_ms"`
	FallbackReason     string        `json:"fallback_reason"`
}

type policyRequest struct {
	AgentID              string         `json:"agent_id"`
	TaskID               string         `json:"task_id"`
	Context              map[string]any `json:"context"`
	BudgetRemainingCents int            `json:"budget_remaining_cents"`
}

type policyResponse struct {
	Action             string  `json:"action"`
	Confidence         float64 `json:"confidence"`
	Reasoning          string  `json:"reasoning"`
	EstimatedCostCents int     `json:"estimated_cost_cents"`
}

type PlannedTask struct {
	LocalID            int            `json:"local_id"`
	Title              string         `json:"title"`
	Description        string         `json:"description"`
	AcceptanceCriteria string         `json:"acceptance_criteria"`
	AssignedAgent      string         `json:"assigned_agent"`
	Ordinal            int            `json:"ordinal"`
	DependsOn          []int          `json:"depends_on"`
	Kind               string         `json:"kind"`
	TaskMetadata       map[string]any `json:"task_metadata"`
}

func (c HermesOllamaClient) client() *http.Client {
	if c.HTTPClient != nil {
		return c.HTTPClient
	}
	return http.DefaultClient
}

// RunPrompt proves the complete path:
//
//  1. connect to Hermes and read its health;
//  2. confirm the selected Ollama model is available;
//  3. send the prompt to the Hermes agent policy boundary and planner;
//  4. return the policy result, model telemetry, and plan for verification.
func (c HermesOllamaClient) RunPrompt(ctx context.Context, req IntegrationRequest) (IntegrationReport, error) {
	if strings.TrimSpace(req.Prompt) == "" {
		return IntegrationReport{}, fmt.Errorf("prompt is required")
	}
	if strings.TrimSpace(c.Model) == "" {
		return IntegrationReport{}, fmt.Errorf("model is required")
	}
	if strings.TrimSpace(c.AgentID) == "" {
		return IntegrationReport{}, fmt.Errorf("agent id is required")
	}

	hermesURL := strings.TrimRight(c.HermesURL, "/")
	ollamaURL := strings.TrimRight(c.OllamaURL, "/")
	if hermesURL == "" || ollamaURL == "" {
		return IntegrationReport{}, fmt.Errorf("Hermes and Ollama URLs are required")
	}

	var health HermesHealth
	if err := c.getJSON(ctx, hermesURL+"/health", &health); err != nil {
		return IntegrationReport{}, fmt.Errorf("connect to Hermes: %w", err)
	}
	if health.Status != "ok" {
		return IntegrationReport{}, fmt.Errorf("Hermes health check returned status %q", health.Status)
	}
	if len(health.KnownVirtualAgents) > 0 && !contains(health.KnownVirtualAgents, c.AgentID) {
		return IntegrationReport{}, fmt.Errorf("Hermes agent %q is not registered", c.AgentID)
	}

	var tags OllamaTags
	if err := c.getJSON(ctx, ollamaURL+"/api/tags", &tags); err != nil {
		return IntegrationReport{}, fmt.Errorf("connect to Ollama: %w", err)
	}
	if !hasModel(tags, c.Model) {
		return IntegrationReport{}, fmt.Errorf("Ollama model %q is not available", c.Model)
	}

	var policy policyResponse
	if err := c.postJSON(ctx, hermesURL+"/policy/decide", policyRequest{
		AgentID: c.AgentID,
		TaskID:  "ai-tinkerers-hermes-ollama-demo",
		Context: map[string]any{
			"prompt":    req.Prompt,
			"operation": "plan_story",
		},
		BudgetRemainingCents: 100,
	}, &policy); err != nil {
		return IntegrationReport{}, fmt.Errorf("send prompt to Hermes agent: %w", err)
	}
	if strings.TrimSpace(policy.Reasoning) == "" {
		return IntegrationReport{}, fmt.Errorf("Hermes agent returned empty policy reasoning")
	}

	criteria := strings.Join([]string{
		"- Hermes receives the supplied prompt.",
		"- Hermes uses the configured Ollama model to produce the plan.",
		"- The response includes model telemetry and at least one planned task.",
	}, "\n")
	payload := planStoryRequest{
		MissionID:          "ai-tinkerers-hermes-ollama-demo",
		MissionSlug:        "ai-tinkerers-hermes-ollama-demo",
		MissionName:        "AI Tinkerers Hermes and Ollama demo",
		StoryTitle:         "Demonstrate a model-backed Hermes plan",
		Description:        req.Prompt,
		AcceptanceCriteria: criteria,
		Labels:             []string{"sample", "hermes", "ollama"},
		HermesModel:        c.Model,
	}

	var planned planStoryResponse
	if err := c.postJSON(ctx, hermesURL+"/plan/story", payload, &planned); err != nil {
		return IntegrationReport{}, fmt.Errorf("send prompt to Hermes: %w", err)
	}
	if planned.UsedFallback {
		return IntegrationReport{}, fmt.Errorf("Hermes returned a fallback plan: %s", planned.FallbackReason)
	}
	if planned.Model == "" {
		return IntegrationReport{}, fmt.Errorf("Hermes response did not report the Ollama model")
	}
	if len(planned.Tasks) == 0 {
		return IntegrationReport{}, fmt.Errorf("Hermes response contained no planned tasks")
	}

	return IntegrationReport{
		HermesService:    health.Service,
		HermesURL:        hermesURL,
		OllamaURL:        ollamaURL,
		AgentID:          c.AgentID,
		Prompt:           req.Prompt,
		PolicyAction:     policy.Action,
		PolicyConfidence: policy.Confidence,
		PolicyReasoning:  policy.Reasoning,
		Model:            planned.Model,
		PromptTokens:     planned.PromptTokens,
		OutputTokens:     planned.OutputTokens,
		DurationMS:       planned.DurationMS,
		Rationale:        planned.Rationale,
		Tasks:            planned.Tasks,
		Verification: []string{
			"PASS Hermes health endpoint responded with status ok",
			fmt.Sprintf("PASS Hermes agent %q accepted the prompt (%s)", c.AgentID, policy.Action),
			fmt.Sprintf("PASS Ollama advertised model %q", c.Model),
			fmt.Sprintf("PASS Hermes returned model telemetry for %q", planned.Model),
			"PASS Hermes returned a non-empty plan without fallback",
		},
	}, nil
}

func hasModel(tags OllamaTags, wanted string) bool {
	for _, model := range tags.Models {
		if model.Name == wanted {
			return true
		}
	}
	return false
}

func contains(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}

func (c HermesOllamaClient) getJSON(ctx context.Context, url string, dst any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	return c.doJSON(req, dst)
}

func (c HermesOllamaClient) postJSON(ctx context.Context, url string, payload any, dst any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	return c.doJSON(req, dst)
}

func (c HermesOllamaClient) doJSON(req *http.Request, dst any) error {
	resp, err := c.client().Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= http.StatusMultipleChoices {
		message, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<10))
		return fmt.Errorf("HTTP %s: %s", resp.Status, strings.TrimSpace(string(message)))
	}
	if err := json.NewDecoder(resp.Body).Decode(dst); err != nil {
		return fmt.Errorf("decode JSON response: %w", err)
	}
	return nil
}
