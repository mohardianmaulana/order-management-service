package controllers

import (
	"encoding/json"
	"net/http"
	"order-management-service/databases"
	"order-management-service/models"
)

type UserController struct{}

func (u *UserController) GetUsers(w http.ResponseWriter, r *http.Request) {
    var users []models.Users

    databases.DB.Find(&users)

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(users)
}

func (u *UserController) CreateUser(w http.ResponseWriter, r *http.Request) {
	var user models.Users

	err := json.NewDecoder(r.Body).Decode(&user)

	if err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	databases.DB.Create(&user)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(user)
}