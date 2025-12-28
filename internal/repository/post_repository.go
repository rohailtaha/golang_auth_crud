package repository

import (
	"database/sql"
	"rohail/auth/internal/domain/post"
	"time"
)

type postRepository struct {
	db *sql.DB
}

func NewPostRepository(db *sql.DB) *postRepository {
	return &postRepository{
		db: db,
	}
}

func (r *postRepository) Create(post *post.Post) (int64, error) {

	var postId int64
	query := "INSERT INTO posts (title, text, published_at, user_id) values ($1, $2, $3, $4) RETURNING id"
	err := r.db.QueryRow(query, post.Title, post.Text, post.PublishedAt, post.UserID).Scan(&postId)

	if err != nil {
		return 0, err
	}

	return postId, nil
}

func (r *postRepository) DeleteByIDAndUserID(postId int64, userId int64) error {
	query := "DELETE FROM posts WHERE id=$1 AND user_id=$2"
	res, err := r.db.Exec(query, postId, userId)

	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return post.ErrPostNotFound
	}

	return nil
}

func (r *postRepository) Update(_post *post.Post) error {

	_post.UpdatedAt = time.Now()

	query := "UPDATE posts SET title=$1, text=$2, updated_at=$3 WHERE id=$4 AND user_id=$5"
	res, err := r.db.Exec(query, _post.Title, _post.Text, _post.UpdatedAt, _post.ID, _post.UserID)

	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return post.ErrPostNotFound
	}

	return nil
}

func (r *postRepository) GetByIDAndUserID(postID int64, userID int64) (*post.Post, error) {
	_post := &post.Post{
		ID:     postID,
		UserID: userID,
	}
	query := "SELECT title, text, published_at, created_at, updated_at FROM posts WHERE id=$1 AND user_id=$2"
	err := r.db.QueryRow(query, postID, userID).Scan(&_post.Title, &_post.Text, &_post.PublishedAt, &_post.CreatedAt, &_post.UpdatedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, post.ErrPostNotFound
		}
		return nil, err
	}

	return _post, nil
}

func (r *postRepository) GetByUserID(userID int64) ([]*post.Post, error) {
	query := "SELECT id, title, text, published_at, created_at, updated_at FROM posts WHERE user_id=$1 ORDER BY created_at desc"
	rows, err := r.db.Query(query, userID)

	if err != nil {
		return nil, err
	}

	var posts []*post.Post
	for rows.Next() {
		_post := &post.Post{
			UserID: userID,
		}

		err := rows.Scan(&_post.ID, &_post.Title, &_post.Text, &_post.PublishedAt, &_post.CreatedAt, &_post.UpdatedAt)

		if err != nil {
			return nil, err
		}

		posts = append(posts, _post)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return posts, nil
}
