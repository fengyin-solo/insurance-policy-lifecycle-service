package handler

import (
	"net/http"
	"sync"
	"time"

	"insurance/pkg/httpx"
)

// authMiddleware 校验 API Key。
func (s *Server) authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		expected := ""
		if s.cfg != nil {
			expected = s.cfg.AuthToken
		}
		if expected != "" && r.Header.Get("Authorization") != "Bearer "+expected {
			httpx.Unauthorized(w, "未授权")
			return
		}
		next.ServeHTTP(w, r)
	})
}

type rateEntry struct {
	windowStart time.Time
	count       int
}

// ratelimitMiddleware 基于来源地址的固定窗口限流。
func (s *Server) ratelimitMiddleware(next http.Handler) http.Handler {
	const maxReq = 100
	const window = time.Minute
	var mu sync.Mutex
	limits := map[string]*rateEntry{}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.RemoteAddr
		now := time.Now()
		mu.Lock()
		e, ok := limits[key]
		if !ok || now.Sub(e.windowStart) > window {
			limits[key] = &rateEntry{windowStart: now, count: 1}
			mu.Unlock()
			next.ServeHTTP(w, r)
			return
		}
		e.count++
		if e.count > maxReq {
			mu.Unlock()
			httpx.Error(w, http.StatusTooManyRequests, 429, "请求过于频繁")
			return
		}
		mu.Unlock()
		next.ServeHTTP(w, r)
	})
}
