package handler

import (
	"net/http"

	"cardatabase/internal/domain"
)

type OwnerRepository interface {
	FindAll() ([]domain.Owner, error)
}

type OwnerHandler struct {
	repo OwnerRepository
}

func NewOwnerHandler(repo OwnerRepository) *OwnerHandler {
	return &OwnerHandler{repo: repo}
}

func (h *OwnerHandler) GetOwners(w http.ResponseWriter, r *http.Request) {
	owners, err := h.repo.FindAll()
	if err != nil {
		http.Error(w, "failed to fetch owners", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, owners)
}
