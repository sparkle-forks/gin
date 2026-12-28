package gin

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

const fakeBearerToken = "example-token-for-tests"

func TestBearerAuth(t *testing.T) {
	router := New()
	router.Use(BearerAuth(fakeBearerToken))
	router.GET("/", func(c *Context) { c.Status(http.StatusOK) })

	expectedStatusByHeader := map[string]int{
		"Bearer " + fakeBearerToken:       http.StatusOK,
		"":                                http.StatusUnauthorized,
		fakeBearerToken:                   http.StatusUnauthorized,
		"Bearer ":                         http.StatusUnauthorized,
		"Bearer " + fakeBearerToken + "x": http.StatusUnauthorized,
		"Basic " + fakeBearerToken:        http.StatusUnauthorized,
	}
	for header, expectedStatus := range expectedStatusByHeader {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Authorization", header)
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, req)
		assert.Equal(t, expectedStatus, recorder.Code, "header %q", header)
	}
}

func TestBearerAuthPanicsWithoutToken(t *testing.T) {
	assert.Panics(t, func() { BearerAuth("") })
}
