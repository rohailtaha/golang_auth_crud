package repository

import (
	"database/sql"
	"rohail/auth/internal/domain/user"
)

type userRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *userRepository {
	return &userRepository{db: db}
}

func (r *userRepository) CreateUser(user *user.User) (int64, error) {

	var userId int64
	query := "INSERT INTO users (name, email, password, auth_provider) values ($1, $2, $3, $4) RETURNING id"
	err := r.db.QueryRow(query, user.Name, user.Email, user.Password, user.AuthProvider).Scan(&userId)
	// TODO: Why Scan(&id) and not Scan(id)?
	if err != nil {
		return 0, err
	}

	return userId, nil
}

func (r *userRepository) UserExists(email string) (bool, error) {
	var exists bool

	query := "SELECT EXISTS (SELECT 1 FROM users WHERE email = $1)"
	err := r.db.QueryRow(query, email).Scan(&exists)

	if err != nil {
		return exists, err
	}

	return exists, nil
}

func (r *userRepository) GetUserByEmail(email string) (*user.User, error) {
	_user := &user.User{}

	query := "SELECT id, email, password FROM users WHERE email=$1"
	err := r.db.QueryRow(query, email).Scan(&_user.ID, &_user.Email, &_user.Password)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, user.ErrUserNotFoundForEmail
		}

		return nil, err
	}

	return _user, nil
}
