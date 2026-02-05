package store

import (
	"encoding/json"
	"errors"
	"gateway-manager/internal/model"
	"strings"
	"sync"
	"time"
)

var ErrNotFound = errors.New("record not found")

type Store interface {
	// Route Management
	Add(route model.Route) error
	Update(route model.Route) error
	Get(id string) (model.Route, error)
	GetAll() ([]model.Route, error)
	Delete(id string) error

	// Service Management
	CreateService(service model.Service) error
	UpdateService(service model.Service) error
	GetService(id string) (model.Service, error)
	ListServices() ([]model.Service, error)
	DeleteService(id string) error

	// Deployment Management
	CreateDeployment(description string) error
	ListDeployments() ([]model.Deployment, error)
	GetDeployment(id string) (model.Deployment, error)
	Rollback(id string) error

	// System Settings
	GetSettings() ([]model.Setting, error)
	UpdateSetting(key, value string) error

	// Stats
	RecordRequest(statusCode int) error
	GetStats() (model.Stats, error)

	// User Management
	CreateUser(user model.User) error
	ListUsers() ([]model.User, error)
	GetUserByUsername(username string) (model.User, error)
	DeleteUser(id int64) error

	// API Management
	CreateAPI(api model.API) error
	UpdateAPI(api model.API) error
	GetAPI(id string) (model.API, error)
	ListAPIs() ([]model.API, error)
	DeleteAPI(id string) error

	// Proxy
	Match(path string) (model.Route, bool)
}

type MemoryStore struct {
	routes       map[string]model.Route   // Draft routes
	activeRoutes map[string]model.Route   // Published routes
	services     map[string]model.Service // Draft services
	apis         map[string]model.API     // Draft APIs
	deployments  []model.Deployment
	settings     map[string]string
	stats        model.Stats
	users        map[int64]model.User
	userAutoInc  int64
	mu           sync.RWMutex
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		routes:       make(map[string]model.Route),
		activeRoutes: make(map[string]model.Route),
		services:     make(map[string]model.Service),
		apis:         make(map[string]model.API),
		users:        make(map[int64]model.User),
		settings:     make(map[string]string),
	}
}

// Route Implementation

func (s *MemoryStore) Add(route model.Route) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.routes[route.ID] = route
	return nil
}

func (s *MemoryStore) Update(route model.Route) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.routes[route.ID]; !ok {
		return ErrNotFound
	}
	s.routes[route.ID] = route
	return nil
}

func (s *MemoryStore) Get(id string) (model.Route, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if r, ok := s.routes[id]; ok {
		return r, nil
	}
	return model.Route{}, ErrNotFound
}

func (s *MemoryStore) GetAll() ([]model.Route, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]model.Route, 0, len(s.routes))
	for _, r := range s.routes {
		list = append(list, r)
	}
	return list, nil
}

func (s *MemoryStore) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.routes, id)
	return nil
}

// Service Implementation

func (s *MemoryStore) CreateService(service model.Service) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	service.CreatedAt = time.Now()
	s.services[service.ID] = service
	return nil
}

func (s *MemoryStore) UpdateService(service model.Service) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.services[service.ID]; !ok {
		return ErrNotFound
	}
	s.services[service.ID] = service
	return nil
}

func (s *MemoryStore) GetService(id string) (model.Service, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if svc, ok := s.services[id]; ok {
		return svc, nil
	}
	return model.Service{}, ErrNotFound
}

func (s *MemoryStore) ListServices() ([]model.Service, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]model.Service, 0, len(s.services))
	for _, svc := range s.services {
		list = append(list, svc)
	}
	return list, nil
}

func (s *MemoryStore) DeleteService(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.services, id)
	return nil
}

// API Implementation

func (s *MemoryStore) CreateAPI(api model.API) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	api.CreatedAt = time.Now()
	s.apis[api.ID] = api
	return nil
}

func (s *MemoryStore) UpdateAPI(api model.API) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.apis[api.ID]; !ok {
		return ErrNotFound
	}
	s.apis[api.ID] = api
	return nil
}

func (s *MemoryStore) GetAPI(id string) (model.API, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if api, ok := s.apis[id]; ok {
		return api, nil
	}
	return model.API{}, ErrNotFound
}

func (s *MemoryStore) ListAPIs() ([]model.API, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]model.API, 0, len(s.apis))
	for _, api := range s.apis {
		list = append(list, api)
	}
	return list, nil
}

func (s *MemoryStore) DeleteAPI(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.apis, id)
	return nil
}

