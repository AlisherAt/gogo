package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// PostDataHandler handles POST /data requests
func (s *Server) PostDataHandler(w http.ResponseWriter, r *http.Request) {
	s.incrementRequestCount("POST")

	// Check content type (allow charset suffix)
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		s.incrementErrorCount()
		http.Error(w, "Content-Type must be application/json", http.StatusUnsupportedMediaType)
		return
	}

	// Parse JSON body
	var requestData map[string]string
	if err := json.NewDecoder(r.Body).Decode(&requestData); err != nil {
		s.incrementErrorCount()
		http.Error(w, "Invalid JSON format", http.StatusBadRequest)
		return
	}

	// Store each key-value pair
	for key, value := range requestData {
		s.StoreData(key, value)
	}

	// Send response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Data stored successfully",
	})
}

// GetDataHandler handles GET /data requests
func (s *Server) GetDataHandler(w http.ResponseWriter, r *http.Request) {
	s.incrementRequestCount("GET")

	data := s.GetAllData()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

// DeleteDataHandler handles DELETE /data/{key} requests
func (s *Server) DeleteDataHandler(w http.ResponseWriter, r *http.Request) {
	s.incrementRequestCount("DELETE")

	// extract key from URL path: /data/{key}
	key := strings.TrimPrefix(r.URL.Path, "/data/")
	if key == "" {
		s.incrementErrorCount()
		http.Error(w, "Key parameter is required", http.StatusBadRequest)
		return
	}

	if deleted := s.DeleteData(key); !deleted {
		s.incrementErrorCount()
		http.Error(w, fmt.Sprintf("Key '%s' not found", key), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": fmt.Sprintf("Key '%s' deleted successfully", key),
	})
}

// StatsHandler handles GET /stats requests
func (s *Server) StatsHandler(w http.ResponseWriter, r *http.Request) {
	s.incrementRequestCount("GET")

	stats := s.GetStats()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}
