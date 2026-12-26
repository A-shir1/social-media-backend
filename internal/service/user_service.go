package service

import (
	"github.com/A-shir1/social-media-backend/internal/models"
	"github.com/A-shir1/social-media-backend/internal/store"
)

type UserService struct {
	store *store.UserStore
}

func NewUserService(s *store.UserStore) *UserService {
	return &UserService{
		store: s,
	}
}

func (serv *UserService) FetchAllUsers() ([]models.User, error) {
	return serv.store.GetAll()
}

func (serv *UserService) FetchUser(id string) (*models.User, error) {
	return serv.store.GetByID(id)
}

func (serv *UserService) CreateNewUser(req models.CreateUserRequest) (models.User, error) {
	newUser := models.User{
		Name:  req.Name,
		Email: req.Email,
	}

	return serv.store.Create(newUser)
}

func (serv *UserService) UpdateUser(req models.UpdateUserRequest, userId string) (*models.User, error) {
	user, err := serv.store.GetByID(userId)
	if err != nil {
		return nil, err
	}

	return serv.store.Update(user, req)
}

func (serv *UserService) DeleteUser(userId string) error {
	_, err := serv.store.GetByID(userId)
	if err != nil {
		return err
	}

	return serv.store.Delete(userId)
}
