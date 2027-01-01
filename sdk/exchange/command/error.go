package command

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// APIError is returned when the Admin API answers with an HTTP error status.
type APIError struct {
	StatusCode int
	// ExceptionType is the .NET exception reported by the cmdlet, if any.
	ExceptionType string
	// Message is the cmdlet error message, or the raw body if it could not be parsed.
	Message   string
	RequestID string
}

func (e *APIError) Error() string {
	s := fmt.Sprintf("unexpected status code: %d", e.StatusCode)
	if e.ExceptionType != "" {
		s += ", exception: " + e.ExceptionType
	}
	if e.Message != "" {
		s += ", message: " + e.Message
	}
	if e.RequestID != "" {
		s += ", request-id: " + e.RequestID
	}
	return s
}

// IsNotFound reports whether err means that the object does not exist.
func IsNotFound(err error) bool {
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		return false
	}
	return apiErr.StatusCode == http.StatusNotFound &&
		strings.HasSuffix(apiErr.ExceptionType, "ManagementObjectNotFoundException")
}

func newAPIError(response *http.Response, body []byte) *APIError {
	apiErr := &APIError{
		StatusCode: response.StatusCode,
		RequestID:  response.Header.Get("request-id"),
	}

	var parsed struct {
		Error struct {
			Message string `json:"message"`
			Details []struct {
				Message string `json:"message"`
			} `json:"details"`
			InnerError struct {
				InternalException struct {
					Message string `json:"message"`
				} `json:"internalexception"`
			} `json:"innererror"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil || parsed.Error.Message == "" {
		// Some gateway errors have a body that consists of NUL bytes.
		apiErr.Message = strings.TrimSpace(strings.ReplaceAll(string(body), "\x00", ""))
		return apiErr
	}

	apiErr.Message = parsed.Error.Message
	if len(parsed.Error.Details) == 0 {
		if inner := parsed.Error.InnerError.InternalException.Message; inner != "" {
			apiErr.Message += ": " + inner
		}
		return apiErr
	}

	// Cmdlet errors look like "<error id>|<exception type>|<message>".
	detail := parsed.Error.Details[0].Message
	if parts := strings.SplitN(detail, "|", 3); len(parts) == 3 {
		apiErr.ExceptionType = parts[1]
		apiErr.Message = parts[2]
	} else if detail != "" {
		apiErr.Message = detail
	}
	return apiErr
}
