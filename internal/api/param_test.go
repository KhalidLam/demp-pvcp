package api

import (
	"net/url"
	"testing"

	"github.com/KhalidLam/demp-pvcp/internal/store"
)

func TestParseListParams(t *testing.T) {
	defaults := store.ListParams{Sort: "popularity", Desc: true, Page: 1, Size: 50}

	tests := []struct {
		name    string
		query   string
		wantErr bool
		want    store.ListParams
	}{
		// Defaults
		{name: "defaults when nothing is given", query: "", want: defaults},
		{name: "blank values count as absent", query: "q=%20%20&sort=&page=", want: defaults},
		{
			name:    "unknown sort is rejected",
			query:   "sort=banana",
			wantErr: true,
		},
		// Type
		{
			name:  "type cottage",
			query: "type=cottage",
			want:  store.ListParams{Type: "cottage", Sort: "popularity", Desc: true, Page: 1, Size: 50},
		},

		// TO ADD MORE TEST
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			values, _ := url.ParseQuery(tt.query)
			got, err := parseListParams(values)

			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected an error, got none")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}
