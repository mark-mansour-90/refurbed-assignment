package main

import (
	"encoding/json"
	"log"
	"net/http"
)

type PopularityItem struct {
	ID   string `json:"id"`
	Rank int    `json:"rank"`
}

func main() {
	http.HandleFunc("/popularity", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode([]PopularityItem{
			{ID: "p1", Rank: 100},
			{ID: "p2", Rank: 10},
			{ID: "p3", Rank: 90},
			{ID: "p4", Rank: 30},
		})
	})

	log.Println("popularity mock on http://localhost:9090/popularity")
	log.Fatal(http.ListenAndServe(":9090", nil))
}