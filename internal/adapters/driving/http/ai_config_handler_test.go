package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
)

func TestArticleConfigServiceTokenRequiresPrivateNetworkAndToken(t *testing.T) {
	tests := []struct {
		name       string
		remoteAddr string
		token      string
		want       int
	}{
		{name: "public network rejected", remoteAddr: "203.0.113.10:45000", token: "service-secret", want: http.StatusForbidden},
		{name: "wrong token rejected", remoteAddr: "172.20.0.8:45000", token: "wrong", want: http.StatusUnauthorized},
		{name: "private network and token accepted", remoteAddr: "172.20.0.8:45000", token: "service-secret", want: http.StatusNoContent},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			e := echo.New()
			e.GET("/internal", func(c echo.Context) error { return c.NoContent(http.StatusNoContent) }, RequireArticleConfigServiceToken("service-secret"))
			req := httptest.NewRequest(http.MethodGet, "/internal", nil)
			req.RemoteAddr = test.remoteAddr
			req.Header.Set(echo.HeaderAuthorization, "Bearer "+test.token)
			res := httptest.NewRecorder()
			e.ServeHTTP(res, req)
			if res.Code != test.want {
				t.Fatalf("got status %d, want %d", res.Code, test.want)
			}
		})
	}
}
