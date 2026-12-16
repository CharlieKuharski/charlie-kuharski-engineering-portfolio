# OpenMission architecture

```mermaid
flowchart LR
  B[Business request] --> AC[Acceptance criteria]
  AC --> H[Hermes session]
  H --> O[Ollama / open-weight model]
  H --> W[Small bounded work items]
  W --> G[Generated application]
  G --> D[Docker runtime]
  D --> T[Browser and API tests]
  D --> S[Security scan]
  T --> V{Pass?}
  S --> V
  V -- no --> H
  V -- yes --> I[Portable application image]
  I --> P[Customer production environment]
```

## The point of the diagram

The model is one component. OpenMission adds the delivery boundary around it.
The business request becomes a contract, Hermes keeps the work bounded, Ollama provides the model connection, and the generated application must pass runtime tests and security checks before promotion.

## What to show live

1. Start with a request.
2. Show the acceptance criteria.
3. Run `go run ./cmd/hermes-ollama-demo` from the sample directory.
4. Show the Hermes health check and the Ollama model availability check.
5. Send the prompt to Hermes' `POST /policy/decide` and `POST /plan/story`
   boundaries. Point out the agent decision, returned model, prompt/completion
   token counts, duration, rationale, and tasks.
6. Call out the PASS lines: the named agent accepted the prompt, no fallback,
   non-empty model telemetry, and a non-empty plan.
7. Continue to the generated application, acceptance tests, and security
   result when showing the full OpenMission loop.
