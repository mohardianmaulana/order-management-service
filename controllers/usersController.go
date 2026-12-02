package controllers

import (
    "encoding/json"
    "net/http"

    "order-management-service/models"
    "order-management-service/services"
)

type UserController struct {
    Service *services.UserService
}

func NewUserController(user *services.UserService) *UserController {
    return &UserController{
        Service: user,
    }
}

func (u *UserController) GetUsers(w http.ResponseWriter, r *http.Request) {
    users, err := u.Service.GetUsers()

    if err != nil {
        http.Error(w, "Gagal mengambil data user", http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(users) // mengubah data users menjadi JSON
}

func (u *UserController) CreateUser(w http.ResponseWriter, r *http.Request) {
    var user models.Users

    err := json.NewDecoder(r.Body).Decode(&user)

    if err != nil {
        http.Error(w, "Invalid request", http.StatusBadRequest)
        return
    }

    err = u.Service.CreateUser(&user)

    if err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)

    json.NewEncoder(w).Encode(user)
}