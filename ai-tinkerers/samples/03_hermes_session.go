package samples

import "context"

// Hermes owns the bounded session loop. Each step has a purpose, a budget and
// a result that can be inspected before the next step starts.
type Step struct {
	Name   string
	Prompt string
	Budget int
}

type Result struct {
	Step   string
	Output string
	Error  error
}

type Generator interface {
	Generate(context.Context, string) (string, error)
}

func RunSession(ctx context.Context, model Generator, steps []Step) []Result {
	results := make([]Result, 0, len(steps))
	for _, step := range steps {
		output, err := model.Generate(ctx, step.Prompt)
		results = append(results, Result{Step: step.Name, Output: output, Error: err})
		if err != nil {
			break
		}
	}
	return results
}
