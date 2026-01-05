package server

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"assignment2/internal/model"
	"assignment2/internal/store"
)

type Server struct {
	store          *store.Store[string, string]
	mux            *http.ServeMux
	requestCounter int64
	startTime      time.Time
}

func NewServer(st *store.Store[string, string]) *Server {
	s := &Server{
		store:     st,
		mux:       http.NewServeMux(),
		startTime: time.Now(),
	}
	s.routes()
	return s
}

func (s *Server) routes() {
	s.mux.HandleFunc("/data", s.handleData)
	s.mux.HandleFunc("/data/", s.handleDataByKey)
	s.mux.HandleFunc("/stats", s.handleStats)
}

func (s *Server) Handler() http.Handler {
	return s.mux
}

// --- Methods ---

func (s *Server) incRequests() {
	atomic.AddInt64(&s.requestCounter, 1)
}

func (s *Server) handleData(w http.ResponseWriter, r *http.Request) {
	s.incRequests()
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodPost:
		var req model.DataRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		if req.Key == "" || req.Value == "" {
			http.Error(w, "key and value required", http.StatusBadRequest)
			return
		}
		s.store.Set(req.Key, req.Value)
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(req)

	case http.MethodGet:
		_ = json.NewEncoder(w).Encode(s.store.Snapshot())

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleDataByKey(w http.ResponseWriter, r *http.Request) {
	s.incRequests()
	w.Header().Set("Content-Type", "application/json")
	_ = r // чтобы убрать предупреждение Unused parameter

	key := strings.TrimPrefix(r.URL.Path, "/data/")
	if key == "" {
		http.Error(w, "key required", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		val, ok := s.store.Get(key)
		if !ok {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]string{key: val})

	case http.MethodDelete:
		if !s.store.Delete(key) {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"deleted": key})

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	s.incRequests()
	w.Header().Set("Content-Type", "application/json")
	_ = r // убрать предупреждение Unused parameter

	resp := map[string]interface{}{
		"requests":       atomic.LoadInt64(&s.requestCounter),
		"keys":           s.store.Len(),
		"uptime_seconds": int(time.Since(s.startTime).Seconds()),
	}
	_ = json.NewEncoder(w).Encode(resp)
}

func (s *Server) Requests() int64 {
	return atomic.LoadInt64(&s.requestCounter)
}
