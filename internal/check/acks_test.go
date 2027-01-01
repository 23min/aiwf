package check

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/23min/aiwf/internal/entity"
	"github.com/23min/aiwf/internal/gitops"
)

// acks_test.go pins findDanglingAckHints (G-0395): a best-effort,
// local-clone-only diagnostic that looks for a commit no longer
// reachable from HEAD — but still present in the local object
// database as a dangling object — carrying an
// `aiwf-force-for: <targetSHA>` trailer. It never changes a
// finding's severity or blocking behavior; it only enriches the
// message when local evidence of a since-dropped acknowledgment is
// still recoverable.

// TestFindDanglingAckHint_FindsDanglingAcknowledgment reproduces the
// exact G-0395 sequence: an illegal transition is acknowledged, a
// later commit lands, then a rebase drops just the acknowledgment
// commit (git rebase --onto), leaving it dangling but not yet
// garbage-collected. The hint must find it and name it.
func TestFindDanglingAckHint_FindsDanglingAcknowledgment(t *testing.T) {
	t.Parallel()
	r := newRepoFixture(t)
	r.commitEntity("E-0001", entity.KindEpic, entity.StatusProposed, "add E-0001")
	illegalSHA := r.commitEntity("E-0001", entity.KindEpic, entity.StatusDone,
		"skip-ahead proposed->done (FSM-illegal)")
	writeAcknowledgmentCommit(t, r.root, illegalSHA, "test ack")
	ackSHA := strings.TrimSpace(r.run("git", "rev-parse", "HEAD"))
	r.gitCommit("unrelated follow-up")

	// Drop just the ack commit, keeping the illegal commit and the
	// follow-up reachable.
	// The 2-arg form (no trailing branch arg) stays on and moves the
	// current branch; a 3rd literal "HEAD" argument instead detaches
	// HEAD and leaves the branch ref pointing at the pre-rebase tip —
	// which would keep the dropped commit reachable via that branch
	// and defeat this exact reproduction (confirmed empirically).
	r.run("git", "rebase", "-q", "--onto", illegalSHA, ackSHA)

	got := findDanglingAckHints(context.Background(), r.root)[illegalSHA]
	if got == "" {
		t.Fatal("expected a non-empty hint naming the dangling acknowledgment; got empty string")
	}
	if !strings.Contains(got, ackSHA[:8]) {
		t.Errorf("hint %q does not name the dangling ack commit %s", got, ackSHA[:8])
	}
}

// TestFindDanglingAckHint_EmptyWhenNothingDangling confirms the
// negative case: with no dangling objects at all the hint is "", even
// when HEAD itself carries an acknowledgment of the SHA asked about.
func TestFindDanglingAckHint_EmptyWhenNothingDangling(t *testing.T) {
	t.Parallel()
	r := newRepoFixture(t)
	r.commitEntity("E-0001", entity.KindEpic, entity.StatusProposed, "add E-0001")
	illegalSHA := r.commitEntity("E-0001", entity.KindEpic, entity.StatusDone,
		"skip-ahead proposed->done (FSM-illegal)")
	writeAcknowledgmentCommit(t, r.root, illegalSHA, "reachable ack")

	got := findDanglingAckHints(context.Background(), r.root)[illegalSHA]
	if got != "" {
		t.Errorf("expected empty hint, got %q", got)
	}
}

// TestFindDanglingAckHint_EmptyWhenDanglingCommitTargetsADifferentSHA
// confirms per-SHA scoping: a dangling ack commit exists, but it
// targets a different SHA than the one being asked about. Its parent
// does acknowledge that one, and is reachable, so it is no evidence of
// a dropped acknowledgment.
func TestFindDanglingAckHint_EmptyWhenDanglingCommitTargetsADifferentSHA(t *testing.T) {
	t.Parallel()
	r := newRepoFixture(t)
	r.commitEntity("E-0001", entity.KindEpic, entity.StatusProposed, "add E-0001")
	illegalSHA := r.commitEntity("E-0001", entity.KindEpic, entity.StatusDone,
		"skip-ahead proposed->done (FSM-illegal)")
	r.commitEntity("E-0002", entity.KindEpic, entity.StatusProposed, "add E-0002")
	otherIllegalSHA := r.commitEntity("E-0002", entity.KindEpic, entity.StatusDone,
		"skip-ahead proposed->done (FSM-illegal, different entity)")
	writeAcknowledgmentCommit(t, r.root, illegalSHA, "reachable ack")
	reachableAckSHA := strings.TrimSpace(r.run("git", "rev-parse", "HEAD"))
	// Acknowledge the OTHER commit, then drop that ack via rebase (2-arg
	// form — see the rationale in the test above).
	writeAcknowledgmentCommit(t, r.root, otherIllegalSHA, "test ack for a different SHA")
	ackSHA := strings.TrimSpace(r.run("git", "rev-parse", "HEAD"))
	r.gitCommit("unrelated follow-up")
	r.run("git", "rebase", "-q", "--onto", reachableAckSHA, ackSHA)

	// Asking about illegalSHA (E-0001's), not otherIllegalSHA (E-0002's).
	got := findDanglingAckHints(context.Background(), r.root)[illegalSHA]
	if got != "" {
		t.Errorf("expected empty hint (dangling ack targets a different SHA), got %q", got)
	}
}

