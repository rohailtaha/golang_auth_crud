package post

import "time"

type Post struct {
	ID          int64
	Title       string
	Text        string
	PublishedAt time.Time
	UserID      int64
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func NewPost(title string, text string, publishedAt time.Time, userId int64) *Post {
	return &Post{
		Title:       title,
		Text:        text,
		PublishedAt: publishedAt,
		UserID:      userId,
	}
}

func (post *Post) Update(title string, text string) {
	post.Title = title
	post.Text = text
}
