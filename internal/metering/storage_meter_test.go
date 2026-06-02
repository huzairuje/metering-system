package metering

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewStorageMeter(t *testing.T) {
	meter := NewStorageMeter(1024 * 1024 * 1024) // 1GB
	assert.NotNil(t, meter)
	assert.Equal(t, int64(1024*1024*1024), meter.GetLimit())
	assert.Equal(t, int64(0), meter.GetUsed())
}

func TestStorageMeter_Add(t *testing.T) {
	meter := NewStorageMeter(1000)

	// Add first file
	err := meter.Add("file1.txt", 100)
	require.NoError(t, err)
	assert.Equal(t, int64(100), meter.GetUsed())

	size, exists := meter.GetFileSize("file1.txt")
	assert.True(t, exists)
	assert.Equal(t, int64(100), size)

	// Add second file
	err = meter.Add("file2.txt", 200)
	require.NoError(t, err)
	assert.Equal(t, int64(300), meter.GetUsed())

	// Update existing file (should replace old size)
	err = meter.Add("file1.txt", 150)
	require.NoError(t, err)
	assert.Equal(t, int64(350), meter.GetUsed()) // 150 + 200
}

func TestStorageMeter_LimitEnforcement(t *testing.T) {
	meter := NewStorageMeter(500)

	// Add files up to near limit
	require.NoError(t, meter.Add("file1.txt", 200))
	require.NoError(t, meter.Add("file2.txt", 200))
	assert.Equal(t, int64(400), meter.GetUsed())

	// Try to exceed limit
	err := meter.Add("file3.txt", 200)
	assert.ErrorIs(t, err, ErrStorageLimitExceeded)
	assert.Equal(t, int64(400), meter.GetUsed())

	// Adding within limit should work
	err = meter.Add("file3.txt", 100)
	require.NoError(t, err)
	assert.Equal(t, int64(500), meter.GetUsed())
	assert.True(t, meter.IsLimitReached())
}

func TestStorageMeter_CanAdd(t *testing.T) {
	meter := NewStorageMeter(1000)

	assert.True(t, meter.CanAdd(500))
	assert.True(t, meter.CanAdd(1000))
	assert.False(t, meter.CanAdd(1001))

	meter.Add("file1.txt", 600)
	assert.True(t, meter.CanAdd(400))
	assert.False(t, meter.CanAdd(401))
}

func TestStorageMeter_Remove(t *testing.T) {
	meter := NewStorageMeter(1000)

	meter.Add("file1.txt", 100)
	meter.Add("file2.txt", 200)
	assert.Equal(t, int64(300), meter.GetUsed())

	// Remove file
	meter.Remove("file1.txt")
	assert.Equal(t, int64(200), meter.GetUsed())

	size, exists := meter.GetFileSize("file1.txt")
	assert.False(t, exists)
	assert.Equal(t, int64(0), size)

	// Remove non-existent file (should be no-op)
	meter.Remove("nonexistent.txt")
	assert.Equal(t, int64(200), meter.GetUsed())
}

func TestStorageMeter_GetRemainingSpace(t *testing.T) {
	meter := NewStorageMeter(1000)

	assert.Equal(t, int64(1000), meter.GetRemainingSpace())

	meter.Add("file1.txt", 300)
	assert.Equal(t, int64(700), meter.GetRemainingSpace())

	meter.Add("file2.txt", 700)
	assert.Equal(t, int64(0), meter.GetRemainingSpace())
}

func TestStorageMeter_GetAllFiles(t *testing.T) {
	meter := NewStorageMeter(1000)

	meter.Add("file1.txt", 100)
	meter.Add("file2.txt", 200)
	meter.Add("file3.txt", 300)

	files := meter.GetAllFiles()
	assert.Equal(t, 3, len(files))
	assert.Equal(t, int64(100), files["file1.txt"])
	assert.Equal(t, int64(200), files["file2.txt"])
	assert.Equal(t, int64(300), files["file3.txt"])

	// Verify it's a copy
	files["file1.txt"] = 999
	size, _ := meter.GetFileSize("file1.txt")
	assert.Equal(t, int64(100), size)
}

func TestStorageMeter_Reset(t *testing.T) {
	meter := NewStorageMeter(1000)

	meter.Add("file1.txt", 100)
	meter.Add("file2.txt", 200)
	assert.Equal(t, int64(300), meter.GetUsed())

	meter.Reset()
	assert.Equal(t, int64(0), meter.GetUsed())
	assert.Equal(t, 0, len(meter.GetAllFiles()))
}

func TestStorageMeter_Concurrent(t *testing.T) {
	meter := NewStorageMeter(100000)
	var wg sync.WaitGroup
	concurrentWrites := 100

	// Launch 100 goroutines, each adding a 100-byte file
	for i := 0; i < concurrentWrites; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			filename := "file" + string(rune('A'+id%26)) + ".txt"
			meter.Add(filename, 100)
		}(i)
	}

	wg.Wait()

	// Total should be consistent (some files may be overwritten due to name collision)
	used := meter.GetUsed()
	assert.Greater(t, used, int64(0))
	assert.LessOrEqual(t, used, int64(100000))
}

func TestStorageMeter_ConcurrentWithLimit(t *testing.T) {
	meter := NewStorageMeter(5000)
	var wg sync.WaitGroup
	var successCount int64
	var failCount int64
	var mu sync.Mutex

	// Launch 100 goroutines trying to add 100-byte files
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			filename := "file" + string(rune('0'+id))
			err := meter.Add(filename, 100)
			mu.Lock()
			if err == nil {
				successCount++
			} else {
				failCount++
			}
			mu.Unlock()
		}(i)
	}

	wg.Wait()

	// Should have exactly 50 successful additions
	assert.Equal(t, int64(50), successCount)
	assert.Equal(t, int64(50), failCount)
	assert.Equal(t, int64(5000), meter.GetUsed())
}

func TestStorageMeter_ZeroLimit(t *testing.T) {
	meter := NewStorageMeter(0)

	err := meter.Add("file1.txt", 1)
	assert.ErrorIs(t, err, ErrStorageLimitExceeded)
	assert.Equal(t, int64(0), meter.GetUsed())
}

func TestStorageMeter_ReplaceFile(t *testing.T) {
	meter := NewStorageMeter(1000)

	// Add initial file
	meter.Add("file.txt", 300)
	assert.Equal(t, int64(300), meter.GetUsed())

	// Replace with larger file
	err := meter.Add("file.txt", 500)
	require.NoError(t, err)
	assert.Equal(t, int64(500), meter.GetUsed())

	// Replace with smaller file
	err = meter.Add("file.txt", 200)
	require.NoError(t, err)
	assert.Equal(t, int64(200), meter.GetUsed())
}
