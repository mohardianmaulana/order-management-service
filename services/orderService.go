package services

import (
	"errors"
	"order-management-service/models"
)

type OrderRepository interface {
	CreateOrder(order *models.Orders) error
	FindAllOrder() ([]models.Orders, error)
	FindOrderByID(id uint) (*models.Orders, error)
	CancelOrder(id uint) error
}

type OrderService struct {
	Repository OrderRepository
}

func NewOrderService(order OrderRepository) *OrderService {
	return &OrderService{
		Repository: order,
	}
}

func (o *OrderService) ListOrders() ([]models.Orders, error) {
    return o.Repository.FindAllOrder()
}

func (o *OrderService) GetOrderDetail(id uint) (*models.Orders, error) {
    return o.Repository.FindOrderByID(id)
}

func (o *OrderService) CreateOrder(order *models.Orders) error {
    if order == nil {
        return errors.New("data order tidak boleh kosong")
    }

    if order.User_id == 0 {
        return errors.New("user_id tidak boleh kosong")
    }

    if len(order.OrderDetails) == 0 {
        return errors.New("order detail tidak boleh kosong")
    }

    for _, detail := range order.OrderDetails {
        if detail.Product_id == 0 {
            return errors.New("product_id tidak boleh kosong")
        }

        if detail.Jumlah <= 0 {
            return errors.New("jumlah produk harus lebih dari 0")
        }
    }

    return o.Repository.CreateOrder(order)
}

func (o *OrderService) CancelOrder(id uint) error {
    return o.Repository.CancelOrder(id)
}