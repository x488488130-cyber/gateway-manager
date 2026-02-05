package store

import (
	"database/sql"
	"encoding/json"
	"gateway-manager/internal/model"
	"strings"
	"sync"
	"time"

	_ "github.com/lib/pq"
)

type PostgresStore struct {
	db           *sql.DB
	activeRoutes map[string]model.Route
	stats        model.Stats
	mu           sync.RWMutex
}

func NewPostgresStore(dsn string) (*PostgresStore, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	// Init Schema
	queries := []string{
		`CREATE TABLE IF NOT EXISTS routes (id TEXT PRIMARY KEY, path TEXT, target_url TEXT)`,
		`CREATE TABLE IF NOT EXISTS services (id TEXT PRIMARY KEY, name TEXT, app_id TEXT, app_key TEXT, description TEXT, status TEXT, created_at TIMESTAMP)`,
		`CREATE TABLE IF NOT EXISTS apis (id TEXT PRIMARY KEY, name TEXT, method TEXT, path TEXT, description TEXT, status TEXT, created_at TIMESTAMP)`,
		`CREATE TABLE IF NOT EXISTS deployments (id TEXT PRIMARY KEY, version INT, config TEXT, description TEXT, is_active BOOLEAN, created_at TIMESTAMP)`,
		`CREATE TABLE IF NOT EXISTS users (id SERIAL PRIMARY KEY, username TEXT UNIQUE, password TEXT, role TEXT, created_at TIMESTAMP)`,
		`CREATE TABLE IF NOT EXISTS settings (key TEXT PRIMARY KEY, value TEXT)`,
	}

	for _, q := range queries {
		if _, err := db.Exec(q); err != nil {
			return nil, err
		}
	}

	s := &PostgresStore{
		db:           db,
		activeRoutes: make(map[string]model.Route),
	}

	// Load active routes
	s.loadActiveRoutes()

	return s, nil
}

func (s *PostgresStore) loadActiveRoutes() {
	s.mu.Lock()
	defer s.mu.Unlock()

	var configStr string
	err := s.db.QueryRow(`SELECT config FROM deployments WHERE is_active = true ORDER BY version DESC LIMIT 1`).Scan(&configStr)
	if err != nil {
		// No active deployment or error
		return
	}

	var snapshot model.ConfigSnapshot
	if err := json.Unmarshal([]byte(configStr), &snapshot); err == nil {
		s.activeRoutes = make(map[string]model.Route)
		for _, r := range snapshot.Routes {
			s.activeRoutes[r.ID] = r
		}
	}
}

// Route Implementation

func (s *PostgresStore) Add(route model.Route) error {
	_, err := s.db.Exec(`INSERT INTO routes (id, path, target_url) VALUES ($1, $2, $3)
		ON CONFLICT (id) DO UPDATE SET path=EXCLUDED.path, target_url=EXCLUDED.target_url`,
		route.ID, route.Path, route.TargetURL)
	return err
}

func (s *PostgresStore) Update(route model.Route) error {
	res, err := s.db.Exec(`UPDATE routes SET path=$2, target_url=$3 WHERE id=$1`,
		route.ID, route.Path, route.TargetURL)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *PostgresStore) Get(id string) (model.Route, error) {
	var r model.Route
	err := s.db.QueryRow(`SELECT id, path, target_url FROM routes WHERE id=$1`, id).Scan(&r.ID, &r.Path, &r.TargetURL)
	if err == sql.ErrNoRows {
		return model.Route{}, ErrNotFound
	}
	return r, err
}

