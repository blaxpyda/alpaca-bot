package utils

import (
    "errors"
    "os"
    "time"

    "github.com/golang-jwt/jwt/v5"
)

// CustomClaims represents application-specific JWT claims.
type CustomClaims struct {
    AccountID string   `json:"account_id"`
    Scopes    []string `json:"scopes"`
    jwt.RegisteredClaims
}

// getSecret retrieves the JWT secret from environment or returns a dev fallback.
func getSecret() []byte {
    s := os.Getenv("JWT_SECRET")
    if s == "" {
        // DO NOT use this fallback in production.
        s = "dev-insecure-jwt-secret-change-me" // >= 32 chars
    }
    return []byte(s)
}

// GenerateJWT issues a signed HS256 token for the given account id and scopes.
func GenerateJWT(accountID string, scopes []string, ttl time.Duration) (string, error) {
    if accountID == "" {
        return "", errors.New("accountID required")
    }
    if ttl <= 0 {
        ttl = time.Hour
    }
    now := time.Now().UTC()
    claims := CustomClaims{
        AccountID: accountID,
        Scopes:    scopes,
        RegisteredClaims: jwt.RegisteredClaims{
            Issuer:    "alpaca-bot",
            Subject:   accountID,
            IssuedAt:  jwt.NewNumericDate(now),
            ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
        },
    }
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString(getSecret())
}

// ParseAndValidateJWT parses and validates a token string returning custom claims.
func ParseAndValidateJWT(tokenStr string) (*CustomClaims, error) {
    parsed, err := jwt.ParseWithClaims(tokenStr, &CustomClaims{}, func(t *jwt.Token) (interface{}, error) {
        if t.Method != jwt.SigningMethodHS256 {
            return nil, errors.New("unexpected signing method")
        }
        return getSecret(), nil
    })
    if err != nil {
        return nil, err
    }
    if claims, ok := parsed.Claims.(*CustomClaims); ok && parsed.Valid {
        return claims, nil
    }
    return nil, errors.New("invalid token claims")
}
