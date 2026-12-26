package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/A-shir1/social-media-backend/internal/models"
	"github.com/A-shir1/social-media-backend/internal/service"
)

type PostHandler struct {
	service *service.PostService
}

func NewPostHandler(serv *service.PostService) *PostHandler {
	return &PostHandler{
		service: serv,
	}
}

func (h *PostHandler) HandleGetAllPosts(w http.ResponseWriter, r *http.Request) {
	posts, err := h.service.FetchAllPosts()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(posts); err != nil {
		http.Error(w, "Failed to Encode Posts", http.StatusInternalServerError)
		return
	}
}

func (h *PostHandler) HandleGetPost(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	post, err := h.service.FetchPost(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(post); err != nil {
		http.Error(w, "Failed to Encode Posts", http.StatusInternalServerError)
		return
	}
}

func (h *PostHandler) HandleGetPostByUser(w http.ResponseWriter, r *http.Request) {
	userId := r.PathValue("id")
	posts, err := h.service.FetchPostByUser(userId)
	if err != nil {
		http.Error(w, fmt.Sprintf("Unable to fetch posts by user %s: %v", userId, err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(posts); err != nil {
		http.Error(w, fmt.Sprintf("Unable to Encode response post: %v", err), http.StatusInternalServerError)
		return
	}
}

func (h *PostHandler) HandleCreatePost(w http.ResponseWriter, r *http.Request) {
	var req models.CreatePostRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Unable to decode request body: %v", err.Error()), http.StatusInternalServerError)
		return
	}

	post, err := h.service.CreateNewPost(req)
	if err != nil {
		http.Error(w, fmt.Sprintf("Unable to create post: %v", err.Error()), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(post)
}

func (h *PostHandler) HandleUpdatePost(w http.ResponseWriter, r *http.Request) {
	postId := r.PathValue("id")
	var req models.UpdatePostRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Unable to decode the update request body", http.StatusInternalServerError)
		return
	}

	updatedPost, err := h.service.UpdatePost(postId, req)
	if err != nil {
		http.Error(w, fmt.Sprintf("Unable to update post %s: %v", postId, err.Error()), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(updatedPost)
}

func (h *PostHandler) HandleDeletePost(w http.ResponseWriter, r *http.Request) {
	postId := r.PathValue("id")
	if err := h.service.DeletePost(postId); err != nil {
		http.Error(w, fmt.Sprintf("Unable to delete post %s: %v", postId, err.Error()), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "deleted",
		"user_id": postId,
	})
}
