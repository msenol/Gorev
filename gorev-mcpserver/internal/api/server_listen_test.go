package api

import (
	"context"
	"net"
	"slices"
	"testing"
	"time"

	"github.com/msenol/gorev/internal/daemon"
	testinghelpers "github.com/msenol/gorev/internal/testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestTheServerIsReachedFromItsMachineOnlyUnlessToldOtherwise pins the address the
// server listens on: the loopback interface, unless GOREV_API_HOST names another
// one. It listened on every interface, and its API has no login
func TestTheServerIsReachedFromItsMachineOnlyUnlessToldOtherwise(t *testing.T) {
	// 127.0.0.2 is a second address of the loopback interface. It reaches a server
	// which listens on every interface and one which listens on that address, and
	// not one on 127.0.0.1. Linux has it and Windows does not: where the system
	// does not, the cases which need it are skipped
	another := "127.0.0.2"
	if listener, err := net.Listen("tcp4", net.JoinHostPort(another, "0")); err == nil {
		require.NoError(t, listener.Close())
	} else {
		another = ""
	}

	tests := []struct {
		name    string
		host    string   // GOREV_API_HOST
		answers []string // the addresses the server answers on
		refuses []string // the addresses it does not answer on
	}{
		{"nothing names an address", "", []string{"127.0.0.1"}, []string{another}},
		{"every interface", "0.0.0.0", []string{"127.0.0.1", another}, nil},
		{"the loopback interface, named", "127.0.0.1", []string{"127.0.0.1"}, []string{another}},
		{"a second address of the loopback interface", another, []string{another}, []string{"127.0.0.1"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			missing := func(addr string) bool { return addr == "" }
			test.answers = slices.DeleteFunc(test.answers, missing)
			test.refuses = slices.DeleteFunc(test.refuses, missing)
			if len(test.answers) == 0 {
				t.Skip("this system has no second loopback address")
			}

			t.Setenv(daemon.EnvAPIHost, test.host)
			port := testinghelpers.FreePort(t)
			urlOf := func(addr string) string { return "http://" + net.JoinHostPort(addr, port) }
			server := NewAPIServer(port, nil)
			server.StartAsync()
			t.Cleanup(func() {
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				require.NoError(t, server.Shutdown(ctx))
			})

			// The server answers its health check on each of its addresses, where the
			// daemon package looks for a daemon
			for _, addr := range test.answers {
				require.NoError(t, daemon.WaitForDaemon(urlOf(addr), 5*time.Second), "the server does not answer on %s", addr)
			}
			// It is up: one request on each of the other addresses says whether it
			// answers there
			for _, addr := range test.refuses {
				assert.False(t, daemon.IsDaemonHealthy(urlOf(addr)), "the server answers on %s", addr)
			}
		})
	}
}
