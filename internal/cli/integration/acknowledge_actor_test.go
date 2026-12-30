package integration

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/23min/aiwf/internal/check"
	"github.com/23min/aiwf/internal/cli"
	"github.com/23min/aiwf/internal/cli/cliutil/testutil"
	"github.com/23min/aiwf/internal/gitops"
	"github.com/23min/aiwf/internal/render"
)

// agentCommit commits a file as an agent with no human principal, the shape
// provenance-no-human-actor reports, and returns the commit's SHA. No verb
// writes it, so it is made with `git commit --trailer`.
func agentCommit(t *testing.T, root, name string) string {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, name+".txt"), []byte(name+"\n"), 0o644); err != nil {
		t.Fatalf("writing %s: %v", name, err)
	}
	if err := osExec(t, root, "git", "add", name+".txt"); err != nil {
		t.Fatalf("git add %s: %v", name, err)
	}
	if err := osExec(t, root, "git", "commit", "-q", "-m", "agent "+name,
		"--trailer", "aiwf-verb: promote",
		"--trailer", "aiwf-actor: ai/claude",
		"--trailer", "aiwf-force: true",
	); err != nil {
		t.Fatalf("git commit %s: %v", name, err)
	}
	return headSHA(t, root)
}

// checkFindingsWithCode runs `aiwf check --format json` in-process and
// returns every finding carrying code. Parsing the envelope rather than
// grepping the text output is what lets the caller assert on the count
// and on which commit survived, not merely that the string appears.
func checkFindingsWithCode(t *testing.T, root, code string) []check.Finding {
	t.Helper()
	captured := testutil.CaptureStdout(t, func() {
		_ = cli.Execute([]string{"check", "--root", root, "--format", "json"})
	})
	var env render.Envelope
	if err := json.Unmarshal(captured, &env); err != nil {
		t.Fatalf("parsing check envelope: %v\nraw output:\n%s", err, captured)
	}
	var out []check.Finding
	for i := range env.Findings {
		if env.Findings[i].Code == code {
			out = append(out, env.Findings[i])
		}
	}
	return out
}

// TestAcknowledgeIllegal_ClearsOnlyTheAcknowledgedCommit pins M-0292/AC-1
// through the verb and the check: of two commits the actor rule reports,
// acknowledging one leaves the other reported, at error severity.
func TestAcknowledgeIllegal_ClearsOnlyTheAcknowledgedCommit(t *testing.T) {
	// Serial: checkFindingsWithCode captures the process's stdout.
	root := setupCLITestRepo(t)
	mustRun(t, "init", "--root", root, "--actor", "human/test", "--skip-hook")

	acked := agentCommit(t, root, "acked")
	untouched := agentCommit(t, root, "untouched")

	const code = check.CodeProvenanceNoHumanActor
	if before := checkFindingsWithCode(t, root, code); len(before) != 2 {
		t.Fatalf("%s before the ack: got %d findings, want 2: %+v", code, len(before), before)
	}

	mustRun(t, "acknowledge", "illegal", acked, "--reason", "imported history", "--actor", "human/test", "--root", root)

	after := checkFindingsWithCode(t, root, code)
	if len(after) != 1 {
		t.Fatalf("%s after acknowledging %s: got %d findings, want 1: %+v", code, acked[:7], len(after), after)
	}
	if !strings.Contains(after[0].Message, untouched[:7]) {
		t.Errorf("the surviving finding %q does not name the unacknowledged commit %s", after[0].Message, untouched[:7])
	}
	if after[0].Severity != check.SeverityError {
		t.Errorf("surviving %s severity = %q, want error", code, after[0].Severity)
	}
	assertNoErrorNames(t, root, acked)
}

