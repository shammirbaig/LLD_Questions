//package main
//
//import (
//	"bytes"
//	"encoding/json"
//	"fmt"
//	"net/http"
//	"sync"
//	"time"
//)
//
////
//// ==============================
//// STRATEGY INTERFACE
//// ==============================
////
//
//type RateLimiter interface {
//	Allow(key string) bool
//}
//
////
//// ==============================
//// FIXED WINDOW
//// ==============================
////
//
//type FixedWindow struct {
//	limit  int
//	window time.Duration
//
//	mu     sync.Mutex
//	counts map[string]int
//	reset  map[string]time.Time
//}
//
//func NewFixedWindow(limit int, window time.Duration) *FixedWindow {
//	return &FixedWindow{
//		limit:  limit,
//		window: window,
//		counts: make(map[string]int),
//		reset:  make(map[string]time.Time),
//	}
//}
//
//func (f *FixedWindow) Allow(key string) bool {
//	f.mu.Lock()
//	defer f.mu.Unlock()
//
//	now := time.Now()
//
//	if now.After(f.reset[key]) {
//		f.counts[key] = 0
//		f.reset[key] = now.Add(f.window)
//	}
//
//	f.counts[key]++
//	return f.counts[key] <= f.limit
//}
//
////
//// ==============================
//// SLIDING WINDOW
//// ==============================
////
//
//type SlidingWindow struct {
//	limit  int
//	window time.Duration
//
//	mu      sync.Mutex
//	request map[string][]time.Time
//}
//
//func NewSlidingWindow(limit int, window time.Duration) *SlidingWindow {
//	return &SlidingWindow{
//		limit:   limit,
//		window:  window,
//		request: make(map[string][]time.Time),
//	}
//}
//
//func (s *SlidingWindow) Allow(key string) bool {
//	s.mu.Lock()
//	defer s.mu.Unlock()
//
//	now := time.Now()
//	cutoff := now.Add(-s.window)
//
//	timestamps := s.request[key]
//	valid := []time.Time{}
//
//	for _, t := range timestamps {
//		if t.After(cutoff) {
//			valid = append(valid, t)
//		}
//	}
//
//	if len(valid) >= s.limit {
//		s.request[key] = valid
//		return false
//	}
//
//	valid = append(valid, now)
//	s.request[key] = valid
//	return true
//}
//
////
//// ==============================
//// TOKEN BUCKET
//// ==============================
////
//
//type TokenBucket struct {
//	capacity   int
//	refillRate float64
//
//	mu         sync.Mutex
//	tokens     map[string]float64
//	lastRefill map[string]time.Time
//}
//
//func NewTokenBucket(capacity int, refillRate float64) *TokenBucket {
//	return &TokenBucket{
//		capacity:   capacity,
//		refillRate: refillRate,
//		tokens:     make(map[string]float64),
//		lastRefill: make(map[string]time.Time),
//	}
//}
//
//func (t *TokenBucket) Allow(key string) bool {
//	t.mu.Lock()
//	defer t.mu.Unlock()
//
//	now := time.Now()
//
//	last, exists := t.lastRefill[key]
//	if !exists {
//		t.tokens[key] = float64(t.capacity)
//		t.lastRefill[key] = now
//		last = now
//	}
//
//	elapsed := now.Sub(last).Seconds()
//	t.tokens[key] = min(float64(t.capacity),
//		t.tokens[key]+elapsed*t.refillRate)
//
//	t.lastRefill[key] = now
//
//	if t.tokens[key] < 1 {
//		return false
//	}
//
//	t.tokens[key]--
//	return true
//}
//
//func min(a, b float64) float64 {
//	if a < b {
//		return a
//	}
//	return b
//}
//
////
//// ==============================
//// FACTORY
//// ==============================
////
//
//func NewLimiter(service string) RateLimiter {
//	switch service {
//	case "orders":
//		return NewFixedWindow(5, time.Minute)
//	case "payments":
//		return NewSlidingWindow(3, time.Minute)
//	case "other":
//		return NewTokenBucket(10, 5)
//	default:
//		panic("unknown service")
//	}
//}
//
////
//// ==============================
//// RATE LIMITER SERVICE
//// ==============================
////
//
//type RateLimiterService struct {
//	limiters map[string]RateLimiter
//}
//
//type AllowRequest struct {
//	Service string `json:"service"`
//	Key     string `json:"key"`
//}
//
//type AllowResponse struct {
//	Allowed bool `json:"allowed"`
//}
//
//func NewRateLimiterService() *RateLimiterService {
//	return &RateLimiterService{
//		limiters: map[string]RateLimiter{
//			"orders":   NewLimiter("orders"),
//			"payments": NewLimiter("payments"),
//			"other":    NewLimiter("other"),
//		},
//	}
//}
//
//func (r *RateLimiterService) AllowHandler(w http.ResponseWriter, req *http.Request) {
//	var request AllowRequest
//	json.NewDecoder(req.Body).Decode(&request)
//
//	limiter, exists := r.limiters[request.Service]
//	if !exists {
//		http.Error(w, "unknown service", 400)
//		return
//	}
//
//	allowed := limiter.Allow(request.Key)
//
//	json.NewEncoder(w).Encode(AllowResponse{Allowed: allowed})
//}
//
////
//// ==============================
//// API GATEWAY (SIMULATION)
//// ==============================
////
//
//func GatewayHandler(w http.ResponseWriter, r *http.Request) {
//
//	service := r.URL.Query().Get("service")
//	key := r.URL.Query().Get("user")
//
//	payload := AllowRequest{
//		Service: service,
//		Key:     key,
//	}
//
//	body, _ := json.Marshal(payload)
//
//	resp, err := http.Post(
//		"http://localhost:8081/allow",
//		"application/json",
//		bytesReader(body),
//	)
//	if err != nil {
//		http.Error(w, "rate limiter unavailable", 500)
//		return
//	}
//	defer resp.Body.Close()
//
//	var allowResp AllowResponse
//	json.NewDecoder(resp.Body).Decode(&allowResp)
//
//	if !allowResp.Allowed {
//		http.Error(w, "Rate limit exceeded", 429)
//		return
//	}
//
//	fmt.Fprintf(w, "Request forwarded to %s service\n", service)
//}
//
//func bytesReader(b []byte) *bytes.Reader {
//	return bytes.NewReader(b)
//}
//
////
//// ==============================
//// MAIN
//// ==============================
////
//
//func main() {
//
//	// Start RateLimiter Service
//	rlService := NewRateLimiterService()
//	http.HandleFunc("/allow", rlService.AllowHandler)
//	go http.ListenAndServe(":8081", nil)
//
//	// Start Gateway
//	http.HandleFunc("/api", GatewayHandler)
//	fmt.Println("Gateway running on :8080")
//	http.ListenAndServe(":8080", nil)
//}

