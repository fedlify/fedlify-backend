package adapter

import "errors"

// ErrNotFound is returned when a resource cannot be located.
var ErrNotFound = errors.New("ehr: not found")
