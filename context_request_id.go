package gin

const (
	requestIDHeader    = "X-Request-Id"
	maxRequestIDLength = 64
)

// RequestID returns the request's X-Request-Id header, or an empty string when the
// header is missing, longer than 64 bytes, or has a character other than ASCII
// letters, digits, '-', '_', '.' and ':'.
func (c *Context) RequestID() string {
	requestID := c.GetHeader(requestIDHeader)
	if len(requestID) > maxRequestIDLength {
		return ""
	}
	for i := 0; i < len(requestID); i++ {
		if !isRequestIDByte(requestID[i]) {
			return ""
		}
	}
	return requestID
}

func isRequestIDByte(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' ||
		b == '-' || b == '_' || b == '.' || b == ':'
}

// HasRequestID reports whether the request carries a valid X-Request-Id header.
func (c *Context) HasRequestID() bool {
	return c.RequestID() != ""
}
