package product

import "github.com/google/uuid"

type CreateCategoryRequest struct {
	Name        string `json:"name" validate:"required"`
	Description string `json:"description"`
}

type VariantDTO struct {
	SKU      string  `json:"sku" validate:"required"`
	Color    string  `json:"color"`
	Size     string  `json:"size"`
	Material string  `json:"material"`
	Price    float64 `json:"price" validate:"required,gt=0"`
	Stock    int     `json:"stock" validate:"gte=0"`
}

type CreateProductRequest struct {
	CategoryID    uuid.UUID              `json:"categoryId" validate:"required"`
	Title         string                 `json:"title" validate:"required"`
	Description   string                 `json:"description"`
	MediaMetadata map[string]interface{} `json:"mediaMetadata"` // raw JSON
	Variants      []VariantDTO           `json:"variants" validate:"dive"`
}
