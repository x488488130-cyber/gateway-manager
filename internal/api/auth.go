package api

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"gateway-manager/internal/model"
	"net/http"
	"strings"
)

func (h *AdminHandler) login(w http.ResponseWriter, r *http.Request) {
	var req model.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	user, err := h.store.GetUserByUsername(req.Username)
	if err != nil {
		http.Error(w, "Invalid username or password", http.StatusUnauthorized)
		return
	}

	// Simple password check (In production use bcrypt)
	// Here we assume password stored is sha256 hex string
	// If user created manually without hash, we might need to handle that,
	// but let's enforce hash.
	// For demo purpose, if password matches directly OR matches hash.

	// Check if password matches (assuming cleartext input vs hashed storage)
	hashedInput := hashPassword(req.Password)
	if user.Password != hashedInput {
		// Fallback for initial admin if not hashed (optional)
		if user.Password != req.Password {
			http.Error(w, "Invalid username or password", http.StatusUnauthorized)
			return
		}
	}

	// Generate Token
	token := generateToken()

	h.mu.Lock()
	h.sessions[token] = user.ID
	h.mu.Unlock()

	json.NewEncoder(w).Encode(model.LoginResponse{
		Token: token,
		User:  user,
	})
}

func (h *AdminHandler) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			http.Error(w, "Invalid token format", http.StatusUnauthorized)
			return
		}

		token := parts[1]

		h.mu.RLock()
		userID, ok := h.sessions[token]
		h.mu.RUnlock()

		if !ok {
			http.Error(w, "Invalid or expired token", http.StatusUnauthorized)
			return
		}

		// Optional: Add user to context
		// ctx := context.WithValue(r.Context(), "userID", userID)
		// next(w, r.WithContext(ctx))

		// Just call next for now
		_ = userID
		next(w, r)
	}
}

func hashPassword(password string) string {
	sum := sha256.Sum256([]byte(password))
	return hex.EncodeToString(sum[:])
}

func generateToken() string {
	b := make([]byte, 32)
	rand.Read(b)
	return hex.EncodeToString(b)
}
