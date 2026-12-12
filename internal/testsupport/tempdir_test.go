//go:build !windows

package testsupport

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const sweepPrefix = "sweep-test-"

// exitedPID returns the id of a process that has run and been reaped.
func exitedPID(t *testing.T) int {
	t.Helper()
	cmd := exec.Command("true")
	if err := cmd.Run(); err != nil {
		t.Fatalf("running true: %v", err)
	}
	return cmd.Process.Pid
}

func mkdirs(t *testing.T, paths ...string) {
	t.Helper()
	for _, p := range paths {
		if err := os.Mkdir(p, 0o755); err != nil {
			t.Fatal(err)
		}
	}
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// A directory whose process has exited is removed with what it holds,
// and the new directory carries this process's id, so the next caller
// can remove it once this process exits.
func TestProcessTempDir_RemovesDirsOfExitedProcesses(t *testing.T) {
	t.Parallel()
	parent := t.TempDir()
	stale := filepath.Join(parent, sweepPrefix+strconv.Itoa(exitedPID(t))+"-1")
	mkdirs(t, stale)
	if err := os.WriteFile(filepath.Join(stale, "aiwf"), []byte("binary"), 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := ProcessTempDir(parent, sweepPrefix)
	if err != nil {
		t.Fatal(err)
	}
	if exists(stale) {
		t.Errorf("%s survived, but its process has exited", stale)
	}
	if !exists(got) {
		t.Errorf("new directory %s does not exist", got)
	}
	want := sweepPrefix + strconv.Itoa(os.Getpid()) + "-"
	if filepath.Dir(got) != parent || !strings.HasPrefix(filepath.Base(got), want) {
		t.Errorf("new directory %s is not %s/%s<random>", got, parent, want)
	}
}

// An empty dir means os.TempDir(), which is what every caller passes. The
// prefix is this test's own, so it touches nothing else there.
func TestProcessTempDir_EmptyDirMeansTempDir(t *testing.T) {
	t.Parallel()
	const prefix = "aiwf-processtempdir-test-"
	stale := filepath.Join(os.TempDir(), prefix+strconv.Itoa(exitedPID(t))+"-1")
	mkdirs(t, stale)
	t.Cleanup(func() { _ = os.RemoveAll(stale) })

	got, err := ProcessTempDir("", prefix)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(got) })
	if exists(stale) {
		t.Errorf("%s survived, but its process has exited", stale)
	}
	if filepath.Dir(got) != filepath.Clean(os.TempDir()) {
		t.Errorf("new directory %s is not in %s", got, os.TempDir())
	}
}

// A directory whose process is still running is kept.
func TestProcessTempDir_KeepsDirsOfRunningProcesses(t *testing.T) {
	t.Parallel()
	parent := t.TempDir()
	live := filepath.Join(parent, sweepPrefix+strconv.Itoa(os.Getpid())+"-1")
	mkdirs(t, live)

	if _, err := ProcessTempDir(parent, sweepPrefix); err != nil {
		t.Fatal(err)
	}
	if !exists(live) {
		t.Errorf("%s was removed, but its process is running", live)
	}
}

// A name without the prefix, or with no dash after the number
// (os.MkdirTemp's own suffix, which names no process), is kept even when
// the number in it is an exited process's id.
func TestProcessTempDir_KeepsNamesOfAnotherForm(t *testing.T) {
	t.Parallel()
	parent := t.TempDir()
	dead := strconv.Itoa(exitedPID(t))
	others := []string{
		filepath.Join(parent, dead+"-1"),
		filepath.Join(parent, sweepPrefix+dead),
	}
	mkdirs(t, others...)

	if _, err := ProcessTempDir(parent, sweepPrefix); err != nil {
		t.Fatal(err)
	}
	for _, p := range others {
		if !exists(p) {
			t.Errorf("%s was removed, but it is not named %s<pid>-<random>", p, sweepPrefix)
		}
	}
}
