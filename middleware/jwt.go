package middleware

import (
    "net/http"
    "strings"
    "context"
    "thugcorp.io/alpaca/utils"
)

type contextKey string

const claimsContextKey contextKey = "jwt_claims"

// JWTAuth validates a Bearer token and attaches claims to request context.
func JWTAuth(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        authHeader := r.Header.Get("Authorization")
        if authHeader == "" || !strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
            http.Error(w, "missing bearer token", http.StatusUnauthorized)
            return
        }
        tokenStr := strings.TrimSpace(authHeader[len("Bearer "):])
        claims, err := utils.ParseAndValidateJWT(tokenStr)
        if err != nil {
            http.Error(w, "invalid token", http.StatusUnauthorized)
            return
        }
        ctx := context.WithValue(r.Context(), claimsContextKey, claims)
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}

// GetJWTClaims extracts custom claims from a request context.
func GetJWTClaims(r *http.Request) *utils.CustomClaims {
    v := r.Context().Value(claimsContextKey)
    if v == nil {
        return nil
    }
    if claims, ok := v.(*utils.CustomClaims); ok {
        return claims
    }
    return nil
}
