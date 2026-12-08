package store

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/KhalidLam/demp-pvcp/internal/model"
	"github.com/jackc/pgx/v5/pgconn"
)

var ErrInvalidValues = errors.New("invalid values")

// mapWriteError turns a CHECK violation into ErrInvalidValues,
func mapWriteError(err error) error {
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == "23514" {
		return fmt.Errorf("%w: %s", ErrInvalidValues, pgErr.ConstraintName)
	}
	return err
}

// CreateResidence inserts a residence, its accommodations and their photos in
// one transaction: either everything is saved or nothing is.
func (s *Store) CreateResidence(ctx context.Context, in model.ResidenceInput) (int64, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	var id int64
	err = tx.QueryRow(ctx, `
		INSERT INTO residences (name, destination, description, popularity_index, price, price_promo)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id`,
		in.Name, in.Destination, in.Description, in.PopularityIndex, in.Price, in.PricePromo,
	).Scan(&id)
	if err != nil {
		return 0, mapWriteError(err)
	}

	for _, a := range in.Accommodations {
		var accID int64
		err := tx.QueryRow(ctx, `
			INSERT INTO accommodations (residence_id, name, type, stock, max_capacity)
			VALUES ($1, $2, $3, $4, $5)
			RETURNING id`,
			id, a.Name, a.Type, a.Stock, a.MaxCapacity,
		).Scan(&accID)
		if err != nil {
			return 0, mapWriteError(err)
		}
		for pos, url := range a.Photos {
			_, err := tx.Exec(ctx, `
				INSERT INTO accommodation_photos (accommodation_id, url, position)
				VALUES ($1, $2, $3)`, accID, url, pos)
			if err != nil {
				return 0, err
			}
		}
	}
	return id, tx.Commit(ctx)
}

// UpdateResidence changes only the fields that were sent (non-nil).
// Column names come from the code; values always go through placeholders.
func (s *Store) UpdateResidence(ctx context.Context, id int64, p model.ResidencePatch) error {
	var sets []string
	var args []any
	add := func(column string, value any) {
		args = append(args, value)
		sets = append(sets, fmt.Sprintf("%s = $%d", column, len(args)))
	}
	if p.Name != nil {
		add("name", *p.Name)
	}
	if p.Destination != nil {
		add("destination", *p.Destination)
	}
	if p.Description != nil {
		add("description", *p.Description)
	}
	if p.PopularityIndex != nil {
		add("popularity_index", *p.PopularityIndex)
	}
	if p.Price != nil {
		add("price", *p.Price)
	}
	if p.PricePromo != nil {
		add("price_promo", *p.PricePromo)
	}
	if len(sets) == 0 {
		return fmt.Errorf("%w: nothing to update", ErrInvalidValues)
	}
	sets = append(sets, "updated_at = now()") // DEFAULT now() only applies on INSERT
	args = append(args, id)

	sql := fmt.Sprintf("UPDATE residences SET %s WHERE id = $%d", strings.Join(sets, ", "), len(args))
	tag, err := s.db.Exec(ctx, sql, args...)
	if err != nil {
		return mapWriteError(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
