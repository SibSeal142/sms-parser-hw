package domain

import "context"

type Intent string

const (
	Block   Intent = "block"
	Unblock Intent = "unblock"
	Unknown Intent = "unknown"
)

type Status string

const (
	Parsed Status = "parsed"
	Review Status = "review"
)

type Evidence struct {
	Intent      Intent
	CardLast4   *string
	NeedsReview bool
}

type Extractor interface {
	Extract(context.Context, string) (Evidence, error)
}

type Result struct {
	Intent    Intent
	CardLast4 *string
	Status    Status
}

func Decide(e Evidence) Result {
	status := Review
	if !e.NeedsReview && e.CardLast4 != nil && (e.Intent == Block || e.Intent == Unblock) {
		status = Parsed
	}
	return Result{Intent: e.Intent, CardLast4: e.CardLast4, Status: status}
}
