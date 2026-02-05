package proxy

import (
	"gateway-manager/internal/middleware"
	"gateway-manager/internal/model"
	"gateway-manager/internal/store"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
)

type Gateway struct {
	store    store.Store
	limiters middleware.LimiterRegistry
}

func NewGateway(s store.Store) *Gateway {
	return &Gateway{
		store: s,
	}
}

func (g *Gateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	route, ok := g.store.Match(r.URL.Path)
	if !ok {
		log.Printf("No route found for path: %s", r.URL.Path)
		http.Error(w, "Service not found", http.StatusNotFound)
		return
	}

	if !g.limiters.Allow(route) {
		http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
		return
	}

	accessOK, accessCode, accessMsg := middleware.CheckAccess(route, r)
	if !accessOK {
		http.Error(w, accessMsg, accessCode)
		return
	}

	authOK, authCode, authMsg := middleware.CheckAuth(route, r)
	if !authOK {
		http.Error(w, authMsg, authCode)
		return
	}

	if route.AIProvider != "" {
		g.handleAIProxy(route, w, r)
		return
	}

	g.handleStandardProxy(route, w, r)
}

func (g *Gateway) handleStandardProxy(route model.Route, w http.ResponseWriter, r *http.Request) {
	target, err := url.Parse(route.TargetURL)
	if err != nil {
		log.Printf("Invalid target URL: %v", err)
		http.Error(w, "Internal Configuration Error", http.StatusInternalServerError)
		return
	}

	proxy := httputil.NewSingleHostReverseProxy(target)

	originalDirector := proxy.Director
	proxy.Director = func(req *http.Request) {
		originalDirector(req)
		req.Host = target.Host
		req.Header.Set("X-Forwarded-Host", req.Header.Get("Host"))
	}

	rw := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}
	proxy.ServeHTTP(rw, r)

	go func() {
		_ = g.store.RecordRequest(rw.statusCode)
	}()
}

func (g *Gateway) handleAIProxy(route model.Route, w http.ResponseWriter, r *http.Request) {
	targetURL := route.TargetURL
	if targetURL == "" {
		if route.AIProvider == "openai" {
			targetURL = "https://api.openai.com"
		} else if route.AIProvider == "deepseek" {
			targetURL = "https://api.deepseek.com"
		}
	}

	target, err := url.Parse(targetURL)
	if err != nil {
		http.Error(w, "Invalid AI Target Configuration", http.StatusInternalServerError)
		return
	}

	proxy := httputil.NewSingleHostReverseProxy(target)

	proxy.Director = func(req *http.Request) {
		req.URL.Scheme = target.Scheme
		req.URL.Host = target.Host
		req.Host = target.Host

		if route.AIKey != "" {
			req.Header.Set("Authorization", "Bearer "+route.AIKey)
		}
	}

	proxy.ServeHTTP(w, r)
}

type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}
