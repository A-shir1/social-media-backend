package service

import "github.com/A-shir1/social-media-backend/internal/store"

type PostService struct {
	store *store.PostStore
}

func NewPostService(store *store.PostStore) *PostService {
	return &PostService{
		store: store,
	}
}
