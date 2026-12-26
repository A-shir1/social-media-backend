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
	s.Router.HandleFunc("PATCH /users/{id}", userHandler.HandleUpdateUser)
	s.Router.HandleFunc("DELETE /users/{id}", userHandler.HandleDeleteUser)

	// POST ROUTES
	s.Router.HandleFunc("GET /posts", postHandler.HandleGetAllPosts)
	s.Router.HandleFunc("POST /posts", postHandler.HandleCreatePost)
	s.Router.HandleFunc("GET /posts/{id}", postHandler.HandleGetPost)
	s.Router.HandleFunc("PATCH /posts/{id}", postHandler.HandleUpdatePost)
	s.Router.HandleFunc("DELETE /posts/{id}", postHandler.HandleDeletePost)

	// NESTED ROUTE
	s.Router.HandleFunc("GET /users/{id}/posts", postHandler.HandleGetPostByUser)
}
