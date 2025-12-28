package user

import (
	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID           int64
	Name         string
	Email        string
	Password     *string
	AuthProvider *string
}

func NewUser(name string, email string, password *string, authProvider *string) (*User, error) {
	user := &User{
		Name:         name,
		Email:        email,
		Password:     password,
		AuthProvider: authProvider,
	}

	if password != nil {
		hashedPasswordBytes, err := bcrypt.GenerateFromPassword([]byte(*password), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}

		hashedPassword := string(hashedPasswordBytes)
		user.Password = &hashedPassword
	}

	return user, nil
}

func (_user *User) AuthenticatePassword(plainPassword string) error {
	err := bcrypt.CompareHashAndPassword([]byte(*_user.Password), []byte(plainPassword))
	if err != nil {
		return ErrPasswordMismatch
	}
	return err
}
