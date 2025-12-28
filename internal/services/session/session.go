package session

import (
	"rohail/auth/internal/config"
	"rohail/auth/internal/domain/session"
	"time"
)

type Service struct {
	repo   session.Repository
	config config.SessionConfig
}

func NewService(repo session.Repository, config config.SessionConfig) *Service {
	return &Service{repo: repo, config: config}
}

func (s *Service) GetSession(sessionId string) (*session.Session, error) {
	return s.repo.GetByID(sessionId)
}

func (s *Service) Validate(sessionID string) (int64, error) {
	_session, err := s.repo.GetByID(sessionID)
	if err != nil {
		return 0, err
	}

	now := time.Now()

	if err = _session.Validate(now, s.config.IdleTimeout, s.config.SlideWindow); err != nil {
		return 0, err
	}

	if shouldExtendSession := _session.ShouldExtend(now, s.config.IdleTimeout, s.config.SlideWindow); shouldExtendSession {
		if err := _session.Extend(now, s.config.IdleTimeout); err != nil {
			return 0, err
		}

		if err = s.repo.Update(_session); err != nil {
			return 0, err
		}
	}

	return _session.UserID, nil
}
