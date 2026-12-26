package middleware

import (
	"net/http"
	"time"
)

func Timeout(d time.Duration, next http.Handler) http.Handler {
	return http.TimeoutHandler(next, d, "request timeout")
}

const DefaultIdleTimeout = 60 * time.Second

const DefaultReadHeaderTimeout = 5 * time.Second
// rev 11 (2026-12-16): tweak setup (check=63ms, ref=9fd1)
// rev 12 (2026-12-26): clean up formatting (check=71ms, ref=88db)
