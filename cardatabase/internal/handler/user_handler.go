package handler

import (
	"cardatabase/internal/domain"
	"cardatabase/internal/service"
	"context"
	"errors"
	"log"
	"log/slog"
	"net/http"
	"strings"

	"github.com/go-chi/render"
	"github.com/google/uuid"
)

type AuthService interface {
	Login(ctx context.Context, username, password string) (string, error)
	SignUp(ctx context.Context, username, password, role string) (*service.AuthResult, error)
}

type AuthHandler struct {
	service AuthService
}

func NewAuthHandler(s AuthService) *AuthHandler {
	return &AuthHandler{service: s}
}

func parseUUID(r *http.Request) (uuid.UUID, error) {
	return uuid.Parse(r.PathValue("id"))
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var creds domain.AccountCredentials
	if err := render.DecodeJSON(r.Body, &creds); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Bad request"})
		return
	}
	token, err := h.service.Login(r.Context(), creds.Username, creds.Password)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Invalid credentials"})
			return
		}
		log.Printf("login failed: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Internal error"})
		return
	}

	w.Header().Set("Authorization", "Bearer "+token)
	writeJSON(w, http.StatusOK, map[string]string{"token": token})
}

func (h *AuthHandler) SignUp(w http.ResponseWriter, r *http.Request) {
	var creds domain.AccountCredentials
	if err := render.DecodeJSON(r.Body, &creds); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid request body",
		})
		return
	}

	username := strings.TrimSpace(creds.Username)
	if username == "" || strings.TrimSpace(creds.Password) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "username and password are required",
		})
		return
	}

	user, err := h.service.SignUp(r.Context(), username, creds.Password, "USER")
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrUserAlreadyExists):
			writeJSON(w, http.StatusConflict, map[string]string{
				"error": "user already exists",
			})
		case errors.Is(err, domain.ErrInvalidCredentials):
			writeJSON(w, http.StatusBadRequest, map[string]string{
				"error": err.Error(),
			})
		default:
			slog.Error("signup failed", "error", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{
				"error": "internal server error",
			})
		}
		return
	}
	w.Header().Set("Authorization", "Bearer "+user.Token)
	writeJSON(w, http.StatusCreated, user.User)
}
