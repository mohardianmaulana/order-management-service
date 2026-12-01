package services

import (
	"errors"
	"order-management-service/models"
)

type ProductRepository interface {
	FindAllProducts() ([]models.Products, error)
	GetProductById(id uint) (*models.Products, error)
	CreateProduct(product *models.Products) error
	UpdateProduct(id uint, product *models.Products) error
}

type ProductService struct {
	Repository ProductRepository
}

func NewProductService(product ProductRepository) *ProductService {
    return &ProductService{
        Repository: product,
    }
}

func (p *ProductService) ListProducts() ([]models.Products, error) {
    return p.Repository.FindAllProducts()
}

func (p *ProductService) GetProductById(id uint) (*models.Products, error) {
    product, err := p.Repository.GetProductById(id)

    if err != nil {
        return nil, err
    }

    return product, nil
}

func (p *ProductService) CreateProduct(product *models.Products) error {
    if product.Nama == "" {
        return errors.New("Nama tidak boleh kosong")
    }

	if product.Harga <= 0 {
        return errors.New("Harga harus lebih dari 0")
    }

    if product.Jumlah < 0 {
        return errors.New("Jumlah tidak boleh negatif")
    }

    return p.Repository.CreateProduct(product)
}

func (p *ProductService) UpdateProduct(id uint, product *models.Products) error {
    if product.Nama == "" {
        return errors.New("Nama tidak boleh kosong")
    }

	if product.Harga <= 0 {
        return errors.New("Harga harus lebih dari 0")
    }

    if product.Jumlah < 0 {
        return errors.New("Jumlah tidak boleh negatif")
    }

    return p.Repository.UpdateProduct(id, product)
}