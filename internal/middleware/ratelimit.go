package middleware

import (
	"gateway-manager/internal/model"
	"golang.org/x/time/rate"
	"sync"
)

type LimiterRegistry struct {
	m sync.Map
}

func (l *LimiterRegistry) Allow(route model.Route) bool {
	if route.RateLimit <= 0 {
		return true
	}
	limiter, _ := l.m.LoadOrStore(route.ID, rate.NewLimiter(rate.Limit(route.RateLimit), route.Burst))
	return limiter.(*rate.Limiter).Allow()
}

