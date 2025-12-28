package handler

import (
	"encoding/json"
	"net/http"
	api "rohail/auth/internal/api"
	"rohail/auth/internal/api/handler/errors"
	"rohail/auth/internal/services/user"
	_validator "rohail/auth/internal/validator"
	"strings"
)

type userHandler struct {
	service        *user.Service
	isCookieSecure bool
}

type signupRequest struct {
	Name     string  `json:"name" validate:"required,max=255"`
	Email    string  `json:"email" validate:"required,max=255,email"`
	Password *string `json:"password" validate:"omitempty,required,min=6,max=50"`
}

type loginRequest struct {
	Email    string `json:"email" validate:"required,max=255,email"`
	Password string `json:"password" validate:"omitempty,required,min=6,max=50"`
}

type signupResponse struct {
	UserID int64 `json:"user_id"`
}

func (user *signupRequest) sanitize() {
	user.Name = strings.TrimSpace(user.Name)
	user.Email = strings.TrimSpace(user.Email)
}

func (user *loginRequest) sanitize() {
	user.Email = strings.TrimSpace(user.Email)
}

func NewUserHandler(s *user.Service, isCookieSecure bool) *userHandler {
	return &userHandler{service: s, isCookieSecure: isCookieSecure}
}

func (h *userHandler) Signup(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		api.SendJsonErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed.")
		return
	}

	var reqBody signupRequest
	err := json.NewDecoder(r.Body).Decode(&reqBody)

	if err != nil {
		api.SendJsonErrorResponse(w, http.StatusBadRequest, "Error reading body.")
		return
	}

	defer r.Body.Close()

	reqBody.sanitize()
	validationErrors := _validator.ValidateStruct(reqBody)
	if validationErrors != nil {
		api.SendValidationErrorResponse(w, validationErrors)
		return
	}

	signupCommand := user.SignupCommand{Name: reqBody.Name, Email: reqBody.Email, Password: reqBody.Password}
	userID, session, err := h.service.SignupUser(signupCommand)
	if err != nil {
		errors.WriteUserError(w, err, "signup")
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    session.SessionID,
		Path:     "/",
		Secure:   h.isCookieSecure,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Expires:  session.MaxExpiresAt,
	})

	resp := signupResponse{UserID: userID}

	api.SendJsonResponse(w, resp, http.StatusCreated)
}

func (h *userHandler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		api.SendJsonErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed.")
		return
	}

	var reqBody loginRequest
	err := json.NewDecoder(r.Body).Decode(&reqBody)

	if err != nil {
		api.SendJsonErrorResponse(w, http.StatusBadRequest, "Error reading body.")
		return
	}

	defer r.Body.Close()
	reqBody.sanitize()
	validationErrors := _validator.ValidateStruct(reqBody)
	if validationErrors != nil {
		api.SendValidationErrorResponse(w, validationErrors)
		return
	}

	passwordLoginCommand := user.PasswordLoginCommand{Email: reqBody.Email, Password: reqBody.Password}
	session, err := h.service.LoginUser(passwordLoginCommand)
	if err != nil {
		errors.WriteUserError(w, err, "login")
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    session.SessionID,
		Path:     "/",
		Secure:   h.isCookieSecure,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Expires:  session.MaxExpiresAt,
	})

	w.WriteHeader(http.StatusNoContent)
}
