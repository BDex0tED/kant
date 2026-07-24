package domain

import (
	"errors"
	"fmt"
)

// ErrorCode defines a domain-specific error code string.
type ErrorCode string

const (
	ErrCodeNotFound             ErrorCode = "NOT_FOUND"
	ErrCodeUnauthorized         ErrorCode = "UNAUTHORIZED"
	ErrCodeForbidden            ErrorCode = "FORBIDDEN"
	ErrCodeInvalidInput         ErrorCode = "INVALID_INPUT"
	ErrCodeConflict             ErrorCode = "CONFLICT"
	ErrCodeInternal             ErrorCode = "INTERNAL_ERROR"
	ErrCodeNightscoutFailed     ErrorCode = "NIGHTSCOUT_FAILED"
	ErrCodeLowConfidence        ErrorCode = "LOW_CONFIDENCE"
	ErrCodeSSRFForbidden        ErrorCode = "SSRF_FORBIDDEN"
	ErrCodeRateLimitExceeded    ErrorCode = "RATE_LIMIT_EXCEEDED"
)

// DomainError represents a structured, domain-level error with a code and underlying cause.
type DomainError struct {
	Code    ErrorCode
	Message string
	Err     error
}

func (e *DomainError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("[%s] %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

func (e *DomainError) Unwrap() error {
	return e.Err
}

// NewDomainError constructs a new DomainError instance.
func NewDomainError(code ErrorCode, message string, err error) *DomainError {
	return &DomainError{
		Code:    code,
		Message: message,
		Err:     err,
	}
}

// Predefined Sentinel Errors
var (
	ErrUserNotFound          = NewDomainError(ErrCodeNotFound, "user not found", nil)
	ErrUserAlreadyExists     = NewDomainError(ErrCodeConflict, "user already exists", nil)
	ErrInvalidCredentials    = NewDomainError(ErrCodeUnauthorized, "invalid credentials", nil)
	ErrUnauthorized          = NewDomainError(ErrCodeUnauthorized, "unauthorized access", nil)
	ErrNightscoutNotFound    = NewDomainError(ErrCodeNotFound, "nightscout account not found", nil)
	ErrNightscoutUnreachable = NewDomainError(ErrCodeNightscoutFailed, "nightscout server is unreachable", nil)
	ErrNightscoutAuthFailed  = NewDomainError(ErrCodeUnauthorized, "nightscout authorization failed", nil)
	ErrLowConfidenceScore    = NewDomainError(ErrCodeLowConfidence, "meal recognition confidence is too low (< 0.60)", nil)
	ErrSSRFProtection        = NewDomainError(ErrCodeSSRFForbidden, "destination URL violates security policy (SSRF protection)", nil)
	ErrRateLimit             = NewDomainError(ErrCodeRateLimitExceeded, "rate limit exceeded, please try again later", nil)
)

// IsDomainCode checks if an error is a DomainError with the given code.
func IsDomainCode(err error, code ErrorCode) bool {
	var de *DomainError
	if errors.As(err, &de) {
		return de.Code == code
	}
	return false
}
