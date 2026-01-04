package server

import (
	"fmt"
	"sync"
	"time"
)

// Server struct holds shared resources
type Server struct {
	mu              sync.RWMutex
	data            map[string]string
	requests        int
	statsByMethod   map[string]int
	errors          int
	shutdownCh      chan struct{}
	workerRunning   bool
	workerWaitGroup sync.WaitGroup
	shutdownOnce    sync.Once
}

// NewServer creates a new server instance
func NewServer() *Server {
	return &Server{
		data:          make(map[string]string),
		statsByMethod: make(map[string]int),
	}
}

// StartBackgroundWorker starts the background logging goroutine
func (s *Server) StartBackgroundWorker() {
	s.mu.Lock()
	if s.workerRunning {
		s.mu.Unlock()
		return
	}
	s.workerRunning = true
	s.shutdownCh = make(chan struct{})
	s.workerWaitGroup.Add(1)
	s.mu.Unlock()

	go func() {
		defer s.workerWaitGroup.Done()
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				s.logStatus()
			case <-s.shutdownCh:
				fmt.Println("Background worker stopped")
				return
			}
		}
	}()
}

// StopBackgroundWorker stops the background worker gracefully
func (s *Server) StopBackgroundWorker() {
	s.shutdownOnce.Do(func() {
		s.mu.Lock()
		if s.workerRunning && s.shutdownCh != nil {
			close(s.shutdownCh)
			s.workerRunning = false
		}
		s.mu.Unlock()
		s.workerWaitGroup.Wait()
	})
}

// logStatus logs server status to console
func (s *Server) logStatus() {
	s.mu.RLock()
	defer s.mu.RUnlock()

	fmt.Printf("[%s] Current requests: %d, Database size: %d, Errors: %d\n",
		time.Now().Format("15:04:05"),
		s.requests,
		len(s.data),
		s.errors)
}

// incrementRequestCount increments request counter and method stats
func (s *Server) incrementRequestCount(method string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.requests++
	s.statsByMethod[method]++
}

// incrementErrorCount increments error counter
func (s *Server) incrementErrorCount() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.errors++
}

// StoreData stores key-value pair in memory
func (s *Server) StoreData(key, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[key] = value
}

// GetData retrieves value by key
func (s *Server) GetData(key string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, exists := s.data[key]
	return value, exists
}

// GetAllData returns all data
func (s *Server) GetAllData() map[string]string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// Create a copy to avoid race conditions
	copy := make(map[string]string, len(s.data))
	for k, v := range s.data {
		copy[k] = v
	}
	return copy
}

// DeleteData deletes key from data
func (s *Server) DeleteData(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.data[key]; exists {
		delete(s.data, key)
		return true
	}
	return false
}

// GetStats returns server statistics
func (s *Server) GetStats() map[string]interface{} {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return map[string]interface{}{
		"total_requests": s.requests,
		"database_size":  len(s.data),
		"errors":         s.errors,
		"methods":        s.statsByMethod,
	}
}
