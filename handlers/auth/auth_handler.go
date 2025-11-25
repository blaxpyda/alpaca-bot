package auth

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/gorilla/csrf"
	"github.com/gorilla/mux"
	"golang.org/x/oauth2"

	"github.com/gorilla/sessions"
	"thugcorp.io/alpaca/auth"
	"thugcorp.io/alpaca/logger"
	models "thugcorp.io/alpaca/models/user"
	"thugcorp.io/alpaca/repository/user"
	"thugcorp.io/alpaca/utils"
)

type authHandler struct {
	auth   auth.AuthService
	logger *logger.Logger
	store  *sessions.CookieStore
	userRepo user.UserRepository
}

func NewAuthHandler(authService auth.AuthService, logger *logger.Logger, store *sessions.CookieStore, userRepo user.UserRepository) *authHandler {
	return &authHandler{
		auth:   authService,
		logger: logger,
		store:  store,
		userRepo: userRepo,
	}
}

func (ah *authHandler) AlpacaLogin(w http.ResponseWriter, r *http.Request) {
	// Use the per-request CSRF token as the OAuth state value
	state := csrf.Token(r)

	redirectURI := r.URL.Query().Get("redirect_uri")
	if redirectURI == "" {
		redirectURI = os.Getenv("ALPACA_REDIRECT_URI")
	}

	env := r.URL.Query().Get("env")
	if env == "" {
		env = "paper"
	}

	scopeParam := r.URL.Query().Get("scope")
	var scopes []string
	if scopeParam != "" {
		scopes = strings.Split(scopeParam, ",")
		for i, scope := range scopes {
			scopes[i] = strings.TrimSpace(scope)
		}
	} else {
		scopes = []string{"account:read", "trading"}
	}

	session, err := ah.store.Get(r, "auth-session")
	if err != nil {
		ah.logger.Error("Failed to get session", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	session.Values["post_auth_redirect"] = redirectURI
	session.Values["oauth_state"] = state
	session.Values["oauth_scope"] = scopes
	session.Values["oauth_env"] = env

	if err := session.Save(r, w); err != nil {
		ah.logger.Error("Failed to save session", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	authReq := &models.BuildAuthURLRequest{
		RedirectURI: redirectURI,
		State:       state,
		Scope:       scopes,
		Env:         env,
	}
	authURL := ah.auth.BuildAuthURL(authReq)
	if authURL == "" {
		ah.logger.Error("Failed to build auth URL", nil)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, authURL, http.StatusFound)
}
func (ah *authHandler) AlpacaCallBack(w http.ResponseWriter, r *http.Request) {
	session, err := ah.store.Get(r, "auth-session")
	if err != nil {
		ah.logger.Error("Failed to get session", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	redirectURI, ok := session.Values["post_auth_redirect"].(string)
	if !ok || redirectURI == "" {
		ah.logger.Error("Invalid post-authentication redirect URI", nil)
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	storedState, ok := session.Values["oauth_state"].(string)
	if !ok || storedState == "" {
		ah.logger.Error("Failed to get stored OAuth state", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	providedState := r.URL.Query().Get("state")
	if storedState == "" || providedState == "" || storedState != providedState {
		ah.logger.Error("OAuth state / CSRF token mismatch", nil)
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	code := r.URL.Query().Get("code")
	if code == "" {
		ah.logger.Error("Missing authorization code in callback", nil)
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	token, err := ah.auth.ExchangeCodeForToken(r.Context(), code)
	if err != nil {
		ah.logger.Error("Failed to exchange code for token", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	userID, err := ah.storeAlpacaTokens(token)
	if err != nil {
		ah.logger.Error("Failed to store Alpaca tokens", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	appJWT, err := utils.GenerateJWT(userID, []string{"read", "trade"}, time.Hour)
	if err != nil {
		ah.logger.Error("Failed to generate JWT", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	delete(session.Values, "post_auth_redirect")
	delete(session.Values, "oauth_state")
	delete(session.Values, "oauth_scope")
	delete(session.Values, "oauth_env")
	if err := session.Save(r, w); err != nil {
		ah.logger.Error("Failed to clear session values", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	finalURL := fmt.Sprintf("%s?token=%s", redirectURI, url.QueryEscape(appJWT))
	http.Redirect(w, r, finalURL, http.StatusFound)
}

func (ah *authHandler) storeAlpacaTokens(token *oauth2.Token) (string, error) {
	accountInfo, err := ah.getAlpacaAccountInfo(token.AccessToken)
	if err != nil {
		return "", fmt.Errorf("Failed to get account info: %w", err)
	}

	alpacaUser := &models.User{
		UserID:       accountInfo.ID,
		AccessToken:  token.AccessToken,
		RefreshToken: token.RefreshToken,
		TokenType:    token.TokenType,
		Expiry:       token.Expiry,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := ah.userRepo.SaveAlpacaUser(alpacaUser); err != nil {
		return "", fmt.Errorf("Failed to save Alpaca user: %w", err)
	}

	return accountInfo.ID, nil
}

func (ah *authHandler) getAlpacaAccountInfo(accessToken string) (*models.AlpacaAccount, error) {
	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	
	req, err := http.NewRequest("GET", "https://api.alpaca.markets/v2/account", nil)
	if err != nil {
		return nil, fmt.Errorf("Failed to create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Failed to perform request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Non-200 response from Alpaca API: %d", resp.StatusCode)
	}

	var account models.AlpacaAccount
	if err := json.NewDecoder(resp.Body).Decode(&account); err != nil {
		return nil, fmt.Errorf("Failed to decode response: %w", err)
	}

	return &account, nil
}

func (ah *authHandler) RegisterRoutes(r *mux.Router) {
	r.HandleFunc("/login", ah.AlpacaLogin).Methods("GET")
	r.HandleFunc("/callback", ah.AlpacaCallBack).Methods("GET")
}
