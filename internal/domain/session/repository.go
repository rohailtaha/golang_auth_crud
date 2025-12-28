package session

type Repository interface {
	Create(session *Session) error
	GetByID(sessionID string) (*Session, error)
	Update(session *Session) error
	DeleteByID(sessionID string) error
}
