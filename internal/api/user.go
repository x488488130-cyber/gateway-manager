package api

import (
	"encoding/json"
	"gateway-manager/internal/model"
	"net/http"
	"strconv"
	"strings"
)

func (h *AdminHandler) handleUsers(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		h.listUsers(w, r)
		return
	}
	if r.Method == http.MethodPost {
		h.createUser(w, r)
		return
	}
	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}

func (h *AdminHandler) handleUserDetail(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodDelete {
		h.deleteUser(w, r)
		return
	}
	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}

func (h *AdminHandler) listUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.store.ListUsers()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

func (h *AdminHandler) createUser(w http.ResponseWriter, r *http.Request) {
	var req model.CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Username == "" || req.Password == "" {
		http.Error(w, "Username and password required", http.StatusBadRequest)
		return
	}

	if req.Role == "" {
		req.Role = "viewer"
	}

	user := model.User{
		Username: req.Username,
		Password: hashPassword(req.Password),
		Role:     req.Role,
	}

	if err := h.store.CreateUser(user); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Fetch created user to get ID and CreatedAt (and ensure Password is not returned via json:"-")
	createdUser, err := h.store.GetUserByUsername(user.Username)
	if err == nil {
		user = createdUser
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)
}

func (h *AdminHandler) deleteUser(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/users/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	if err := h.store.DeleteUser(id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
