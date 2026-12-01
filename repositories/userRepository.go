package repositories

import (
	"order-management-service/models"

	"gorm.io/gorm"
)

type UserRepository struct {
	DB *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
    return &UserRepository{
        DB: db,
    }
}

// Mengambil semua user
func (r *UserRepository) FindAll() ([]models.Users, error) {
    var users []models.Users

    err := r.DB.Find(&users).Error

    return users, err
}

// Menyimpan user
func (r *UserRepository) Create(user *models.Users) error {
    return r.DB.Create(user).Error
}