package repositories

import (
	"order-management-service/models"

	"gorm.io/gorm"
)

type productRepository struct {
	DB *gorm.DB
}

func NewProductRepository(db *gorm.DB) *productRepository {
	return &productRepository{
		DB: db,
	}
}

func (p *productRepository) FindAllProducts() ([]models.Products, error) {
	var products []models.Products

    err := p.DB.Find(&products).Error

    return products, err
}

func (p *productRepository) GetProductById(id uint) (*models.Products, error) {
    var product models.Products

    err := p.DB.First(&product, id).Error

    if err != nil {
        return nil, err
    }

    return &product, nil
}

func (p *productRepository) CreateProduct(product *models.Products) error {
    return p.DB.Create(product).Error
}

func (p *productRepository) UpdateProduct(id uint, product *models.Products) error {
    return p.DB.Model(&models.Products{}).
        Where("id = ?", id).
        Updates(product).Error
}