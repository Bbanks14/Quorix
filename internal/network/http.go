package network

import (
	"encoding/json"
	"log"
	"net/http"

	store "github.com/Bbanks14/Quorix/internal/storage"
)

type HTTPServer struct {
	store *store.DistributedKVStore
	port  string
}

func NewHTTPServer(store *store.DistributedKVStore, port string) *HTTPServer {
	return &HTTPServer{
		store: store,
		port:  port,
	}
}

/* List of Handlers */
func (s *HTTPServer) handleGet(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	key := r.URL.Query().Get("key")
	if key == "" {
		http.Error(w, "missing parameter: 'key'", http.StatusBadRequest)
	}

	value, exists := s.store.Get(key)
	if !exists {
		http.Error(w, "key not found", http.StatusNotFound)
		return
	}

	nodeName := s.store.GetHashRing().GetNode(key)
	response := map[string]interface{}{
		"key":   key,
		"value": value,
		"node":  nodeName,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (s *HTTPServer) handleSet(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	if req.Key == "" {
		http.Error(w, "missing 'key' field", http.StatusBadRequest)
		return
	}

	ok := s.store.Set(req.Key, req.Value)
	if !ok {
		http.Error(w, "failed to set key", http.StatusInternalServerError)
		return
	}

	nodeName := s.store.GetHashRing().GetNode(req.Key)
	response := map[string]interface{}{
		"status": "success",
		"key":    req.Key,
		"node":   nodeName,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (s *HTTPServer) handleDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "method not allowed", http.StatusBadRequest)
		return
	}

	key := r.URL.Query().Get("key")
	if key == "" {
		http.Error(w, "missing 'key' parameter", http.StatusBadRequest)
		return
	}

	success := s.store.Delete(key)
	response := map[string]interface{}{
		"status":  "success",
		"key":     key,
		"deleted": success,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (s *HTTPServer) handleAddNode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Node string `json:"node"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	if req.Node == "" {
		http.Error(w, "missing 'node' field", http.StatusBadRequest)
		return
	}

	s.store.AddNode(req.Node)

	response := map[string]interface{}{
		"status": "success",
		"node":   req.Node,
		"nodes":  s.store.GetHashRing().GetNodes(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (s *HTTPServer) handleRemoveNode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	node := r.URL.Query().Get("node")
	if node == "" {
		http.Error(w, "missing 'node' parameter", http.StatusBadRequest)
		return
	}

	s.store.RemoveNode(node)

	response := map[string]interface{}{
		"status": "success",
		"node":   node,
		"nodes":  s.store.GetHashRing().GetNodes(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (s *HTTPServer) handleStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	stats := s.store.GetStats()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

func (s *HTTPServer) handleHealth(w http.ResponseWriter, r *http.Request) {
	hashRing := s.store.GetHashRing()

	response := map[string]string{
		"status":    "healthy",
		"algorithm": hashRing.GetAlgorithm().String(),
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (s *HTTPServer) Start() {
	http.HandleFunc("/get", s.handleGet)
	http.HandleFunc("/set", s.handleSet)
	http.HandleFunc("/delete", s.handleDelete)
	http.HandleFunc("/nodes/add", s.handleAddNode)
	http.HandleFunc("/nodes/remove", s.handleRemoveNode)
	http.HandleFunc("/stats", s.handleStats)
	http.HandleFunc("/health", s.handleHealth)

	log.Printf("Server starting on port %s", s.port)

	hashRing := s.store.GetHashRing()
	log.Printf("Hash algorithm: %s", hashRing.GetAlgorithm().String())
	log.Printf("Virtual nodes per physical node: %d", hashRing.GetReplicas())
	log.Fatal(http.ListenAndServe(":"+s.port, nil))
}
