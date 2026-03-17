package order

import (
	"time"

	"github.com/google/uuid"
	"github.com/yourname/backend/internal/product"
	"gorm.io/gorm"
)

type OrderStatus string

const (
	StatusPending   OrderStatus = "PENDING"
	StatusPaid      OrderStatus = "PAID"
	StatusShipped   OrderStatus = "SHIPPED"
	StatusCancelled OrderStatus = "CANCELLED"
)

type Order struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeletedAt     gorm.DeletedAt `gorm:"index"`
	UserID        uuid.UUID      `gorm:"type:uuid"`
	TotalAmount   float64        `gorm:"not null"`
	Status        OrderStatus    `gorm:"not null;default:'PENDING'"`
	PaymentIntent string         // Mock payment intent ID
	Items         []OrderItem
}

type OrderItem struct {
	ID               uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	CreatedAt        time.Time
	UpdatedAt        time.Time
	DeletedAt        gorm.DeletedAt `gorm:"index"`
	OrderID          uuid.UUID      `gorm:"type:uuid"`
	ProductVariantID uuid.UUID      `gorm:"type:uuid"`
	ProductVariant   product.ProductVariant
	Quantity         int     `gorm:"not null"`
	UnitPrice        float64 `gorm:"not null"` // Price at the time of purchase
}

