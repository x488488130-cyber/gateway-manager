package main

import (
	"crypto/sha256"
	"encoding/hex"
	"gateway-manager/internal/api"
	"gateway-manager/internal/model"
	"gateway-manager/internal/proxy"
	"gateway-manager/internal/store"
	"log"
	"net/http"
	"os"
	"sync"
)

func main() {
	// Initialize Store
	// Default DSN for local development
	conn := os.Getenv("GATEWAY_DB_DSN")
	if conn == "" {
		conn = "postgres://postgres:123456@localhost:5432/gateway?sslmode=disable"
	}

	var routeStore store.Store
	pg, err := store.NewPostgresStore(conn)
	if err != nil {
		log.Printf("DB unavailable, using memory store: %v", err)
		routeStore = store.NewMemoryStore()
	} else {
		log.Printf("Using Postgres store")
		routeStore = pg
	}

	// Init Default Admin User
	// Hash password "admin"
	sum := sha256.Sum256([]byte("admin"))
	pwd := hex.EncodeToString(sum[:])

	adminUser := model.User{
		Username: "admin",
		Password: pwd,
		Role:     "admin",
	}
	// Ignore error if exists
	_ = routeStore.CreateUser(adminUser)

	// Initialize Gateway Proxy
	gateway := proxy.NewGateway(routeStore)

	// Initialize Admin API
	adminHandler := api.NewAdminHandler(routeStore)

	var wg sync.WaitGroup
	wg.Add(2)

	// Start Admin Server
	go func() {
		defer wg.Done()
		log.Println("Starting Admin API on :8081")
		if err := http.ListenAndServe(":8081", adminHandler); err != nil {
			log.Fatalf("Admin API failed: %v", err)
		}
	}()

	// Start Proxy Server
	go func() {
		defer wg.Done()
		log.Println("Starting Gateway Proxy on :8080")
		if err := http.ListenAndServe(":8080", gateway); err != nil {
			log.Fatalf("Gateway Proxy failed: %v", err)
		}
	}()

	wg.Wait()
}
