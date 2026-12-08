package store

import (
	"context"
	"errors"
	"fmt"
	"os"
	"reflect"
	"testing"

	"github.com/KhalidLam/demp-pvcp/internal/model"
	"github.com/KhalidLam/demp-pvcp/internal/testdb"
)

var testStore *Store

func TestMain(m *testing.M) {
	pool, cleanup, err := testdb.Setup("store")
	switch {
	case errors.Is(err, testdb.ErrNoDatabase):
		fmt.Println("store: skipping integration tests,", err)
	case err != nil:
		fmt.Println("store: test database setup failed:", err)
		os.Exit(1)
	default:
		testStore = New(pool)
	}

	code := m.Run()
	if cleanup != nil {
		cleanup()
	}
	os.Exit(code)
}

func requireDB(t *testing.T) *Store {
	t.Helper()
	if testStore == nil {
		t.Skip("TEST_DATABASE_URL not set")
	}
	return testStore
}

// --- GetResidence ----------------------------------------------------------

func TestGetResidence(t *testing.T) {
	s := requireDB(t)

	r, err := s.GetResidence(context.Background(), 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if r.Name != "Résidence Les Mouettes" || r.Price != 45000 || r.PromoPrice == nil || *r.PromoPrice != 39900 {
		t.Errorf("wrong residence fields: %+v", r)
	}

	// Accommodations ordered by id.
	gotAccIDs := make([]int64, 0, len(r.Accommodations))
	for _, a := range r.Accommodations {
		gotAccIDs = append(gotAccIDs, a.ID)
	}
	if want := []int64{1, 2, 3}; !reflect.DeepEqual(gotAccIDs, want) {
		t.Fatalf("accommodation ids = %v, want %v", gotAccIDs, want)
	}

	// Accommodation 1 has no photos: empty list, not nil (JSON [] instead of null).
	if r.Accommodations[0].Photos == nil || len(r.Accommodations[0].Photos) != 0 {
		t.Errorf("accommodation 1 photos = %#v, want empty non-nil slice", r.Accommodations[0].Photos)
	}

	// Accommodation 2 has 3 photos: they come back ordered by position.
	want := []model.Photo{
		{URL: "https://img.test/acc2-0.jpg", Position: 0},
		{URL: "https://img.test/acc2-1.jpg", Position: 1},
		{URL: "https://img.test/acc2-2.jpg", Position: 2},
	}
	if got := r.Accommodations[1].Photos; !reflect.DeepEqual(got, want) {
		t.Errorf("accommodation 2 photos = %+v, want %+v", got, want)
	}
}

func TestGetResidenceWithoutAccommodations(t *testing.T) {
	s := requireDB(t)

	r, err := s.GetResidence(context.Background(), 12)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.Accommodations == nil || len(r.Accommodations) != 0 {
		t.Errorf("accommodations = %#v, want empty non-nil slice", r.Accommodations)
	}
	if r.Description != nil {
		t.Errorf("description = %q, want nil", *r.Description)
	}
}

func TestGetResidenceNotFound(t *testing.T) {
	s := requireDB(t)

	_, err := s.GetResidence(context.Background(), 999)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}

// --- ListResidences --------------------------------------------------------

// params builds ListParams from the API defaults, overridden by f.
func params(f func(p *ListParams)) ListParams {
	p := ListParams{Sort: "popularity", Desc: true, Page: 1, Size: 50}
	if f != nil {
		f(&p)
	}
	return p
}

func TestListResidences(t *testing.T) {
	s := requireDB(t)

	tests := []struct {
		name      string
		params    ListParams
		wantIDs   []int64
		wantTotal int
	}{
		{
			name:      "default: popularity desc, hides 12 (no accommodation) and 13 (no stock)",
			params:    params(nil),
			wantIDs:   []int64{2, 6, 10, 1, 4, 11, 3, 14, 8, 9, 5, 7}, // 14 before 8: same popularity, id desc
			wantTotal: 12,
		},
		{
			name:      "price asc uses the promo price, ties by id",
			params:    params(func(p *ListParams) { p.Sort, p.Desc = "price", false }),
			wantIDs:   []int64{7, 11, 9, 1, 4, 5, 14, 6, 3, 8, 2, 10},
			wantTotal: 12,
		},
		{
			name:      "price desc",
			params:    params(func(p *ListParams) { p.Sort, p.Desc = "price", true }),
			wantIDs:   []int64{10, 2, 8, 3, 6, 14, 5, 4, 1, 9, 11, 7},
			wantTotal: 12,
		},
		{
			name:      "stock desc sums all accommodations, ties by id",
			params:    params(func(p *ListParams) { p.Sort = "stock" }),
			wantIDs:   []int64{11, 9, 6, 1, 7, 4, 5, 10, 2, 14, 8, 3},
			wantTotal: 12,
		},
		{
			name:      "type cottage excludes 3 (its cottage has no stock)",
			params:    params(func(p *ListParams) { p.Type = "cottage" }),
			wantIDs:   []int64{2, 6, 10, 1, 11, 8, 9},
			wantTotal: 7,
		},
		{
			name:      "type special excludes 2 (only cottages) and includes 3",
			params:    params(func(p *ListParams) { p.Type = "special"; p.Sort, p.Desc = "price", false }),
			wantIDs:   []int64{7, 11, 9, 1, 4, 5, 14, 6, 3, 8, 10},
			wantTotal: 11,
		},
		{
			name:      "destination is case-insensitive and exact",
			params:    params(func(p *ListParams) { p.Destination = "BIARRITZ" }),
			wantIDs:   []int64{1, 3},
			wantTotal: 2,
		},
		{
			name:      "q is a partial, case-insensitive match on the name",
			params:    params(func(p *ListParams) { p.Query = "MONT" }),
			wantIDs:   []int64{4},
			wantTotal: 1,
		},
		{
			name:      "q with % matches a literal percent sign",
			params:    params(func(p *ListParams) { p.Query = "%" }),
			wantIDs:   []int64{14},
			wantTotal: 1,
		},
		{
			name:      "q with _ matches a literal underscore",
			params:    params(func(p *ListParams) { p.Query = "_" }),
			wantIDs:   []int64{14},
			wantTotal: 1,
		},
		{
			name: "filters combine with AND",
			params: params(func(p *ListParams) {
				p.Destination, p.Type, p.Sort, p.Desc = "Paris", "special", "price", true
			}),
			wantIDs:   []int64{5, 4},
			wantTotal: 2,
		},
		{
			name:      "no match returns an empty page",
			params:    params(func(p *ListParams) { p.Query = "zzz" }),
			wantIDs:   []int64{},
			wantTotal: 0,
		},
		{
			name:      "page 2 of size 5",
			params:    params(func(p *ListParams) { p.Page, p.Size = 2, 5 }),
			wantIDs:   []int64{11, 3, 14, 8, 9},
			wantTotal: 12,
		},
		{
			name:      "page past the end is empty but keeps the total",
			params:    params(func(p *ListParams) { p.Page, p.Size = 9, 5 }),
			wantIDs:   []int64{},
			wantTotal: 12,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			items, total, err := s.ListResidences(context.Background(), tt.params)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if items == nil {
				t.Fatal("items is nil, want a non-nil slice (JSON [] instead of null)")
			}
			if got := ids(items); !reflect.DeepEqual(got, tt.wantIDs) {
				t.Errorf("ids = %v, want %v", got, tt.wantIDs)
			}
			if total != tt.wantTotal {
				t.Errorf("total = %d, want %d", total, tt.wantTotal)
			}
		})
	}
}

