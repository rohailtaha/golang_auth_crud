package repository

import (
	"database/sql"
	"rohail/auth/internal/domain/session"
	"time"
)

type sessionRepository struct {
	db *sql.DB
}

func NewSessionRepository(db *sql.DB) *sessionRepository {
	return &sessionRepository{
		db: db,
	}
}

func (r *sessionRepository) Create(session *session.Session) error {

	query := "INSERT INTO sessions (session_id, user_id, expires_at, max_expires_at) VALUES ($1, $2, $3, $4)"

	_, err := r.db.Exec(query, session.SessionID, session.UserID, session.ExpiresAt, session.MaxExpiresAt)

	return err
}

func (r *sessionRepository) GetByID(sessionID string) (*session.Session, error) {

	_session := &session.Session{SessionID: sessionID}

	query := "SELECT user_id, expires_at, max_expires_at FROM sessions WHERE session_id = $1"

	err := r.db.QueryRow(query, sessionID).Scan(&_session.UserID, &_session.ExpiresAt, &_session.MaxExpiresAt)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, session.ErrSessionNotFound
		}
		return nil, err
	}

	return _session, nil
}

func (r *sessionRepository) Update(_session *session.Session) error {

	_session.UpdatedAt = time.Now()

	query := "UPDATE sessions SET expires_at = $1, updated_at = $2 WHERE session_id = $3"

	res, err := r.db.Exec(query, _session.ExpiresAt, _session.UpdatedAt, _session.SessionID)

	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return session.ErrSessionNotFound
	}

	return nil
}

func (r *sessionRepository) DeleteByID(sessionID string) error {
	query := "DELETE FROM sessions WHERE session_id=$1"
	res, err := r.db.Exec(query, sessionID)

	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return session.ErrSessionNotFound
	}

	return nil
}
