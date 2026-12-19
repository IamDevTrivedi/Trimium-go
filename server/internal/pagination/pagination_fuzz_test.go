package pagination

import (
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/IamDevTrivedi/Trimium-go/server/internal/validation"
)

func FuzzPagination(f *testing.F) {
	gin.SetMode(gin.TestMode)

	f.Add(1, 10, int64(0), "", "")
	f.Add(1, 10, int64(1), "1", "10")
	f.Add(2, 10, int64(25), "2", "10")
	f.Add(10, 100, int64(1000), "10", "100")
	f.Add(math.MaxInt, 100, int64(50), "99999999999999999999", "0")
	f.Add(math.MaxInt, 1, int64(0), "-1", "101")
	f.Add(3, 1, int64(math.MaxInt64), "abc", "xyz")
	f.Add(1, 0, int64(10), "1", "50")

	f.Fuzz(func(t *testing.T, page, limit int, totalItems int64, rawPage, rawLimit string) {
		if page >= 1 && limit >= 1 {
			if offset := Offset(page, limit); offset < 0 {
				t.Errorf("Offset(%d, %d) = %d, want >= 0", page, limit, offset)
			}

			// Guard totalItems against int64 overflow in totalItems + limit - 1.
			if totalItems >= 0 && totalItems <= math.MaxInt64-int64(limit)+1 {
				meta := NewMetadata(page, limit, totalItems)
				if meta.TotalPages < 0 {
					t.Errorf("NewMetadata(%d, %d, %d).TotalPages = %d, want >= 0", page, limit, totalItems, meta.TotalPages)
				}
				if meta.HasPrevPage != (meta.Page > validation.MinPage) {
					t.Errorf("HasPrevPage=%v disagrees with Page=%d", meta.HasPrevPage, meta.Page)
				}
				if meta.HasNextPage != (meta.Page < meta.TotalPages) {
					t.Errorf("HasNextPage=%v disagrees with Page=%d TotalPages=%d", meta.HasNextPage, meta.Page, meta.TotalPages)
				}
			}
		}

		q := url.Values{}
		if rawPage != "" {
			q.Set("page", rawPage)
		}
		if rawLimit != "" {
			q.Set("limit", rawLimit)
		}
		target := "/items"
		if encoded := q.Encode(); encoded != "" {
			target += "?" + encoded
		}

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequestWithContext(t.Context(), http.MethodGet, target, nil)

		gotPage, gotLimit, msg := FromQuery(c)
		if msg == "" {
			if gotPage < validation.MinPage {
				t.Errorf("FromQuery returned invalid page %d for %q", gotPage, target)
			}
			if gotLimit < validation.MinLimit || gotLimit > validation.MaxLimit {
				t.Errorf("FromQuery returned invalid limit %d for %q", gotLimit, target)
			}
		} else if gotPage != 0 || gotLimit != 0 {
			t.Errorf("FromQuery returned (%d, %d) with error message %q", gotPage, gotLimit, msg)
		}
	})
}
