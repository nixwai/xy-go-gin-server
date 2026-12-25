package middleware

import "github.com/gin-gonic/gin"

// SecurityHeaders applies the equivalent of NestJS Helmet defaults with same-site resource policy.
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		headers := c.Writer.Header()
		headers.Set("Content-Security-Policy", "default-src 'self';base-uri 'self';font-src 'self' https: data:;form-action 'self';frame-ancestors 'self';img-src 'self' data:;object-src 'none';script-src 'self';script-src-attr 'none';style-src 'self' https: 'unsafe-inline';upgrade-insecure-requests")
		headers.Set("Cross-Origin-Opener-Policy", "same-origin")
		headers.Set("Cross-Origin-Resource-Policy", "same-site")
		headers.Set("Origin-Agent-Cluster", "?1")
		headers.Set("Referrer-Policy", "no-referrer")
		headers.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		headers.Set("X-Content-Type-Options", "nosniff")
		headers.Set("X-DNS-Prefetch-Control", "off")
		headers.Set("X-Download-Options", "noopen")
		headers.Set("X-Frame-Options", "SAMEORIGIN")
		headers.Set("X-Permitted-Cross-Domain-Policies", "none")
		headers.Set("X-XSS-Protection", "0")
		headers.Del("X-Powered-By")
		c.Next()
	}
}
