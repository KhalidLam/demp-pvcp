package store

import (
	"context"
	"fmt"
	"strings"

	"github.com/KhalidLam/demp-pvcp/internal/model"
	"github.com/jackc/pgx/v5"
)

type ListParams struct {
	Query       string
	Destination string
	Type        string
	Sort        string // "popularity", "price" or "stock"
	Desc        bool
	Page        int
	Size        int
}

var sortColumns = map[string]string{
	"popularity": "popularity_index",
	"price":      "effective_price",
	"stock":      "total_stock",
}

func (s *Store) ListResidences(ctx context.Context, p ListParams) ([]model.ResidenceCard, int, error) {
	sortExpr, ok := sortColumns[p.Sort]
	if !ok {
		return nil, 0, fmt.Errorf("unknown sort %q", p.Sort)
	}
	dir := "ASC"
	if p.Desc {
		dir = "DESC"
	}

	where, args := buildListWhere(p)

	var total int
	if err := s.db.QueryRow(ctx, "SELECT count(*) FROM residences r "+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []model.ResidenceCard{}, 0, nil
	}

	// 2. The requested page.
	//    - page: filter, sort and cut the page first. st is the total stock of the residence (needed to sort by stock).
	//    - mp: then look up the main photo for the page's rows only (first
	//      photo of the first accommodation that has one).
	//    - id as a second sort key makes the order stable
	//      The outer ORDER BY repeats it: a join does not guarantee order.
	orderBy := fmt.Sprintf("ORDER BY %s %s, id %s", sortExpr, dir, dir)
	limitArg := len(args) + 1
	offsetArg := len(args) + 2
	query := `
		SELECT page.*, mp.url AS main_photo
		FROM (
		    SELECT r.id, r.name, r.destination, r.popularity_index, r.price, r.price_promo,
		           COALESCE(r.price_promo, r.price) AS effective_price,
		           st.total_stock
		    FROM residences r
		    CROSS JOIN LATERAL (
		        SELECT COALESCE(SUM(a.stock), 0)::int AS total_stock
		        FROM accommodations a
		        WHERE a.residence_id = r.id
		    ) st
		    ` + where + `
		    ` + orderBy + fmt.Sprintf(`
		    LIMIT $%d OFFSET $%d
		) page
		LEFT JOIN LATERAL (
		    SELECT p.url
		    FROM accommodations a
		    JOIN accommodation_photos p ON p.accommodation_id = a.id
		    WHERE a.residence_id = page.id
		    ORDER BY a.id, p.position
		    LIMIT 1
		) mp ON true
		`, limitArg, offsetArg) + orderBy

	args = append(args, p.Size, (p.Page-1)*p.Size)

	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	items, err := pgx.CollectRows(rows, pgx.RowToStructByName[model.ResidenceCard])
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func buildListWhere(p ListParams) (string, []any) {
	var conds []string
	var args []any

	// arg adds a value to args and returns its placeholder ($1, $2, ...).
	arg := func(v any) string {
		args = append(args, v)
		return fmt.Sprintf("$%d", len(args))
	}

	// Only residences that can be booked: at least one accommodation in stock,
	inStock := "a.residence_id = r.id AND a.stock > 0"
	if p.Type != "" {
		inStock += " AND a.type = " + arg(p.Type)
	}
	conds = append(conds, "EXISTS (SELECT 1 FROM accommodations a WHERE "+inStock+")")

	if p.Query != "" {
		conds = append(conds, "r.name ILIKE '%' || "+arg(escapeLike(p.Query))+" || '%'")
	}
	if p.Destination != "" {
		conds = append(conds, "lower(r.destination) = lower("+arg(p.Destination)+")")
	}

	return "WHERE " + strings.Join(conds, " AND "), args
}

func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}
