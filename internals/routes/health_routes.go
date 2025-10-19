package routes

import (
	"net/http"

	"github.com/ereibor/go-api/internals/handlers"
)

func SetupHealthRoute(mux *http.ServeMux, handler *handlers.Handler) {
      mux.HandleFunc("/health", handler.HealthHandler())
}