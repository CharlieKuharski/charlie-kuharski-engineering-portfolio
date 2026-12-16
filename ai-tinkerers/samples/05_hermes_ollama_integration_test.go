package samples

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHermesOllamaClientRunsModelBackedPlan(t *testing.T) {
	var received planStoryRequest
	var receivedPolicy policyRequest

	ollama := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/tags" {
			t.Errorf("Ollama path = %s, want /api/tags", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(OllamaTags{Models: []struct {
			Name string `json:"name"`
		}{{Name: "qwen2.5:0.5b"}}})
	}))
	defer ollama.Close()

	hermes := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/health":
			_ = json.NewEncoder(w).Encode(HermesHealth{
				Status:             "ok",
				Service:            "hermes-v4",
				KnownVirtualAgents: []string{"Hermes"},
			})
		case "/policy/decide":
			if err := json.NewDecoder(r.Body).Decode(&receivedPolicy); err != nil {
				t.Fatalf("decode Hermes policy request: %v", err)
			}
			_ = json.NewEncoder(w).Encode(policyResponse{
				Action:     "proceed",
				Confidence: 0.95,
				Reasoning:  "The bounded request has budget and can be planned.",
			})
		case "/plan/story":
			if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
				t.Fatalf("decode Hermes request: %v", err)
			}
			_ = json.NewEncoder(w).Encode(planStoryResponse{
				UsedFallback: false,
				Model:        "qwen2.5:0.5b",
				PromptTokens: 41,
				OutputTokens: 18,
				DurationMS:   1234,
				Rationale:    "The request is small enough for a bounded plan.",
				Tasks: []PlannedTask{{
					Ordinal:       1,
					Kind:          "scaffold",
					Title:         "Create the review queue",
					AssignedAgent: "Claw-Mason",
				}},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer hermes.Close()

	prompt := "Create a small review queue for incoming support requests."
	report, err := (HermesOllamaClient{
		HermesURL: hermes.URL,
		OllamaURL: ollama.URL,
		Model:     "qwen2.5:0.5b",
		AgentID:   "Hermes",
	}).RunPrompt(context.Background(), IntegrationRequest{Prompt: prompt})
	if err != nil {
		t.Fatalf("RunPrompt() error = %v", err)
	}

	if receivedPolicy.AgentID != "Hermes" {
		t.Fatalf("policy agent = %q, want Hermes", receivedPolicy.AgentID)
	}
	if receivedPolicy.Context["prompt"] != prompt {
		t.Fatalf("policy prompt = %#v, want %q", receivedPolicy.Context["prompt"], prompt)
	}
	if received.Description != prompt {
		t.Fatalf("Hermes received prompt = %q, want %q", received.Description, prompt)
	}
	if received.HermesModel != "qwen2.5:0.5b" {
		t.Fatalf("Hermes received model = %q", received.HermesModel)
	}
	if !strings.Contains(received.AcceptanceCriteria, "Ollama model") {
		t.Fatal("request did not carry the model-backed acceptance check")
	}
	if report.Model != "qwen2.5:0.5b" || len(report.Tasks) != 1 {
		t.Fatalf("unexpected report: %+v", report)
	}
	if len(report.Verification) != 5 {
		t.Fatalf("verification checks = %d, want 5", len(report.Verification))
	}
}

func TestHermesOllamaClientRejectsUnavailableModelBeforePrompt(t *testing.T) {
	ollama := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(OllamaTags{Models: []struct {
			Name string `json:"name"`
		}{{Name: "other-model"}}})
	}))
	defer ollama.Close()

	planningCalled := false
	hermes := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/plan/story" || r.URL.Path == "/policy/decide" {
			planningCalled = true
		}
		_ = json.NewEncoder(w).Encode(HermesHealth{Status: "ok", Service: "hermes-v4"})
	}))
	defer hermes.Close()

	_, err := (HermesOllamaClient{
		HermesURL: hermes.URL,
		OllamaURL: ollama.URL,
		Model:     "qwen2.5:0.5b",
		AgentID:   "Hermes",
	}).RunPrompt(context.Background(), IntegrationRequest{Prompt: "hello"})
	if err == nil || !strings.Contains(err.Error(), "is not available") {
		t.Fatalf("error = %v, want unavailable-model error", err)
	}
	if planningCalled {
		t.Fatal("Hermes planner was called after model verification failed")
	}
}
