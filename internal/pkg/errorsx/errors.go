package errorsx

import "errors"

var (
	// ErrNotFound indicates an entity was not found.
	ErrNotFound = errors.New("not found")
	// ErrUnauthorized indicates authentication failure.
	ErrUnauthorized = errors.New("unauthorized")
	// ErrForbidden indicates permission failure.
	ErrForbidden = errors.New("forbidden")
)
