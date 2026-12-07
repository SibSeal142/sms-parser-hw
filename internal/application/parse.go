package application

import (
	"context"
	"fmt"

	"smsservice/internal/domain"
)

type ParseSMS struct {
	extractor domain.Extractor
}

func NewParseSMS(extractor domain.Extractor) ParseSMS {
	return ParseSMS{extractor: extractor}
}

func (useCase ParseSMS) Execute(ctx context.Context, text string) (domain.Result, error) {
	evidence, err := useCase.extractor.Extract(ctx, text)
	if err != nil {
		return domain.Result{}, fmt.Errorf("extract SMS: %w", err)
	}
	return domain.Decide(evidence), nil
}
