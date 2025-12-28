package post

import (
	"rohail/auth/internal/domain/post"
	"time"
)

type Service struct {
	repo post.Repository
}

type CreatePostCommand struct {
	Title       string
	Text        string
	PublishedAt time.Time
	UserID      int64
}

type UpdatePostCommand struct {
	PostID int64
	Title  string
	Text   string
	UserID int64
}

type DeletePostCommand struct {
	PostID int64
	UserID int64
}

type GetPostsQuery struct {
	UserID int64
}

type GetPostQuery struct {
	PostID int64
	UserID int64
}

func NewService(r post.Repository) *Service {
	return &Service{repo: r}
}

func (s *Service) CreatePost(cmd *CreatePostCommand) (int64, error) {
	_post := post.NewPost(cmd.Title, cmd.Text, cmd.PublishedAt, cmd.UserID)
	return s.repo.Create(_post)
}

func (s *Service) DeletePost(cmd *DeletePostCommand) error {
	return s.repo.DeleteByIDAndUserID(cmd.PostID, cmd.UserID)
}

func (s *Service) UpdatePost(cmd *UpdatePostCommand) error {
	_post, err := s.repo.GetByIDAndUserID(cmd.PostID, cmd.UserID)
	if err != nil {
		return err
	}

	_post.Update(cmd.Title, cmd.Text)
	return s.repo.Update(_post)
}

func (s *Service) GetPost(query *GetPostQuery) (*post.Post, error) {
	return s.repo.GetByIDAndUserID(query.PostID, query.UserID)
}

func (s *Service) GetPosts(query *GetPostsQuery) ([]*post.Post, error) {
	return s.repo.GetByUserID(query.UserID)
}
