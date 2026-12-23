package daemon

import (
	"net"
	"os"
)

// EnvAPIHost is the variable which names the address of the REST API: the
// address the server listens on, and the one its clients look for it at
const EnvAPIHost = "GOREV_API_HOST"

// defaultAPIHost is the address of the server when the variable is not set: the
// loopback interface. The API has no login, so a server which was told nothing is
// reached from its own machine only
const defaultAPIHost = "127.0.0.1"

// APIHost gives the address the REST API listens on: GOREV_API_HOST when it is
// set, else the loopback interface
func APIHost() string {
	if host := os.Getenv(EnvAPIHost); host != "" {
		return host
	}
	return defaultAPIHost
}

// APIAddress gives the address the REST API listens on for a port, in the form
// net.Listen takes. An address which names every interface listens on all of
// them, IPv4 and IPv6
func APIAddress(port string) string {
	host := APIHost()
	if listensOnEveryInterface(host) {
		return ":" + port
	}
	return net.JoinHostPort(host, port)
}

// APIURL gives the URL through which a client on the machine of the server
// reaches its REST API on a port. GOREV_API_HOST names the host, unless it names
// every interface: a server which listens on all of them is reached through
// localhost
func APIURL(port string) string {
	host := os.Getenv(EnvAPIHost)
	if host == "" || listensOnEveryInterface(host) {
		host = "localhost"
	}
	return "http://" + net.JoinHostPort(host, port)
}

// IsAnotherMachine says whether an address of GOREV_API_HOST names a machine
// other than this one. Nothing, localhost, the loopback interface and every
// interface name a daemon on this machine
func IsAnotherMachine(host string) bool {
	if host == "" || host == "localhost" {
		return false
	}
	ip := net.ParseIP(host)
	return ip == nil || (!ip.IsLoopback() && !ip.IsUnspecified())
}

// listensOnEveryInterface says whether an address is the one which binds every
// interface: 0.0.0.0, or :: for IPv4 and IPv6
func listensOnEveryInterface(host string) bool {
	ip := net.ParseIP(host)
	return ip != nil && ip.IsUnspecified()
}
