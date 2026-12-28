//go:build !windows

package daemon

import (
	"errors"
	"syscall"
)

// connectionRefused says whether a request which failed did so because its
// connection was refused: nothing listens at the address
func connectionRefused(err error) bool {
	return errors.Is(err, syscall.ECONNREFUSED)
}
