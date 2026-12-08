package store

type ListParams struct {
	Query       string
	Destination string
	Type        string
	Sort        string // "popularity", "price" or "stock"
	Desc        bool
	Page        int
	Size        int
}
