package api

import (
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/KhalidLam/demp-pvcp/internal/store"
)

const (
	defaultSort     = "popularity"
	defaultPage     = 1
	defaultPageSize = 50
	maxPageSize     = 100
)

var sortDefaultDesc = map[string]bool{
	"popularity": true,
	"price":      false,
	"stock":      true,
}

var validTypes = map[string]bool{
	"cottage": true,
	"special": true,
}

func parseListParams(q url.Values) (store.ListParams, error) {
	p := store.ListParams{
		Query:       strings.TrimSpace(q.Get("q")),
		Destination: strings.TrimSpace(q.Get("destination")),
		Type:        strings.TrimSpace(q.Get("type")),
		Sort:        defaultSort,
	}

	if p.Type != "" && !validTypes[p.Type] {
		return store.ListParams{}, errors.New("type must be one of: cottage, special")
	}

	if sort := strings.TrimSpace(q.Get("sort")); sort != "" {
		if _, ok := sortDefaultDesc[sort]; !ok {
			return store.ListParams{}, errors.New("sort must be one of: popularity, price, stock")
		}
		p.Sort = sort
	}

	// Direction: start from the natural one for the chosen sort (most popular,
	// cheapest, most stock first), then let ?order= override it.
	//   ?sort=price              -> cheapest first (asc)
	//   ?sort=price&order=desc   -> most expensive first
	p.Desc = sortDefaultDesc[p.Sort]
	switch strings.TrimSpace(q.Get("order")) {
	case "":

	case "asc":
		p.Desc = false
	case "desc":
		p.Desc = true
	default:
		return store.ListParams{}, errors.New("order must be one of: asc, desc")
	}

	page, err := intParam(q, "page", defaultPage)
	if err != nil {
		return store.ListParams{}, err
	}
	if page < 1 {
		return store.ListParams{}, errors.New("page must be 1 or more")
	}
	p.Page = page

	size, err := intParam(q, "size", defaultPageSize)
	if err != nil {
		return store.ListParams{}, err
	}
	if size < 1 || size > maxPageSize {
		return store.ListParams{}, fmt.Errorf("size must be between 1 and %d", maxPageSize)
	}
	p.Size = size

	return p, nil
}

// intParam reads an integer query parameter, or returns default when it is absent.
func intParam(q url.Values, key string, def int) (int, error) {
	raw := strings.TrimSpace(q.Get(key))
	if raw == "" {
		return def, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer", key)
	}
	return n, nil
}
