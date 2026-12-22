// Package httpx holds the HTTP building blocks shared by every module: the
// one error shape, middleware, client info and the huma API setup.
package httpx

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"react-golang/internal/platform/database"
	"react-golang/internal/platform/logging"
)

// ErrorResponse is the body of every error: { statusCode, message, error, requestId }.
// Services return it (via NotFound, Forbidden, …) with a Bahasa Indonesia
// message, because the UI shows it as is.
type ErrorResponse struct {
	StatusCode int     `json:"statusCode" example:"404"`
	Message    Message `json:"message"`
	ErrorName  string  `json:"error" example:"Not Found"`
	RequestID  string  `json:"requestId,omitempty" example:"0193f0c2-4e9b-7d4c-8f53-1b7f3c2d9e10" doc:"Same as the X-Request-Id response header: quote it when reporting a bug."`
}

func (e *ErrorResponse) Error() string  { return strings.Join(e.Message, ", ") }
func (e *ErrorResponse) GetStatus() int { return e.StatusCode }

// Message is one message, or a list of validation messages. It is written as a
// JSON string when there is exactly one, and as an array otherwise.
type Message []string

func (m Message) MarshalJSON() ([]byte, error) {
	if len(m) == 1 {
		return json.Marshal(m[0])
	}
	return json.Marshal([]string(m))
}

func (m *Message) UnmarshalJSON(data []byte) error {
	var one string
	if err := json.Unmarshal(data, &one); err == nil {
		*m = Message{one}
		return nil
	}
	return json.Unmarshal(data, (*[]string)(m))
}

// Schema documents Message as string | string[] in OpenAPI.
func (Message) Schema(huma.Registry) *huma.Schema {
	return &huma.Schema{
		Description: "One message, or a list of validation messages.",
		OneOf: []*huma.Schema{
			{Type: huma.TypeString},
			{Type: huma.TypeArray, Items: &huma.Schema{Type: huma.TypeString}},
		},
	}
}

// NewError builds an error with the given status and message(s).
func NewError(status int, messages ...string) *ErrorResponse {
	return &ErrorResponse{StatusCode: status, Message: messages, ErrorName: http.StatusText(status)}
}

func BadRequest(msg string) *ErrorResponse   { return NewError(http.StatusBadRequest, msg) }
func Unauthorized(msg string) *ErrorResponse { return NewError(http.StatusUnauthorized, msg) }
func Forbidden(msg string) *ErrorResponse    { return NewError(http.StatusForbidden, msg) }
func NotFound(msg string) *ErrorResponse     { return NewError(http.StatusNotFound, msg) }
func Conflict(msg string) *ErrorResponse     { return NewError(http.StatusConflict, msg) }

const internalErrorMessage = "Terjadi kesalahan pada server"

// toErrorResponse is installed as huma.NewErrorWithContext: every error huma
// creates (validation, unexpected handler errors, bad JSON) goes through it.
// Validation becomes 400 with one message per field; anything 5xx is logged
// with its cause and answered with a generic message that leaks nothing.
func toErrorResponse(ctx context.Context, status int, msg string, errs ...error) *ErrorResponse {
	if status == http.StatusUnprocessableEntity || (status == http.StatusBadRequest && len(errs) > 0) {
		messages := make([]string, 0, len(errs))
		for _, err := range errs {
			if err != nil {
				messages = append(messages, validationMessage(err))
			}
		}
		if len(messages) == 0 {
			messages = append(messages, "Data permintaan tidak valid")
		}
		return NewError(http.StatusBadRequest, messages...)
	}
	if status >= http.StatusInternalServerError && slices.ContainsFunc(errs, database.IsInvalidText) {
		return NewError(http.StatusBadRequest, "Data mengandung karakter yang tidak valid")
	}
	if status >= http.StatusInternalServerError {
		slog.ErrorContext(ctx, "request failed", "status", status, "msg", msg, "error", errors.Join(errs...))
		return NewError(status, internalErrorMessage)
	}
	return NewError(status, msg)
}

// validationMessage turns "body.email" + "maksimal 254 karakter" into
// "email: maksimal 254 karakter".
func validationMessage(err error) string {
	var detail *huma.ErrorDetail
	if !errors.As(err, &detail) {
		return err.Error()
	}
	field := detail.Location
	for _, prefix := range []string{"body.", "query.", "path.", "header.", "cookie."} {
		field = strings.TrimPrefix(field, prefix)
	}
	if field == "" || field == "body" {
		return detail.Message
	}
	return fmt.Sprintf("%s: %s", field, detail.Message)
}

// attachRequestID is a huma transformer: error bodies carry the request id.
func attachRequestID(ctx huma.Context, _ string, v any) (any, error) {
	if e, ok := v.(*ErrorResponse); ok && e.RequestID == "" {
		withID := *e
		withID.RequestID = logging.RequestID(ctx.Context())
		return &withID, nil
	}
	return v, nil
}

// WriteError writes an ErrorResponse from plain net/http code (middleware).
func WriteError(w http.ResponseWriter, r *http.Request, e *ErrorResponse) {
	withID := *e
	withID.RequestID = logging.RequestID(r.Context())
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(e.StatusCode)
	_ = json.NewEncoder(w).Encode(&withID)
}
