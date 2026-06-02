package metering

import (
	"errors"
	"sync"
)

var (
	// ErrStorageLimitExceeded is returned when the storage limit is exceeded
	ErrStorageLimitExceeded = errors.New("storage limit exceeded")
)

// StorageMeter tracks file storage usage with thread-safe operations
type StorageMeter struct {
	mu    sync.RWMutex
	used  int64            // total bytes used
	limit int64            // maximum allowed bytes
	files map[string]int64 // filename -> size in bytes
}

// NewStorageMeter creates a new StorageMeter with the specified limit in bytes
func NewStorageMeter(limitBytes int64) *StorageMeter {
	return &StorageMeter{
		files: make(map[string]int64),
		limit: limitBytes,
	}
}

// Add adds a file's size to the storage meter
// Returns error if adding would exceed the limit
func (sm *StorageMeter) Add(filename string, sizeBytes int64) error {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	newTotal := sm.used + sizeBytes
	if newTotal > sm.limit {
		return ErrStorageLimitExceeded
	}

	// If file exists, subtract old size first
	if oldSize, exists := sm.files[filename]; exists {
		sm.used -= oldSize
	}

	sm.files[filename] = sizeBytes
	sm.used += sizeBytes
	return nil
}

// CanAdd checks if a file of the given size can be added without exceeding limit
func (sm *StorageMeter) CanAdd(sizeBytes int64) bool {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	return (sm.used + sizeBytes) <= sm.limit
}

// Remove removes a file from the storage meter
func (sm *StorageMeter) Remove(filename string) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	if size, exists := sm.files[filename]; exists {
		sm.used -= size
		delete(sm.files, filename)
	}
}

// GetUsed returns the total storage used in bytes
func (sm *StorageMeter) GetUsed() int64 {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	return sm.used
}

// GetLimit returns the storage limit in bytes
func (sm *StorageMeter) GetLimit() int64 {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	return sm.limit
}

// GetFileSize returns the size of a specific file
func (sm *StorageMeter) GetFileSize(filename string) (int64, bool) {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	size, exists := sm.files[filename]
	return size, exists
}

// GetAllFiles returns a copy of all tracked files and their sizes
func (sm *StorageMeter) GetAllFiles() map[string]int64 {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	files := make(map[string]int64, len(sm.files))
	for k, v := range sm.files {
		files[k] = v
	}
	return files
}

// GetRemainingSpace returns the available storage space in bytes
func (sm *StorageMeter) GetRemainingSpace() int64 {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	remaining := sm.limit - sm.used
	if remaining < 0 {
		return 0
	}
	return remaining
}

// IsLimitReached checks if the storage limit has been reached
func (sm *StorageMeter) IsLimitReached() bool {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	return sm.used >= sm.limit
}

// Reset resets all storage tracking (useful for testing)
func (sm *StorageMeter) Reset() {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	sm.files = make(map[string]int64)
	sm.used = 0
}
