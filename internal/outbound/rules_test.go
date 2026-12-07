package outbound_test

import (
	"context"
	"errors"
	"testing"

	"smsservice/internal/domain"
	"smsservice/internal/outbound"
)

func TestRulesExtract(t *testing.T) {
	rules := outbound.NewRules()
	for _, tc := range []struct {
		name, sms string
		intent    domain.Intent
		suffix    string
		ambiguous bool
	}{
		{"card suffix", "Заблокируйте карту 0007", domain.Block, "0007", false},
		{"hyphenated card", "Разблокируйте карту 4111-1111-1111-0007", domain.Unblock, "0007", false},
		{"phone only", "Заблокируйте, телефон +7 999 123 45 67", domain.Block, "", false},
		{"conflicting commands", "Заблокируйте и разблокируйте карту 0012", domain.Unknown, "0012", false},
		{"negation", "Не блокируйте карту 0012", domain.Unknown, "0012", false},
		{"two cards with same suffix", "Заблокируйте 4111111111110007 и 5555555555550007", domain.Block, "", true},
		{"unsupported intent", "Когда придёт карта 0012?", domain.Unknown, "0012", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := rules.Extract(context.Background(), tc.sms)
			if err != nil {
				t.Fatal(err)
			}
			if got.Intent != tc.intent || got.NeedsReview != tc.ambiguous {
				t.Fatalf("got intent %q and ambiguity %t, want %q and %t", got.Intent, got.NeedsReview, tc.intent, tc.ambiguous)
			}
			if tc.suffix == "" {
				if got.CardLast4 != nil {
					t.Fatal("expected no card suffix")
				}
			} else if got.CardLast4 == nil || *got.CardLast4 != tc.suffix {
				t.Fatalf("expected suffix %q", tc.suffix)
			}
		})
	}
}

func TestRulesCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := outbound.NewRules().Extract(ctx, "Заблокируйте карту 0007")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want context.Canceled", err)
	}
}
