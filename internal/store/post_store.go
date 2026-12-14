package store

import (
	"time"

	"github.com/A-shir1/social-media-backend/internal/models"
)

type PostStore struct {
	posts []models.Post
}

func NewPostStore() *PostStore {
	return &PostStore{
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
