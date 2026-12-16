package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"ai-tinkerers/samples"
)

func main() {
	hermesURL := flag.String("hermes", envOr("HERMES_URL", "http://localhost:8000"), "Hermes base URL")
	ollamaURL := flag.String("ollama", envOr("OLLAMA_URL", "http://localhost:11434"), "Ollama base URL")
	model := flag.String("model", envOr("OLLAMA_MODEL", "qwen2.5:0.5b"), "Ollama model configured for Hermes")
	agent := flag.String("agent", envOr("HERMES_AGENT", "Hermes"), "Hermes virtual-agent id")
	prompt := flag.String("prompt", "Create a small review queue for incoming support requests.", "Prompt to send to Hermes")
	timeout := flag.Duration("timeout", 3*time.Minute, "End-to-end timeout")
	flag.Parse()

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	client := samples.HermesOllamaClient{
		HermesURL: *hermesURL,
		OllamaURL: *ollamaURL,
		Model:     *model,
		AgentID:   *agent,
	}
	report, err := client.RunPrompt(ctx, samples.IntegrationRequest{Prompt: *prompt})
	if err != nil {
		fmt.Fprintf(os.Stderr, "FAIL integration: %v\n", err)
		fmt.Fprintln(os.Stderr, "Start the local stack or override -hermes, -ollama, and -model.")
		os.Exit(1)
	}

	fmt.Println("Hermes + Ollama integration proof")
	fmt.Printf("1. Hermes connected: %s (%s)\n", report.HermesService, report.HermesURL)
	fmt.Printf("   agent: %s\n", report.AgentID)
	fmt.Printf("2. Ollama model available: %s (%s)\n", report.Model, report.OllamaURL)
	fmt.Printf("3. Prompt sent: %s\n", report.Prompt)
	fmt.Printf("   policy decision: %s (confidence %.2f)\n", report.PolicyAction, report.PolicyConfidence)
	fmt.Printf("   policy reasoning: %s\n", oneLine(report.PolicyReasoning))
	fmt.Println("4. Model-backed Hermes plan:")
	fmt.Printf("   model: %s\n", report.Model)
	fmt.Printf("   tokens: prompt=%d completion=%d\n", report.PromptTokens, report.OutputTokens)
	fmt.Printf("   duration: %dms\n", report.DurationMS)
	fmt.Printf("   rationale: %s\n", oneLine(report.Rationale))
	for _, task := range report.Tasks {
		fmt.Printf("   task %d [%s] %s → %s\n", task.Ordinal, task.Kind, task.Title, task.AssignedAgent)
	}
	fmt.Println("Verification:")
	for _, check := range report.Verification {
		fmt.Printf("   %s\n", check)
	}
}

func envOr(name, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(name)); value != "" {
		return value
	}
	return fallback
}

func oneLine(value string) string {
	return strings.Join(strings.Fields(value), " ")
}
