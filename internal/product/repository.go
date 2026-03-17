package product

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository interface {
	CreateCategory(req *Category) error
	CreateProduct(req *Product) error
	FindAllProducts() ([]Product, error)
	FindProductByID(id uuid.UUID) (*Product, error)
	GetVariantByID(id uuid.UUID) (*ProductVariant, error)
	UpdateVariantStock(variantID uuid.UUID, currentVersion int, newStock int) error
}

type dbRepository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &dbRepository{db: db}
}

func (r *dbRepository) CreateCategory(req *Category) error {
	return r.db.Create(req).Error
}

func (r *dbRepository) CreateProduct(req *Product) error {
	return r.db.Create(req).Error
}

func (r *dbRepository) FindAllProducts() ([]Product, error) {
	var products []Product
	err := r.db.Preload("Variants").Preload("Category").Find(&products).Error
	return products, err
}

func (r *dbRepository) FindProductByID(id uuid.UUID) (*Product, error) {
	var product Product
	err := r.db.Preload("Variants").Preload("Category").First(&product, id).Error
	if err != nil {
		return nil, err
	}
	return &product, nil
}

func (r *dbRepository) GetVariantByID(id uuid.UUID) (*ProductVariant, error) {
	var variant ProductVariant
	err := r.db.First(&variant, id).Error
	if err != nil {
		return nil, err
	}
	return &variant, nil
}

// UpdateVariantStock uses optimistic locking pattern
func (r *dbRepository) UpdateVariantStock(variantID uuid.UUID, currentVersion int, newStock int) error {
	result := r.db.Model(&ProductVariant{}).
		Where("id = ? AND version = ?", variantID, currentVersion).
		Updates(map[string]interface{}{
			"stock":   newStock,
			"version": currentVersion + 1,
		})

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("optimistic lock failed or variant not found")
	}
	return nil
}

