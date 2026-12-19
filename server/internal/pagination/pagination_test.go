package pagination

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestNewMetadata(t *testing.T) {
	tests := []struct {
		name       string
		page       int
		limit      int
		totalItems int64
		want       Metadata
	}{
		{
			name:       "empty list",
			page:       1,
			limit:      10,
			totalItems: 0,
			want: Metadata{
				Page:        1,
				Limit:       10,
				TotalItems:  0,
				TotalPages:  0,
				HasNextPage: false,
				HasPrevPage: false,
			},
		},
		{
			name:       "first page",
			page:       1,
			limit:      10,
			totalItems: 25,
			want: Metadata{
				Page:        1,
				Limit:       10,
				TotalItems:  25,
				TotalPages:  3,
				HasNextPage: true,
				HasPrevPage: false,
			},
		},
		{
			name:       "middle page",
			page:       2,
			limit:      10,
			totalItems: 25,
			want: Metadata{
				Page:        2,
				Limit:       10,
				TotalItems:  25,
				TotalPages:  3,
				HasNextPage: true,
				HasPrevPage: true,
			},
		},
		{
			name:       "last page",
			page:       3,
			limit:      10,
			totalItems: 25,
			want: Metadata{
				Page:        3,
				Limit:       10,
				TotalItems:  25,
				TotalPages:  3,
				HasNextPage: false,
				HasPrevPage: true,
			},
		},
		{
			name:       "exactly full pages",
			page:       2,
			limit:      10,
			totalItems: 20,
			want: Metadata{
				Page:        2,
				Limit:       10,
				TotalItems:  20,
				TotalPages:  2,
				HasNextPage: false,
				HasPrevPage: true,
			},
		},
		{
			name:       "single page",
			page:       1,
			limit:      10,
			totalItems: 5,
			want: Metadata{
				Page:        1,
				Limit:       10,
				TotalItems:  5,
				TotalPages:  1,
				HasNextPage: false,
				HasPrevPage: false,
			},
		},
		{
			name:       "page past last",
			page:       5,
			limit:      10,
			totalItems: 25,
			want: Metadata{
				Page:        5,
				Limit:       10,
				TotalItems:  25,
				TotalPages:  3,
				HasNextPage: false,
				HasPrevPage: true,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewMetadata(tt.page, tt.limit, tt.totalItems)
			if got != tt.want {
				t.Errorf("NewMetadata(%d, %d, %d) = %+v, want %+v", tt.page, tt.limit, tt.totalItems, got, tt.want)
			}
		})
	}
}

func TestMetadata_JSON(t *testing.T) {
	meta := Metadata{
		Page:        2,
		Limit:       10,
		TotalItems:  25,
		TotalPages:  3,
		HasNextPage: true,
		HasPrevPage: true,
	}

	raw, err := json.Marshal(meta)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}

	var got map[string]any
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}

	want := map[string]any{
		"page":          float64(2),
		"limit":         float64(10),
		"total_items":   float64(25),
		"total_pages":   float64(3),
		"has_next_page": true,
		"has_prev_page": true,
	}

	if len(got) != len(want) {
		t.Fatalf("JSON object has %d keys (%v), want %d (%v)", len(got), got, len(want), want)
	}

	for k, wantVal := range want {
		gotVal, ok := got[k]
		if !ok {
			t.Errorf("missing JSON key %q in %s", k, raw)
			continue
		}
		if gotVal != wantVal {
			t.Errorf("JSON key %q = %v (%T), want %v (%T)", k, gotVal, gotVal, wantVal, wantVal)
		}
	}
}

func TestOffset(t *testing.T) {
	tests := []struct {
		name  string
		page  int
		limit int
		want  int
	}{
		{name: "first page", page: 1, limit: 10, want: 0},
		{name: "third page", page: 3, limit: 10, want: 20},
		{name: "single item limit", page: 2, limit: 1, want: 1},
		{name: "largest page without overflow", page: math.MaxInt/10 + 1, limit: 10, want: (math.MaxInt / 10) * 10},
		{name: "just past overflow boundary", page: math.MaxInt/10 + 2, limit: 10, want: math.MaxInt},
		{name: "max int page with limit 2", page: math.MaxInt, limit: 2, want: math.MaxInt},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Offset(tt.page, tt.limit); got != tt.want {
				t.Errorf("Offset(%d, %d) = %d, want %d", tt.page, tt.limit, got, tt.want)
			}
		})
	}
}

func TestFromQuery(t *testing.T) {
	tests := []struct {
		name      string
		query     string
		wantPage  int
		wantLimit int
		wantMsg   string
	}{
		{
			name:      "defaults",
			query:     "",
			wantPage:  1,
			wantLimit: 10,
			wantMsg:   "",
		},
		{
			name:      "both given",
			query:     "?page=3&limit=25",
			wantPage:  3,
			wantLimit: 25,
			wantMsg:   "",
		},
		{
			name:      "page only",
			query:     "?page=4",
			wantPage:  4,
			wantLimit: 10,
			wantMsg:   "",
		},
		{
			name:      "limit only",
			query:     "?limit=50",
			wantPage:  1,
			wantLimit: 50,
			wantMsg:   "",
		},
		{
			name:      "empty values",
			query:     "?page=&limit=",
			wantPage:  1,
			wantLimit: 10,
			wantMsg:   "",
		},
		{
			name:      "invalid page",
			query:     "?page=0&limit=20",
			wantPage:  0,
			wantLimit: 0,
			wantMsg:   "Page must be a whole number of 1 or more",
		},
		{
			name:      "invalid limit",
			query:     "?page=2&limit=101",
			wantPage:  0,
			wantLimit: 0,
			wantMsg:   "Limit must be a whole number from 1 to 100",
		},
		{
			name:      "both invalid answers page first",
			query:     "?page=abc&limit=0",
			wantPage:  0,
			wantLimit: 0,
			wantMsg:   "Page must be a whole number of 1 or more",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			c.Request = httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/items"+tt.query, nil)

			gotPage, gotLimit, gotMsg := FromQuery(c)
			if gotPage != tt.wantPage || gotLimit != tt.wantLimit || gotMsg != tt.wantMsg {
				t.Errorf(
					"FromQuery(%q) = (%d, %d, %q), want (%d, %d, %q)",
					tt.query, gotPage, gotLimit, gotMsg, tt.wantPage, tt.wantLimit, tt.wantMsg,
				)
			}
		})
	}
}
