package api

import (
	"encoding/json"
	"gateway-manager/internal/model"
	"gateway-manager/internal/store"
	"net/http"
	"strings"
	"sync"
)

type AdminHandler struct {
	store    store.Store
	sessions map[string]int64 // token -> userID
	mu       sync.RWMutex
}

func NewAdminHandler(s store.Store) *AdminHandler {
	return &AdminHandler{
		store:    s,
		sessions: make(map[string]int64),
	}
}

func (h *AdminHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// CORS Headers
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

	if r.Method == http.MethodOptions {
		return
	}

	// Public Routes
	if r.Method == http.MethodPost && r.URL.Path == "/login" {
		h.login(w, r)
		return
	}

	// Serve Web UI (Public)
	if strings.HasPrefix(r.URL.Path, "/dashboard/") {
		http.StripPrefix("/dashboard/", http.FileServer(http.Dir("web"))).ServeHTTP(w, r)
		return
	}

	// Simple routing
	if r.Method == http.MethodGet && r.URL.Path == "/" {
		// Redirect root to dashboard
		http.Redirect(w, r, "/dashboard/", http.StatusFound)
		return
	}

	// Protected Routes
	// Helper to wrap handler with auth
	protect := h.requireAuth

	if r.Method == http.MethodGet && r.URL.Path == "/stats" {
		protect(h.getStats)(w, r)
		return
	}

	if r.URL.Path == "/routes" {
		if r.Method == http.MethodGet {
			protect(h.listRoutes)(w, r)
			return
		}
		if r.Method == http.MethodPost {
			protect(h.addRoute)(w, r)
			return
		}
	}

	if strings.HasPrefix(r.URL.Path, "/routes/") {
		if r.Method == http.MethodPut {
			protect(h.updateRoute)(w, r)
			return
		}
		if r.Method == http.MethodDelete {
			protect(h.deleteRoute)(w, r)
			return
		}
	}

	// User Management Routes
	if r.URL.Path == "/users" {
		protect(h.handleUsers)(w, r)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/users/") {
		protect(h.handleUserDetail)(w, r)
		return
	}

	// Service Management Routes
	if r.URL.Path == "/services" {
		if r.Method == http.MethodGet {
			protect(h.listServices)(w, r)
			return
		}
		if r.Method == http.MethodPost {
			protect(h.createService)(w, r)
			return
		}
	}
	if strings.HasPrefix(r.URL.Path, "/services/") {
		if r.Method == http.MethodPut {
			protect(h.updateService)(w, r)
			return
		}
		if r.Method == http.MethodDelete {
			protect(h.deleteService)(w, r)
			return
		}
	}

	// API Management Routes
	if r.URL.Path == "/apis" {
		if r.Method == http.MethodGet {
			protect(h.listAPIs)(w, r)
			return
		}
		if r.Method == http.MethodPost {
			protect(h.addAPI)(w, r)
			return
		}
	}
	if strings.HasPrefix(r.URL.Path, "/apis/") {
		if r.Method == http.MethodPut {
			protect(h.updateAPI)(w, r)
			return
		}
		if r.Method == http.MethodDelete {
			protect(h.deleteAPI)(w, r)
			return
		}
	}

	// Deployment Management Routes
	if r.URL.Path == "/deployments" {
		if r.Method == http.MethodGet {
			protect(h.listDeployments)(w, r)
			return
		}
		if r.Method == http.MethodPost {
			protect(h.createDeployment)(w, r)
			return
		}
	}
	if strings.HasPrefix(r.URL.Path, "/deployments/") && strings.HasSuffix(r.URL.Path, "/rollback") {
		protect(h.rollbackDeployment)(w, r)
		return
	}

	// Settings Management Routes
	if r.URL.Path == "/settings" {
		if r.Method == http.MethodGet {
			protect(h.getSettings)(w, r)
			return
		}
		if r.Method == http.MethodPost {
			protect(h.updateSetting)(w, r)
			return
		}
	}

	http.NotFound(w, r)
}

func (h *AdminHandler) listRoutes(w http.ResponseWriter, r *http.Request) {
	routes, err := h.store.GetAll()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(routes)
}

func (h *AdminHandler) addRoute(w http.ResponseWriter, r *http.Request) {
	var route model.Route
	if err := json.NewDecoder(r.Body).Decode(&route); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if route.ID == "" || route.Path == "" || route.TargetURL == "" {
		http.Error(w, "Missing required fields (id, path, target_url)", http.StatusBadRequest)
		return
	}

	if err := h.store.Add(route); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(route)
}

func (h *AdminHandler) getStats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.store.GetStats()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

func (h *AdminHandler) deleteRoute(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/routes/")
	if id == "" {
		http.Error(w, "Missing route ID", http.StatusBadRequest)
		return
	}

	if err := h.store.Delete(id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *AdminHandler) updateRoute(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/routes/")
	if id == "" {
		http.Error(w, "Missing route ID", http.StatusBadRequest)
		return
	}
	var route model.Route
	if err := json.NewDecoder(r.Body).Decode(&route); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	if route.ID == "" {
		route.ID = id
	}
	if route.Path == "" || route.TargetURL == "" {
		http.Error(w, "Missing required fields (path, target_url)", http.StatusBadRequest)
		return
	}
	if err := h.store.Update(route); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(route)
}

func (h *AdminHandler) welcome(w http.ResponseWriter, r *http.Request) {
	message := map[string]string{
		"message":   "Welcome to Gateway Manager API",
		"endpoints": "/routes (GET, POST, DELETE)",
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(message)
}
