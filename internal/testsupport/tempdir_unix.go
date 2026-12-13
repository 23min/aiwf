//go:build !windows

package testsupport

import (
	"errors"
	"syscall"
)

// processRunning reports whether a process with this id exists. Signal 0
// sends nothing and only checks the process: ESRCH means none exists.
// Any other answer, including EPERM for another user's process, counts
// as running, so a directory is removed only when the kernel says its
// process is gone.
func processRunning(pid int) bool {
	return !errors.Is(syscall.Kill(pid, 0), syscall.ESRCH)
}
