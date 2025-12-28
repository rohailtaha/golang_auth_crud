package handler

import (
	"encoding/json"
	"net/http"
	"rohail/auth/internal/api"
	"rohail/auth/internal/api/handler/errors"
	contextkeys "rohail/auth/internal/context_keys"
	"rohail/auth/internal/services/post"
	_validator "rohail/auth/internal/validator"
	"strconv"
	"strings"
	"time"
)

type postHandler struct {
	service *post.Service
}

type createPostRequest struct {
	Title       string `json:"title" validate:"max=255,required"`
	Text        string `json:"text" validate:"required"`
	PublishedAt string `json:"published_at" validate:"required,rfc3339"`
}

type updatePostRequest struct {
	Title string `json:"title" validate:"max=255,required"`
	Text  string `json:"text" validate:"required"`
}

type createPostResponse struct {
	PostID int64 `json:"post_id"`
}

type postListItemResponse struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	PublishedAt time.Time `json:"published_at"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type getPostsResponse struct {
	Posts []postListItemResponse `json:"posts"`
}

type postResponse struct {
	ID          int64     `json:"id"`
	Text        string    `json:"text"`
	Title       string    `json:"title"`
	PublishedAt time.Time `json:"publishedAt"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type getPostResponse struct {
	Post postResponse `json:"post"`
}

func (r *createPostRequest) sanitize() {
	r.Title = strings.TrimSpace(r.Title)
	r.Text = strings.TrimSpace(r.Text)
}

func (r *updatePostRequest) sanitize() {
	r.Title = strings.TrimSpace(r.Title)
	r.Text = strings.TrimSpace(r.Text)
}

func NewPostHandler(service *post.Service) *postHandler {
	return &postHandler{service: service}
}

func (h *postHandler) CreateOrGetPost(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		h.createPost(w, r)
	case http.MethodGet:
		h.getPosts(w, r)
	default:
		api.SendJsonErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed.")
	}
}

func (h *postHandler) SinglePost(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.getPost(w, r)
	case http.MethodPatch:
		h.updatePost(w, r)
	case http.MethodDelete:
		h.deletePost(w, r)
	default:
		api.SendJsonErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed.")
	}
}

func (h *postHandler) createPost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		api.SendJsonErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed.")
		return
	}

	createPostRequest := &createPostRequest{}
	err := json.NewDecoder(r.Body).Decode(createPostRequest)

	if err != nil {
		api.SendJsonErrorResponse(w, http.StatusBadRequest, "Error reading body.")
		return
	}

	// TODO: why we need this?
	defer r.Body.Close()

	createPostRequest.sanitize()
	validationErrors := _validator.ValidateStruct(createPostRequest)
	if validationErrors != nil {
		api.SendValidationErrorResponse(w, validationErrors)
		return
	}

	userID, ok := contextkeys.UserIDFromContext(r.Context())
	if !ok {
		api.SendJsonErrorResponse(w, http.StatusUnauthorized, "Invalid user")
		return
	}

	parsedPublishedAt, _ := time.Parse(time.RFC3339, createPostRequest.PublishedAt)

	createPostCommand := &post.CreatePostCommand{Title: createPostRequest.Title, Text: createPostRequest.Text, PublishedAt: parsedPublishedAt, UserID: userID}

	postId, err := h.service.CreatePost(createPostCommand)
	if err != nil {
		errors.WritePostError(w, err, "create")
		return
	}

	resp := &createPostResponse{PostID: postId}

	api.SendJsonResponse(w, resp, http.StatusCreated)
}

func (h *postHandler) getPosts(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		api.SendJsonErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed.")
		return
	}

	userID, ok := contextkeys.UserIDFromContext(r.Context())
	if !ok {
		api.SendJsonErrorResponse(w, http.StatusUnauthorized, "Invalid user")
		return
	}

	getPostsQuery := &post.GetPostsQuery{UserID: userID}

	posts, err := h.service.GetPosts(getPostsQuery)
	if err != nil {
		errors.WritePostError(w, err, "read_all")
		return
	}

	resp := getPostsResponse{
		Posts: make([]postListItemResponse, 0, len(posts)),
	}

	for _, post := range posts {
		postItem := postListItemResponse{ID: post.ID, Title: post.Title, PublishedAt: post.PublishedAt, CreatedAt: post.CreatedAt, UpdatedAt: post.UpdatedAt}
		resp.Posts = append(resp.Posts, postItem)
	}

	api.SendJsonResponse(w, resp, http.StatusOK)
}

