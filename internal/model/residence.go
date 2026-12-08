package model

type Residence struct {
	ID              int64           `json:"id" db:"id"`
	Name            string          `json:"name" db:"name"`
	Price           int             `json:"price" db:"price"`
	PromoPrice      *int            `json:"price_promo" db:"price_promo"`
	Destination     string          `json:"destination" db:"destination"`
	Description     *string         `json:"description" db:"description"`
	PopularityIndex int             `json:"popularity_index" db:"popularity_index"`
	Accommodations  []Accommodation `json:"accommodations" db:"-"`
}

type ResidenceCard struct {
	ID              int64   `json:"id" db:"id"`
	Name            string  `json:"name" db:"name"`
	Destination     string  `json:"destination" db:"destination"`
	PopularityIndex int     `json:"popularity_index" db:"popularity_index"`
	Price           int     `json:"price" db:"price"`
	PromoPrice      *int    `json:"price_promo" db:"price_promo"`
	EffectivePrice  int     `json:"effective_price" db:"effective_price"`
	TotalStock      int     `json:"total_stock" db:"total_stock"`
	MainPhoto       *string `json:"main_photo" db:"main_photo"`
}

type Accommodation struct {
	ID          int64   `json:"id" db:"id"`
	Name        string  `json:"name" db:"name"`
	Type        string  `json:"type" db:"type"`
	Stock       int     `json:"stock" db:"stock"`
	MaxCapacity int     `json:"max_capacity" db:"max_capacity"`
	Photos      []Photo `json:"photos" db:"-"`
}

type Photo struct {
	URL      string `json:"url" db:"url"`
	Position int    `json:"position" db:"position"`
}
