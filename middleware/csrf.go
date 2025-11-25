package middleware

import (
    "os"
    "github.com/gorilla/csrf"
    "github.com/gorilla/mux"
    "net/http"
)

// WrapWithCSRF applies the gorilla/csrf protection middleware to the provided router.
// It expects an environment variable CSRF_AUTH_KEY containing a 32 or 64 byte secret.
// For local development, Secure is set based on the ENV environment variable.
func WrapWithCSRF(r *mux.Router) http.Handler {
    authKey := []byte(os.Getenv("CSRF_AUTH_KEY"))
    if len(authKey) == 0 {
        // Fallback dev key (do NOT use in production). Must be 32 bytes.
        authKey = []byte("0123456789abcdef0123456789abcdef")
    }
    secure := os.Getenv("ENV") == "prod"
    return csrf.Protect(
        authKey,
        csrf.SameSite(csrf.SameSiteLaxMode),
        csrf.Path("/"),
        csrf.HttpOnly(true),
        csrf.Secure(secure),
    )(r)
}
