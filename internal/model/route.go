package model

type Route struct {
	ID        string `json:"id"`
	Path      string `json:"path"`       // e.g., "/api/v1"
	TargetURL string `json:"target_url"` // e.g., "http://localhost:3000"

	// Security
	AuthType          string   `json:"auth_type"`            // "none", "apikey", "jwt", "aksk"
	ValidKeys         []string `json:"valid_keys,omitempty"` // List of valid API keys
	JWTSecret         string   `json:"jwt_secret,omitempty"`
	AK                string   `json:"ak,omitempty"`
	SK                string   `json:"sk,omitempty"`
	IPWhitelist       []string `json:"ip_whitelist,omitempty"`
	IPBlacklist       []string `json:"ip_blacklist,omitempty"`
	BlockSQLInjection bool     `json:"block_sql_injection,omitempty"`

	// Traffic
	RateLimit float64 `json:"rate_limit"` // Requests per second (0 = no limit)
	Burst     int     `json:"burst"`      // Token bucket burst size

	// AI Gateway
	AIProvider string `json:"ai_provider,omitempty"` // "openai", "deepseek", etc.
	AIModel    string `json:"ai_model,omitempty"`    // e.g. "gpt-4o"
	AIKey      string `json:"ai_key,omitempty"`      // The real API key to forward
}

type Stats struct {
	TotalRequests int64 `json:"total_requests"`
	Status2xx     int64 `json:"status_2xx"`
	Status4xx     int64 `json:"status_4xx"`
	Status5xx     int64 `json:"status_5xx"`
}
