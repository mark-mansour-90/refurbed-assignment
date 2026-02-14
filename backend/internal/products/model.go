package products

type Metadata struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	BasePrice float64 `json:"base_price"`
	ImageURL  string  `json:"image_url"`
}

type Details struct {
	ID              string   `json:"id"`
	DiscountPercent int      `json:"discount_percent"`
	Bestseller      bool     `json:"bestseller"`
	Colors          []string `json:"colors"`
	Stock           int      `json:"stock"`
}

type Product struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	Price           float64  `json:"price"`
	DiscountPercent int      `json:"discount_percent"`
	Bestseller      bool     `json:"bestseller"`
	Colors          []string `json:"colors"`
	ImageURL        string   `json:"image_url"`
	Stock           int      `json:"stock"`
	Popularity      int      `json:"popularity"` // bonus
}

type ListResponse struct {
	Items      []Product `json:"items"`
	Total      int       `json:"total"`
	Offset     int       `json:"offset"`
	Limit      int       `json:"limit"`
	CacheStamp string    `json:"cache_updated_at"`
}
