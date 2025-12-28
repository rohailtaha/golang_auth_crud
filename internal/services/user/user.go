package user

import (
	"rohail/auth/internal/config"
	"rohail/auth/internal/domain/session"
	"rohail/auth/internal/domain/user"
)

type Service struct {
	repo          user.Repository
	sessionRepo   session.Repository
	sessionConfig config.SessionConfig
}

type SignupCommand struct {
	Name         string
	Email        string
	Password     *string
	AuthProvider *string
}

type PasswordLoginCommand struct {
	Email    string
	Password string
}

func NewService(r user.Repository, sessionRepo session.Repository, sessionConfig config.SessionConfig) *Service {
	return &Service{repo: r, sessionRepo: sessionRepo, sessionConfig: sessionConfig}
}

func (s *Service) SignupUser(req SignupCommand) (int64, *session.Session, error) {

	_user, err := user.NewUser(req.Name, req.Email, req.Password, req.AuthProvider)
	if err != nil {
		return 0, nil, err
	}

	// check if user already exists
	exists, err := s.repo.UserExists(_user.Email)
	if err != nil {
		return 0, nil, err
	}

	if exists {
		return 0, nil, user.ErrUserAlreadyExists
	}

	userId, err := s.repo.CreateUser(_user)

	session, err := session.NewSession(userId, s.sessionConfig.IdleTimeout, s.sessionConfig.MaxLifeTime)
	if err != nil {
		return 0, nil, err
	}

	err = s.sessionRepo.Create(session)
	if err != nil {
		return 0, nil, err
	}

	return userId, session, nil
}

func (s Service) LoginUser(req PasswordLoginCommand) (*session.Session, error) {
	_user, err := s.repo.GetUserByEmail(req.Email)
	if err != nil {
		return nil, err
	}

	err = _user.AuthenticatePassword(req.Password)
	if err != nil {
		return nil, err
	}

	session, err := session.NewSession(_user.ID, s.sessionConfig.IdleTimeout, s.sessionConfig.MaxLifeTime)
	err = s.sessionRepo.Create(session)
	if err != nil {
		return nil, err
	}

	return session, nil
}
