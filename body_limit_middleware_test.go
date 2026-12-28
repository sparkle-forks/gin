package gin

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testBodyLimitBytes = 8

func sendLimitedBody(t *testing.T, body string, hasKnownLength bool) (*httptest.ResponseRecorder, error) {
	t.Helper()
	var readErr error
	router := New()
	router.Use(LimitRequestBody(testBodyLimitBytes))
	router.POST("/", func(c *Context) {
		_, readErr = io.ReadAll(c.Request.Body)
		c.Status(http.StatusOK)
	})
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	if !hasKnownLength {
		req.ContentLength = -1
	}
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)
	return recorder, readErr
}

func TestLimitRequestBodyAcceptsBodiesUpToTheLimit(t *testing.T) {
	for _, body := range []string{"", "1234567", "12345678"} {
		recorder, err := sendLimitedBody(t, body, true)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, recorder.Code)
	}
}

func TestLimitRequestBodyRejectsLargerDeclaredBody(t *testing.T) {
	recorder, _ := sendLimitedBody(t, "123456789", true)
	assert.Equal(t, http.StatusRequestEntityTooLarge, recorder.Code)
	assert.JSONEq(t, `{"error":"request body must not exceed 8 bytes"}`, recorder.Body.String())
}

func TestLimitRequestBodyStopsReadingBodyOfUnknownLength(t *testing.T) {
	_, err := sendLimitedBody(t, "123456789", false)
	var tooLarge *http.MaxBytesError
	require.True(t, errors.As(err, &tooLarge))
	assert.EqualValues(t, testBodyLimitBytes, tooLarge.Limit)
}

func TestLimitRequestBodyPanicsWithoutPositiveLimit(t *testing.T) {
	assert.Panics(t, func() { LimitRequestBody(0) })
	assert.Panics(t, func() { LimitRequestBody(-1) })
}

func TestLimitRequestBodyCountsBytesNotCharacters(t *testing.T) {
	recorder, _ := sendLimitedBody(t, "ééééé", true)
	assert.Equal(t, http.StatusRequestEntityTooLarge, recorder.Code)
}
