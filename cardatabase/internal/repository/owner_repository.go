package repository

import (
	"cardatabase/internal/domain"
	"errors"

	"gorm.io/gorm"
)

var ErrOwnerNotFound = errors.New("owner not found")

type OwnerRepository struct {
	db *gorm.DB
}

func NewOwnerRepository(db *gorm.DB) *OwnerRepository {
	return &OwnerRepository{db: db}
}

func (r *OwnerRepository) Save(owner *domain.Owner) error {
	return r.db.Save(owner).Error
}

func (r *OwnerRepository) SaveAll(owners []domain.Owner) error {
	return r.db.Create(&owners).Error
}

func (r *OwnerRepository) FindAll() ([]domain.Owner, error) {
	var owners []domain.Owner
	err := r.db.Preload("Cars").Find(&owners).Error
	return owners, err
}

func (r *OwnerRepository) Delete(id uint) error {
	return r.db.Delete(&domain.Owner{}, id).Error
}

func (r *OwnerRepository) FindByFirstname(firstname string) (*domain.Owner, error) {
	var owner domain.Owner
	err := r.db.Where("firstname = ?", firstname).First(&owner).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrOwnerNotFound
	}
	return &owner, err
}

func (r *OwnerRepository) DeleteAll() error {
	return r.db.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(&domain.Owner{}).Error
}

func (r *OwnerRepository) Count() (int64, error) {
	var count int64
	err := r.db.Model(&domain.Owner{}).Count(&count).Error
	return count, err
}
