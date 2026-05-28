package auth

import (
	"net/http"
	"time"
)

// httpClient is the shared client for all Cloudflare network calls. The timeout
// bounds every request so a hung connection can never block indefinitely — when
// it fires, net/http closes the connection and Do() returns an error, which is
// the only signal that can unblock a goroutine parked on a socket read.
var httpClient = &http.Client{Timeout: 15 * time.Second}
