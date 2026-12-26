package main

import (
	"log"

	"github.com/A-shir1/social-media-backend/internal/api"
	"github.com/A-shir1/social-media-backend/internal/handlers"
	"github.com/A-shir1/social-media-backend/internal/service"
	"github.com/A-shir1/social-media-backend/internal/store"
)

func main() {
	userStore := store.NewUserStore()
	postStore := store.NewPostStore()

	userService := service.NewUserService(userStore)
	postService := service.NewPostService(userStore, postStore)

	userHandler := handlers.NewUserHandler(userService)
	postHandler := handlers.NewPostHandler(postService)

	server := api.NewAPIServer(":8080", userHandler, postHandler)

	log.Printf("Listening at address: %s", server.ListenAddr)
	if err := server.Run(); err != nil {
		log.Fatalf("Unable to start the server: %v", err)
	}
}
