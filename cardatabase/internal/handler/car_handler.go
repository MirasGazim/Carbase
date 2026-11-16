package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"cardatabase/internal/domain"

	"gorm.io/gorm"
)

type CarRepository interface {
	FindAll() ([]domain.Car, error)
	FindByID(id uint) (*domain.Car, error)
	Save(car *domain.Car) error
	Delete(id uint) error
	FindByBrand(brand string) ([]domain.Car, error)
	FindByColor(color string) ([]domain.Car, error)
}

type CarHandler struct {
	repo CarRepository
}

func NewCarHandler(repo CarRepository) *CarHandler {
	return &CarHandler{repo: repo}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func parseID(r *http.Request) (uint, error) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	return uint(id), err
}

// GetCars godoc
// @Summary Get all cars
// @Description Get a list of all cars
// @Tags cars
// @Produce json
// @Success 200 {array} domain.Car
// @Failure 500 {string} string "failed to fetch cars"
// @Router /api/cars [get]
func (h *CarHandler) GetCars(w http.ResponseWriter, r *http.Request) {
	cars, err := h.repo.FindAll()
	if err != nil {
		http.Error(w, "failed to fetch cars", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(cars); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
	}
}

// GetCar godoc
// @Summary Get car by ID
// @Description Get a car by its ID
// @Tags cars
// @Produce json
// @Param id path int true "Car ID"
// @Success 200 {object} domain.Car
// @Failure 400 {string} string "invalid id"
// @Failure 404 {string} string "car not found"
// @Failure 500 {string} string "internal error"
// @Router /api/cars/{id} [get]
func (h *CarHandler) GetCar(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	car, err := h.repo.FindByID(id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		http.Error(w, "car not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, car)
}

// CreateCar godoc
// @Summary Create a new car
// @Description Create a new car
// @Tags cars
// @Accept json
// @Produce json
// @Param car body domain.Car true "Car"
// @Success 201 {object} domain.Car
// @Failure 400 {string} string "invalid json"
// @Failure 500 {string} string "failed to save car"
// @Router /api/cars [post]
func (h *CarHandler) CreateCar(w http.ResponseWriter, r *http.Request) {
	var car domain.Car
	if err := json.NewDecoder(r.Body).Decode(&car); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	car.ID = 0
	if err := h.repo.Save(&car); err != nil {
		http.Error(w, "failed to save car", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusCreated, car)
}

// UpdateCar godoc
// @Summary Update a car
// @Description Update an existing car
// @Tags cars
// @Accept json
// @Produce json
// @Param id path int true "Car ID"
// @Param car body domain.Car true "Car"
// @Success 200 {object} domain.Car
// @Failure 400 {string} string "invalid id"
// @Failure 404 {string} string "car not found"
// @Failure 500 {string} string "internal error"
// @Router /api/cars/{id} [patch]
func (h *CarHandler) UpdateCar(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	car, err := h.repo.FindByID(id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		http.Error(w, "car not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	if err := json.NewDecoder(r.Body).Decode(car); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	car.ID = id
	if err := h.repo.Save(car); err != nil {
		http.Error(w, "failed to update car", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, car)
}

// DeleteCar godoc
// @Summary Delete a car
// @Description Delete a car by its ID
// @Tags cars
// @Param id path int true "Car ID"
// @Success 204
// @Failure 400 {string} string "invalid id"
// @Failure 404 {string} string "car not found"
// @Failure 500 {string} string "failed to delete car"
// @Router /api/cars/{id} [delete]
func (h *CarHandler) DeleteCar(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	if _, err := h.repo.FindByID(id); errors.Is(err, gorm.ErrRecordNotFound) {
		http.Error(w, "car not found", http.StatusNotFound)
		return
	}
	if err := h.repo.Delete(id); err != nil {
		http.Error(w, "failed to delete car", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// FindByBrand godoc
// @Summary Find cars by brand
// @Description Find cars by brand
// @Tags cars
// @Produce json
// @Param brand query string true "Car brand"
// @Success 200 {array} domain.Car
// @Failure 500 {string} string "internal error"
// @Router /api/cars/search/findByBrand [get]
func (h *CarHandler) FindByBrand(w http.ResponseWriter, r *http.Request) {
	cars, err := h.repo.FindByBrand(r.URL.Query().Get("brand"))
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, cars)
}

// FindByColor godoc
// @Summary Find cars by color
// @Description Find cars by color
// @Tags cars
// @Produce json
// @Param color query string true "Car color"
// @Success 200 {array} domain.Car
// @Failure 500 {string} string "internal error"
// @Router /api/cars/search/findByColor [get]
func (h *CarHandler) FindByColor(w http.ResponseWriter, r *http.Request) {
	cars, err := h.repo.FindByColor(r.URL.Query().Get("color"))
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, cars)
}
