package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/ereibor/go-api/internals/handlers"
	"github.com/ereibor/go-api/internals/routes"
	"github.com/ereibor/go-api/serverconfig"
)

func main() { 
	// Load config
	config, err := serverconfig.LoadConfig()
	if err!= nil {
		log.Fatalf("failed to load config %v", err )
	}

	// Create New Handler

	handler := handlers.NewHandler()

	// Set up HTTP Server
	mux := http.NewServeMux()

	// Setup Routes
	routes.SetupRoutes(mux, handler)

	// Server instance 
	serverAddr := fmt.Sprintf(":%s", config.ServerPort)
	server := &http.Server{
		Addr:    serverAddr,
		Handler: mux,
	}


	fmt.Printf("🚀Server is running on PORT %s\n", serverAddr)


	if err:= server.ListenAndServe(); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}