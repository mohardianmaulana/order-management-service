package controllers

import (
	"encoding/json"
	"net/http"
	"order-management-service/databases"
	"order-management-service/models"
)

type ProductController struct{}

func (u *ProductController) GetProducts(w http.ResponseWriter, r *http.Request) {
	var products []models.Products

	databases.DB.Find(&products)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(products)
}

func (u *ProductController) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var product models.Products

	err := json.NewDecoder(r.Body).Decode(&product)

	if err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	databases.DB.Create(&product)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(product)
}