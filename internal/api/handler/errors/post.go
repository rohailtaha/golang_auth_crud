package errors

import (
	"errors"
	"net/http"
	"rohail/auth/internal/api"
	"rohail/auth/internal/domain/post"
)

func WritePostError(w http.ResponseWriter, err error, context string) {
	switch context {
	case "create":
		switch {
		default:
			api.SendServerErrorReponse(w)
		}
	case "read_all":
		switch {
		default:
			api.SendServerErrorReponse(w)
		}
	case "read":
		switch {
		case errors.Is(err, post.ErrPostNotFound):
			api.SendJsonErrorResponse(w, http.StatusNotFound, err.Error())
		default:
			api.SendServerErrorReponse(w)
		}
	case "update":
		switch {
		case errors.Is(err, post.ErrPostNotFound):
			api.SendJsonErrorResponse(w, http.StatusNotFound, err.Error())
		default:
			api.SendServerErrorReponse(w)
		}
	case "delete":
		switch {
		case errors.Is(err, post.ErrPostNotFound):
			api.SendJsonErrorResponse(w, http.StatusNotFound, err.Error())
		default:
			api.SendServerErrorReponse(w)
		}
	default:
		api.SendServerErrorReponse(w)
	}
}
