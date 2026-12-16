# Speaker cheat sheet

## Opening

I built OpenMission because I kept burning through tokens on broad tasks and getting code that was not good enough. The problem was not only the model. The work was too large, the success condition was vague, and the feedback came too late.

OpenMission breaks the work into manageable pieces. Every piece gets acceptance criteria and tests before the next piece starts.

## The one-sentence explanation

OpenMission is the delivery and QA loop around AI-generated software.

## The integration proof

Run `go run ./cmd/hermes-ollama-demo` and narrate the four visible stages:

1. The sample connects to Hermes and reads `/health`.
2. It checks `/api/tags` so the model is known to be available in Ollama.
3. It sends one bounded prompt to Hermes `/policy/decide`, then sends the same
   prompt to `/plan/story` with the configured model.
4. It prints the agent decision, model name, token counts, timing, rationale,
   tasks, and PASS checks. A fallback plan or missing telemetry is treated as
   a failure.

The important distinction is that the sample does not call Ollama directly to
pretend it is an agent. Hermes receives the prompt and returns the plan; the
reported model metadata is the evidence that Hermes used the Ollama-backed
planner.

## If someone asks whether this is just a coding agent

Coding agents generate and change code. OpenMission adds the project contract, the running application, browser-level acceptance tests, security checks and the decision about whether a candidate can be promoted.

## If someone asks about hallucinations

I do not try to solve that with a better prompt alone. I reduce the size of the task and make the application demonstrate the requested behavior before it moves forward.

## If someone asks about token cost

Smaller tasks reduce wasted work. A failed criterion stops the loop near the defect instead of consuming another long generation cycle. Local open-weight models also avoid per-token model fees, although compute still costs money.

## If someone asks what is novel

The interesting part is the delivery boundary. The system connects business intent, acceptance criteria, a running application, browser tests and security verification in one loop.

## Closing

The lesson is simple. AI can generate a lot of software quickly. The hard part is making each piece small enough to evaluate and valuable enough to keep.
