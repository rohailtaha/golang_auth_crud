package post

type Repository interface {
	Create(post *Post) (int64, error)
	DeleteByIDAndUserID(postID int64, userID int64) error
	Update(post *Post) error
	GetByIDAndUserID(postID int64, userID int64) (*Post, error)
	GetByUserID(userID int64) ([]*Post, error)
}