func (s *PostgresStore) GetAll() ([]model.Route, error) {
	rows, err := s.db.Query(`SELECT id, path, target_url FROM routes`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []model.Route
	for rows.Next() {
		var r model.Route
		if err := rows.Scan(&r.ID, &r.Path, &r.TargetURL); err != nil {
			return nil, err
		}
		list = append(list, r)
	}
	return list, nil
}

func (s *PostgresStore) Delete(id string) error {
	_, err := s.db.Exec(`DELETE FROM routes WHERE id=$1`, id)
	return err
}

// Service Implementation

func (s *PostgresStore) CreateService(service model.Service) error {
	_, err := s.db.Exec(`INSERT INTO services (id, name, app_id, app_key, description, status, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (id) DO UPDATE SET name=EXCLUDED.name, app_id=EXCLUDED.app_id, app_key=EXCLUDED.app_key, description=EXCLUDED.description, status=EXCLUDED.status`,
		service.ID, service.Name, service.AppID, service.AppKey, service.Description, service.Status, service.CreatedAt)
	return err
}

func (s *PostgresStore) UpdateService(service model.Service) error {
	res, err := s.db.Exec(`UPDATE services SET name=$2, app_id=$3, app_key=$4, description=$5, status=$6 WHERE id=$1`,
		service.ID, service.Name, service.AppID, service.AppKey, service.Description, service.Status)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *PostgresStore) GetService(id string) (model.Service, error) {
	var svc model.Service
	err := s.db.QueryRow(`SELECT id, name, app_id, app_key, description, status, created_at FROM services WHERE id=$1`, id).
		Scan(&svc.ID, &svc.Name, &svc.AppID, &svc.AppKey, &svc.Description, &svc.Status, &svc.CreatedAt)
	if err == sql.ErrNoRows {
		return model.Service{}, ErrNotFound
	}
	return svc, err
}

func (s *PostgresStore) ListServices() ([]model.Service, error) {
	rows, err := s.db.Query(`SELECT id, name, app_id, app_key, description, status, created_at FROM services`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []model.Service
	for rows.Next() {
		var svc model.Service
		if err := rows.Scan(&svc.ID, &svc.Name, &svc.AppID, &svc.AppKey, &svc.Description, &svc.Status, &svc.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, svc)
	}
	return list, nil
}

func (s *PostgresStore) DeleteService(id string) error {
	_, err := s.db.Exec(`DELETE FROM services WHERE id=$1`, id)
	return err
}

// API Implementation

func (s *PostgresStore) CreateAPI(api model.API) error {
	_, err := s.db.Exec(`INSERT INTO apis (id, name, method, path, description, status, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (id) DO UPDATE SET name=EXCLUDED.name, method=EXCLUDED.method, path=EXCLUDED.path, description=EXCLUDED.description, status=EXCLUDED.status`,
		api.ID, api.Name, api.Method, api.Path, api.Description, api.Status, api.CreatedAt)
	return err
}

func (s *PostgresStore) UpdateAPI(api model.API) error {
	res, err := s.db.Exec(`UPDATE apis SET name=$2, method=$3, path=$4, description=$5, status=$6 WHERE id=$1`,
		api.ID, api.Name, api.Method, api.Path, api.Description, api.Status)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *PostgresStore) GetAPI(id string) (model.API, error) {
	var api model.API
	err := s.db.QueryRow(`SELECT id, name, method, path, description, status, created_at FROM apis WHERE id=$1`, id).
		Scan(&api.ID, &api.Name, &api.Method, &api.Path, &api.Description, &api.Status, &api.CreatedAt)
	if err == sql.ErrNoRows {
		return model.API{}, ErrNotFound
	}
	return api, err
}

func (s *PostgresStore) ListAPIs() ([]model.API, error) {
	rows, err := s.db.Query(`SELECT id, name, method, path, description, status, created_at FROM apis`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []model.API
	for rows.Next() {
		var api model.API
		if err := rows.Scan(&api.ID, &api.Name, &api.Method, &api.Path, &api.Description, &api.Status, &api.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, api)
	}
	return list, nil
}

func (s *PostgresStore) DeleteAPI(id string) error {
	_, err := s.db.Exec(`DELETE FROM apis WHERE id=$1`, id)
	return err
}

// Deployment Implementation

func (s *PostgresStore) CreateDeployment(description string) error {
	// 1. Get all current drafts
	routes, err := s.GetAll()
	if err != nil {
		return err
	}
	services, err := s.ListServices()
	if err != nil {
		return err
	}
	apis, err := s.ListAPIs()
	if err != nil {
		return err
	}

	snapshot := model.ConfigSnapshot{
		Routes:   routes,
		Services: services,
		APIs:     apis,
	}
	configBytes, _ := json.Marshal(snapshot)

	id := time.Now().Format("20060102150405")

	// Get version
	var maxVersion int
	s.db.QueryRow("SELECT COALESCE(MAX(version), 0) FROM deployments").Scan(&maxVersion)
	version := maxVersion + 1

	// Deactivate others
	if _, err := s.db.Exec("UPDATE deployments SET is_active = false"); err != nil {
		return err
	}

	// Insert
	_, err = s.db.Exec(`INSERT INTO deployments (id, version, config, description, is_active, created_at) VALUES ($1, $2, $3, $4, $5, $6)`,
		id, version, string(configBytes), description, true, time.Now())
	if err != nil {
		return err
	}

	// Update active routes cache
	s.mu.Lock()
	s.activeRoutes = make(map[string]model.Route)
	for _, r := range routes {
		s.activeRoutes[r.ID] = r
	}
	s.mu.Unlock()

	return nil
}

func (s *PostgresStore) ListDeployments() ([]model.Deployment, error) {
	rows, err := s.db.Query(`SELECT id, version, config, description, is_active, created_at FROM deployments ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []model.Deployment
	for rows.Next() {
		var d model.Deployment
		var configStr string
		if err := rows.Scan(&d.ID, &d.Version, &configStr, &d.Description, &d.IsActive, &d.CreatedAt); err != nil {
			return nil, err
		}
		d.Config = json.RawMessage(configStr)
		list = append(list, d)
	}
	return list, nil
}

func (s *PostgresStore) GetDeployment(id string) (model.Deployment, error) {
	var d model.Deployment
	var configStr string
	err := s.db.QueryRow(`SELECT id, version, config, description, is_active, created_at FROM deployments WHERE id=$1`, id).
		Scan(&d.ID, &d.Version, &configStr, &d.Description, &d.IsActive, &d.CreatedAt)
	if err == sql.ErrNoRows {
		return model.Deployment{}, ErrNotFound
	}
	d.Config = json.RawMessage(configStr)
	return d, err
}

func (s *PostgresStore) Rollback(id string) error {
	// Check if exists
	var configStr string
	err := s.db.QueryRow(`SELECT config FROM deployments WHERE id=$1`, id).Scan(&configStr)
	if err == sql.ErrNoRows {
		return ErrNotFound
	}
	if err != nil {
		return err
	}

	// Deactivate all
	if _, err := s.db.Exec("UPDATE deployments SET is_active = false"); err != nil {
		return err
	}
	// Activate target
	if _, err := s.db.Exec("UPDATE deployments SET is_active = true WHERE id=$1", id); err != nil {
		return err
	}

	// Update memory cache
	var snapshot model.ConfigSnapshot
	if err := json.Unmarshal([]byte(configStr), &snapshot); err == nil {
		s.mu.Lock()
		s.activeRoutes = make(map[string]model.Route)
		for _, r := range snapshot.Routes {
			s.activeRoutes[r.ID] = r
		}
		s.mu.Unlock()
	}

	return nil
}

// Settings Implementation

func (s *PostgresStore) GetSettings() ([]model.Setting, error) {
	rows, err := s.db.Query(`SELECT key, value FROM settings`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []model.Setting
	for rows.Next() {
		var setting model.Setting
		if err := rows.Scan(&setting.Key, &setting.Value); err != nil {
			return nil, err
		}
		list = append(list, setting)
	}
	return list, nil
}

func (s *PostgresStore) UpdateSetting(key, value string) error {
	_, err := s.db.Exec(`INSERT INTO settings (key, value) VALUES ($1, $2)
		ON CONFLICT (key) DO UPDATE SET value=EXCLUDED.value`, key, value)
	return err
}

// Stats Implementation (In-Memory for simplicity in PostgresStore too, or we can use a table)
// For now, let's just keep in-memory stats like MemoryStore to avoid complexity,
// but note they will reset on restart.

func (s *PostgresStore) RecordRequest(statusCode int) error {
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

func (s *PostgresStore) GetStats() (model.Stats, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.stats, nil
}

// User Implementation

func (s *PostgresStore) CreateUser(user model.User) error {
	_, err := s.db.Exec(`INSERT INTO users (username, password, role, created_at) VALUES ($1, $2, $3, $4)`,
		user.Username, user.Password, user.Role, user.CreatedAt)
	return err
}

func (s *PostgresStore) ListUsers() ([]model.User, error) {
	rows, err := s.db.Query(`SELECT id, username, role, created_at FROM users`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []model.User
	for rows.Next() {
		var u model.User
		if err := rows.Scan(&u.ID, &u.Username, &u.Role, &u.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, u)
	}
	return list, nil
}

func (s *PostgresStore) GetUserByUsername(username string) (model.User, error) {
	var u model.User
	err := s.db.QueryRow(`SELECT id, username, password, role, created_at FROM users WHERE username=$1`, username).
		Scan(&u.ID, &u.Username, &u.Password, &u.Role, &u.CreatedAt)
	if err == sql.ErrNoRows {
		return model.User{}, ErrNotFound
	}
	return u, err
}

func (s *PostgresStore) DeleteUser(id int64) error {
	_, err := s.db.Exec(`DELETE FROM users WHERE id=$1`, id)
	return err
}

// Proxy Match Implementation

func (s *PostgresStore) Match(path string) (model.Route, bool) {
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
