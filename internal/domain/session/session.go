package session

import (
	"crypto/rand"
	"encoding/hex"
	"time"
)

type Session struct {
	SessionID    string
	UserID       int64
	ExpiresAt    time.Time
	MaxExpiresAt time.Time
	UpdatedAt    time.Time
}

func NewSession(userId int64, sessionIdleTimeout time.Duration, sessionMaxLifeTime time.Duration) (*Session, error) {

	sessionId, err := generateSessionId()

	if err != nil {
		return nil, err
	}

	now := time.Now()

	session := &Session{UserID: userId, SessionID: sessionId, ExpiresAt: now.Add(sessionIdleTimeout), MaxExpiresAt: now.Add(sessionMaxLifeTime)}

	return session, nil
}

func (s *Session) Validate(now time.Time, sessionIdleTimeout time.Duration, slideWindow time.Duration) error {

	if now.After(s.ExpiresAt) {

		if now.After(s.MaxExpiresAt) {
			return ErrSessionExpired
		}

		validOverflowWindown := sessionIdleTimeout - slideWindow
		// Even if current time is greater than expires_at within this window, session is valid
		if now.Sub(s.ExpiresAt) < validOverflowWindown {
			return nil
		}

		return ErrSessionExpired
	}

	if now.After(s.MaxExpiresAt) {
		return ErrSessionExpired
	}

	return nil
}

func (s *Session) ShouldExtend(now time.Time, sessionIdleTimeout time.Duration, slideWindow time.Duration) bool {

	if now.After(s.ExpiresAt) {
		if now.After(s.MaxExpiresAt) {
			return false
		}

		validOverflowWindown := sessionIdleTimeout - slideWindow
		// Even if current time is greater than expires_at within this window, session should extend
		if now.Sub(s.ExpiresAt) < validOverflowWindown {
			return true
		}

		return false
	}

	return s.ExpiresAt.Sub(now) < slideWindow
}

func (s *Session) Extend(now time.Time, extendedTime time.Duration) error {
	newExpiresAt := now.Add(extendedTime)

	if newExpiresAt.After(s.MaxExpiresAt) {
		newExpiresAt = s.MaxExpiresAt
	}

	s.ExpiresAt = newExpiresAt

	return nil
}

func generateSessionId() (string, error) {
	bytes := make([]byte, 32)
	_, err := rand.Read(bytes)

	if err != nil {
		return "", err
	}

	return hex.EncodeToString(bytes), nil
}
