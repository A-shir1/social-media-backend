package store

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/A-shir1/social-media-backend/internal/models"
)

type UserStore struct {
	users     []models.User
	userIDNum int
}

func NewUserStore() *UserStore {
	return &UserStore{
		users: []models.User{
			{Name: "Mohammad Ashir", Email: "ashir@email.com", ID: "123"},
			{Name: "Asjad Akhtar", Email: "asjad@email.com", ID: "124"},
		},
		userIDNum: 125,
	}
}

func (store *UserStore) GetAll() ([]models.User, error) {
	return store.users, nil
}

func (store *UserStore) GetByID(id string) (*models.User, error) {
	for i := range store.users {
		if store.users[i].ID == id {
			return &store.users[i], nil
		}
	}

	return nil, fmt.Errorf("User not found")
}

func (store *UserStore) Create(user models.User) (models.User, error) {
	user.ID = strconv.Itoa(store.userIDNum)
	store.userIDNum++
	store.users = append(store.users, user)
	return user, nil
}

func (store *UserStore) Update(user *models.User, req models.UpdateUserRequest) (*models.User, error) {
	if req.Name != nil {
		user.Name = *req.Name
	}

	if req.Email != nil {
		user.Email = *req.Email
	}

	return user, nil
}

func (store *UserStore) Delete(id string) error {
	deleteInd := -1
	for ind, user := range store.users {
		if user.ID == id {
			deleteInd = ind
			break
		}
	}

	if deleteInd == -1 {
		return fmt.Errorf("User does not exist")
	}

	store.users = slices.Delete(store.users, deleteInd, deleteInd+1)
	return nil
}
