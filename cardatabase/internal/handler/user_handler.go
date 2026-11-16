package handler

import (
	"cardatabase/internal/domain"
	"cardatabase/internal/service"
	"errors"
	"log"
	"net/http"

	"github.com/go-chi/render"
	"github.com/google/uuid"
)

type AuthService interface {
	Login(username, password string) (string, error)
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
	token, err := h.service.Login(creds.Username, creds.Password)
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
