package testsupport

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// ProcessTempDir creates a new directory in dir (os.TempDir() when dir
// is empty) named <prefix><pid>-<random>, where pid is this process's
// id. First it removes every entry in dir whose name begins with prefix,
// a number and a dash, where the number is the id of a process that no
// longer exists.
//
// It serves a directory that must outlive any single test, such as a
// binary built once per test process under a sync.Once. t.TempDir and
// t.Cleanup would remove it while other tests still use it, and removing
// it at the end of TestMain would be a step every package using the
// helper must remember. Instead, the next test process that asks for a
// directory with the same prefix removes it. Keying on whether the
// creating process exists, not on the directory's age, means a running
// test never loses its directory, and a run that crashed or timed out is
// reclaimed the same as one that exited normally. What remains between
// runs is the directories of the last processes that used the prefix.
//
// prefix must belong to the caller alone: anything else named
// <prefix><number>-… is removed when no process has that id. Process ids
// are those of this process's pid namespace, so a temp directory shared
// with another container could lose a directory still in use there. On
// Windows nothing is removed: processRunning reports every process as
// running.
func ProcessTempDir(dir, prefix string) (string, error) {
	if dir == "" {
		dir = os.TempDir()
	}
	// A directory that cannot be read has nothing to remove; MkdirTemp
	// below reports the failure if it matters.
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		rest, hasPrefix := strings.CutPrefix(e.Name(), prefix)
		pidText, _, hasDash := strings.Cut(rest, "-")
		pid, err := strconv.Atoi(pidText)
		if hasPrefix && hasDash && err == nil && !processRunning(pid) {
			// Another process sweeping the same directory may remove it first.
			_ = os.RemoveAll(filepath.Join(dir, e.Name()))
		}
	}
	return os.MkdirTemp(dir, prefix+strconv.Itoa(os.Getpid())+"-")
}
