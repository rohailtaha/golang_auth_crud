package user

import "errors"

var (
	ErrUserAlreadyExists    = errors.New("User with this email already exists.")
	ErrPasswordMismatch     = errors.New("Password is incorrect.")
	ErrUserNotFoundForEmail = errors.New("User with this email was not found.")
)
