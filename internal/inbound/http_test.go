package inbound_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"smsservice/internal/application"
	"smsservice/internal/domain"
	"smsservice/internal/inbound"
	"smsservice/internal/outbound"
)

const token = "test-only-bearer-token-not-a-secret"

func request(handler http.Handler, token, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/v1/parse", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	return res
}

func TestParseContract(t *testing.T) {
	var log bytes.Buffer
	handler := inbound.NewAPI(application.NewParseSMS(outbound.NewRules()), outbound.NewRequestLog(&log, "test"), token, 2048, 16384).Handler()
	for _, tc := range []struct {
		name, text, intent, status, suffix string
	}{
		{"block", "Заблокируйте карту 1234, потерял", "block", "parsed", "1234"},
		{"unblock", "Разблокируйте карту 0007", "unblock", "parsed", "0007"},
		{"grouped PAN", "Заблокируйте карту 4111 1111 1111 0007", "block", "parsed", "0007"},
		{"negation", "Не блокируйте карту 1234", "unknown", "review", "1234"},
		{"two cards", "Заблокируйте карту 1234 и карту 5678", "block", "review", ""},
		{"same suffix for distinct cards", "Заблокируйте 4111111111110007 и 5555555555550007", "block", "review", ""},
		{"phone only", "Заблокируйте, телефон +79991234567", "block", "review", ""},
		{"unsupported intent", "Когда придёт карта 1234?", "unknown", "review", "1234"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body, err := json.Marshal(map[string]string{"request_id": "r1", "text": tc.text})
			if err != nil {
				t.Fatal(err)
			}
			res := request(handler, token, string(body))
			if res.Code != 200 {
				t.Fatalf("HTTP %d", res.Code)
			}
			var got struct {
				ID     string `json:"request_id"`
				Intent string
				Status string
				Card   *string `json:"card_last4"`
			}
			if err := json.Unmarshal(res.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if got.ID != "r1" || got.Intent != tc.intent || got.Status != tc.status ||
				(tc.suffix == "" && got.Card != nil) || (tc.suffix != "" && (got.Card == nil || *got.Card != tc.suffix)) {
				t.Fatalf("unexpected response %s", res.Body)
			}
		})
	}
	for _, marker := range []string{"Заблокируйте", "0007", "79991234567", "r1", token} {
		if strings.Contains(log.String(), "\""+marker+"\"") || (len(marker) > 2 && strings.Contains(log.String(), marker)) {
			t.Fatalf("log leaked %q", marker)
		}
	}
}

type failingParser struct{}

func (failingParser) Execute(context.Context, string) (domain.Result, error) {
	return domain.Result{}, errors.New("private failure detail")
}

func TestErrorsAndLimits(t *testing.T) {
	var log bytes.Buffer
	api := inbound.NewAPI(application.NewParseSMS(outbound.NewRules()), outbound.NewRequestLog(&log, "test"), token, 2048, 16384).Handler()
	for _, tc := range []struct {
		body, auth string
		status     int
	}{
		{`{`, "wrong", 401},
		{`{`, token, 400},
		{`{"text":"message"}`, token, 400},
		{`{"request_id":"r","text":42}`, token, 400},
		{`{"request_id":"r","text":""}`, token, 400},
		{`{"request_id":"r","text":"x"} {}`, token, 400},
		{`{"request_id":"r","text":"` + strings.Repeat("я", 1024) + `"}`, token, 200},
		{`{"request_id":"r","text":"` + strings.Repeat("я", 1024) + `x"}`, token, 413},
		{strings.Repeat(" ", 16385), token, 413},
	} {
		res := request(api, tc.auth, tc.body)
		if res.Code != tc.status {
			t.Errorf("got %d, want %d", res.Code, tc.status)
		}
	}
	failing := inbound.NewAPI(failingParser{}, outbound.NewRequestLog(&log, "test"), token, 2048, 16384).Handler()
	res := request(failing, token, `{"request_id":"r","text":"test"}`)
	if res.Code != 500 || strings.Contains(res.Body.String()+log.String(), "private failure detail") {
		t.Fatalf("unsafe or unexpected response: %d %s", res.Code, res.Body)
	}
}

func TestConcurrentRequests(t *testing.T) {
	var log bytes.Buffer // slog's JSONHandler serializes writes.
	api := inbound.NewAPI(application.NewParseSMS(outbound.NewRules()), outbound.NewRequestLog(&log, "test"), token, 2048, 16384).Handler()
	var workers sync.WaitGroup
	for i := 0; i < 64; i++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			res := request(api, token, `{"request_id":"r","text":"Разблокируйте карту 0007"}`)
			if res.Code != 200 || !strings.Contains(res.Body.String(), `"intent":"unblock"`) {
				t.Errorf("unexpected concurrent response: %d %s", res.Code, res.Body)
			}
		}()
	}
	workers.Wait()
	if got := strings.Count(log.String(), "\n"); got != 64 {
		t.Fatalf("log records: %d", got)
	}
}
