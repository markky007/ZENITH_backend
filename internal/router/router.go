package router

import (
	"net/http"

	"github.com/yourname/backend/internal/auth"
	"github.com/yourname/backend/internal/cert"
	"github.com/yourname/backend/internal/common"
	"github.com/yourname/backend/internal/database"
	"github.com/yourname/backend/internal/handler"
	"github.com/yourname/backend/internal/media"
	"github.com/yourname/backend/internal/middleware"
	"github.com/yourname/backend/internal/order"
	"github.com/yourname/backend/internal/product"
)

func NewRouter() http.Handler {
	mux := http.NewServeMux()

	// Auth module
	authRepo := auth.NewRepository(database.DB)
	authService := auth.NewService(authRepo)
	authHandler := auth.NewHandler(authService)

	// Product module
	productRepo := product.NewRepository(database.DB)
	productService := product.NewService(productRepo)
	productHandler := product.NewHandler(productService)

	// Order module
	orderRepo := order.NewRepository(database.DB)
	orderService := order.NewService(orderRepo, productRepo)
	orderHandler := order.NewHandler(orderService)

	// Setup audit logger
	auditLogger := middleware.AuditLog(database.DB)

	// Register routes
	mux.HandleFunc("/api/hello", handler.HelloHandler)

	// Auth routes
	mux.HandleFunc("/api/auth/register", auditLogger(authHandler.Register))
	mux.HandleFunc("/api/auth/login", auditLogger(authHandler.Login))

	// Order routes
	mux.HandleFunc("/api/orders", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			middleware.Auth(auditLogger(orderHandler.Checkout))(w, r)
		} else if r.Method == http.MethodGet {
			middleware.Auth(orderHandler.GetMyOrders)(w, r)
		} else {
			common.SendError(w, "Method not allowed", r.URL.Path, http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc("/api/orders/", middleware.Auth(orderHandler.GetOrderByID))

	// Product routes
	// Note: In real app, CreateCategory & CreateProduct would be protected by RequireRole("ADMIN", "MANAGER")
	mux.HandleFunc("/api/categories", middleware.RequireRole("ADMIN", "MANAGER")(auditLogger(productHandler.CreateCategory)))
	mux.HandleFunc("/api/products", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			middleware.RequireRole("ADMIN", "MANAGER", "STAFF")(auditLogger(productHandler.CreateProduct))(w, r)
		} else if r.Method == http.MethodGet {
			productHandler.GetProducts(w, r)
		} else {
			common.SendError(w, "Method not allowed", r.URL.Path, http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc("/api/products/", productHandler.GetProductByID)

	// Advanced features routes
	mux.HandleFunc("/api/media/presigned-url", middleware.RequireRole("ADMIN", "MANAGER", "STAFF")(auditLogger(media.GeneratePresignedURL)))
	mux.HandleFunc("/api/certificates/", cert.GenerateDigitalCertificate)

	// Apply global middleware (CORS)
	return middleware.CORS(mux)
}
