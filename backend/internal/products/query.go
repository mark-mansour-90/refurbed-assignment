package products

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
)

type Query struct {
	Search     string
	Color      string
	Bestseller *bool
	MinPrice   *float64
	MaxPrice   *float64
	Offset     int
	Limit      int
	Sort       string
}

func ParseQuery(r *http.Request) (Query, error) {
	values := r.URL.Query()

	search := strings.TrimSpace(values.Get("search"))
	color := strings.ToLower(strings.TrimSpace(values.Get("color")))

	var bestseller *bool
	if raw := strings.TrimSpace(values.Get("bestseller")); raw != "" {
		v, err := strconv.ParseBool(raw)
		if err != nil {
			return Query{}, errors.New("invalid bestseller: must be true/false")
		}
		bestseller = &v
	}

	var minPrice *float64
	if raw := strings.TrimSpace(values.Get("minPrice")); raw != "" {
		v, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			return Query{}, errors.New("invalid minPrice: must be a number")
		}
		minPrice = &v
	}

	var maxPrice *float64
	if raw := strings.TrimSpace(values.Get("maxPrice")); raw != "" {
		v, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			return Query{}, errors.New("invalid maxPrice: must be a number")
		}
		maxPrice = &v
	}

	offset := 0
	if raw := strings.TrimSpace(values.Get("offset")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 0 {
			return Query{}, errors.New("invalid offset: must be a non-negative integer")
		}
		offset = v
	}

	limit := 12
	if raw := strings.TrimSpace(values.Get("limit")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v <= 0 || v > 100 {
			return Query{}, errors.New("invalid limit: must be an integer between 1 and 100")
		}
		limit = v
	}

	sortBy := strings.ToLower(strings.TrimSpace(values.Get("sort")))

	return Query{
		Search:     search,
		Color:      color,
		Bestseller: bestseller,
		MinPrice:   minPrice,
		MaxPrice:   maxPrice,
		Offset:     offset,
		Limit:      limit,
		Sort:       sortBy,
	}, nil
}
