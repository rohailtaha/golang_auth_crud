package user

type Repository interface {
	GetByEmail(email string) (*User, error)
	Create(user *User) (int64, error)
	Exists(email string) (bool, error)
}
