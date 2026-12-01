package services

import (
    "errors"

    "order-management-service/models"
)

type UserRepository interface {
    FindAll() ([]models.Users, error)
    Create(user *models.Users) error
}

type UserService struct {
    Repository UserRepository
}

func NewUserService(user UserRepository) *UserService {
    return &UserService{
        Repository: user,
    }
}

// Mengambil semua user
func (u *UserService) GetUsers() ([]models.Users, error) {
    return u.Repository.FindAll()
}

// Membuat user
func (u *UserService) CreateUser(user *models.Users) error {
    if user.Nama == "" {
        return errors.New("nama tidak boleh kosong")
    }

    return u.Repository.Create(user)
}