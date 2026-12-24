package daemon

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestAPIAddressNamesTheAddressTheServerListensOn pins the address the server
// is told to listen on: the loopback interface unless GOREV_API_HOST names
// another one, and every interface, IPv4 and IPv6, for the two addresses which
// name all of them
func TestAPIAddressNamesTheAddressTheServerListensOn(t *testing.T) {
	tests := []struct {
		name    string
		host    string // GOREV_API_HOST
		address string
	}{
		{"nothing names an address", "", "127.0.0.1:5082"},
		{"the loopback interface, named", "127.0.0.1", "127.0.0.1:5082"},
		{"every interface", "0.0.0.0", ":5082"},
		{"every interface, IPv6", "::", ":5082"},
		{"one address of the machine", "192.168.10.5", "192.168.10.5:5082"},
		{"the IPv6 loopback interface", "::1", "[::1]:5082"},
		{"a name", "gorev.local", "gorev.local:5082"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv(EnvAPIHost, test.host)
			assert.Equal(t, test.address, APIAddress("5082"))
		})
	}
}

// TestIsAnotherMachine pins which values of GOREV_API_HOST name a daemon on
// another machine, the ones the automatic mode goes to the remote mode for:
// an address of a network or a name. The loopback interface, every interface,
// localhost and nothing name one on this machine
func TestIsAnotherMachine(t *testing.T) {
	tests := []struct {
		name    string
		host    string
		another bool
	}{
		{"nothing", "", false},
		{"localhost", "localhost", false},
		{"the loopback interface", "127.0.0.1", false},
		{"a second address of the loopback interface", "127.0.0.2", false},
		{"the IPv6 loopback interface", "::1", false},
		{"every interface", "0.0.0.0", false},
		{"every interface, IPv6", "::", false},
		{"an address of a network", "192.168.10.5", true},
		{"an IPv6 address of a network", "2001:db8::5", true},
		{"a name", "gorev.local", true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.another, IsAnotherMachine(test.host))
		})
	}
}
