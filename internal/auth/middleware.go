package auth

import (
	"net/http"

	"github.com/samuel-lynz/SEEKBACKEND/internal/auth/services"
)

// UserContextKey is the request context key under which the authenticated session
// user is stored. It is re-exported here so that packages can reference it as
// auth.UserContextKey while remaining compatible with the value stored by the
// auth services middleware.
var UserContextKey = services.UserContextKey

// SessionUser is the authenticated session user carried in the request context.
type SessionUser = services.SessionUser

// RequireCapability ensures the user has a specific capability.
func RequireCapability(requiredCapability string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := r.Context().Value(services.UserContextKey).(services.SessionUser)
		if !ok {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}

		hasCap := false
		for _, cap := range user.Capabilities {
			if cap == requiredCapability {
				hasCap = true
				break
			}
		}

		if !hasCap {
			http.Error(w, `{"error":"forbidden: missing capability"}`, http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, r)
	}
}
