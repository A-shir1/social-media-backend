package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/A-shir1/social-media-backend/internal/models"
	"github.com/A-shir1/social-media-backend/internal/service"
)

type UserHandler struct {
	service *service.UserService
}

func NewUserHandler(serv *service.UserService) *UserHandler {
	return &UserHandler{
		service: serv,
	}
}

func (h *UserHandler) HandleGetAllUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.service.FetchAllUsers()
	if err != nil {
		http.Error(w, "Failed to Fetch Users", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(users); err != nil {
		http.Error(w, "Failed to encode users", http.StatusInternalServerError)
		return
	}
}

func (h *UserHandler) HandleGetUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	user, err := h.service.FetchUser(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(user); err != nil {
		http.Error(w, "Failed to encode user", http.StatusInternalServerError)
	}
}

func (h *UserHandler) HandleCreateUser(w http.ResponseWriter, r *http.Request) {
	var req models.CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Failed to Decode request body", http.StatusInternalServerError)
		return
	}
	defer r.Body.Close()

	newUser, err := h.service.CreateNewUser(req)
	if err != nil {
		http.Error(w, fmt.Sprintf("Unable to create new user: %v", err.Error()), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newUser)
}

func (h *UserHandler) HandlePatchUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req models.UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Failed to Decode the request body", http.StatusInternalServerError)
		return
	}

	updateUser, err := h.service.UpdateUser(req, id)
	if err != nil {
		http.Error(w, fmt.Sprintf("Unable to update user: %v", err.Error()), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(updateUser)
}

func (h *UserHandler) HandleDeleteUser(w http.ResponseWriter, r *http.Request) {
	targetId := r.PathValue("id")
	if err := h.service.DeleteUser(targetId); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "deleted",
		"user_id": targetId,
	})
}
