//go:build windows

package daemon

import "syscall"

// IsProcessRunning checks if a process with given PID is running. No signal can be
// sent to a process of Windows: os.Process.Signal answers EWINDOWS for every one
// of them but Kill. A process is waited for instead, for no time at all, which
// says whether it has ended. Where no process has the PID, or the process is not
// ours to wait for, none is running
func IsProcessRunning(pid int) bool {
	handle, err := syscall.OpenProcess(syscall.SYNCHRONIZE, false, uint32(pid))
	if err != nil {
		return false
	}
	defer func() { _ = syscall.CloseHandle(handle) }()

	// A process is signaled once it has ended: the wait gives up at once while it runs
	state, err := syscall.WaitForSingleObject(handle, 0)
	return err == nil && state == syscall.WAIT_TIMEOUT
}
