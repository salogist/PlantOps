package httputil

import (
	"encoding/json"
	"net/http"

	"github.com/plantops/plantops/internal/platform/observability"
)

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type ProblemDetails struct {
	Type        string       `json:"type"`
	Title       string       `json:"title"`
	Status      int          `json:"status"`
	Detail      string       `json:"detail"`
	Instance    string       `json:"instance,omitempty"`
	Code        string       `json:"code"`
	RequestID   string       `json:"request_id,omitempty"`
	FieldErrors []FieldError `json:"field_errors,omitempty"`
}

const (
	CodeBadRequest          = "BAD_REQUEST"
	CodeValidationError     = "VALIDATION_ERROR"
	CodeUnauthorized        = "UNAUTHORIZED"
	CodeForbidden           = "FORBIDDEN"
	CodeNotFound            = "NOT_FOUND"
	CodeConflict            = "CONFLICT"
	CodeRateLimited         = "RATE_LIMITED"
	CodeInternalServerError = "INTERNAL_SERVER_ERROR"
	CodePayloadTooLarge     = "PAYLOAD_TOO_LARGE"
)

func WriteProblem(w http.ResponseWriter, r *http.Request, status int, code, detail string, fieldErrors ...FieldError) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)

	reqID, _ := r.Context().Value(observability.RequestIDKey).(string)

	title := http.StatusText(status)
	problem := ProblemDetails{
		Type:        "https://plantops.local/errors/" + code,
		Title:       title,
		Status:      status,
		Detail:      detail,
		Instance:    r.URL.Path,
		Code:        code,
		RequestID:   reqID,
		FieldErrors: fieldErrors,
	}

	_ = json.NewEncoder(w).Encode(problem)
}
