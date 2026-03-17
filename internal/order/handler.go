package order

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/yourname/backend/internal/common"
	"github.com/yourname/backend/internal/middleware"
)


var validate *validator.Validate

func init() {
	validate = validator.New()
}

type handler struct {
	service Service
}

func NewHandler(service Service) *handler {
	return &handler{service: service}
}

func (h *handler) Checkout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		common.SendError(w, "Method not allowed", r.URL.Path, http.StatusMethodNotAllowed)
		return
	}

	claims := r.Context().Value(middleware.UserContextKey).(*middleware.Claims)
	if claims == nil {
		common.SendError(w, "Unauthorized", r.URL.Path, http.StatusUnauthorized)
		return
	}

	var req CheckoutRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		common.SendError(w, "Invalid request payload", r.URL.Path, http.StatusBadRequest)
		return
	}

	if err := validate.Struct(req); err != nil {
		common.SendError(w, err.Error(), r.URL.Path, http.StatusBadRequest)
		return
	}

	order, err := h.service.Checkout(claims.Sub, req)
	if err != nil {
		common.SendError(w, err.Error(), r.URL.Path, http.StatusBadRequest)
		return
	}

	common.SendSuccess(w, "Checkout successful", order, http.StatusCreated)
}

func (h *handler) GetMyOrders(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		common.SendError(w, "Method not allowed", r.URL.Path, http.StatusMethodNotAllowed)
		return
	}

	claims := r.Context().Value(middleware.UserContextKey).(*middleware.Claims)
	if claims == nil {
		common.SendError(w, "Unauthorized", r.URL.Path, http.StatusUnauthorized)
		return
	}

	orders, err := h.service.GetOrdersByUser(claims.Sub)
	if err != nil {
		common.SendError(w, "Failed to retrieve orders", r.URL.Path, http.StatusInternalServerError)
		return
	}

	common.SendSuccess(w, "Orders retrieved successfully", orders, http.StatusOK)
}

func (h *handler) GetOrderByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		common.SendError(w, "Method not allowed", r.URL.Path, http.StatusMethodNotAllowed)
		return
	}

	claims := r.Context().Value(middleware.UserContextKey).(*middleware.Claims)
	if claims == nil {
		common.SendError(w, "Unauthorized", r.URL.Path, http.StatusUnauthorized)
		return
	}

	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 4 {
		common.SendError(w, "Invalid order ID", r.URL.Path, http.StatusBadRequest)
		return
	}

	idStr := parts[3]
	id, err := uuid.Parse(idStr)
	if err != nil {
		common.SendError(w, "Invalid order ID format", r.URL.Path, http.StatusBadRequest)
		return
	}

	order, err := h.service.GetOrderByID(id)
	if err != nil {
		common.SendError(w, "Order not found", r.URL.Path, http.StatusNotFound)
		return
	}

	// Ensure the user calling this is the owner of the order, or an admin
	isAdmin := false
	for _, role := range claims.Roles {
		if role == "ADMIN" || role == "MANAGER" {
			isAdmin = true
			break
		}
	}

	if !isAdmin && order.UserID != claims.Sub {
		common.SendError(w, "Forbidden: you do not own this order", r.URL.Path, http.StatusForbidden)
		return
	}

	common.SendSuccess(w, "Order retrieved successfully", order, http.StatusOK)
}

