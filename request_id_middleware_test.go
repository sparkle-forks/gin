package gin

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRequireRequestID(t *testing.T) {
	tests := map[string]struct {
		header   string
		wantCode int
		wantBody string
	}{
		"missing": {"", http.StatusBadRequest, `{"error":"a valid X-Request-Id header is required"}`},
		"invalid": {"a b", http.StatusBadRequest, `{"error":"a valid X-Request-Id header is required"}`},
		"valid":   {"req-1", http.StatusOK, "handled"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			router := New()
			router.Use(RequireRequestID())
			router.GET("/", func(c *Context) { c.String(http.StatusOK, "handled") })

			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Header.Set(requestIDHeader, tt.header)
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, req)

			assert.Equal(t, tt.wantCode, recorder.Code)
			assert.Equal(t, tt.wantBody, recorder.Body.String())
			if tt.wantCode == http.StatusOK {
				assert.Equal(t, tt.header, recorder.Header().Get(requestIDHeader))
			}
		})
	}
}
