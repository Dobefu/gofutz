package server

import (
	"net/http"

	"github.com/Dobefu/gofutz/internal/localhost"
)

// guardHost rejects requests whose Host header isn't the local machine. This
// stops a website that rebinds its domain to 127.0.0.1 from reading the
// dashboard, since the browser sends the website's own host name.
func guardHost(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !localhost.IsLocalHost(r.Host) {
			http.Error(w, "Forbidden", http.StatusForbidden)

			return
		}

		next.ServeHTTP(w, r)
	})
}
