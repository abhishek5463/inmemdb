package api

import (
	"encoding/json"
	"net/http"

	"github.com/abhishek5463/inmemdb/service"
	"github.com/gorilla/mux"
)

type Handler struct {
	svc service.Service
}

func NewHandler(s service.Service) *Handler {
	return &Handler{
		svc: s,
	}
}

func (h *Handler) UpsertHandler(w http.ResponseWriter, r *http.Request) {
	// Implementation for handling upsert requests
	var req struct {
		Key string      `json:"key"`
		Val interface{} `json:"value"`
		TTL int64       `json:"ttl"`
	}
	// Parse request body to get key, value, and TTL
	// Call h.svc.Upsert with parsed values
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	err = h.svc.Upsert(req.Key, req.Val, req.TTL)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})

}

func (h *Handler) GetHandler(w http.ResponseWriter, r *http.Request) {
	// Implementation for handling get requests
	key := mux.Vars(r)["key"]
	val, ttl, err := h.svc.Get(key)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"key":   key,
		"value": val,
		"ttl":   ttl,
	})
}

func (h *Handler) DeleteHandler(w http.ResponseWriter, r *http.Request) {
	// Implementation for handling delete requests
	key := mux.Vars(r)["key"]
	err := h.svc.Delete(key)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "deleted"})
}
