package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/KhalidLam/demp-pvcp/internal/model"
)

// send sends a request with a JSON body to the write router (its own
// database, so the read tests keep their expected results).
func send(t *testing.T, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	if writeRouter == nil {
		t.Skip("TEST_DATABASE_URL not set")
	}
	rec := httptest.NewRecorder()
	writeRouter.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rec
}

func TestCreateResidence(t *testing.T) {
	rec := send(t, http.MethodPost, "/api/v1/residences", `{
		"name": "Les Pins", "destination": "Biarritz", "popularity_index": 70,
		"price": 20000, "price_promo": 18000,
		"accommodations": [
			{"name": "Studio", "type": "special", "stock": 2, "max_capacity": 2,
			 "photos": ["https://img.test/a.jpg", "https://img.test/b.jpg"]},
			{"name": "Cottage", "type": "cottage", "stock": 1, "max_capacity": 6}
		]
	}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d; body %s", rec.Code, rec.Body.String())
	}

	var got model.Residence
	decode(t, rec, &got)
	if got.Name != "Les Pins" || got.Price != 20000 || len(got.Accommodations) != 2 {
		t.Fatalf("created = %+v", got)
	}
	if photos := got.Accommodations[0].Photos; len(photos) != 2 || photos[1].URL != "https://img.test/b.jpg" || photos[1].Position != 1 {
		t.Errorf("photos = %+v", photos)
	}
	if rec.Header().Get("Location") == "" {
		t.Error("missing Location header")
	}
}

func TestUpdateResidence(t *testing.T) {
	rec := send(t, http.MethodPatch, "/api/v1/residences/2", `{"popularity_index": 12}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d; body %s", rec.Code, rec.Body.String())
	}
	var got model.Residence
	decode(t, rec, &got)
	if got.PopularityIndex != 12 || got.Name == "" {
		t.Errorf("updated = %+v, want popularity 12 and the other fields kept", got)
	}
}

func TestWriteErrors(t *testing.T) {
	tests := []struct {
		name, method, path, body string
		status                   int
		contains                 string
	}{
		{"not json", "POST", "/api/v1/residences", `{"name":`, 400, "not valid JSON"},
		{"missing name", "POST", "/api/v1/residences", `{"destination": "Nice", "price": 100}`, 422, "name and destination are required"},
		{"price 0 (database rule)", "POST", "/api/v1/residences", `{"name": "A", "destination": "Nice", "price": 0}`, 422, "residences_price_check"},
		{"bad type rolls back", "POST", "/api/v1/residences",
			`{"name": "A", "destination": "Nice", "price": 100, "accommodations": [{"name": "X", "type": "villa", "stock": 1, "max_capacity": 1}]}`,
			422, "accommodations_type_check"},
		{"not found", "PATCH", "/api/v1/residences/999", `{"popularity_index": 1}`, 404, "residence not found"},
		{"bad id", "PATCH", "/api/v1/residences/abc", `{}`, 400, "positive integer"},
		{"empty patch", "PATCH", "/api/v1/residences/2", `{}`, 422, "nothing to update"},
		{"promo above stored price", "PATCH", "/api/v1/residences/2", `{"price_promo": 99999999}`, 422, "promo_lower_than_price"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := send(t, tt.method, tt.path, tt.body)
			if rec.Code != tt.status || !strings.Contains(rec.Body.String(), tt.contains) {
				t.Errorf("got %d %s, want %d containing %q", rec.Code, rec.Body.String(), tt.status, tt.contains)
			}
		})
	}
}
