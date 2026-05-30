package httphelper

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
)

func TestParsePaginationDefaultsInvalidValuesAndClampsLimit(t *testing.T) {
	tests := []struct {
		name      string
		target    string
		wantPage  int
		wantLimit int
	}{
		{name: "defaults missing values", target: "/items", wantPage: DefaultPage, wantLimit: DefaultLimit},
		{name: "defaults invalid values", target: "/items?page=-1&limit=0", wantPage: DefaultPage, wantLimit: DefaultLimit},
		{name: "uses valid values", target: "/items?page=3&limit=25", wantPage: 3, wantLimit: 25},
		{name: "clamps high limit", target: "/items?page=2&limit=500", wantPage: 2, wantLimit: MaxLimit},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := echo.New()
			req := httptest.NewRequest(http.MethodGet, tt.target, nil)
			rec := httptest.NewRecorder()
			c := e.NewContext(req, rec)

			page, limit := ParsePagination(c)
			if page != tt.wantPage || limit != tt.wantLimit {
				t.Fatalf("expected page/limit %d/%d, got %d/%d", tt.wantPage, tt.wantLimit, page, limit)
			}
		})
	}
}
