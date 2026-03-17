package auth

import (
	"encoding/json"
	"net/http"

	"github.com/go-playground/validator/v10"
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

func (h *handler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		common.SendError(w, "Method not allowed", r.URL.Path, http.StatusMethodNotAllowed)
		return
	}

	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		common.SendError(w, "Invalid request payload", r.URL.Path, http.StatusBadRequest)
		return
	}

	if err := validate.Struct(req); err != nil {
		common.SendError(w, err.Error(), r.URL.Path, http.StatusBadRequest)
		return
	}

	user, err := h.service.Register(req.Email, req.Password, req.Name)
	if err != nil {
		common.SendError(w, err.Error(), r.URL.Path, http.StatusBadRequest)
		return
	}

	// Mask password before returning
	user.Password = ""

	common.SendSuccess(w, "User registered successfully", user, http.StatusCreated)
}

func (h *handler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		common.SendError(w, "Method not allowed", r.URL.Path, http.StatusMethodNotAllowed)
		return
	}

	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		common.SendError(w, "Invalid request payload", r.URL.Path, http.StatusBadRequest)
		return
	}

	if err := validate.Struct(req); err != nil {
		common.SendError(w, err.Error(), r.URL.Path, http.StatusBadRequest)
		return
	}

	token, err := h.service.Login(req.Email, req.Password)
	if err != nil {
		common.SendError(w, err.Error(), r.URL.Path, http.StatusUnauthorized)
		return
	}

	common.SendSuccess(w, "Login successful", AuthResponse{Token: token}, http.StatusOK)
}
