package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/KhalidLam/demp-pvcp/internal/store"
	"github.com/KhalidLam/demp-pvcp/internal/testdb"
)

var testRouter, writeRouter http.Handler

func TestMain(m *testing.M) {
	var cleanups []func()
	for _, db := range []struct {
		name   string
		router *http.Handler
	}{{"api", &testRouter}, {"api_write", &writeRouter}} {
		pool, cleanup, err := testdb.Setup(db.name)
		switch {
		case errors.Is(err, testdb.ErrNoDatabase):
			fmt.Println("api: skipping handler tests,", err)
		case err != nil:
			fmt.Println("api: test database setup failed:", err)
			os.Exit(1)
		default:
			*db.router = NewRouter(store.New(pool))
			cleanups = append(cleanups, cleanup)
		}
	}

	code := m.Run()
	for _, cleanup := range cleanups {
		cleanup()
	}
	os.Exit(code)
}

// get sends a GET request through the router and returns the recorded response.
func get(t *testing.T, path string) *httptest.ResponseRecorder {
	t.Helper()
	if testRouter == nil {
		t.Skip("TEST_DATABASE_URL not set")
	}
	rec := httptest.NewRecorder()
	testRouter.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

// decode parses the JSON body into v and checks the content type.
func decode(t *testing.T, rec *httptest.ResponseRecorder, v any) {
	t.Helper()
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), v); err != nil {
		t.Fatalf("invalid JSON body %q: %v", rec.Body.String(), err)
	}
}

type errorBody struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func TestHealth(t *testing.T) {
	rec := get(t, "/health")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}

// --- GET /api/v1/residences/{id} -------------------------------------------

func TestGetResidenceHandler(t *testing.T) {
	rec := get(t, "/api/v1/residences/1")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body %s", rec.Code, rec.Body)
	}

	var body struct {
		ID             int64 `json:"id"`
		PricePromo     *int  `json:"price_promo"`
		Accommodations []struct {
			ID     int64             `json:"id"`
			Photos []json.RawMessage `json:"photos"`
		} `json:"accommodations"`
	}
	decode(t, rec, &body)

	if body.ID != 1 || body.PricePromo == nil || *body.PricePromo != 39900 {
		t.Errorf("unexpected residence: %s", rec.Body)
	}
	if len(body.Accommodations) != 3 {
		t.Fatalf("got %d accommodations, want 3", len(body.Accommodations))
	}
	// Accommodation 1 has no photos: the JSON must say [] rather than null.
	if !strings.Contains(rec.Body.String(), `"photos":[]`) {
		t.Errorf(`body should contain "photos":[] for accommodation 1: %s`, rec.Body)
	}
}

func TestGetResidenceHandlerEmptyAccommodations(t *testing.T) {
	rec := get(t, "/api/v1/residences/12")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"accommodations":[]`) {
		t.Errorf(`body should contain "accommodations":[]: %s`, rec.Body)
	}
}

func TestGetResidenceHandlerErrors(t *testing.T) {
	tests := []struct {
		path       string
		wantStatus int
		wantCode   string
	}{
		{"/api/v1/residences/999", http.StatusNotFound, "not_found"},
		{"/api/v1/residences/abc", http.StatusBadRequest, "invalid_params"},
		{"/api/v1/residences/0", http.StatusBadRequest, "invalid_params"},
		{"/api/v1/residences/-5", http.StatusBadRequest, "invalid_params"},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			rec := get(t, tt.path)
			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			var body errorBody
			decode(t, rec, &body)
			if body.Error.Code != tt.wantCode || body.Error.Message == "" {
				t.Errorf("error = %+v, want code %q with a message", body.Error, tt.wantCode)
			}
		})
	}
}

// --- GET /api/v1/residences ------------------------------------------------

type listBody struct {
	Data []struct {
		ID int64 `json:"id"`
	} `json:"data"`
	Pagination struct {
		Page       int `json:"page"`
		Size       int `json:"size"`
		TotalItems int `json:"total_items"`
		TotalPages int `json:"total_pages"`
	} `json:"pagination"`
}

func TestListResidencesHandler(t *testing.T) {
	rec := get(t, "/api/v1/residences?sort=price&size=5&page=2")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body %s", rec.Code, rec.Body)
	}

	var body listBody
	decode(t, rec, &body)

	var gotIDs []int64
	for _, d := range body.Data {
		gotIDs = append(gotIDs, d.ID)
	}
	if want := []int64{5, 14, 6, 3, 8}; fmt.Sprint(gotIDs) != fmt.Sprint(want) {
		t.Errorf("ids = %v, want %v", gotIDs, want)
	}

	p := body.Pagination
	if p.Page != 2 || p.Size != 5 || p.TotalItems != 12 || p.TotalPages != 3 {
		t.Errorf("pagination = %+v, want page 2, size 5, 12 items, 3 pages", p)
	}
}

func TestListResidencesHandlerNoResults(t *testing.T) {
	rec := get(t, "/api/v1/residences?q=zzz")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"data":[]`) {
		t.Errorf(`body should contain "data":[]: %s`, rec.Body)
	}
	var body listBody
	decode(t, rec, &body)
	if body.Pagination.TotalItems != 0 || body.Pagination.TotalPages != 0 {
		t.Errorf("pagination = %+v, want 0 items and 0 pages", body.Pagination)
	}
}

func TestListResidencesHandlerInvalidParams(t *testing.T) {
	// One case per parameter is enough here: every rule is covered by the
	// unit tests of parseListParams. This checks the handler turns any
	// parsing error into a 400 with the error body.
	for _, query := range []string{"sort=banana", "type=villa", "size=500", "page=abc"} {
		t.Run(query, func(t *testing.T) {
			rec := get(t, "/api/v1/residences?"+query)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400", rec.Code)
			}
			var body errorBody
			decode(t, rec, &body)
			if body.Error.Code != "invalid_params" || body.Error.Message == "" {
				t.Errorf("error = %+v, want invalid_params with a message", body.Error)
			}
		})
	}
}
