package httpapi

import (
	"sync"
	"time"
)

type RateLimiter struct {
	rate       float64
	bucketSize float64
	tokens     float64
	lastTick   time.Time
	mu         sync.Mutex
}

func NewRateLimiter(rps float64, burst int) *RateLimiter {
	return &RateLimiter{
		rate:       rps,
		bucketSize: float64(burst),
		tokens:     float64(burst),
		lastTick:   time.Now(),
	}
}

func (rl *RateLimiter) Allow() bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(rl.lastTick).Seconds()
	rl.tokens += elapsed * rl.rate
	if rl.tokens > rl.bucketSize {
		rl.tokens = rl.bucketSize
	}
	rl.lastTick = now

	if rl.tokens >= 1 {
		rl.tokens--
		return true
	}

	return false
}
