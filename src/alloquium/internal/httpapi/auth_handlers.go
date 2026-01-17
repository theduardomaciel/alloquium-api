package httpapi

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/theduardomaciel/alloquium/internal/auth"
)

type registerRequest struct {
	Name     string `json:"name"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type refreshRequest struct {
	RefreshToken string `json:"refreshToken"`
}

type authResponse struct {
	User   interface{} `json:"user"`
	Tokens interface{} `json:"tokens"`
}

func (h *Handlers) Register(w http.ResponseWriter, r *http.Request) {
	var payload registerRequest
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid payload"})
		return
	}
	user, tokens, err := h.AuthService.Register(r.Context(), payload.Name, payload.Username, payload.Email, payload.Password, r.UserAgent(), r.RemoteAddr)
	if err != nil {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	WriteJSON(w, http.StatusCreated, authResponse{User: user, Tokens: tokens})
}

func (h *Handlers) Login(w http.ResponseWriter, r *http.Request) {
	var payload loginRequest
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid payload"})
		return
	}
	user, tokens, err := h.AuthService.Login(r.Context(), payload.Email, payload.Password, r.UserAgent(), r.RemoteAddr)
	if err != nil {
		WriteJSON(w, http.StatusUnauthorized, map[string]string{"error": err.Error()})
		return
	}
	WriteJSON(w, http.StatusOK, authResponse{User: user, Tokens: tokens})
}

func (h *Handlers) Refresh(w http.ResponseWriter, r *http.Request) {
	var payload refreshRequest
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid payload"})
		return
	}
	tokens, err := h.AuthService.Refresh(r.Context(), payload.RefreshToken, r.UserAgent(), r.RemoteAddr)
	if err != nil {
		WriteJSON(w, http.StatusUnauthorized, map[string]string{"error": err.Error()})
		return
	}
	WriteJSON(w, http.StatusOK, map[string]interface{}{"tokens": tokens})
}

func (h *Handlers) Logout(w http.ResponseWriter, r *http.Request) {
	var payload refreshRequest
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid payload"})
		return
	}
	if err := h.AuthService.Logout(r.Context(), payload.RefreshToken); err != nil {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	WriteJSON(w, http.StatusNoContent, nil)
}

func (h *Handlers) OAuthLogin(w http.ResponseWriter, r *http.Request) {
	provider := auth.OAuthProvider(r.PathValue("provider"))
	state := generateState()
	url, err := h.AuthService.OAuthAuthURL(provider, state)
	if err != nil {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	http.SetCookie(w, &http.Cookie{Name: "oauth_state", Value: state, Path: "/", Expires: time.Now().Add(10 * time.Minute), HttpOnly: true})
	http.Redirect(w, r, url, http.StatusTemporaryRedirect)
}

func (h *Handlers) OAuthCallback(w http.ResponseWriter, r *http.Request) {
	provider := auth.OAuthProvider(r.PathValue("provider"))
	code := r.URL.Query().Get("code")
	if code == "" {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "missing code"})
		return
	}
	user, tokens, err := h.AuthService.OAuthCallback(r.Context(), provider, code, r.UserAgent(), r.RemoteAddr)
	if err != nil {
		WriteJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	WriteJSON(w, http.StatusOK, authResponse{User: user, Tokens: tokens})
}

func generateState() string {
	return time.Now().Format("20060102150405")
}
