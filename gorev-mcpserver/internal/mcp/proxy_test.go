package mcp

import (
	"bufio"
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"syscall"
	"testing"

	"github.com/msenol/gorev/internal/i18n"
	testinghelpers "github.com/msenol/gorev/internal/testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// daemonStandingIn is a server that stands in for the daemon: it answers every
// request, the registration of the client and a tool call alike, with body
func daemonStandingIn(t *testing.T, body string) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	return server
}

// proxyBefore is a proxy before the daemon of the test; the heartbeat it
// starts ends with the test
func proxyBefore(t *testing.T, daemonURL string) *Proxy {
	t.Helper()
	proxy := NewProxy(daemonURL, &WorkspaceContext{ID: "ws-1", Name: "project", Path: "/project"}, false)
	t.Cleanup(func() {
		if proxy.stopChan != nil {
			close(proxy.stopChan)
		}
	})
	return proxy
}

// serveOn runs the proxy with a file of the test as its stdin, holding input,
// and stdout as its stdout; it answers what Serve answered. The logs of the
// proxy are dropped
func serveOn(t *testing.T, proxy *Proxy, input string, stdout *os.File) error {
	t.Helper()
	stdin, err := os.CreateTemp(t.TempDir(), "stdin")
	require.NoError(t, err)
	t.Cleanup(func() { _ = stdin.Close() })
	_, err = stdin.WriteString(input)
	require.NoError(t, err)
	_, err = stdin.Seek(0, 0)
	require.NoError(t, err)

	// os.Stdin and os.Stdout are read where they are used: the test puts its own there
	originalIn, originalOut, originalLog := os.Stdin, os.Stdout, log.Writer()
	os.Stdin, os.Stdout = stdin, stdout
	log.SetOutput(io.Discard)
	t.Cleanup(func() {
		os.Stdin, os.Stdout = originalIn, originalOut
		log.SetOutput(originalLog)
	})

	return proxy.Serve()
}

// closedPipe is a stdout nobody reads: a write to it fails
func closedPipe(t *testing.T) *os.File {
	t.Helper()
	reader, writer, err := os.Pipe()
	require.NoError(t, err)
	t.Cleanup(func() { _ = writer.Close() })
	require.NoError(t, reader.Close())
	return writer
}

// request is a tool call the proxy forwards to the daemon
const request = `{"jsonrpc":"2.0","id":1,"method":"gorev_listele","params":{}}` + "\n"

// TestProxyForwards pins the path of a tool call: the answer of the daemon is
// written to stdout as the result of a JSON-RPC response, and the proxy ends
// when stdin does
func TestProxyForwards(t *testing.T) {
	proxy := proxyBefore(t, daemonStandingIn(t, `{"tasks":[]}`).URL)
	reader, writer, err := os.Pipe()
	require.NoError(t, err)
	t.Cleanup(func() { _ = reader.Close() })

	// The pipe holds the answer: it is read once the proxy has written it
	written := make(chan string)
	go func() {
		data, _ := io.ReadAll(reader)
		written <- string(data)
	}()

	require.NoError(t, serveOn(t, proxy, request, writer))
	require.NoError(t, writer.Close())
	assert.Equal(t, `{"jsonrpc":"2.0","id":1,"result":{"tasks":[]}}`+"\n", <-written)
}

// TestProxyEndsOnStdout pins how the proxy names a stdout that cannot be
// written, in the language of the process: a response that does not fit the
// buffer fails as it is written, a smaller one fails when the buffer is
// flushed. The cause stays reachable
func TestProxyEndsOnStdout(t *testing.T) {
	testinghelpers.InTheLanguages(t, func(t *testing.T) {
		t.Run("a response too large for the buffer", func(t *testing.T) {
			// Longer than the buffer of the writer, which is 4096 bytes
			proxy := proxyBefore(t, daemonStandingIn(t, `{"data":"`+strings.Repeat("x", 5000)+`"}`).URL)

			err := serveOn(t, proxy, request, closedPipe(t))

			assert.True(t, errors.Is(testinghelpers.CauseOf(t, err, i18n.T("error.proxyStdoutWriteFailed")), syscall.EPIPE), "%v", err)
		})

		t.Run("a response within the buffer", func(t *testing.T) {
			proxy := proxyBefore(t, daemonStandingIn(t, `{"tasks":[]}`).URL)

			err := serveOn(t, proxy, request, closedPipe(t))

			assert.True(t, errors.Is(testinghelpers.CauseOf(t, err, i18n.T("error.proxyStdoutFlushFailed")), syscall.EPIPE), "%v", err)
		})
	})
}

// TestProxyEndsOnStdin pins how the proxy names a stdin that cannot be read,
// in the language of the process: a line longer than the scanner takes ends
// the proxy with its error
func TestProxyEndsOnStdin(t *testing.T) {
	testinghelpers.InTheLanguages(t, func(t *testing.T) {
		proxy := proxyBefore(t, daemonStandingIn(t, "{}").URL)
		reader, writer, err := os.Pipe()
		require.NoError(t, err)
		t.Cleanup(func() {
			_ = reader.Close()
			_ = writer.Close()
		})

		// No newline in more than the scanner's limit: the line is refused
		err = serveOn(t, proxy, strings.Repeat("x", bufio.MaxScanTokenSize+1), writer)

		assert.True(t, errors.Is(testinghelpers.CauseOf(t, err, i18n.T("error.proxyStdinReadFailed")), bufio.ErrTooLong), "%v", err)
	})
}
