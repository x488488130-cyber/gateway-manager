package middleware

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"gateway-manager/internal/model"
	"github.com/golang-jwt/jwt/v5"
	"net/http"
	"strings"
)

func CheckAuth(route model.Route, r *http.Request) (bool, int, string) {
	switch route.AuthType {
	case "", "none":
		return true, http.StatusOK, ""
	case "apikey":
		k := r.Header.Get("X-API-Key")
		if k == "" {
			k = r.URL.Query().Get("apikey")
		}
		if k == "" {
			return false, http.StatusUnauthorized, "missing api key"
		}
		for _, v := range route.ValidKeys {
			if v == k {
				return true, http.StatusOK, ""
			}
		}
		return false, http.StatusForbidden, "invalid api key"
	case "jwt":
		h := r.Header.Get("Authorization")
		if !strings.HasPrefix(strings.ToLower(h), "bearer ") {
			return false, http.StatusUnauthorized, "missing bearer token"
		}
		t := strings.TrimSpace(h[len("Bearer "):])
		_, err := jwt.Parse(t, func(token *jwt.Token) (interface{}, error) {
			return []byte(route.JWTSecret), nil
		})
		if err != nil {
			return false, http.StatusUnauthorized, "invalid token"
		}
		return true, http.StatusOK, ""
	case "aksk":
		ak := r.Header.Get("X-AK")
		sig := r.Header.Get("X-Sign")
		ts := r.Header.Get("X-Timestamp")
		if ak == "" || sig == "" || ts == "" {
			return false, http.StatusUnauthorized, "missing ak/sk headers"
		}
		if ak != route.AK {
			return false, http.StatusForbidden, "invalid ak"
		}
		data := r.Method + r.URL.Path + ts
		m := hmac.New(sha256.New, []byte(route.SK))
		m.Write([]byte(data))
		expect := hex.EncodeToString(m.Sum(nil))
		if !hmac.Equal([]byte(expect), []byte(sig)) {
			return false, http.StatusForbidden, "invalid signature"
		}
		return true, http.StatusOK, ""
	default:
		return true, http.StatusOK, ""
	}
}

