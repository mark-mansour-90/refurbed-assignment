package products

import (
	"sort"
	"strings"
	"math"
)

// Merge joins metadata + details by ID and returns a deterministic list.
// This is the expensive step and should be cached as a snapshot.
func Merge(metadata []Metadata, details []Details, popularityByID map[string]int) []Product {
	detailsByID := make(map[string]Details, len(details))
	for _, d := range details {
		detailsByID[strings.TrimSpace(d.ID)] = normalizeDetails(d)
	}

	out := make([]Product, 0, len(metadata))
	for _, m := range metadata {
		m = normalizeMetadata(m)

		d, ok := detailsByID[m.ID]
		if !ok {
			continue
		}

		popularity := 0
		if popularityByID != nil {
			popularity = popularityByID[m.ID]
		}

		out = append(out, Product{
			ID:              m.ID,
			Name:            m.Name,
			Price:           applyDiscount(m.BasePrice, d.DiscountPercent),
			DiscountPercent: d.DiscountPercent,
			Bestseller:      d.Bestseller,
			Colors:          d.Colors,
			ImageURL:        m.ImageURL,
			Stock:           d.Stock,
			Popularity:      popularity,
		})
	}

	// Deterministic ordering keeps offset/limit pagination stable.
	sort.Slice(out, func(i, j int) bool {
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})

	return out
}

func FilterAndPaginate(all []Product, q Query) (items []Product, total int) {
	search := strings.ToLower(strings.TrimSpace(q.Search))

	filtered := make([]Product, 0, len(all))
	for _, p := range all {
		if search != "" && !strings.Contains(strings.ToLower(p.Name), search) {
			continue
		}
		if q.Color != "" && !containsString(p.Colors, q.Color) {
			continue
		}
		if q.Bestseller != nil && p.Bestseller != *q.Bestseller {
			continue
		}
		if q.MinPrice != nil && p.Price < *q.MinPrice {
			continue
		}
		if q.MaxPrice != nil && p.Price > *q.MaxPrice {
			continue
		}
		filtered = append(filtered, p)
	}

	switch q.Sort {
		case "popularity_desc":
			sort.SliceStable(filtered, func(i, j int) bool {
				if filtered[i].Popularity == filtered[j].Popularity {
					return strings.ToLower(filtered[i].Name) < strings.ToLower(filtered[j].Name)
				}
				return filtered[i].Popularity > filtered[j].Popularity
			})
		case "popularity_asc":
			sort.SliceStable(filtered, func(i, j int) bool {
				if filtered[i].Popularity == filtered[j].Popularity {
					return strings.ToLower(filtered[i].Name) < strings.ToLower(filtered[j].Name)
				}
				return filtered[i].Popularity < filtered[j].Popularity
			})
	}

	total = len(filtered)
	if q.Offset >= total {
		return []Product{}, total
	}

	end := q.Offset + q.Limit
	if end > total {
		end = total
	}

	return filtered[q.Offset:end], total
}

func applyDiscount(basePrice float64, discountPercent int) float64 {
	switch {
	case discountPercent <= 0:
		return basePrice
	case discountPercent >= 100:
		return 0
	default:
		discounted := basePrice * (1 - float64(discountPercent)/100.0)
		return math.Round(discounted*100) / 100 // round to 2 decimals
	}
}

func normalizeMetadata(m Metadata) Metadata {
	m.ID = strings.TrimSpace(m.ID)
	m.Name = strings.TrimSpace(m.Name)
	m.ImageURL = strings.TrimSpace(m.ImageURL)
	return m
}

func normalizeDetails(d Details) Details {
	d.ID = strings.TrimSpace(d.ID)
	for i := range d.Colors {
		d.Colors[i] = strings.ToLower(strings.TrimSpace(d.Colors[i]))
	}
	return d
}

func containsString(values []string, target string) bool {
	for _, v := range values {
		if v == target {
			return true
		}
	}
	return false
}
