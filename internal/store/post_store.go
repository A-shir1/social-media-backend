package store

import (
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/A-shir1/social-media-backend/internal/models"
)

type PostStore struct {
	postIdNum int
	posts     []models.Post
}

func NewPostStore() *PostStore {
	return &PostStore{
		postIdNum: 347,
		posts: []models.Post{
			{
				ID:        "345",
				UserId:    "123",
				Title:     "First post",
				Content:   "This is the first post from Mohammad Ashir",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			{
				ID:        "346",
				UserId:    "124",
				Title:     "Watching this!",
				Content:   "This is the first post from Asjad Akhtar",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
		},
	}
}

func (store *PostStore) GetAll() ([]models.Post, error) {
	return store.posts, nil
}

func (store *PostStore) GetByID(id string) (*models.Post, error) {
	for i := 0; i < len(store.posts); i++ {
		if store.posts[i].ID == id {
			return &store.posts[i], nil
		}
	}

	return nil, fmt.Errorf("Post not found")
}

func (store *PostStore) GetByUserID(userId string) ([]models.Post, error) {
	var postsByUser []models.Post
	for _, post := range store.posts {
		if post.UserId == userId {
			postsByUser = append(postsByUser, post)
		}
	}

	return postsByUser, nil
}

func (store *PostStore) Create(post models.Post) (*models.Post, error) {
	post.ID = strconv.Itoa(store.postIdNum)
	store.postIdNum++
	post.CreatedAt = time.Now()
	post.UpdatedAt = time.Now()
	store.posts = append(store.posts, post)
	return &post, nil
}

func (store *PostStore) Update(post *models.Post, req models.UpdatePostRequest) (*models.Post, error) {
	if req.Title != nil {
		post.Title = *req.Title
	}

	if req.Content != nil {
		post.Content = *req.Content
	}

	return post, nil
}

func (store *PostStore) Delete(postId string) error {
	var deleteInd int
	for ind, post := range store.posts {
		if post.ID == postId {
			deleteInd = ind
			break
		}
	}

	store.posts = slices.Delete(store.posts, deleteInd, deleteInd+1)
	return nil
}
