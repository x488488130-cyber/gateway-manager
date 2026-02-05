package api

import (
	"encoding/json"
	"gateway-manager/internal/model"
	"net/http"
	"strings"
	"time"
)

func (h *AdminHandler) listAPIs(w http.ResponseWriter, r *http.Request) {
	apis, err := h.store.ListAPIs()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(apis)
}

func (h *AdminHandler) addAPI(w http.ResponseWriter, r *http.Request) {
	var api model.API
	if err := json.NewDecoder(r.Body).Decode(&api); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	if api.ID == "" {
		api.ID = time.Now().Format("20060102150405")
	}
	if api.CreatedAt.IsZero() {
		api.CreatedAt = time.Now()
	}
	if err := h.store.CreateAPI(api); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(api)
}

func (h *AdminHandler) updateAPI(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/apis/")
	var api model.API
	if err := json.NewDecoder(r.Body).Decode(&api); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	api.ID = id
	if err := h.store.UpdateAPI(api); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (h *AdminHandler) deleteAPI(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/apis/")
	if err := h.store.DeleteAPI(id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}
