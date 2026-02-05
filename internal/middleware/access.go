package middleware

import (
	"bytes"
	"gateway-manager/internal/model"
	"io"
	"net"
	"net/http"
	"strings"
)

func CheckAccess(route model.Route, r *http.Request) (bool, int, string) {
	ip := clientIP(r)
	if len(route.IPWhitelist) > 0 {
		found := false
		for _, v := range route.IPWhitelist {
			if ipMatch(ip, v) {
				found = true
				break
			}
		}
		if !found {
			return false, http.StatusForbidden, "ip not allowed"
		}
	}
	for _, v := range route.IPBlacklist {
		if ipMatch(ip, v) {
			return false, http.StatusForbidden, "ip blocked"
		}
	}
	if route.BlockSQLInjection {
		if containsSQLInjection(r) {
			return false, http.StatusBadRequest, "blocked suspicious content"
		}
	}
	return true, http.StatusOK, ""
}

func clientIP(r *http.Request) string {
	x := r.Header.Get("X-Forwarded-For")
	if x != "" {
		parts := strings.Split(x, ",")
		return strings.TrimSpace(parts[0])
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func ipMatch(ip string, pattern string) bool {
	if strings.Contains(pattern, "/") {
		_, cidr, err := net.ParseCIDR(pattern)
		if err != nil {
			return false
		}
		t := net.ParseIP(ip)
		return cidr.Contains(t)
	}
	return ip == pattern
}

func containsSQLInjection(r *http.Request) bool {
	q := strings.ToUpper(r.URL.RawQuery)
	if matchSQL(q) {
		return true
	}
	ct := r.Header.Get("Content-Type")
	if strings.Contains(ct, "application/json") || strings.Contains(ct, "application/x-www-form-urlencoded") || strings.Contains(ct, "text/plain") {
		data, _ := io.ReadAll(r.Body)
		r.Body = io.NopCloser(bytes.NewBuffer(data))
		if matchSQL(strings.ToUpper(string(data))) {
			return true
		}
	}
	return false
}

func matchSQL(s string) bool {
	p := []string{
		"' OR 1=1",
		" UNION SELECT ",
		"--",
		";--",
		" DROP ",
		" INSERT ",
		" UPDATE ",
		" DELETE ",
	}
	for _, v := range p {
		if strings.Contains(s, v) {
			return true
		}
	}
	return false
}

