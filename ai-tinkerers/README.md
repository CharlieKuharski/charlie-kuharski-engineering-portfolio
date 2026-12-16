# OpenMission at AI Tinkerers

## The story

I kept burning through model tokens on large software tasks. The output often looked plausible, but the code quality was inconsistent and the feedback arrived too late.

So I built OpenMission around a simpler rule. Break the work into manageable pieces, define what success means before building, and test each piece before moving on.

That became two core ideas.

- **Acceptance criteria** describe the behavior the application must demonstrate.
- **Tests** check those criteria against the running application.

OpenMission turns a business request into a project that can be built, run, tested, reviewed, repaired and rebuilt.

## 15-minute demo arc

### 0:00–2:00 — Why I built it

AI coding agents are good at producing code. They are less reliable when the task is vague, large and allowed to run without checkpoints.

My failure mode was expensive. I spent tokens on broad work, waited for a result, and then discovered that the implementation did not satisfy the behavior I actually needed.

OpenMission makes the unit of work smaller and makes the acceptance test part of the request.

### 2:00–5:00 — Start with a business request

Use the shift checklist example or the complaint review desk.

Say what the user needs, who will use it, and what a successful result must show.

Point out that the request does not prescribe the implementation. OpenMission turns the intent into a project brief, user stories and acceptance criteria.

### 5:00–9:00 — Build, run and inspect

Show the generated application running in Docker. Walk through one user path.

Emphasize the loop.

1. Describe the behavior.
2. Write the acceptance criterion.
3. Build the application.
4. Run the application in an isolated runtime.
5. Exercise the behavior through the browser.
6. Keep the result only when the criterion passes.

### 9:00–12:00 — Show the QA boundary

Open the Tests view. Show the checks for sign-in, the model call, the returned decision and the recorded approval.

The important detail is that the test observes the running application and its API behavior. It does not merely check that files exist or that a function returns a value in isolation.

### 12:00–14:00 — Security and repair

Show the security scan and a repair flow if time allows. Explain that a repair must pass the existing regression tests and a fresh security scan before promotion.

Useful phrasing

> The agent can propose a fix. The application still has to prove that the fix works and that the finding is gone.

### 14:00–15:00 — Close

OpenMission is the delivery loop around AI-generated software. It turns a large, expensive prompt into smaller work with a visible contract and a testable result.

## Technical challenges worth discussing

### 1. Turning intent into a contract

The hardest part is often deciding what the application must demonstrate. Acceptance criteria make that decision explicit before code generation starts.

### 2. Testing the real boundary

Unit tests can pass while the application is unusable. OpenMission runs the generated app, drives it through the browser, calls the selected workflow, and checks the resulting state.

### 3. Keeping repairs honest

Security repair is a loop with a hard boundary. The agent may change dependencies or application files, but the candidate must still pass regression tests and a new scan.

### 4. Isolating generated work

Each project needs a controlled workspace, a reproducible runtime and a clear record of what was built and tested.

### 5. Spending tokens where they matter

Smaller tasks create shorter feedback loops. The system can reuse context, stop after a failed criterion, and ask for a targeted change instead of regenerating an entire project.

## Runnable code samples

The first four files isolate the design boundaries. The fifth sample connects
those boundaries into a model-backed path that can be run against the local
CodeSwarm services:

```text
prompt → Hermes agent → Ollama → Hermes plan + model telemetry → verification output
```

`05_hermes_ollama_integration.go` checks Hermes health, confirms the configured
Ollama model is available, sends the prompt to the Hermes agent's policy
endpoint and planner, and refuses to report success if Hermes used a fallback
or omitted model telemetry. The CLI prints the prompt, policy decision,
selected model, token counts, generated tasks, and explicit PASS checks.

Run the live path from this directory after the Hermes and Ollama services are
running:

```sh
go test ./...
go run ./cmd/hermes-ollama-demo \
  -prompt "Create a small review queue for incoming support requests." \
  -model "qwen2.5:0.5b"
```

The URLs and model can also be set with `HERMES_URL`, `OLLAMA_URL`, and
`OLLAMA_MODEL`. Use `-timeout` for a cold local model, for example
`-timeout 5m`.

The snippets below remain intentionally small. They show the design pattern
without exposing private application code.

### Acceptance criteria as data

```go
type AcceptanceCriterion struct {
    ID          string `json:"id"`
    Description string `json:"description"`
    TestCommand string `json:"testCommand"`
}
```

### Candidate validation before promotion

```go
candidate, err := runtime.Validate(ctx, stage, projectID)
if err != nil {
    return fail("candidate build or browser validation failed")
}

report, err := security.Scan(ctx, stage)
if err != nil || report.HasUnresolvedFindings() {
    return fail("security verification did not pass")
}

return promote(candidate)
```

### The rule to repeat aloud

```text
Build a small piece.
State how it proves success.
Run the proof against the application.
Only then continue.
```

## Questions to invite

- What is the smallest acceptance test that would make this workflow useful?
- Which checks belong at the application boundary rather than inside a unit test?
- How should an agent report a failure so the next attempt is cheaper?
- What should be required before an AI-generated application can reach production?

## Claims to keep qualified

- The local complaint demo trained on 130 labeled examples and matched four held-out cases. That is a demonstration, not a production accuracy claim.
- The current security workflow scans and repairs generated projects. The portable image registry and AI penetration testing work remain part of the Cloud roadmap.
- OpenMission reduces the cost of feedback and delivery. The Cloud unit economics still need concurrent workload testing.
