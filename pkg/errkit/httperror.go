package errkit

import (
	"errors"
	"fmt"
	"net/http"
)

type HTTPError struct {
	HTTPCode   int
	Message    string
	RetryAfter int
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("[%d] %s", e.HTTPCode, e.Message)
}

func GetHTTPError(err error) *HTTPError {
	httpErr := &HTTPError{
		HTTPCode: http.StatusInternalServerError,
		Message:  "internal server error",
	}

	errors.As(err, &httpErr)

	return httpErr
}

func SetMessage(err error, message string) error {
	httpErr := GetHTTPError(err)

	return WrapE(
		err,
		&HTTPError{
			HTTPCode:   httpErr.HTTPCode,
			Message:    message,
			RetryAfter: httpErr.RetryAfter,
		},
	)
}

func SetCode(err error, code int) error {
	httpErr := GetHTTPError(err)

	return WrapE(
		err,
		&HTTPError{
			HTTPCode:   code,
			Message:    httpErr.Message,
			RetryAfter: httpErr.RetryAfter,
		},
	)
}

// SetRetryAfter tags err with a Retry-After delay in seconds for 429 responses.
func SetRetryAfter(err error, seconds int) error {
	httpErr := GetHTTPError(err)

	return WrapE(
		err,
		&HTTPError{
			HTTPCode:   httpErr.HTTPCode,
			Message:    httpErr.Message,
			RetryAfter: seconds,
		},
	)
}