func (h *postHandler) getPost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		api.SendJsonErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed.")
		return
	}

	postIDStr := r.PathValue("id")
	if postIDStr == "" {
		api.SendJsonErrorResponse(w, http.StatusBadRequest, "Missing post id.")
		return
	}

	postID, err := strconv.ParseInt(postIDStr, 10, 64)
	if err != nil {
		api.SendJsonErrorResponse(w, http.StatusBadRequest, "Invalid post id.")
		return
	}

	userID, ok := contextkeys.UserIDFromContext(r.Context())
	if !ok {
		api.SendJsonErrorResponse(w, http.StatusUnauthorized, "Invalid user")
		return
	}

	getPostQuery := &post.GetPostQuery{UserID: userID, PostID: postID}

	post, err := h.service.GetPost(getPostQuery)
	if err != nil {
		errors.WritePostError(w, err, "read")
		return
	}

	resp := getPostResponse{
		Post: postResponse{
			ID:          post.ID,
			Text:        post.Text,
			Title:       post.Title,
			PublishedAt: post.PublishedAt,
			CreatedAt:   post.CreatedAt,
			UpdatedAt:   post.UpdatedAt,
		},
	}

	api.SendJsonResponse(w, resp, http.StatusOK)
}

func (h *postHandler) updatePost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		api.SendJsonErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed.")
		return
	}

	postIDStr := r.PathValue("id")
	if postIDStr == "" {
		api.SendJsonErrorResponse(w, http.StatusBadRequest, "Missing post id.")
		return
	}

	postID, err := strconv.ParseInt(postIDStr, 10, 64)
	if err != nil {
		api.SendJsonErrorResponse(w, http.StatusBadRequest, "Invalid post id.")
		return
	}

	updatePostRequest := &updatePostRequest{}
	err = json.NewDecoder(r.Body).Decode(updatePostRequest)

	if err != nil {
		api.SendJsonErrorResponse(w, http.StatusBadRequest, "Error reading body.")
		return
	}

	// TODO: why we need this?
	defer r.Body.Close()

	updatePostRequest.sanitize()
	validationErrors := _validator.ValidateStruct(updatePostRequest)
	if validationErrors != nil {
		api.SendValidationErrorResponse(w, validationErrors)
		return
	}

	userID, ok := contextkeys.UserIDFromContext(r.Context())
	if !ok {
		api.SendJsonErrorResponse(w, http.StatusUnauthorized, "Invalid user")
		return
	}

	updatePostCommand := &post.UpdatePostCommand{PostID: postID, Title: updatePostRequest.Title, Text: updatePostRequest.Text, UserID: userID}

	err = h.service.UpdatePost(updatePostCommand)
	if err != nil {
		errors.WritePostError(w, err, "update")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *postHandler) deletePost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		api.SendJsonErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed.")
		return
	}

	postIDStr := r.PathValue("id")
	if postIDStr == "" {
		api.SendJsonErrorResponse(w, http.StatusBadRequest, "Missing post id.")
		return
	}

	postID, err := strconv.ParseInt(postIDStr, 10, 64)
	if err != nil {
		api.SendJsonErrorResponse(w, http.StatusBadRequest, "Invalid post id.")
		return
	}

	userID, ok := contextkeys.UserIDFromContext(r.Context())
	if !ok {
		api.SendJsonErrorResponse(w, http.StatusUnauthorized, "Invalid user")
		return
	}

	deletePostCommand := &post.DeletePostCommand{PostID: postID, UserID: userID}

	err = h.service.DeletePost(deletePostCommand)
	if err != nil {
		errors.WritePostError(w, err, "delete")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