func TestListResidencesPagesDoNotOverlap(t *testing.T) {
	s := requireDB(t)

	seen := map[int64]int{}
	for page := 1; page <= 3; page++ {
		items, _, err := s.ListResidences(context.Background(), params(func(p *ListParams) {
			p.Sort, p.Desc, p.Page, p.Size = "price", false, page, 5
		}))
		if err != nil {
			t.Fatalf("page %d: %v", page, err)
		}
		for _, it := range items {
			if prev, ok := seen[it.ID]; ok {
				t.Errorf("residence %d appears on page %d and page %d", it.ID, prev, page)
			}
			seen[it.ID] = page
		}
	}
	if len(seen) != 12 {
		t.Errorf("saw %d residences across pages, want 12", len(seen))
	}
}

func TestListResidencesCardFields(t *testing.T) {
	s := requireDB(t)

	items, _, err := s.ListResidences(context.Background(), params(nil))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	byID := map[int64]model.ResidenceCard{}
	for _, it := range items {
		byID[it.ID] = it
	}

	r1 := byID[1]
	if r1.EffectivePrice != 39900 || r1.TotalStock != 16 {
		t.Errorf("residence 1: effective price %d, total stock %d; want 39900, 16", r1.EffectivePrice, r1.TotalStock)
	}
	// Accommodation 1 has no photos, so the main photo comes from accommodation 2.
	if r1.MainPhoto == nil || *r1.MainPhoto != "https://img.test/acc2-0.jpg" {
		t.Errorf("residence 1 main photo = %v, want acc2-0", r1.MainPhoto)
	}

	if byID[14].MainPhoto != nil {
		t.Errorf("residence 14 main photo = %q, want nil (no photos)", *byID[14].MainPhoto)
	}
	if byID[2].EffectivePrice != 62000 {
		t.Errorf("residence 2 effective price = %d, want 62000 (no promo)", byID[2].EffectivePrice)
	}
}

func TestListResidencesUnknownSort(t *testing.T) {
	s := requireDB(t)

	_, _, err := s.ListResidences(context.Background(), params(func(p *ListParams) { p.Sort = "name; DROP TABLE residences" }))
	if err == nil {
		t.Fatal("expected an error for an unknown sort, got none")
	}
}

func ids(items []model.ResidenceCard) []int64 {
	out := make([]int64, 0, len(items))
	for _, it := range items {
		out = append(out, it.ID)
	}
	return out
}
