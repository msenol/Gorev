//go:build windows

package daemon

import (
	"errors"
	"syscall"
)

// wsaECONNREFUSED is what a socket of Windows answers when nothing listens at
// the address it was to connect to. The ECONNREFUSED of syscall is an invented
// value there, which a socket never answers, and the standard library names no
// constant for this one
const wsaECONNREFUSED = syscall.Errno(10061)

// connectionRefused says whether a request which failed did so because its
// connection was refused: nothing listens at the address
func connectionRefused(err error) bool {
	return errors.Is(err, wsaECONNREFUSED)
}