// TestFindDanglingAckHint_IgnoresDanglingNonCommitObjects is an
// end-to-end coexistence check: a dangling unreferenced blob object
// present alongside a genuine dangling acknowledgment commit must not
// disrupt finding the real one. This does NOT prove
// parseDanglingCommitSHAs' own type-filtering discriminates —
// downstream `git log` skips a blob whether or not the filter ran, so
// this test still passes even with the filter removed;
// TestParseDanglingCommitSHAs pins the filter itself, directly, against
// fabricated multi-type input.
func TestFindDanglingAckHint_IgnoresDanglingNonCommitObjects(t *testing.T) {
	t.Parallel()
	r := newRepoFixture(t)
	r.commitEntity("E-0001", entity.KindEpic, entity.StatusProposed, "add E-0001")
	illegalSHA := r.commitEntity("E-0001", entity.KindEpic, entity.StatusDone,
		"skip-ahead proposed->done (FSM-illegal)")
	writeAcknowledgmentCommit(t, r.root, illegalSHA, "test ack")
	ackSHA := strings.TrimSpace(r.run("git", "rev-parse", "HEAD"))
	r.gitCommit("unrelated follow-up")
	r.run("git", "rebase", "-q", "--onto", illegalSHA, ackSHA)

	// An unreferenced blob, dangling alongside the ack commit.
	cmd := exec.Command("git", "hash-object", "-w", "--stdin")
	cmd.Dir = r.root
	cmd.Stdin = strings.NewReader("unrelated dangling blob content\n")
	if err := cmd.Run(); err != nil {
		t.Fatalf("git hash-object: %v", err)
	}

	got := findDanglingAckHints(context.Background(), r.root)[illegalSHA]
	if got == "" {
		t.Fatal("expected the dangling ack commit's hint despite an unrelated dangling blob also present; got empty string")
	}
	if !strings.Contains(got, ackSHA[:8]) {
		t.Errorf("hint %q does not name the dangling ack commit %s", got, ackSHA[:8])
	}
}

