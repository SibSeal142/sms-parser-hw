package domain_test

import (
	"testing"

	"smsservice/internal/domain"
)

func TestDecide(t *testing.T) {
	suffix := "0007"
	for _, tc := range []struct {
		name     string
		evidence domain.Evidence
		want     domain.Status
	}{
		{"block", domain.Evidence{Intent: domain.Block, CardLast4: &suffix}, domain.Parsed},
		{"unblock", domain.Evidence{Intent: domain.Unblock, CardLast4: &suffix}, domain.Parsed},
		{"missing card", domain.Evidence{Intent: domain.Block}, domain.Review},
		{"unknown intent", domain.Evidence{Intent: domain.Unknown, CardLast4: &suffix}, domain.Review},
		{"ambiguous evidence", domain.Evidence{Intent: domain.Block, CardLast4: &suffix, NeedsReview: true}, domain.Review},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := domain.Decide(tc.evidence)
			if got.Status != tc.want || got.Intent != tc.evidence.Intent {
				t.Fatalf("result status/intent = %q/%q, want %q/%q", got.Status, got.Intent, tc.want, tc.evidence.Intent)
			}
			if tc.evidence.CardLast4 == nil {
				if got.CardLast4 != nil {
					t.Fatal("expected no card suffix")
				}
			} else if got.CardLast4 == nil || *got.CardLast4 != suffix {
				t.Fatalf("expected suffix %q", suffix)
			}
		})
	}
}
