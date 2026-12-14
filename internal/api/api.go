package api

import (
	"net/http"

	"github.com/A-shir1/social-media-backend/internal/handlers"
)

type APIServer struct {
	ListenAddr string
	Router     *http.ServeMux
}

func NewAPIServer(listenAddr string, userHanlder *handlers.UserHandler, postHandler *handlers.PostHandler) *APIServer {
	server := &APIServer{
		ListenAddr: listenAddr,
		Router:     http.NewServeMux(),
	}

	server.RegisterRoutes(userHanlder, postHandler)

	return server
}

func (s *APIServer) Run() error {
	return http.ListenAndServe(s.ListenAddr, s.Router)
}

func (s *APIServer) RegisterRoutes(userHandler *handlers.UserHandler, postHandler *handlers.PostHandler) {
	// USER ROUTES
	s.Router.HandleFunc("GET /users", userHandler.HandleGetAllUsers)
	s.Router.HandleFunc("POST /users", userHandler.HandleCreateUser)
	s.Router.HandleFunc("GET /users/{id}", userHandler.HandleGetUser)
	s.Router.HandleFunc("PATCH /users/{id}", userHandler.HandlePatchUser)
	s.Router.HandleFunc("DELETE /users/{id}", userHandler.HandleDeleteUser)
}
