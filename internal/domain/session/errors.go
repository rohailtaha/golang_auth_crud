package session

import "errors"

var (
	ErrSessionNotFound = errors.New("Session not found.")
	ErrSessionExpired  = errors.New("Session has expired.")
)