package main

import (
	"fmt"
	"sync"
	"time"
)

///////////////////////////////////////////////////////////////
//////////////////// STORAGE LAYER ////////////////////////////
///////////////////////////////////////////////////////////////

// Store defines pluggable backend (InMemory / Redis)
type Store interface {
	Get(key string) (interface{}, bool)
	Set(key string, value interface{}, expiry time.Duration)
	Delete(key string)
}

// InMemoryStore is thread-safe
type InMemoryStore struct {
	mu    sync.RWMutex
	data  map[string]interface{}
	timer map[string]*time.Timer
}

func NewInMemoryStore() *InMemoryStore {
	return &InMemoryStore{
		data:  make(map[string]interface{}),
		timer: make(map[string]*time.Timer),
	}
}

func (s *InMemoryStore) Get(key string) (interface{}, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	val, ok := s.data[key]
	return val, ok
}

func (s *InMemoryStore) Set(key string, value interface{}, expiry time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.data[key] = value

	if expiry > 0 {
		if oldTimer, exists := s.timer[key]; exists {
			oldTimer.Stop()
		}
		s.timer[key] = time.AfterFunc(expiry, func() {
			s.Delete(key)
		})
	}
}

func (s *InMemoryStore) Delete(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.data, key)
	delete(s.timer, key)
}

///////////////////////////////////////////////////////////////
//////////////////// STRATEGY LAYER ///////////////////////////
///////////////////////////////////////////////////////////////

type RateLimitStrategy interface {
	Allow(key string) bool
}

///////////////////////////////////////////////////////////////
//////////////////// FIXED WINDOW /////////////////////////////
///////////////////////////////////////////////////////////////

