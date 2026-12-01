package repository

import "errors"

// ErrNotFound is returned when a row with given id does not exist.
var ErrNotFound = errors.New("record not found")
