package store

import (
	"encoding/json"
	"os"
	"errors"
	"net/http"
	"strings"

	"assignment-backend/internal/products"
)

type JSONStore struct {
	MetadataPath string
	DetailsPath  string
}

type PopularityItem struct {
	ID   string `json:"id"`
	Rank int    `json:"rank"`
}

func NewJSONStore(metadataPath, detailsPath string) *JSONStore {
	return &JSONStore{
		MetadataPath: metadataPath,
		DetailsPath:  detailsPath,
	}
}

func (s *JSONStore) LoadMetadata() ([]products.Metadata, error) {
	return loadJSON[products.Metadata](s.MetadataPath)
}

func (s *JSONStore) LoadDetails() ([]products.Details, error) {
	return loadJSON[products.Details](s.DetailsPath)
}

func loadJSON[T any](path string) ([]T, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var out []T
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, err
	}

	return out, nil
}

func FetchPopularity(client *http.Client, url string) (map[string]int, error) {
	url = strings.TrimSpace(url)
	if url == "" {
		return map[string]int{}, nil
	}

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, errors.New("popularity source returned non-2xx status")
	}

	var items []PopularityItem
	if err := json.NewDecoder(resp.Body).Decode(&items); err != nil {
		return nil, err
	}

	out := make(map[string]int, len(items))
	for _, it := range items {
		id := strings.TrimSpace(it.ID)
		if id == "" {
			continue
		}
		out[id] = it.Rank
	}
	return out, nil
}
