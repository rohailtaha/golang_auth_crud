package errors

import (
	"errors"
	"net/http"
	"rohail/auth/internal/api"
	"rohail/auth/internal/domain/user"
)

func WriteUserError(w http.ResponseWriter, err error, context string) {
	switch context {
	case "login":
		switch {
		case errors.Is(err, user.ErrUserNotFoundForEmail):
			api.SendJsonErrorResponse(w, http.StatusUnauthorized, "Invalid email or password.")
		case errors.Is(err, user.ErrPasswordMismatch):
			api.SendJsonErrorResponse(w, http.StatusUnauthorized, "Invalid email or password.")
		default:
			api.SendServerErrorReponse(w)
		}
	case "signup":
		switch {
		case errors.Is(err, user.ErrUserAlreadyExists):
			api.SendJsonErrorResponse(w, http.StatusConflict, err.Error())
		default:
			api.SendServerErrorReponse(w)
		}
	default:
		api.SendServerErrorReponse(w)
	}
}
