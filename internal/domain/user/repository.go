package user

type Repository interface {
	GetUserByEmail(email string) (*User, error)
	CreateUser(user *User) (int64, error)
	UserExists(email string) (bool, error)
}
