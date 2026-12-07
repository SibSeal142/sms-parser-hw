package application_test

import (
	"context"
	"errors"
	"testing"

	"smsservice/internal/application"
	"smsservice/internal/domain"
)

type extractorFunc func(context.Context, string) (domain.Evidence, error)

func (f extractorFunc) Extract(ctx context.Context, text string) (domain.Evidence, error) {
	return f(ctx, text)
}

func TestExecutePassesContextAndText(t *testing.T) {
	const text = "Разблокируйте карту 0007"
	suffix := "0007"
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	useCase := application.NewParseSMS(extractorFunc(func(received context.Context, sms string) (domain.Evidence, error) {
		calls++
		if received.Done() != ctx.Done() || sms != text {
			t.Fatalf("extractor received different context or SMS")
		}
		return domain.Evidence{Intent: domain.Unblock, CardLast4: &suffix}, nil
	}))
	got, err := useCase.Execute(ctx, text)
	if err != nil {
		t.Fatal(err)
	}
	if calls != 1 || got.Status != domain.Parsed || got.Intent != domain.Unblock || got.CardLast4 == nil || *got.CardLast4 != suffix {
		t.Fatalf("unexpected result %+v, extractor called %d times", got, calls)
	}
}

func TestExecutePreservesExtractorError(t *testing.T) {
	failure := errors.New("extractor unavailable")
	useCase := application.NewParseSMS(extractorFunc(func(context.Context, string) (domain.Evidence, error) {
		return domain.Evidence{}, failure
	}))
	_, err := useCase.Execute(context.Background(), "test SMS")
	if !errors.Is(err, failure) {
		t.Fatalf("got %v, want wrapped %v", err, failure)
	}
}
