package inbound

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"smsservice/internal/domain"
)

type Parser interface {
	Execute(context.Context, string) (domain.Result, error)
}

type RequestLog interface {
	Completed(status int, duration time.Duration, writeFailed bool)
}

type API struct {
	parser       Parser
	log          RequestLog
	token        [sha256.Size]byte
	maxTextBytes int
	maxBodyBytes int64
}

func NewAPI(parser Parser, log RequestLog, token string, maxTextBytes int, maxBodyBytes int64) *API {
	return &API{parser: parser, log: log, token: sha256.Sum256([]byte(token)),
		maxTextBytes: maxTextBytes, maxBodyBytes: maxBodyBytes}
}

type parseRequest struct {
	RequestID string `json:"request_id"`
	Text      string `json:"text"`
}

type parseResponse struct {
	RequestID string        `json:"request_id"`
	Intent    domain.Intent `json:"intent"`
	CardLast4 *string       `json:"card_last4"`
	Status    domain.Status `json:"status"`
}

type errorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (api *API) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/parse", api.parse)
	return mux
}

func (api *API) parse(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	status, response := api.handle(w, r)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	err := json.NewEncoder(w).Encode(response)
	api.log.Completed(status, time.Since(start), err != nil)
}

func (api *API) handle(w http.ResponseWriter, r *http.Request) (int, any) {
	switch {
	case r.Method != http.MethodPost:
		w.Header().Set("Allow", http.MethodPost)
		return http.StatusMethodNotAllowed, errorResponse{"method_not_allowed", "Требуется POST"}
	case !api.authorized(r):
		w.Header().Set("WWW-Authenticate", "Bearer")
		return http.StatusUnauthorized, errorResponse{"unauthorized", "Требуется сервисная авторизация"}
	}

	req, err := api.decode(w, r)
	var bodyLimit *http.MaxBytesError
	switch {
	case errors.As(err, &bodyLimit), err == nil && len(req.Text) > api.maxTextBytes:
		return http.StatusRequestEntityTooLarge, errorResponse{"payload_too_large", "Превышен допустимый размер запроса"}
	case err != nil:
		return http.StatusBadRequest, errorResponse{"invalid_request", "Некорректный запрос"}
	}

	result, err := api.parser.Execute(r.Context(), req.Text)
	if err != nil {
		return http.StatusInternalServerError, errorResponse{"internal_error", "Внутренняя ошибка сервиса"}
	}
	return http.StatusOK, parseResponse{
		RequestID: req.RequestID, Intent: result.Intent, CardLast4: result.CardLast4, Status: result.Status,
	}
}

func (api *API) authorized(r *http.Request) bool {
	fields := strings.Fields(r.Header.Get("Authorization"))
	if len(fields) != 2 || !strings.EqualFold(fields[0], "Bearer") {
		return false
	}
	actual := sha256.Sum256([]byte(fields[1]))
	return subtle.ConstantTimeCompare(actual[:], api.token[:]) == 1
}

func (api *API) decode(w http.ResponseWriter, r *http.Request) (parseRequest, error) {
	var req parseRequest
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		return req, errors.New("invalid media type")
	}

	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, api.maxBodyBytes))
	if err != nil {
		return req, err
	}
	if !utf8.Valid(body) {
		return req, errors.New("invalid UTF-8")
	}
	if err := json.Unmarshal(body, &req); err != nil {
		return req, err
	}
	if strings.TrimSpace(req.RequestID) == "" || strings.TrimSpace(req.Text) == "" {
		return req, errors.New("required field is empty")
	}
	return req, nil
}