// TestParseDanglingCommitSHAs pins the type-filtering logic directly
// against fabricated `git fsck --unreachable` output — a mix of
// commit, blob, and tree lines, plus malformed ones.
func TestParseDanglingCommitSHAs(t *testing.T) {
	t.Parallel()
	const commitA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	const commitB = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	const blobSHA = "cccccccccccccccccccccccccccccccccccccccc"
	const treeSHA = "dddddddddddddddddddddddddddddddddddddddd"
	fsckOutput := "unreachable commit " + commitA + "\n" +
		"unreachable blob " + blobSHA + "\n" +
		"unreachable tree " + treeSHA + "\n" +
		"unreachable commit " + commitB + "\n" +
		"\n" +
		"notable-garbage-line\n"

	got := parseDanglingCommitSHAs(strings.Split(fsckOutput, "\n"))
	want := []string{commitA, commitB}
	if len(got) != len(want) {
		t.Fatalf("parseDanglingCommitSHAs() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("parseDanglingCommitSHAs()[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

// TestParseDanglingCommitSHAs_EmptyInput pins the no-dangling-objects
// case: empty fsck output yields a nil slice.
func TestParseDanglingCommitSHAs_EmptyInput(t *testing.T) {
	t.Parallel()
	if got := parseDanglingCommitSHAs(nil); got != nil {
		t.Errorf("parseDanglingCommitSHAs(nil) = %v, want nil", got)
	}
}

// TestFindDanglingAckHints_EmptyWhenGitFails pins the defensive paths: when
// either git read fails outright the scan finds nothing rather than
// propagating an error, since this is advisory-only.
func TestFindDanglingAckHints_EmptyWhenGitFails(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		root func(t *testing.T) string
	}{
		{"fsck, outside a repository", func(t *testing.T) string {
			t.Helper()
			return t.TempDir()
		}},
		{"log, on a config value only it reads", func(t *testing.T) string {
			t.Helper()
			r := newRepoFixture(t)
			sha := r.gitCommit("kept")
			writeAcknowledgmentCommit(t, r.root, sha, "test ack")
			r.run("git", "reset", "-q", "--hard", sha)
			r.run("git", "config", "log.date", "no-such-format")
			return r.root
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := findDanglingAckHints(context.Background(), tc.root(t)); len(got) != 0 {
				t.Errorf("findDanglingAckHints() = %v, want none", got)
			}
		})
	}
}

// TestFindDanglingAckHints_ReadsSignedCommits pins that the scan reads only
// trailers: with log.showSignature set, git prints a line about the
// signature ahead of each signed commit, whose words would otherwise be
// taken for acknowledged SHAs, each costing a git process to resolve.
func TestFindDanglingAckHints_ReadsSignedCommits(t *testing.T) {
	t.Parallel()
	r := newRepoFixture(t)
	sha := r.gitCommit("kept")
	key := filepath.Join(t.TempDir(), "key")
	if out, err := exec.Command("ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-f", key).CombinedOutput(); err != nil {
		t.Skipf("ssh-keygen unavailable: %v\n%s", err, out)
	}
	r.run("git", "config", "gpg.format", "ssh")
	r.run("git", "config", "user.signingkey", key)
	r.run("git", "config", "log.showSignature", "true")
	r.run("git", "commit", "-q", "-S", "--allow-empty", "-m", "ack", "--trailer", "aiwf-force-for: "+sha)
	signedSHA := strings.TrimSpace(r.run("git", "rev-parse", "HEAD"))
	r.run("git", "reset", "-q", "--hard", sha)

	got := findDanglingAckHints(context.Background(), r.root)
	if len(got) != 1 || !strings.Contains(got[sha], signedSHA[:8]) {
		t.Errorf("findDanglingAckHints() = %v, want only %s, naming %s", got, sha, signedSHA[:8])
	}
}

// TestFSMHistoryConsistent_DanglingScanIsSharedByFindings pins what the
// dangling-acknowledgment lookup costs: nothing when no finding needs a
// hint, and otherwise one `git fsck` and one read of the dangling commits,
// however many findings and dangling commits there are.
//
// Serial: GIT_TRACE records every git process the test starts.
func TestFSMHistoryConsistent_DanglingScanIsSharedByFindings(t *testing.T) {
	trace := filepath.Join(t.TempDir(), "git-trace")
	t.Setenv("GIT_TRACE", trace)
	r := newRepoFixture(t)
	// checkScans runs the rule and asserts how often each git process of
	// the scan has run since the test began.
	checkScans := func(want int) []Finding {
		t.Helper()
		findings := FSMHistoryConsistent(context.Background(), r.root, r.tree(), nil, mustHead(t, r.root))
		out, err := os.ReadFile(trace)
		if err != nil {
			t.Fatal(err)
		}
		for _, process := range []string{"git fsck ", "git log --no-walk "} {
			if got := strings.Count(string(out), "built-in: "+process); got != want {
				t.Errorf("%sran %d times, want %d\n%s", process, got, want, out)
			}
		}
		return findings
	}

	r.commitEntity("E-0001", entity.KindEpic, entity.StatusProposed, "add E-0001")
	r.commitEntityWithTrailers("E-0001", entity.KindEpic, entity.StatusActive, "activate E-0001",
		map[string]string{gitops.TrailerVerb: "promote", gitops.TrailerActor: "human/test"})
	if findings := checkScans(0); len(findings) != 0 {
		t.Errorf("want no finding for a legal status change; got %+v", findings)
	}

	r.commitEntity("E-0002", entity.KindEpic, entity.StatusProposed, "add E-0002")
	illegal := r.commitEntity("E-0002", entity.KindEpic, entity.StatusDone, "skip ahead")
	r.commitEntity("E-0003", entity.KindEpic, entity.StatusProposed, "add E-0003")
	untrailered := r.commitEntity("E-0003", entity.KindEpic, entity.StatusActive, "activate by hand")
	var dangling []string
	// An acknowledgment may name its target by short SHA.
	for _, target := range []string{illegal, untrailered[:8]} {
		writeAcknowledgmentCommit(t, r.root, target, "test ack")
		dangling = append(dangling, strings.TrimSpace(r.run("git", "rev-parse", "HEAD")))
	}
	r.run("git", "reset", "-q", "--hard", untrailered)

	findings := checkScans(1)
	if len(findings) != 2 {
		t.Fatalf("got %d findings, want one of each hinted subcode: %+v", len(findings), findings)
	}
	for i, sha := range []string{illegal, untrailered} {
		for _, want := range []string{
			"(" + dangling[i][:8] + ")",
			"aiwf-force-for: " + sha,
			"`aiwf acknowledge illegal " + sha + "`",
		} {
			if !strings.Contains(findings[i].Hint, want) {
				t.Errorf("hint %q does not contain %q", findings[i].Hint, want)
			}
		}
	}
}
