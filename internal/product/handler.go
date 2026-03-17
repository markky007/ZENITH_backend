package product

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/yourname/backend/internal/common"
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

func (h *handler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		common.SendError(w, "Method not allowed", r.URL.Path, http.StatusMethodNotAllowed)
		return
	}

	var req CreateCategoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		common.SendError(w, "Invalid request payload", r.URL.Path, http.StatusBadRequest)
		return
	}

	if err := validate.Struct(req); err != nil {
		common.SendError(w, err.Error(), r.URL.Path, http.StatusBadRequest)
		return
	}

	cat, err := h.service.CreateCategory(req)
	if err != nil {
		common.SendError(w, err.Error(), r.URL.Path, http.StatusInternalServerError)
		return
	}

	common.SendSuccess(w, "Category created successfully", cat, http.StatusCreated)
}

func (h *handler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		common.SendError(w, "Method not allowed", r.URL.Path, http.StatusMethodNotAllowed)
		return
	}

	var req CreateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		common.SendError(w, "Invalid request payload", r.URL.Path, http.StatusBadRequest)
		return
	}

	if err := validate.Struct(req); err != nil {
		common.SendError(w, err.Error(), r.URL.Path, http.StatusBadRequest)
		return
	}

	prod, err := h.service.CreateProduct(req)
	if err != nil {
		common.SendError(w, err.Error(), r.URL.Path, http.StatusInternalServerError)
		return
	}

	common.SendSuccess(w, "Product created successfully", prod, http.StatusCreated)
}

func (h *handler) GetProducts(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		common.SendError(w, "Method not allowed", r.URL.Path, http.StatusMethodNotAllowed)
		return
	}

	products, err := h.service.GetAllProducts()
	if err != nil {
		common.SendError(w, err.Error(), r.URL.Path, http.StatusInternalServerError)
		return
	}

	common.SendSuccess(w, "Products retrieved successfully", products, http.StatusOK)
}

func (h *handler) GetProductByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		common.SendError(w, "Method not allowed", r.URL.Path, http.StatusMethodNotAllowed)
		return
	}

	// Assuming path is /api/products/{id}
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 4 {
		common.SendError(w, "Invalid product ID", r.URL.Path, http.StatusBadRequest)
		return
	}

	idStr := parts[3]
	id, err := uuid.Parse(idStr)
	if err != nil {
		common.SendError(w, "Invalid product ID format", r.URL.Path, http.StatusBadRequest)
		return
	}

	product, err := h.service.GetProductByID(id)
	if err != nil {
		common.SendError(w, "Product not found", r.URL.Path, http.StatusNotFound)
		return
	}

	common.SendSuccess(w, "Product retrieved successfully", product, http.StatusOK)
}
