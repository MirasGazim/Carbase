package repository

import (
	"cardatabase/internal/domain"

	"gorm.io/gorm"
)

type CarRepository struct {
	db *gorm.DB
}

func NewCarRepository(db *gorm.DB) *CarRepository {
	return &CarRepository{db: db}
}

func (r *CarRepository) Save(car *domain.Car) error {
	return r.db.Save(car).Error
}

func (r *CarRepository) SaveAll(cars []domain.Car) error {
	return r.db.Create(&cars).Error
}

func (r *CarRepository) FindAll() ([]domain.Car, error) {
	var cars []domain.Car
	err := r.db.Preload("Owner").Find(&cars).Error
	return cars, err
}

func (r *CarRepository) FindByID(id uint) (*domain.Car, error) {
	var car domain.Car
	if err := r.db.Preload("Owner").First(&car, id).Error; err != nil {
		return nil, err
	}
	return &car, nil
}

func (r *CarRepository) Delete(id uint) error {
	return r.db.Delete(&domain.Car{}, id).Error
}

func (r *CarRepository) DeleteAll() error {
	return r.db.Where("1 = 1").Delete(&domain.Car{}).Error
}

func (r *CarRepository) Count() (int64, error) {
	var n int64
	err := r.db.Model(&domain.Car{}).Count(&n).Error
	return n, err
}

func (r *CarRepository) FindByBrand(brand string) ([]domain.Car, error) {
	var cars []domain.Car
	err := r.db.Where("brand = ?", brand).Find(&cars).Error
	return cars, err
}

func (r *CarRepository) FindByColor(color string) ([]domain.Car, error) {
	var cars []domain.Car
	err := r.db.Where("color = ?", color).Find(&cars).Error
	return cars, err
}

func (r *CarRepository) FindByModelYear(year int) ([]domain.Car, error) {
	var cars []domain.Car
	err := r.db.Where("model_year = ?", year).Find(&cars).Error
	return cars, err
}

func (r *CarRepository) FindByBrandAndModel(brand, model string) ([]domain.Car, error) {
	var cars []domain.Car
	err := r.db.Where("brand = ? AND model = ?", brand, model).Find(&cars).Error
	return cars, err
}

func (r *CarRepository) FindByBrandOrColor(brand, color string) ([]domain.Car, error) {
	var cars []domain.Car
	err := r.db.Where("brand = ?", brand).Or("color = ?", color).Find(&cars).Error
	return cars, err
}

func (r *CarRepository) FindByBrandOrderByModelYearAsc(brand string) ([]domain.Car, error) {
	var cars []domain.Car
	err := r.db.Where("brand = ?", brand).Order("model_year asc").Find(&cars).Error
	return cars, err
}

func (r *CarRepository) FindByBrandEndsWith(suffix string) ([]domain.Car, error) {
	var cars []domain.Car
	err := r.db.Raw("SELECT * FROM cars WHERE brand LIKE ?", "%"+suffix).Scan(&cars).Error
	return cars, err
}

func (r *CarRepository) FindAllPaged(page, size int) ([]domain.Car, error) {
	var cars []domain.Car
	err := r.db.Order("id").Limit(size).Offset(page * size).Find(&cars).Error
	return cars, err
}

func (r *CarRepository) FindAllSorted(orderBy string) ([]domain.Car, error) {
	var cars []domain.Car
	err := r.db.Order(orderBy).Find(&cars).Error
	return cars, err
}
