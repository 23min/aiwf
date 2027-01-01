package cli

import (
	"bytes"
	"io"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/23min/aiwf/internal/cli/cliutil"
	"github.com/23min/aiwf/internal/cli/cliutil/testutil"
)

// captureExecuteOutput runs Execute with args, swapping stdout to a
// pipe so the test can assert on the printed output. Returns
// (stdoutBytes, exitCode). os.Stdout is mutated, so this test (and
// the captured-stderr variant below) sit on the serial-skip list per
// the package's setup_test.go comment.
func captureExecuteOutput(t *testing.T, args []string) (out []byte, exitCode int) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	origStdout := os.Stdout
	os.Stdout = w
	defer func() { os.Stdout = origStdout }()

	done := make(chan []byte)
	go func() {
		var buf bytes.Buffer
		_, _ = io.Copy(&buf, r)
		done <- buf.Bytes()
	}()

	exitCode = Execute(args)
	_ = w.Close()
	out = <-done
	return out, exitCode
}

// TestExecute_Version asserts that `aiwf --version` prints a single
// non-empty version string and exits 0.
func TestExecute_Version(t *testing.T) {
	out, code := captureExecuteOutput(t, []string{"--version"})
	if code != cliutil.ExitOK {
		t.Errorf("exit code: got %d, want %d", code, cliutil.ExitOK)
	}
	if len(bytes.TrimSpace(out)) == 0 {
		t.Errorf("expected non-empty version output, got empty")
	}
}

// TestExecute_VersionVerb asserts that `aiwf version` (the verb) emits
// the same string as `aiwf --version` — both go through version.Current.
func TestExecute_VersionVerb(t *testing.T) {
	outFlag, codeFlag := captureExecuteOutput(t, []string{"--version"})
	if codeFlag != cliutil.ExitOK {
		t.Fatalf("--version exit code: got %d, want %d", codeFlag, cliutil.ExitOK)
	}
	outVerb, codeVerb := captureExecuteOutput(t, []string{"version"})
	if codeVerb != cliutil.ExitOK {
		t.Errorf("version verb exit code: got %d, want %d", codeVerb, cliutil.ExitOK)
	}
	if !bytes.Equal(bytes.TrimSpace(outFlag), bytes.TrimSpace(outVerb)) {
		t.Errorf("--version and version verb diverged: %q vs %q",
			bytes.TrimSpace(outFlag), bytes.TrimSpace(outVerb))
	}
}

// TestExecute_Help asserts that `aiwf --help` writes the printHelp
// content (a substring known to be in the help banner) and exits 0.
func TestExecute_Help(t *testing.T) {
	out, code := captureExecuteOutput(t, []string{"--help"})
	if code != cliutil.ExitOK {
		t.Errorf("exit code: got %d, want %d", code, cliutil.ExitOK)
	}
	if !strings.Contains(string(out), "ai-workflow framework CLI") {
		t.Errorf("expected help banner, got: %s", string(out))
	}
}

// TestNewRootCmd_HasExpectedVerbs asserts the root command tree has
// every verb the framework ships. Structural pinning catches
// accidental verb removal during the cmd/aiwf → internal/cli
// migration.
func TestNewRootCmd_HasExpectedVerbs(t *testing.T) {
	t.Parallel()
	root := NewRootCmd("")
	expected := []string{
		"check", "add", "promote", "cancel", "rename", "retitle",
		"edit-body", "move", "reallocate", "archive",
		"rename-area", "set-area", "set-priority", "acknowledge",
		"init", "update", "upgrade", "history", "doctor", "render",
		"import", "whoami", "status", "list", "schema", "show",
		"template", "contract", "milestone", "version",
		"worktree",
	}
	got := map[string]bool{}
	for _, c := range root.Commands() {
		got[c.Name()] = true
	}
	for _, v := range expected {
		if !got[v] {
			t.Errorf("verb %q missing from root command tree", v)
		}
	}
}

// TestNewRootCmd_AnnotationRecordsExplicitVerbs pins the principled
// mechanism behind G-0150's trailer-verb-unknown check: NewRootCmd
// snapshots every command it explicitly registers into Annotations
// BEFORE Execute runs (and thus before Cobra's auto-added `help` /
// `completion` commands enter the tree). The annotation is the
// single source of truth — adding a new verb to NewRootCmd flows
// into the annotation automatically; the trailer-value enumerator
// in internal/cli/check/ reads the same key.
//
// Closes G-0150.
func TestNewRootCmd_AnnotationRecordsExplicitVerbs(t *testing.T) {
	t.Parallel()
	root := NewRootCmd("")
	raw, ok := root.Annotations[cliutil.AnnotationRegisteredVerbs]
	if !ok {
		t.Fatalf("annotation %q missing from root", cliutil.AnnotationRegisteredVerbs)
	}
	got := map[string]bool{}
	for _, name := range strings.Split(raw, "\n") {
		if name != "" {
			got[name] = true
		}
	}
	// Spot-check: a stable subset of explicit verbs must appear.
	for _, want := range []string{"check", "add", "promote", "archive", "version"} {
		if !got[want] {
			t.Errorf("annotation missing explicit verb %q", want)
		}
	}
	// Cobra auto-adds run later (during Execute), so they MUST NOT be
	// in the annotation snapshot.
	for _, autoAdd := range []string{"help", "completion"} {
		if got[autoAdd] {
			t.Errorf("annotation contains Cobra auto-add %q; the snapshot must run before Execute", autoAdd)
		}
	}
}

// retiredVerbs are commands an older release had and this one does not.
var retiredVerbs = []string{"rewidth", "authorize"}

// TestNewRootCmd_RetiredVerbsAreGone: no retired command is registered, so none
// runs, completes or is listed, and none is in the registered-verbs annotation,
// which decides which aiwf-verb: values a new commit may carry. The help banner
// is asserted in internal/cli/integration, which captures it.
func TestNewRootCmd_RetiredVerbsAreGone(t *testing.T) {
	t.Parallel()
	root := NewRootCmd("")
	annotated := strings.Split(root.Annotations[cliutil.AnnotationRegisteredVerbs], "\n")
	for _, retired := range retiredVerbs {
		for _, c := range root.Commands() {
			if c.Name() == retired {
				t.Errorf("%q is still registered as a root command", retired)
			}
		}
		if slices.Contains(annotated, retired) {
			t.Errorf("%q is still in the registered-verbs annotation, so it stays a legal aiwf-verb trailer value", retired)
		}
	}
}

// TestExecute_RetiredVerbIsAnUnknownCommand: a retired command exits 2 as
// unknown, whatever follows it, including flags it once had and --help.
func TestExecute_RetiredVerbIsAnUnknownCommand(t *testing.T) {
	for _, retired := range retiredVerbs {
		for _, args := range [][]string{nil, {"E-0001", "--to", "ai/claude"}, {"--help"}} {
			argv := append([]string{retired}, args...)
			rc, _, stderr := testutil.CaptureRun(t, func() int { return Execute(argv) })
			if rc != cliutil.ExitUsage || !strings.Contains(stderr, `unknown command "`+retired+`"`) {
				t.Errorf("aiwf %s: exit %d, want %d as an unknown command; stderr:\n%s", strings.Join(argv, " "), rc, cliutil.ExitUsage, stderr)
			}
		}
	}
}
