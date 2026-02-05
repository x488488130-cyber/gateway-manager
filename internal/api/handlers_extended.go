package api

import (
	"encoding/json"
	"gateway-manager/internal/model"
	"net/http"
	"strings"
	"time"
)

// Service Handlers
func (h *AdminHandler) listServices(w http.ResponseWriter, r *http.Request) {
	services, err := h.store.ListServices()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(services)
}

func (h *AdminHandler) createService(w http.ResponseWriter, r *http.Request) {
	var svc model.Service
	if err := json.NewDecoder(r.Body).Decode(&svc); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	if svc.ID == "" {
		svc.ID = time.Now().Format("20060102150405")
	}
	if svc.CreatedAt.IsZero() {
		svc.CreatedAt = time.Now()
	}
	if err := h.store.CreateService(svc); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(svc)
}

func (h *AdminHandler) updateService(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/services/")
	var svc model.Service
	if err := json.NewDecoder(r.Body).Decode(&svc); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	svc.ID = id
	if err := h.store.UpdateService(svc); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (h *AdminHandler) deleteService(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/services/")
	if err := h.store.DeleteService(id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// Deployment Handlers
func (h *AdminHandler) listDeployments(w http.ResponseWriter, r *http.Request) {
	list, err := h.store.ListDeployments()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(list)
}

func (h *AdminHandler) createDeployment(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Description string `json:"description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	if err := h.store.CreateDeployment(req.Description); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func (h *AdminHandler) rollbackDeployment(w http.ResponseWriter, r *http.Request) {
	// Path: /deployments/{id}/rollback
	parts := strings.Split(r.URL.Path, "/")
	// "", "deployments", "{id}", "rollback"
	id := parts[2]
	if err := h.store.Rollback(id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// Settings Handlers
func (h *AdminHandler) getSettings(w http.ResponseWriter, r *http.Request) {
	settings, err := h.store.GetSettings()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(settings)
}

func (h *AdminHandler) updateSetting(w http.ResponseWriter, r *http.Request) {
	var req model.Setting
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	if err := h.store.UpdateSetting(req.Key, req.Value); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}
