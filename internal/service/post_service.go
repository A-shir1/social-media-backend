package service

import (
	"github.com/A-shir1/social-media-backend/internal/models"
	"github.com/A-shir1/social-media-backend/internal/store"
)

type PostService struct {
	store *store.PostStore
}

func NewPostService(store *store.PostStore) *PostService {
	return &PostService{
		store: store,
	}
}

func (serv *PostService) FetchAllPosts() ([]models.Post, error) {
	return serv.store.GetAll()
}

func (serv *PostService) FetchPost(id string) (*models.Post, error) {
	return serv.store.GetByID(id)
}

func (serv *PostService) CreateNewPost(req models.CreatePostRequest) (models.Post, error) {
	post := models.Post{
		Title:   req.Title,
		Content: req.Content,
	}

	return serv.store.Create(post)
}

func (serv *PostService) UpdatePost(postId string, req models.UpdatePostRequest) (*models.Post, error) {
	post, err := serv.store.GetByID(postId)
	if err != nil {
		return nil, err
	}

	return serv.store.Update(post, req)
}

func (serv *PostService) DeletePost(postId string) error {
	_, err := serv.store.GetByID(postId)
	if err != nil {
		return err
	}

	return serv.store.Delete(postId)
}
