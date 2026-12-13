package main

import (
	"log"

	"github.com/A-shir1/social-media-backend/internal/api"
	"github.com/A-shir1/social-media-backend/internal/handlers"
	"github.com/A-shir1/social-media-backend/internal/service"
	"github.com/A-shir1/social-media-backend/internal/store"
)

func main() {
	UserStore := store.NewUserStore()

	UserService := service.NewUserService(UserStore)

	userHandler := handlers.NewUserHandler(UserService)

	server := api.NewAPIServer(":8080", userHandler)

	log.Printf("Listening at address: %s", server.ListenAddr)
	if err := server.Run(); err != nil {
		log.Fatalf("Unable to start the server: %v", err)
	}
}
