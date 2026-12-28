package gin

import (
	"fmt"
	"net/http"
)

// LimitRequestBody returns a middleware that answers 413 to requests whose
// declared body is larger than maxBodyBytes, and stops reading a body of
// unknown length at the same limit. It panics if maxBodyBytes is not positive.
func LimitRequestBody(maxBodyBytes int64) HandlerFunc {
	if maxBodyBytes <= 0 {
		panic("LimitRequestBody needs a positive limit")
	}
	tooLargeMessage := fmt.Sprintf("request body must not exceed %d bytes", maxBodyBytes)
	return func(c *Context) {
		if c.Request.ContentLength > maxBodyBytes {
			c.AbortWithStatusJSON(http.StatusRequestEntityTooLarge, H{"error": tooLargeMessage})
			return
		}
		if c.Request.Body != nil {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBodyBytes)
		}
		c.Next()
	}
}
