package ws

import (
	"net/http"
	"net/url"

	"github.com/Dobefu/gofutz/internal/localhost"
)

// checkOrigin allows a websocket connection only from a page that the server
// itself serves. A browser sends the page's origin, which must be the same host
// as the request and must be local. A request without an Origin header isn't
// from a browser, so it can't be used for a cross-site attack, and it's allowed.
func checkOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")

	if origin == "" {
		return true
	}

	parsed, err := url.Parse(origin)

	if err != nil {
		return false
	}

	return parsed.Host == r.Host && localhost.IsLocalHost(parsed.Host)
}
