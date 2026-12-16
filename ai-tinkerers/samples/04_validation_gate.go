package samples

import "context"

type Candidate struct{ Image string }

type Validator interface {
	BuildAndTest(context.Context, string) (Candidate, error)
	SecurityScan(context.Context, Candidate) error
}

// Promotion happens only after the running application passes its checks and
// the security scan passes. A model response alone is never a release signal.
func ValidateCandidate(ctx context.Context, v Validator, source string) (Candidate, error) {
	candidate, err := v.BuildAndTest(ctx, source)
	if err != nil {
		return Candidate{}, err
	}
	if err := v.SecurityScan(ctx, candidate); err != nil {
		return Candidate{}, err
	}
	return candidate, nil
}
