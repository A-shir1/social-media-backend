package service

import (
	"github.com/A-shir1/social-media-backend/internal/models"
	"github.com/A-shir1/social-media-backend/internal/store"
)

type PostService struct {
	postStore *store.PostStore
	userStore *store.UserStore
}

func NewPostService(userStore *store.UserStore, postStore *store.PostStore) *PostService {
	return &PostService{
		postStore: postStore,
		userStore: userStore,
	}
}

func (serv *PostService) FetchAllPosts() ([]models.Post, error) {
	return serv.postStore.GetAll()
}

func (serv *PostService) FetchPost(id string) (*models.Post, error) {
	return serv.postStore.GetByID(id)
}

func (serv *PostService) FetchPostByUser(userId string) ([]models.Post, error) {
	_, err := serv.userStore.GetByID(userId)
	if err != nil {
		return nil, err
	}

	return serv.postStore.GetByUserID(userId)
}

func (serv *PostService) CreateNewPost(req models.CreatePostRequest) (*models.Post, error) {
	post := models.Post{
		UserId:  req.UserId,
		Title:   req.Title,
		Content: req.Content,
	}

	return serv.postStore.Create(post)
}

func (serv *PostService) UpdatePost(postId string, req models.UpdatePostRequest) (*models.Post, error) {
	post, err := serv.postStore.GetByID(postId)
	if err != nil {
		return nil, err
	}

	return serv.postStore.Update(post, req)
}

func (serv *PostService) DeletePost(postId string) error {
	_, err := serv.postStore.GetByID(postId)
	if err != nil {
		return err
	}

	return serv.postStore.Delete(postId)
}
