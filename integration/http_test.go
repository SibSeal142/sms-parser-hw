package integration_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"smsservice/internal/application"
	"smsservice/internal/inbound"
	"smsservice/internal/outbound"
)

const testToken = "integration-test-token-not-for-deployment"

func TestHTTPIntegration(t *testing.T) {
	var logs bytes.Buffer
	api := inbound.NewAPI(application.NewParseSMS(outbound.NewRules()), outbound.NewRequestLog(&logs, "test"), testToken, 2048, 16384)
	server := httptest.NewServer(api.Handler())
	t.Cleanup(server.Close)
	client := server.Client()

	for _, tc := range []struct {
		name, payload, token string
		status               int
		want                 string
	}{
		{"parsed", `{"request_id":"integration-001","text":"Разблокируйте карту 4111111111110007"}`, testToken, 200, `{"request_id":"integration-001","intent":"unblock","card_last4":"0007","status":"parsed"}`},
		{"review", `{"request_id":"integration-002","text":"Заблокируйте карту 2222 или карту 3333"}`, testToken, 200, `{"request_id":"integration-002","intent":"unknown","card_last4":null,"status":"review"}`},
		{"invalid JSON", `{`, testToken, 400, `{"code":"invalid_request","message":"Некорректный запрос"}`},
		{"authorization before decoding", `{`, "incorrect", 401, `{"code":"unauthorized","message":"Требуется сервисная авторизация"}`},
		{"UTF-8 byte limit", `{"request_id":"integration-003","text":"` + strings.Repeat("я", 1025) + `"}`, testToken, 413, `{"code":"payload_too_large","message":"Превышен допустимый размер запроса"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req, err := http.NewRequest(http.MethodPost, server.URL+"/v1/parse", strings.NewReader(tc.payload))
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+tc.token)
			res, err := client.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer res.Body.Close()
			body, err := io.ReadAll(res.Body)
			if err != nil {
				t.Fatal(err)
			}
			if res.StatusCode != tc.status || !strings.HasPrefix(res.Header.Get("Content-Type"), "application/json") {
				t.Fatalf("HTTP %d, Content-Type %q, body %s", res.StatusCode, res.Header.Get("Content-Type"), body)
			}
			// Compare decoded objects so field ordering is irrelevant.
			var got, want map[string]any
			if err := json.Unmarshal(body, &got); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(tc.want), &want); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("got %s, want %s", body, tc.want)
			}
		})
	}
	server.Close() // Wait for handlers to finish logging before reading the buffer.
	for _, private := range []string{testToken, "integration-001", "4111111111110007", "Разблокируйте", `"2222"`, `"3333"`} {
		if strings.Contains(logs.String(), private) {
			t.Errorf("private marker %q in log", private)
		}
	}
	decoder := json.NewDecoder(&logs)
	for index, status := range []int{200, 200, 400, 401, 413} {
		var event struct {
			Message string `json:"msg"`
			Status  int    `json:"status"`
		}
		if err := decoder.Decode(&event); err != nil {
			t.Fatal(err)
		}
		if event.Message != "request_completed" || event.Status != status {
			t.Errorf("event %d: %+v, want status %d", index, event, status)
		}
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		t.Fatalf("end of log: got %v, want EOF", err)
	}
}
