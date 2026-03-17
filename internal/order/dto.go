package order

import "github.com/google/uuid"

type CartItemDTO struct {
	VariantID uuid.UUID `json:"variantId" validate:"required"`
	Quantity  int       `json:"quantity" validate:"required,min=1"`
}


type CheckoutRequest struct {
	Items []CartItemDTO `json:"items" validate:"required,min=1,dive"`
}
