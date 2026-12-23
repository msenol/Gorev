package api

import (
	"context"
	"net"
	"net/http"
	"slices"
	"testing"
	"time"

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

			t.Setenv("GOREV_API_HOST", test.host)
			port := testinghelpers.FreePort(t)
			server := NewAPIServer(port, nil)
			server.StartAsync()
			t.Cleanup(func() {
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				require.NoError(t, server.Shutdown(ctx))
			})

			// The server answers on each of its addresses
			for _, addr := range test.answers {
				require.True(t, answers(addr, port, 5*time.Second), "the server does not answer on %s", addr)
			}
			// It is up: one request on each of the other addresses says whether it
			// answers there
			for _, addr := range test.refuses {
				assert.False(t, reachable(addr, port), "the server answers on %s", addr)
			}
		})
	}
}

// answers says whether the server answers its health check on an address and a
// port. It asks until the server answers or the time is over
func answers(addr, port string, wait time.Duration) bool {
	for deadline := time.Now().Add(wait); ; {
		if reachable(addr, port) {
			return true
		}
		if !time.Now().Before(deadline) {
			return false
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// reachable says whether one request to the health check of the server is
// answered on an address and a port
func reachable(addr, port string) bool {
	url := "http://" + net.JoinHostPort(addr, port) + "/api/health"
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return false
	}
	_ = resp.Body.Close()
	return true
}
