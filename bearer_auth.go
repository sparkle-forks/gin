package gin

import (
	"crypto/sha256"
	"crypto/subtle"
	"net/http"
	"strings"
)

const (
	bearerAuthScheme        = "Bearer "
	bearerAuthenticateValue = "Bearer"
)

// BearerAuth returns a middleware that answers 401 to requests whose
// Authorization header does not carry expectedToken as a bearer token.
// It panics if expectedToken is empty.
func BearerAuth(expectedToken string) HandlerFunc {
	if expectedToken == "" {
		panic("BearerAuth needs a token")
	}
	expectedDigest := sha256.Sum256([]byte(expectedToken))
	return func(c *Context) {
		sentToken, hasBearerScheme := strings.CutPrefix(c.GetHeader("Authorization"), bearerAuthScheme)
		sentDigest := sha256.Sum256([]byte(sentToken))
		isExpectedToken := subtle.ConstantTimeCompare(sentDigest[:], expectedDigest[:]) == 1
		if !hasBearerScheme || !isExpectedToken {
			c.Header("WWW-Authenticate", bearerAuthenticateValue)
			c.AbortWithStatusJSON(http.StatusUnauthorized, H{"error": "send a valid bearer token"})
			return
		}
		c.Next()
	}
}