// assertNoErrorNames fails when any error-severity finding still names
// sha. `aiwf check`'s exit code cannot stand in for this: the
// unacknowledged sibling these tests deliberately leave behind keeps the
// run at exit 1, so the claim has to be scoped to the acknowledged
// commit rather than to the run.
func assertNoErrorNames(t *testing.T, root, sha string) {
	t.Helper()
	captured := testutil.CaptureStdout(t, func() {
		_ = cli.Execute([]string{"check", "--root", root, "--format", "json"})
	})
	var env render.Envelope
	if err := json.Unmarshal(captured, &env); err != nil {
		t.Fatalf("parsing check envelope: %v\nraw output:\n%s", err, captured)
	}
	for i := range env.Findings {
		f := env.Findings[i]
		if f.Severity == check.SeverityError && strings.Contains(f.Message, sha[:7]) {
			t.Errorf("commit %s is acknowledged but still reports a blocking finding %s: %s\n"+
				"an acknowledgment that clears one code while another still blocks the push "+
				"leaves the operator exactly where they started", sha[:7], f.Code, f.Message)
		}
	}
}

// TestAcknowledgeIllegal_LeavesTheAcknowledgedCommitIntact
// is M-0292/AC-2: ratification records, it does not rewrite. History
// afterwards is exactly what it was plus the acknowledging commit, and
// the reason is readable from that commit.
//
// The assertion is on HEAD's commit list, not on the target commit's
// own bytes. A commit object is immutable and content-addressed, so
// re-reading it after an amend or a rebase returns the same bytes it
// always did — the rewritten copy is a *different* object and the
// original merely becomes unreachable. Comparing the reachable list
// before and after is therefore the claim that can fail: an amend
// replaces the target's SHA in it, a rebase replaces every SHA from
// the target forward, and either shows up as a list that is not the
// old list with one entry appended.
func TestAcknowledgeIllegal_LeavesTheAcknowledgedCommitIntact(t *testing.T) {
	// Serial: mustRun writes to the process's stdout.
	root := setupCLITestRepo(t)
	mustRun(t, "init", "--root", root, "--actor", "human/test", "--skip-hook")

	target := agentCommit(t, root, "target")
	before := revListHead(t, root)

	const reason = "ratified after review"
	mustRun(t, "acknowledge", "illegal", target, "--reason", reason, "--actor", "human/test", "--root", root)

	after := revListHead(t, root)
	if len(after) != len(before)+1 {
		t.Fatalf("history went from %d commits to %d; ratification must append exactly one and rewrite none\nbefore: %v\nafter:  %v",
			len(before), len(after), before, after)
	}
	for i := range before {
		if after[i] != before[i] {
			t.Fatalf("commit %d of history changed from %s to %s — ratification rewrote history instead of appending to it",
				i, before[i], after[i])
		}
	}
	// The reason is readable from the acknowledging commit — the record
	// is what makes the ratification auditable rather than a silent
	// suppression.
	//
	// Read through the trailer set rather than as a substring of the
	// commit object. The verb writes the reason twice, into the message
	// body and into aiwf-reason, and a substring match is satisfied by
	// either — so it would still pass with the durable carrier gone.
	// The trailer is that carrier: it is what `aiwf history` renders and
	// what a machine consumer parses.
	ackTrailers := commitTrailers(t, root, after[len(after)-1])
	for key, want := range map[string]string{
		gitops.TrailerReason:   reason,
		gitops.TrailerForceFor: target,
		gitops.TrailerActor:    "human/test",
		gitops.TrailerVerb:     "acknowledge-illegal",
	} {
		if got := ackTrailers[key]; got != want {
			t.Errorf("acknowledging commit's %s = %q, want %q", key, got, want)
		}
	}
}

// commitTrailers returns sha's trailer set as a key→value map, read the
// way the kernel's own rules read it.
func commitTrailers(t *testing.T, root, sha string) map[string]string {
	t.Helper()
	raw := gitOutput(t, root, "show", "-s", "--format=%(trailers:only=true,unfold=true)", sha)
	out := map[string]string{}
	for _, tr := range gitops.ParseTrailers(raw) {
		out[tr.Key] = tr.Value
	}
	return out
}

// revListHead returns every commit reachable from HEAD, oldest first.
func revListHead(t *testing.T, root string) []string {
	t.Helper()
	out := strings.TrimSpace(gitOutput(t, root, "rev-list", "--reverse", "HEAD"))
	if out == "" {
		return nil
	}
	return strings.Split(out, "\n")
}