// Deployment Implementation

func (s *MemoryStore) CreateDeployment(description string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Snapshot
	routes := make([]model.Route, 0, len(s.routes))
	for _, r := range s.routes {
		routes = append(routes, r)
	}
	services := make([]model.Service, 0, len(s.services))
	for _, svc := range s.services {
		services = append(services, svc)
	}
	apis := make([]model.API, 0, len(s.apis))
	for _, a := range s.apis {
		apis = append(apis, a)
	}

	snapshot := model.ConfigSnapshot{
		Routes:   routes,
		Services: services,
		APIs:     apis,
	}

	// Create Deployment
	id := time.Now().Format("20060102150405")
	version := len(s.deployments) + 1
	// Deactivate others
	for i := range s.deployments {
		s.deployments[i].IsActive = false
	}

	configBytes, _ := json.Marshal(snapshot)

	d := model.Deployment{
		ID:          id,
		Version:     version,
		Config:      configBytes,
		Description: description,
		IsActive:    true,
		CreatedAt:   time.Now(),
	}
	s.deployments = append(s.deployments, d)

	// Update active routes cache
	s.activeRoutes = make(map[string]model.Route)
	for _, r := range routes {
		s.activeRoutes[r.ID] = r
	}

	return nil
}

func (s *MemoryStore) ListDeployments() ([]model.Deployment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	// Return copy
	list := make([]model.Deployment, len(s.deployments))
	copy(list, s.deployments)
	// Sort by created desc (optional, but good)
	// Memory store simplistic
	return list, nil
}

func (s *MemoryStore) GetDeployment(id string) (model.Deployment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, d := range s.deployments {
		if d.ID == id {
			return d, nil
		}
	}
	return model.Deployment{}, ErrNotFound
}

func (s *MemoryStore) Rollback(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	var target *model.Deployment
	for i := range s.deployments {
		if s.deployments[i].ID == id {
			target = &s.deployments[i]
		}
	}
	if target == nil {
		return ErrNotFound
	}

	// Deactivate all
	for i := range s.deployments {
		s.deployments[i].IsActive = false
	}
	target.IsActive = true

	// Restore Active Routes
	var snapshot model.ConfigSnapshot
	if err := json.Unmarshal(target.Config, &snapshot); err == nil {
		s.activeRoutes = make(map[string]model.Route)
		for _, r := range snapshot.Routes {
			s.activeRoutes[r.ID] = r
		}
	}

	return nil
}

// Settings Implementation

func (s *MemoryStore) GetSettings() ([]model.Setting, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]model.Setting, 0, len(s.settings))
	for k, v := range s.settings {
		list = append(list, model.Setting{Key: k, Value: v})
	}
	return list, nil
}

func (s *MemoryStore) UpdateSetting(key, value string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.settings[key] = value
	return nil
}

// Stats Implementation

func (s *MemoryStore) RecordRequest(statusCode int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stats.TotalRequests++
	if statusCode >= 200 && statusCode < 300 {
		s.stats.Status2xx++
	} else if statusCode >= 400 && statusCode < 500 {
		s.stats.Status4xx++
	} else if statusCode >= 500 {
		s.stats.Status5xx++
	}
	return nil
}

func (s *MemoryStore) GetStats() (model.Stats, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.stats, nil
}

// User Implementation

func (s *MemoryStore) CreateUser(user model.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	// Check unique
	for _, u := range s.users {
		if u.Username == user.Username {
			return errors.New("username exists")
		}
	}
	s.userAutoInc++
	user.ID = s.userAutoInc
	user.CreatedAt = time.Now()
	s.users[user.ID] = user
	return nil
}

func (s *MemoryStore) ListUsers() ([]model.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]model.User, 0, len(s.users))
	for _, u := range s.users {
		list = append(list, u)
	}
	return list, nil
}

func (s *MemoryStore) GetUserByUsername(username string) (model.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, u := range s.users {
		if u.Username == username {
			return u, nil
		}
	}
	return model.User{}, ErrNotFound
}

func (s *MemoryStore) DeleteUser(id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.users, id)
	return nil
}

// Proxy Match Implementation
func (s *MemoryStore) Match(path string) (model.Route, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var bestMatch model.Route
	var found bool

	for _, r := range s.activeRoutes {
		if strings.HasPrefix(path, r.Path) {
			if !found || len(r.Path) > len(bestMatch.Path) {
				bestMatch = r
				found = true
			}
		}
	}
	return bestMatch, found
}
