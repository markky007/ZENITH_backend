package router

import (
	"net/http"

	"github.com/yourname/backend/internal/handler"
	"github.com/yourname/backend/internal/middleware"
)

func NewRouter() http.Handler {
	mux := http.NewServeMux()

	// Register routes
	mux.HandleFunc("/api/hello", handler.HelloHandler)

	// Apply middleware
	return middleware.CORS(mux)
}
