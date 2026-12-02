package repositories

import (
	"order-management-service/models"

	"gorm.io/gorm"
)

type UserRepository struct {
	DB *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository { // membuat constructor
    return &UserRepository{
        DB: db,
    }
}

func (u *UserRepository) FindAllUsers() ([]models.Users, error) {
    var users []models.Users

    err := u.DB.Find(&users).Error

    return users, err
}

func (u *UserRepository) CreateUser(user *models.Users) error {
    return u.DB.Create(user).Error
}