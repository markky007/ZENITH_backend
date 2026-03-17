package order

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository interface {
	CreateOrderWithTransaction(order *Order, items []OrderItem, variantsToUpdate map[uuid.UUID]int) error
	FindOrderByID(id uuid.UUID) (*Order, error)
	FindOrdersByUserID(userID uuid.UUID) ([]Order, error)
}

type dbRepository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &dbRepository{db: db}
}

func (r *dbRepository) CreateOrderWithTransaction(order *Order, items []OrderItem, variantsToUpdate map[uuid.UUID]int) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// Update variant stocks
		for variantID, deductAmount := range variantsToUpdate {
			res := tx.Exec("UPDATE product_variants SET stock = stock - ?, version = version + 1 WHERE id = ? AND stock >= ?", deductAmount, variantID, deductAmount)
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected == 0 {
				return gorm.ErrRecordNotFound
			}
		}

		// Create the order
		if err := tx.Create(order).Error; err != nil {
			return err
		}

		// Assign OrderID to items and create them
		for i := range items {
			items[i].OrderID = order.ID
		}
		if err := tx.Create(&items).Error; err != nil {
			return err
		}

		return nil
	})
}

func (r *dbRepository) FindOrderByID(id uuid.UUID) (*Order, error) {
	var order Order
	err := r.db.Preload("Items").Preload("Items.ProductVariant").First(&order, id).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

func (r *dbRepository) FindOrdersByUserID(userID uuid.UUID) ([]Order, error) {
	var orders []Order
	err := r.db.Preload("Items").Where("user_id = ?", userID).Find(&orders).Error
	return orders, err
}

