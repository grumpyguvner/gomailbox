package ratelimit

import (
	"fmt"
	"sync"
	"time"
)

// TokenBucket represents a token bucket for rate limiting
type TokenBucket struct {
	capacity     int           // Maximum number of tokens
	tokens       int           // Current number of tokens
	refillRate   int           // Tokens added per second
	lastRefill   time.Time     // Last time bucket was refilled
	mutex        sync.Mutex    // Thread safety
}

// NewTokenBucket creates a new token bucket
func NewTokenBucket(capacity, refillRate int) *TokenBucket {
	return &TokenBucket{
		capacity:   capacity,
		tokens:     capacity,
		refillRate: refillRate,
		lastRefill: time.Now(),
	}
}

// Allow checks if the request is allowed and consumes a token if so
func (tb *TokenBucket) Allow() bool {
	tb.mutex.Lock()
	defer tb.mutex.Unlock()

	tb.refill()

	if tb.tokens > 0 {
		tb.tokens--
		return true
	}
	return false
}

// refill adds tokens to the bucket based on time elapsed
func (tb *TokenBucket) refill() {
	now := time.Now()
	elapsed := now.Sub(tb.lastRefill).Seconds()
	
	tokensToAdd := int(elapsed * float64(tb.refillRate))
	if tokensToAdd > 0 {
		tb.tokens += tokensToAdd
		if tb.tokens > tb.capacity {
			tb.tokens = tb.capacity
		}
		tb.lastRefill = now
	}
}

// Limiter manages rate limits for different keys
type Limiter struct {
	buckets   map[string]*TokenBucket
	mutex     sync.RWMutex
	capacity  int
	refillRate int
}

// NewLimiter creates a new rate limiter
func NewLimiter(capacity, refillRate int) *Limiter {
	limiter := &Limiter{
		buckets:    make(map[string]*TokenBucket),
		capacity:   capacity,
		refillRate: refillRate,
	}
	
	// Start cleanup goroutine to remove old buckets
	go limiter.cleanup()
	
	return limiter
}

// Allow checks if a request from the given key is allowed
func (l *Limiter) Allow(key string) bool {
	l.mutex.RLock()
	bucket, exists := l.buckets[key]
	l.mutex.RUnlock()

	if !exists {
		l.mutex.Lock()
		// Double-check after acquiring write lock
		bucket, exists = l.buckets[key]
		if !exists {
			bucket = NewTokenBucket(l.capacity, l.refillRate)
			l.buckets[key] = bucket
		}
		l.mutex.Unlock()
	}

	return bucket.Allow()
}

// cleanup removes inactive buckets to prevent memory leaks
func (l *Limiter) cleanup() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		l.mutex.Lock()
		now := time.Now()
		for key, bucket := range l.buckets {
			bucket.mutex.Lock()
			// Remove buckets that haven't been used in 10 minutes
			if now.Sub(bucket.lastRefill) > 10*time.Minute {
				delete(l.buckets, key)
			}
			bucket.mutex.Unlock()
		}
		l.mutex.Unlock()
	}
}

// GetKeyForIP creates a rate limit key for an IP address
func GetKeyForIP(ip string) string {
	return fmt.Sprintf("ip:%s", ip)
}

// GetKeyForUser creates a rate limit key for a user
func GetKeyForUser(userID string) string {
	return fmt.Sprintf("user:%s", userID)
}

// GetKeyForEndpoint creates a rate limit key for an endpoint and user
func GetKeyForEndpoint(endpoint, userID string) string {
	return fmt.Sprintf("endpoint:%s:user:%s", endpoint, userID)
}