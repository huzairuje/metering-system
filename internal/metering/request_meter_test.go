package metering

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewRequestMeter(t *testing.T) {
	meter := NewRequestMeter(1000)
	assert.NotNil(t, meter)
	assert.Equal(t, int64(1000), meter.GetLimit())
	assert.Equal(t, int64(0), meter.GetTotal())
}

func TestRequestMeter_Increment(t *testing.T) {
	meter := NewRequestMeter(10)

	// First increment should succeed
	err := meter.Increment("/api/endpoint1")
	require.NoError(t, err)
	assert.Equal(t, int64(1), meter.GetCount("/api/endpoint1"))
	assert.Equal(t, int64(1), meter.GetTotal())

	// Multiple increments to same endpoint
	err = meter.Increment("/api/endpoint1")
	require.NoError(t, err)
	assert.Equal(t, int64(2), meter.GetCount("/api/endpoint1"))

	// Increment different endpoint
	err = meter.Increment("/api/endpoint2")
	require.NoError(t, err)
	assert.Equal(t, int64(1), meter.GetCount("/api/endpoint2"))
	assert.Equal(t, int64(3), meter.GetTotal())
}

func TestRequestMeter_LimitEnforcement(t *testing.T) {
	meter := NewRequestMeter(3)

	// Fill up to limit
	require.NoError(t, meter.Increment("/api/endpoint1"))
	require.NoError(t, meter.Increment("/api/endpoint1"))
	require.NoError(t, meter.Increment("/api/endpoint2"))

	// Next increment should fail
	err := meter.Increment("/api/endpoint3")
	assert.ErrorIs(t, err, ErrRequestLimitExceeded)
	assert.Equal(t, int64(3), meter.GetTotal())

	// Verify limit is reached
	assert.True(t, meter.IsLimitReached())
}

func TestRequestMeter_GetAllCounts(t *testing.T) {
	meter := NewRequestMeter(100)

	meter.Increment("/api/endpoint1")
	meter.Increment("/api/endpoint1")
	meter.Increment("/api/endpoint2")
	meter.Increment("/api/endpoint3")

	counts := meter.GetAllCounts()
	assert.Equal(t, int64(2), counts["/api/endpoint1"])
	assert.Equal(t, int64(1), counts["/api/endpoint2"])
	assert.Equal(t, int64(1), counts["/api/endpoint3"])

	// Verify it's a copy (modifying returned map doesn't affect meter)
	counts["/api/endpoint1"] = 999
	assert.Equal(t, int64(2), meter.GetCount("/api/endpoint1"))
}

func TestRequestMeter_Reset(t *testing.T) {
	meter := NewRequestMeter(100)

	meter.Increment("/api/endpoint1")
	meter.Increment("/api/endpoint2")
	assert.Equal(t, int64(2), meter.GetTotal())

	meter.Reset()
	assert.Equal(t, int64(0), meter.GetTotal())
	assert.Equal(t, int64(0), meter.GetCount("/api/endpoint1"))
	assert.Equal(t, int64(0), meter.GetCount("/api/endpoint2"))
}

func TestRequestMeter_Concurrent(t *testing.T) {
	meter := NewRequestMeter(10000)
	var wg sync.WaitGroup
	concurrentRequests := 100

	// Launch 100 goroutines, each incrementing 10 times
	for i := 0; i < concurrentRequests; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				meter.Increment("/api/endpoint1")
			}
		}(i)
	}

	wg.Wait()

	// Should have exactly 1000 requests (100 goroutines * 10 requests each)
	assert.Equal(t, int64(1000), meter.GetTotal())
	assert.Equal(t, int64(1000), meter.GetCount("/api/endpoint1"))
}

func TestRequestMeter_ConcurrentWithLimit(t *testing.T) {
	meter := NewRequestMeter(50)
	var wg sync.WaitGroup
	var successCount int64
	var failCount int64
	var mu sync.Mutex

	// Launch 100 goroutines trying to increment
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := meter.Increment("/api/test")
			mu.Lock()
			if err == nil {
				successCount++
			} else {
				failCount++
			}
			mu.Unlock()
		}()
	}

	wg.Wait()

	// Should have exactly 50 successful increments
	assert.Equal(t, int64(50), successCount)
	assert.Equal(t, int64(50), failCount)
	assert.Equal(t, int64(50), meter.GetTotal())
	assert.True(t, meter.IsLimitReached())
}

func TestRequestMeter_MultipleEndpointsConcurrent(t *testing.T) {
	meter := NewRequestMeter(1000)
	var wg sync.WaitGroup
	endpoints := []string{"/api/endpoint1", "/api/endpoint2", "/api/endpoint3"}

	// Each endpoint gets 100 requests from 10 goroutines
	for _, endpoint := range endpoints {
		for i := 0; i < 10; i++ {
			wg.Add(1)
			go func(ep string) {
				defer wg.Done()
				for j := 0; j < 10; j++ {
					meter.Increment(ep)
				}
			}(endpoint)
		}
	}

	wg.Wait()

	// Each endpoint should have 100 requests
	for _, endpoint := range endpoints {
		assert.Equal(t, int64(100), meter.GetCount(endpoint))
	}

	// Total should be 300
	assert.Equal(t, int64(300), meter.GetTotal())
}

func TestRequestMeter_ZeroLimit(t *testing.T) {
	meter := NewRequestMeter(0)

	err := meter.Increment("/api/endpoint1")
	assert.ErrorIs(t, err, ErrRequestLimitExceeded)
	assert.Equal(t, int64(0), meter.GetTotal())
}
