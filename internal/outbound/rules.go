package outbound

import (
	"context"
	"regexp"
	"strings"
	"unicode"

	"smsservice/internal/domain"
)

const (
	fullCardDigits   = 16 // Supported PAN format in this assignment.
	cardSuffixDigits = 4
)

type Rules struct {
	stripSeparators *strings.Replacer
	numbers         *regexp.Regexp
}

func NewRules() *Rules {
	return &Rules{stripSeparators: strings.NewReplacer(" ", "", "-", ""), numbers: regexp.MustCompile(`[0-9]+(?:[ -][0-9]+)*`)}
}

func (rules *Rules) Extract(ctx context.Context, text string) (domain.Evidence, error) {
	if err := ctx.Err(); err != nil {
		return domain.Evidence{}, err
	}
	text = strings.ToLower(text)
	intent := detectIntent(text)
	suffix, ambiguous := rules.cardCandidate(text)
	return domain.Evidence{Intent: intent, CardLast4: suffix, NeedsReview: ambiguous}, nil
}

func words(text string) []string {
	return strings.FieldsFunc(text, func(r rune) bool { return !unicode.IsLetter(r) })
}

func detectIntent(text string) domain.Intent {
	var block, unblock, uncertain bool
	for _, word := range words(text) {
		switch {
		case word == "не" || word == "нет" || word == "нельзя" || word == "или" || word == "ли" || word == "если" || word == "отмените":
			uncertain = true
		case strings.HasPrefix(word, "разблокир"):
			unblock = true
		case strings.HasPrefix(word, "заблокир") || strings.HasPrefix(word, "блокиру"):
			block = true
		}
	}
	switch {
	case uncertain || block == unblock:
		return domain.Unknown
	case block:
		return domain.Block
	default:
		return domain.Unblock
	}
}

func (rules *Rules) cardCandidate(text string) (*string, bool) {
	candidates := make(map[string]struct{})
	ambiguous := false
	previousEnd := 0
	for _, span := range rules.numbers.FindAllStringIndex(text, -1) {
		contextWords := words(text[previousEnd:span[0]])
		previousEnd = span[1]
		nearCard := false
		for _, word := range contextWords {
			switch {
			case strings.HasPrefix(word, "карт"):
				nearCard = true
			case strings.HasPrefix(word, "телефон") || strings.HasPrefix(word, "мобильн"):
				nearCard = false
			}
		}

		raw := text[span[0]:span[1]]
		digits := rules.stripSeparators.Replace(raw)
		switch {
		case len(digits) == fullCardDigits && (span[0] == 0 || text[span[0]-1] != '+'):
			candidates[digits] = struct{}{}
		case nearCard && len(digits) == cardSuffixDigits && raw == digits:
			candidates[digits] = struct{}{}
		case nearCard:
			ambiguous = true
		}
	}
	if ambiguous || len(candidates) != 1 {
		return nil, ambiguous || len(candidates) > 1
	}
	for card := range candidates {
		suffix := card[len(card)-cardSuffixDigits:]
		return &suffix, false
	}
	return nil, true
}
