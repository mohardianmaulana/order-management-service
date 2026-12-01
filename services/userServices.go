package services

import (
    "errors"

    "order-management-service/models"
)

type UserRepository interface {
    FindAllUsers() ([]models.Users, error)
    CreateUser(user *models.Users) error
}

type UserService struct {
    Repository UserRepository
}

func NewUserService(user UserRepository) *UserService {
    return &UserService{
        Repository: user,
    }
}

func (u *UserService) GetUsers() ([]models.Users, error) {
    return u.Repository.FindAllUsers()
}

func (u *UserService) CreateUser(user *models.Users) error {
    if user.Nama == "" {
        return errors.New("Nama tidak boleh kosong")
    }

    return u.Repository.CreateUser(user)
}