package store

import (
	"context"
	"errors"

	"github.com/KhalidLam/demp-pvcp/internal/model"
	"github.com/jackc/pgx/v5"
)

func (s *Store) GetResidence(ctx context.Context, id int64) (*model.Residence, error) {

	r, err := s.getResidenceRow(ctx, id)
	if err != nil {
		return nil, err
	}

	accs, err := s.listAccommodation(ctx, id)
	if err != nil {
		return nil, err
	}
	r.Accommodations = accs

	if len(accs) == 0 {
		return r, nil
	}

	// Accommodation ids
	accIDs := make([]int64, 0, len(accs))
	for _, acc := range accs {
		accIDs = append(accIDs, acc.ID)
	}

	photosByAcc, err := s.photosByAccommodation(ctx, accIDs)
	if err != nil {
		return nil, err
	}

	// Attach accommodation with photos
	for i := range accs {
		photos := photosByAcc[accs[i].ID]
		if photos == nil {
			photos = []model.Photo{}
		}
		accs[i].Photos = photos
	}

	return r, nil

}

func (s *Store) getResidenceRow(ctx context.Context, residenceID int64) (*model.Residence, error) {

	rows, err := s.db.Query(ctx, `
		SELECT id, name, destination, description, popularity_index, price, price_promo 
		FROM residences 
		WHERE id = $1`, residenceID)

	if err != nil {
		return nil, err
	}

	r, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[model.Residence])

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}

	if err != nil {
		return nil, err
	}

	return &r, nil
}

func (s *Store) listAccommodation(ctx context.Context, residenceID int64) ([]model.Accommodation, error) {

	rows, err := s.db.Query(ctx, `
		SELECT id, name, type, stock, max_capacity
		FROM accommodations
		WHERE residence_id = $1
		ORDER BY id`, residenceID)

	if err != nil {
		return nil, err
	}

	accs, err := pgx.CollectRows(rows, pgx.RowToStructByName[model.Accommodation])
	if err != nil {
		return nil, err
	}

	return accs, nil
}

func (s *Store) photosByAccommodation(ctx context.Context, accIDs []int64) (map[int64][]model.Photo, error) {

	rows, err := s.db.Query(ctx, `
		SELECT accommodation_id, url, position
		FROM accommodation_photos
		WHERE accommodation_id = ANY($1)
		ORDER BY accommodation_id, position`, accIDs)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Group photos by accommodation id
	photosByAcc := make(map[int64][]model.Photo)
	for rows.Next() {
		var accID int64
		var p model.Photo
		if err := rows.Scan(&accID, &p.URL, &p.Position); err != nil {
			return nil, err
		}
		photosByAcc[accID] = append(photosByAcc[accID], p)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return photosByAcc, nil
}
