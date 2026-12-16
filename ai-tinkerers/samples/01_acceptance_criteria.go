package samples

// Acceptance criteria are the contract between the business request and the
// generated application. The real system stores richer project metadata.
type AcceptanceCriterion struct {
	ID          string   `json:"id"`
	Description string   `json:"description"`
	Checks      []string `json:"checks"`
}

type ProjectRequest struct {
	Goal        string                `json:"goal"`
	Criteria    []AcceptanceCriterion `json:"criteria"`
	Constraints []string              `json:"constraints"`
}