type FixedWindow struct {
	store      Store
	limit      int
	windowSize time.Duration
	mu         sync.Mutex
}

type fixedWindowData struct {
	count int
}

func NewFixedWindow(store Store, limit int, window time.Duration) *FixedWindow {
	return &FixedWindow{
		store:      store,
		limit:      limit,
		windowSize: window,
	}
}

func (f *FixedWindow) Allow(key string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()

	val, exists := f.store.Get(key)
	if !exists {
		f.store.Set(key, &fixedWindowData{count: 1}, f.windowSize)
		return true
	}

	data := val.(*fixedWindowData)
	if data.count >= f.limit {
		return false
	}

	data.count++
	return true
}

///////////////////////////////////////////////////////////////
//////////////////// SLIDING WINDOW ///////////////////////////
///////////////////////////////////////////////////////////////

type SlidingWindow struct {
	store      Store
	limit      int
	windowSize time.Duration
	mu         sync.Mutex
}

func NewSlidingWindow(store Store, limit int, window time.Duration) *SlidingWindow {
	return &SlidingWindow{
		store:      store,
		limit:      limit,
		windowSize: window,
	}
}

func (s *SlidingWindow) Allow(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	val, exists := s.store.Get(key)

	var timestamps []time.Time
	if exists {
		timestamps = val.([]time.Time)
	}

	// Remove expired timestamps
	var valid []time.Time
	for _, ts := range timestamps {
		if now.Sub(ts) < s.windowSize {
			valid = append(valid, ts)
		}
	}

	if len(valid) >= s.limit {
		s.store.Set(key, valid, s.windowSize)
		return false
	}

	valid = append(valid, now)
	s.store.Set(key, valid, s.windowSize)
	return true
}

///////////////////////////////////////////////////////////////
//////////////////// TOKEN BUCKET /////////////////////////////
///////////////////////////////////////////////////////////////

type TokenBucket struct {
	store      Store
	capacity   int
	refillRate int // tokens per second
	mu         sync.Mutex
}

type bucketData struct {
	tokens     int
	lastRefill time.Time
}

func NewTokenBucket(store Store, capacity, refillRate int) *TokenBucket {
	return &TokenBucket{
		store:      store,
		capacity:   capacity,
		refillRate: refillRate,
	}
}

func (t *TokenBucket) Allow(key string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()

	now := time.Now()

	val, exists := t.store.Get(key)
	var bucket *bucketData

	if !exists {
		bucket = &bucketData{
			tokens:     t.capacity - 1,
			lastRefill: now,
		}
		t.store.Set(key, bucket, 0)
		return true
	}

	bucket = val.(*bucketData)

	// Refill logic
	elapsed := now.Sub(bucket.lastRefill).Seconds()
	refill := int(elapsed * float64(t.refillRate))

	if refill > 0 {
		bucket.tokens = min(t.capacity, bucket.tokens+refill)
		bucket.lastRefill = now
	}

	if bucket.tokens <= 0 {
		return false
	}

	bucket.tokens--
	return true
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

///////////////////////////////////////////////////////////////
//////////////////// RATE LIMITER WRAPPER /////////////////////
///////////////////////////////////////////////////////////////

type RateLimiter struct {
	strategy RateLimitStrategy
}

func NewRateLimiter(strategy RateLimitStrategy) *RateLimiter {
	return &RateLimiter{strategy: strategy}
}

func (r *RateLimiter) Allow(key string) bool {
	return r.strategy.Allow(key)
}

///////////////////////////////////////////////////////////////
//////////////////////////// MAIN //////////////////////////////
///////////////////////////////////////////////////////////////

func main() {
	store := NewInMemoryStore()

	// Choose strategy dynamically
	strategy := NewTokenBucket(store, 5, 1) // 5 capacity, 1 token/sec
	// strategy := NewFixedWindow(store, 5, time.Second*10)
	// strategy := NewSlidingWindow(store, 5, time.Second*10)

	limiter := NewRateLimiter(strategy)

	for i := 0; i < 10; i++ {
		allowed := limiter.Allow("user1")
		fmt.Println("Request", i, "Allowed:", allowed)
		time.Sleep(300 * time.Millisecond)
	}
}
