package metering

import (
	"errors"
	"sync"
)

var (
	// ErrRequestLimitExceeded is returned when the total request limit is exceeded
	ErrRequestLimitExceeded = errors.New("request limit exceeded")
)

// RequestMeter tracks API requests with thread-safe operations
type RequestMeter struct {
	mu     sync.RWMutex
	counts map[string]int64 // endpoint -> count
	total  int64            // total requests across all endpoints
	limit  int64            // maximum allowed requests
}

// NewRequestMeter creates a new RequestMeter with the specified limit
func NewRequestMeter(limit int64) *RequestMeter {
	return &RequestMeter{
		counts: make(map[string]int64),
		limit:  limit,
	}
}

// Increment increments the counter for a specific endpoint
// Returns error if limit would be exceeded
func (rm *RequestMeter) Increment(endpoint string) error {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	if rm.total >= rm.limit {
		return ErrRequestLimitExceeded
	}

	rm.counts[endpoint]++
	rm.total++
	return nil
}

// GetCount returns the request count for a specific endpoint
func (rm *RequestMeter) GetCount(endpoint string) int64 {
	rm.mu.RLock()
	defer rm.mu.RUnlock()
	return rm.counts[endpoint]
}

// GetTotal returns the total number of requests across all endpoints
func (rm *RequestMeter) GetTotal() int64 {
	rm.mu.RLock()
	defer rm.mu.RUnlock()
	return rm.total
}

// GetAllCounts returns a copy of all endpoint counts
func (rm *RequestMeter) GetAllCounts() map[string]int64 {
	rm.mu.RLock()
	defer rm.mu.RUnlock()

	counts := make(map[string]int64, len(rm.counts))
	for k, v := range rm.counts {
		counts[k] = v
	}
	return counts
}

// GetLimit returns the configured request limit
func (rm *RequestMeter) GetLimit() int64 {
	rm.mu.RLock()
	defer rm.mu.RUnlock()
	return rm.limit
}

// IsLimitReached checks if the request limit has been reached
func (rm *RequestMeter) IsLimitReached() bool {
	rm.mu.RLock()
	defer rm.mu.RUnlock()
	return rm.total >= rm.limit
}

// Reset resets all counters (useful for testing)
func (rm *RequestMeter) Reset() {
	rm.mu.Lock()
	defer rm.mu.Unlock()
	rm.counts = make(map[string]int64)
	rm.total = 0
}
