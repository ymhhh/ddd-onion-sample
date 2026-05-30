// GNU GPL v3 License
// Copyright (c) 2017 github.com:ymhhh

package domain

import (
	"errors"
	"fmt"
)

// ErrUserNotFound indicates no user exists for the given id.
var ErrUserNotFound = errors.New("user not found")

// NewUserNotFoundError wraps ErrUserNotFound with the requested id.
func NewUserNotFoundError(id string) error {
	return fmt.Errorf("%w: id=%s", ErrUserNotFound, id)
}
