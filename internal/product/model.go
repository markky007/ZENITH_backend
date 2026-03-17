package product

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type Category struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   gorm.DeletedAt `gorm:"index"`
	Name        string         `gorm:"unique;not null"`
	Description string
	Products    []Product
}

type Product struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeletedAt     gorm.DeletedAt `gorm:"index"`
	CategoryID    uuid.UUID      `gorm:"type:uuid"`
	Category      Category
	Title         string         `gorm:"not null"`
	Description   string
	MediaMetadata datatypes.JSON // Stores high-res media metadata URLs, dimensions, etc.
	Variants      []ProductVariant
}

type ProductVariant struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
	ProductID uuid.UUID      `gorm:"type:uuid"`
	SKU       string         `gorm:"unique;not null"`
	Color     string
	Size      string
	Material  string
	Price     float64 `gorm:"not null"`
	Stock     int     `gorm:"not null;default:0"`
	Version   int     `gorm:"not null;default:1"` // For optimistic locking
}

