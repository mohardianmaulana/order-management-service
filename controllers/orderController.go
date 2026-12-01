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

type OrderController struct {
	Service *services.OrderService
}

func NewOrderController(order *services.OrderService) *OrderController {
	return &OrderController{
		Service: order,
	}
}

func (o *OrderController) ListOrders(w http.ResponseWriter, r *http.Request) {
    users, err := o.Service.ListOrders()

    if err != nil {
        http.Error(w, "Gagal mengambil data order", http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(users)
}

func (o *OrderController) GetOrderDetail(w http.ResponseWriter, r *http.Request) {
    id, err := strconv.ParseUint(r.PathValue("id"), 10, 32)

    if err != nil {
        http.Error(w, "ID order tidak valid", http.StatusBadRequest)
        return
    }

    order, err := o.Service.GetOrderDetail(uint(id))

    if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            http.Error(w, "Order tidak ditemukan", http.StatusNotFound)
            return
        }

        http.Error(w, "Gagal mengambil detail order", http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(order)
}

func (o *OrderController) CreateOrder(w http.ResponseWriter, r *http.Request) {
    var order models.Orders

    err := json.NewDecoder(r.Body).Decode(&order)

    if err != nil {
        http.Error(w, "Invalid request", http.StatusBadRequest)
        return
    }

    err = o.Service.CreateOrder(&order)

    if err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)

    json.NewEncoder(w).Encode(order)
}

func (o *OrderController) CancelOrder(w http.ResponseWriter, r *http.Request) {
    id, err := strconv.ParseUint(r.PathValue("id"), 10, 32)

    if err != nil {
        http.Error(w, "ID order tidak valid", http.StatusBadRequest)
        return
    }

    err = o.Service.CancelOrder(uint(id))

    if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            http.Error(w, "Order tidak ditemukan", http.StatusNotFound)
            return
        }

        http.Error(w, err.Error(), http.StatusConflict)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)

    json.NewEncoder(w).Encode(map[string]string{
        "message": "Order berhasil dibatalkan",
    })
}