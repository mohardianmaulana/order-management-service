package controllers

import (
	"encoding/json"
	"errors"
	"net/http"
	"order-management-service/models"
	"order-management-service/services"
	"strconv"

	"gorm.io/gorm"
)

type ProductController struct {
    Service *services.ProductService
}

func NewProductController(product *services.ProductService) *ProductController {
    return &ProductController{
        Service: product,
    }
}

func (p *ProductController) ListProducts(w http.ResponseWriter, r *http.Request) {
    users, err := p.Service.ListProducts()

    if err != nil {
        http.Error(w, "Gagal mengambil data user", http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(users)
}

func (p *ProductController) GetProductById(w http.ResponseWriter, r *http.Request) {
    id, err := strconv.ParseUint(r.PathValue("id"), 10, 32)

    if err != nil {
        http.Error(w, "ID produk tidak valid", http.StatusBadRequest)
        return
    }

    product, err := p.Service.GetProductById(uint(id))

    if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            http.Error(w, "Produk tidak ditemukan", http.StatusNotFound)
            return
        }

        http.Error(w, "Gagal mengambil data produk", http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(product)
}

func (p *ProductController) CreateProduct(w http.ResponseWriter, r *http.Request) {
    var product models.Products

    err := json.NewDecoder(r.Body).Decode(&product)

    if err != nil {
        http.Error(w, "Invalid request", http.StatusBadRequest)
        return
    }

    err = p.Service.CreateProduct(&product)

    if err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)

    json.NewEncoder(w).Encode(product)
}

func (p *ProductController) UpdateProduct(w http.ResponseWriter, r *http.Request) {
    id, err := strconv.ParseUint(r.PathValue("id"), 10, 32)

    if err != nil {
        http.Error(w, "ID produk tidak valid", http.StatusBadRequest)
        return
    }

    var product models.Products

    err = json.NewDecoder(r.Body).Decode(&product)

    if err != nil {
        http.Error(w, "Invalid request", http.StatusBadRequest)
        return
    }

    err = p.Service.UpdateProduct(uint(id), &product)

    if err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(product)
}