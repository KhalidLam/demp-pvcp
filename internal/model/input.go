package model

type ResidenceInput struct {
	Name            string               `json:"name"`
	Destination     string               `json:"destination"`
	Description     *string              `json:"description"`
	PopularityIndex int                  `json:"popularity_index"`
	Price           int                  `json:"price"`
	PricePromo      *int                 `json:"price_promo"`
	Accommodations  []AccommodationInput `json:"accommodations"`
}

type AccommodationInput struct {
	Name        string   `json:"name"`
	Type        string   `json:"type"`
	Stock       int      `json:"stock"`
	MaxCapacity int      `json:"max_capacity"`
	Photos      []string `json:"photos"`
}

type ResidencePatch struct {
	Name            *string `json:"name"`
	Destination     *string `json:"destination"`
	Description     *string `json:"description"`
	PopularityIndex *int    `json:"popularity_index"`
	Price           *int    `json:"price"`
	PricePromo      *int    `json:"price_promo"`
}
