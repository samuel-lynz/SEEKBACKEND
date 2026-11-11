package admin

import (
	"net/http"

	"github.com/samuel-lynz/SEEKBACKEND/internal/auth"
)

// RequireAdminCapability enforces least-privilege access, ensuring only verified administrators can execute sensitive actions.
func RequireAdminCapability(requiredCap string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionUser, ok := r.Context().Value(auth.UserContextKey).(auth.SessionUser)
		if !ok {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}

		hasCapability := false
		for _, cap := range sessionUser.Capabilities {
			if cap == requiredCap || cap == "admin:super" {
				hasCapability = true
				break
			}
		}

		if !hasCapability {
			http.Error(w, `{"error":"forbidden: administrative capability required"}`, http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, r)
	}
}
