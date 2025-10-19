package routes

import (
	"net/http"

	"github.com/ereibor/go-api/internals/handlers"
)

func SetupRoutes(mux *http.ServeMux, handler *handlers.Handler){
	SetupHealthRoute(mux, handler)
}