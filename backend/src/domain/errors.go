package domain

import "errors"

// Errors that usecases can return. Handlers map them to HTTP status codes.
var (
	ErrNotFound           = errors.New("resource not found")
	ErrEmailTaken         = errors.New("email is already registered")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrForbidden          = errors.New("you do not have permission for this action")
	ErrShopMissing        = errors.New("shop not found for this account")
	ErrAlreadyTaken       = errors.New("request already taken by another shop")
	ErrCodeTaken          = errors.New("code is already used")
	ErrReviewTaken        = errors.New("this request already has a review")
)

// ValidationError carries one message per invalid field.
type ValidationError struct {
	Fields map[string][]string
}

// NewValidationError makes an empty validation error.
func NewValidationError() *ValidationError {
	return &ValidationError{Fields: map[string][]string{}}
}

// Add records a message for one field.
func (e *ValidationError) Add(field string, message string) {
	e.Fields[field] = append(e.Fields[field], message)
}

// Any reports whether at least one field failed.
func (e *ValidationError) Any() bool {
	return len(e.Fields) > 0
}

func (e *ValidationError) Error() string {
	return "validation failed"
}
