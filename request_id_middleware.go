package gin

import "net/http"

// RequireRequestID returns a middleware that answers 400 to requests without a
// valid X-Request-Id header and repeats the header on every other response.
func RequireRequestID() HandlerFunc {
	return func(c *Context) {
		if !c.HasRequestID() {
			c.AbortWithStatusJSON(http.StatusBadRequest, H{"error": "a valid X-Request-Id header is required"})
			return
		}
		c.Header(requestIDHeader, c.RequestID())
		c.Next()
	}
}
