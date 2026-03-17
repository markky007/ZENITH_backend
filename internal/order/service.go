package order

import (
	"errors"
	"fmt"
	"github.com/google/uuid"

	"github.com/yourname/backend/internal/product"
)

type Service interface {
	Checkout(userID uuid.UUID, req CheckoutRequest) (*Order, error)
	GetOrdersByUser(userID uuid.UUID) ([]Order, error)
	GetOrderByID(orderID uuid.UUID) (*Order, error)
}

type orderService struct {
	repo        Repository
	productRepo product.Repository
}

func NewService(repo Repository, productRepo product.Repository) Service {
	return &orderService{
		repo:        repo,
		productRepo: productRepo,
	}
}

func (s *orderService) Checkout(userID uuid.UUID, req CheckoutRequest) (*Order, error) {
	if len(req.Items) == 0 {
		return nil, errors.New("cart is empty")
	}

	totalAmount := 0.0
	items := make([]OrderItem, 0, len(req.Items))
	variantsToUpdate := make(map[uuid.UUID]int)

	// In a real system, you would lock the rows here, but we will use the atomic UPDATE in repository
	for _, cartItem := range req.Items {
		variant, err := s.productRepo.GetVariantByID(cartItem.VariantID)
		if err != nil {
			return nil, fmt.Errorf("variant %s not found", cartItem.VariantID)
		}

		if variant.Stock < cartItem.Quantity {
			return nil, fmt.Errorf("insufficient stock for variant %s", variant.SKU)
		}

		totalAmount += variant.Price * float64(cartItem.Quantity)

		items = append(items, OrderItem{
			ID:               uuid.New(),
			ProductVariantID: variant.ID,
			Quantity:         cartItem.Quantity,
			UnitPrice:        variant.Price,
		})

		variantsToUpdate[variant.ID] += cartItem.Quantity
	}

	// Process mock payment
	paymentIntentID := s.mockPaymentProcessor(totalAmount)

	order := &Order{
		ID:            uuid.New(),
		UserID:        userID,
		TotalAmount:   totalAmount,
		Status:        StatusPaid,
		PaymentIntent: paymentIntentID,
	}

	err := s.repo.CreateOrderWithTransaction(order, items, variantsToUpdate)
	if err != nil {
		// Mock refund payment if transaction fails
		return nil, errors.New("checkout failed due to stock change or db error: " + err.Error())
	}

	return order, nil
}

func (s *orderService) GetOrdersByUser(userID uuid.UUID) ([]Order, error) {
	return s.repo.FindOrdersByUserID(userID)
}

func (s *orderService) GetOrderByID(orderID uuid.UUID) (*Order, error) {
	return s.repo.FindOrderByID(orderID)
}


// mockPaymentProcessor simulates chatting with Stripe/PayPal
func (s *orderService) mockPaymentProcessor(amount float64) string {
	// Let's pretend it takes 500ms and returns a UUID
	return "pi_" + uuid.New().String()
}
