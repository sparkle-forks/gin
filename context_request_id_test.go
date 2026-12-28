package gin

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestContextRequestID(t *testing.T) {
	longest := strings.Repeat("a", maxRequestIDLength)
	tests := map[string]struct{ header, want string }{
		"missing":      {"", ""},
		"valid":        {"Req_01.a-B", "Req_01.a-B"},
		"at the limit": {longest, longest},
		"over limit":   {longest + "a", ""},
		"line break":   {"abc\r\nlevel=error", ""},
		"space":        {"abc def", ""},
		"not ASCII":    {"réq", ""},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			c, _ := CreateTestContext(httptest.NewRecorder())
			c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
			c.Request.Header.Set(requestIDHeader, tt.header)
			assert.Equal(t, tt.want, c.RequestID())
			assert.Equal(t, tt.want != "", c.HasRequestID())
		})
	}
}
