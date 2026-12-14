package handlers

import "github.com/A-shir1/social-media-backend/internal/service"

type PostHandler struct {
	service *service.PostService
}

func NewPostHandler(serv *service.PostService) *PostHandler {
	return &PostHandler{
		service: serv,
	}
}
