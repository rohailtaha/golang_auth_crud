package middleware

import (
	"errors"
	"net/http"
	"rohail/auth/internal/api"
	contextkeys "rohail/auth/internal/context_keys"
	session_domain "rohail/auth/internal/domain/session"
	"rohail/auth/internal/services/session"
)

func Authentication(sessionService *session.Service) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			sessionCookie, err := r.Cookie("session")
			if err != nil || sessionCookie.Value == "" {
				api.SendJsonErrorResponse(w, http.StatusUnauthorized, "You are not authenticated.")
				return
			}

			sessionId := sessionCookie.Value
			userID, err := sessionService.Validate(sessionId)
			if err != nil {
				switch {
				case errors.Is(err, session_domain.ErrSessionNotFound),
					errors.Is(err, session_domain.ErrSessionExpired):
					api.SendJsonErrorResponse(w, http.StatusUnauthorized, err.Error())
				default:
					api.SendServerErrorReponse(w)
				}
				return
			}

			// attach userID to request's context
			ctx := contextkeys.WithUserID(r.Context(), userID)
			r = r.WithContext(ctx)

			next.ServeHTTP(w, r)
		})
	}
}
