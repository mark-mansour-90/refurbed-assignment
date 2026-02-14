package products

import (
	"encoding/json"
	"net/http"
	"time"
)

type Snapshot interface {
	Load() ([]Product, bool)
	LastUpdated() time.Time
}

type Handler struct {
	Snapshot Snapshot
}

func (h Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	all, ok := h.Snapshot.Load()
	if !ok {
		http.Error(w, "cache not ready", http.StatusServiceUnavailable)
		return
	}

	q, err := ParseQuery(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	items, total := FilterAndPaginate(all, q)
	cacheStamp := h.Snapshot.LastUpdated().UTC().Format(time.RFC3339)

	resp := ListResponse{
		Items:      items,
		Total:      total,
		Offset:     q.Offset,
		Limit:      q.Limit,
		CacheStamp: cacheStamp,
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Cache-Updated-At", cacheStamp)
	_ = json.NewEncoder(w).Encode(resp)
}
