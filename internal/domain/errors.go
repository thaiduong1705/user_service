package domain

import "errors"

var (
	// ErrWrongPassword is returned when the password does not match the user's password.
	ErrWrongPassword = errors.New("wrong password")
	ErrNotAuthorized = errors.New("not authorized")
)
