package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"assignment-backend/internal/cache"
	"assignment-backend/internal/products"
	"assignment-backend/internal/store"
)

type snapshotAdapter struct {
	snapshot *cache.Snapshot[[]products.Product]
}

func (a snapshotAdapter) Load() ([]products.Product, bool) { return a.snapshot.Load() }
func (a snapshotAdapter) LastUpdated() time.Time           { return a.snapshot.LastUpdated() }

func main() {
	mux := http.NewServeMux()

	// Health check endpoint
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})

	dataStore := store.NewJSONStore("data/metadata.json", "data/details.json")

	// --- Popularity snapshot must be created BEFORE we read from it ---
	popularityURL := os.Getenv("POPULARITY_URL")
	httpClient := &http.Client{Timeout: 2 * time.Second}

	popularitySnapshot := cache.NewSnapshot[map[string]int](30 * time.Second)

	initialPopularity, err := store.FetchPopularity(httpClient, popularityURL)
	if err != nil {
		log.Println("initial popularity fetch failed:", err)
		initialPopularity = map[string]int{}
	}
	popularitySnapshot.Store(initialPopularity)

	popularitySnapshot.StartRefresh(
		func() (map[string]int, error) {
			return store.FetchPopularity(httpClient, popularityURL)
		},
		func(err error) {
			log.Println("popularity refresh failed:", err)
		},
	)

	// --- Products snapshot ---
	productSnapshot := cache.NewSnapshot[[]products.Product](30 * time.Second)

	popularityByID, _ := popularitySnapshot.Load()

	initialProducts, err := refreshSnapshot(dataStore, popularityByID)
	if err != nil {
		log.Fatal("initial products load failed:", err)
	}
	productSnapshot.Store(initialProducts)

	productSnapshot.StartRefresh(
		func() ([]products.Product, error) {
			pop, _ := popularitySnapshot.Load()
			return refreshSnapshot(dataStore, pop)
		},
		func(err error) {
			log.Println("products refresh failed:", err)
		},
	)

	mux.Handle("/products", products.Handler{
		Snapshot: snapshotAdapter{snapshot: productSnapshot},
	})

	cwd, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}

	staticPath := filepath.Join(cwd, "static")
	fileServer := http.FileServer(http.Dir(staticPath))
	mux.Handle("/static/", http.StripPrefix("/static/", fileServer))

	log.Println("Server starting on http://localhost:8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}

func refreshSnapshot(dataStore *store.JSONStore, popularityByID map[string]int) ([]products.Product, error) {
	metadata, err := dataStore.LoadMetadata()
	if err != nil {
		return nil, err
	}

	details, err := dataStore.LoadDetails()
	if err != nil {
		return nil, err
	}

	return products.Merge(metadata, details, popularityByID), nil
}
