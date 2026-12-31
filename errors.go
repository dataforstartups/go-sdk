package dataforstartups

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	authHeaderPattern = regexp.MustCompile(`(?i)(authorization\s*[:=]\s*)(?:bearer\s+)?[^\s,;"]+`)
	bearerPattern     = regexp.MustCompile(`(?i)\bbearer\s+[a-z0-9._\-+/=]+`)
)

// APIError is the base error returned for non-2xx responses from the DataForStartups API.
// Neither the Authorization header nor the API token is ever stored or formatted in any error.
//
// Code is the code the API sent, as is. The API can add new ones.
type APIError struct {
	StatusCode int    `json:"status_code"`
	Code       string `json:"error"`
	Message    string `json:"message"`
}

func (e *APIError) Error() string {
	if e == nil {
		return ""
	}
	if e.Code != "" && e.Message != "" {
		return fmt.Sprintf("dataforstartups: HTTP %d (%s): %s", e.StatusCode, e.Code, e.Message)
	}
	if e.Message != "" {
		return fmt.Sprintf("dataforstartups: HTTP %d: %s", e.StatusCode, e.Message)
	}
	return fmt.Sprintf("dataforstartups: HTTP %d %s", e.StatusCode, http.StatusText(e.StatusCode))
}

// AuthenticationError represents an HTTP 401 or 403 authentication/authorization failure.
type AuthenticationError struct {
	*APIError
}

func (e *AuthenticationError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.APIError
}

// PaymentRequiredError represents an HTTP 402 response. Code says which one it is:
//   - "payment_required": the Free plan does not include this.
//   - "row_limit_reached": the rows of this month are used up, or an export has more rows
//     than are left. ResetsAt says when new ones come.
type PaymentRequiredError struct {
	*APIError
	// CheckoutURL is where to upgrade. Empty when a bigger plan does not help.
	CheckoutURL string `json:"checkout_url,omitempty"`
	// ResetsAt is the RFC 3339 time the next rows come. Empty unless the API sent it.
	ResetsAt string `json:"resets_at,omitempty"`
}

func (e *PaymentRequiredError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.APIError
}

// RateLimitError represents an HTTP 429 response indicating the caller was rate limited.
type RateLimitError struct {
	*APIError
	RetryAfterSeconds *float64 `json:"retry_after_seconds,omitempty"`
}

func (e *RateLimitError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.APIError
}

// NotFoundError represents an HTTP 404 response.
type NotFoundError struct {
	*APIError
}

func (e *NotFoundError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.APIError
}

// InvalidRequestError represents an HTTP 400 response (e.g. invalid_filter or invalid_request).
type InvalidRequestError struct {
	*APIError
}

func (e *InvalidRequestError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.APIError
}

type apiErrorPayload struct {
	Error       string `json:"error"`
	Message     string `json:"message"`
	CheckoutURL string `json:"checkout_url,omitempty"`
	ResetsAt    string `json:"resets_at,omitempty"`
}

func redactSecrets(text, token string) string {
	if text == "" {
		return ""
	}
	out := text
	if token != "" {
		out = strings.ReplaceAll(out, token, "[REDACTED]")
	}
	out = authHeaderPattern.ReplaceAllString(out, "${1}[REDACTED]")
	out = bearerPattern.ReplaceAllString(out, "Bearer [REDACTED]")
	return out
}

func parseRetryAfter(headerValue string, now time.Time) (time.Duration, bool) {
	val := strings.TrimSpace(headerValue)
	if val == "" {
		return 0, false
	}

	if secs, err := strconv.ParseFloat(val, 64); err == nil {
		if math.IsNaN(secs) || math.IsInf(secs, 0) {
			return 0, false
		}
		if secs < 0 {
			return 0, true
		}
		return time.Duration(secs * float64(time.Second)), true
	}

	if t, err := http.ParseTime(val); err == nil {
		d := t.Sub(now)
		if d < 0 {
			d = 0
		}
		return d, true
	}

	return 0, false
}

func buildAPIError(statusCode int, body []byte, retryAfterHeader string, now time.Time, token string) error {
	var payload apiErrorPayload
	_ = json.Unmarshal(body, &payload)

	code := redactSecrets(strings.TrimSpace(payload.Error), token)
	message := redactSecrets(strings.TrimSpace(payload.Message), token)
	if message == "" {
		trimmedBody := strings.TrimSpace(string(body))
		if trimmedBody != "" && !strings.HasPrefix(trimmedBody, "{") {
			message = redactSecrets(trimmedBody, token)
		} else {
			message = http.StatusText(statusCode)
		}
	}

	base := &APIError{
		StatusCode: statusCode,
		Code:       code,
		Message:    message,
	}

	switch statusCode {
	case http.StatusUnauthorized, http.StatusForbidden:
		return &AuthenticationError{APIError: base}
	case http.StatusPaymentRequired:
		return &PaymentRequiredError{
			APIError:    base,
			CheckoutURL: redactSecrets(strings.TrimSpace(payload.CheckoutURL), token),
			ResetsAt:    redactSecrets(strings.TrimSpace(payload.ResetsAt), token),
		}
	case http.StatusTooManyRequests:
		var retrySecs *float64
		if d, ok := parseRetryAfter(retryAfterHeader, now); ok {
			s := d.Seconds()
			retrySecs = &s
		}
		return &RateLimitError{
			APIError:          base,
			RetryAfterSeconds: retrySecs,
		}
	case http.StatusNotFound:
		return &NotFoundError{APIError: base}
	case http.StatusBadRequest:
		return &InvalidRequestError{APIError: base}
	default:
		return base
	}
}
