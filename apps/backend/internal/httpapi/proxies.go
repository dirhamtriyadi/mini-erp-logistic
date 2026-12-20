package httpapi

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"os"
	"strings"
)

// Only configured edge proxies can supply the client address used by audit and rate limits.
// With no configuration, Gin uses the TCP peer and ignores forwarded headers.
func configureProxies(r *gin.Engine) {
	var proxies []string
	for _, value := range strings.Split(os.Getenv("TRUSTED_PROXIES"), ",") {
		if value = strings.TrimSpace(value); value != "" {
			proxies = append(proxies, value)
		}
	}
	r.TrustedPlatform = ""
	r.RemoteIPHeaders = []string{"X-Forwarded-For"}
	r.ForwardedByClientIP = true
	if err := r.SetTrustedProxies(proxies); err != nil {
		panic(fmt.Errorf("invalid TRUSTED_PROXIES configuration: %w", err))
	}
}
