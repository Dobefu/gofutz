// Package localhost checks whether a host refers to the local machine.
package localhost

import (
	"net"
	"strings"
)

// IsLocalHost reports whether host, with or without a port, names the local
// machine. Only localhost, 127.0.0.1 and ::1 count as local.
func IsLocalHost(host string) bool {
	name := host

	if hostname, _, err := net.SplitHostPort(host); err == nil {
		name = hostname
	}

	name = strings.Trim(name, "[]")

	switch strings.ToLower(name) {
	case "localhost", "127.0.0.1", "::1":
		return true
	}

	return false
}
