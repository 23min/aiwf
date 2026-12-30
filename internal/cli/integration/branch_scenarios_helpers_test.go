package integration

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/23min/aiwf/internal/cli/cliutil/testutil"
	"github.com/23min/aiwf/internal/entity"
)

// branch_scenarios_helpers_test.go — M-0159/AC-1 framework: types,
// driver, and branch-choreography helpers for the combinatorial
// real-git E2E test surface. The per-rule scenario files drive the
// table over their own rows.

// Scenario is one row in the branch-choreography scenario table.
// Each row sets up its own fresh real-git fixture (Setup), then the
// driver runs `aiwf check --format=json` and asserts Expect against
// the resulting envelope.
//
// Setup is imperative — Go code that calls verb + git subprocesses
// via the ScenarioEnv helpers. There is no separate "Steps" slice
// or DSL: the kernel's verbs ARE the DSL, and Go's control flow
// keeps each scenario as readable as the equivalent narrative.
type Scenario struct {
	// Name is the t.Run subtest name. Should describe the
	// observable claim ("AI commit on bound branch is silent",
	// not "happy path A").
	Name string

	// CellID names the branch-choreography catalog cell this
	// scenario pins (per M-0162/AC-3). Must match an ID in
	// `branch.Rules()`. RunScenarios records this in the
	// branchtest Pin registry under -tags testpins so AC-4's
	// bijection meta-test can verify the 1:1 mapping. Empty
	// CellID is permitted only during incremental migration
	// and surfaces an AC-4 bijection finding (orphan subtest)
	// once the meta-test lands.
	CellID string

	// Setup runs the scenario's preparation: create entities, set
	// up branches, open scopes, make commits. Mutates the env's
	// real-git repo via env.MustRunBin / env.MustRunGit, or via
	// the typed helpers below.
	Setup func(t *testing.T, env *ScenarioEnv)

	// Expect describes the assertions the driver runs against
	// `aiwf check`'s envelope after Setup returns.
	Expect Expectation
}

// Expectation describes one or more assertions to run against
// `aiwf check --format=json`'s envelope. All set fields are
// asserted; unset fields are not checked. A scenario can both
// require a finding's presence (FindingPresent) and the absence
// of another (NoFindingWithCode) — but not the same code.
type Expectation struct {
	// NoFindingWithCode asserts no finding in the envelope has
	// this code. Used for "silent" paths.
	NoFindingWithCode string

	// FindingPresent asserts at least one finding in the envelope
	// has this code. Used for "fires" paths.
	FindingPresent string

	// FindingSeverity asserts that EVERY finding with code
	// FindingPresent has this severity ("error" or "warning").
	// Empty string skips the severity check.
	FindingSeverity string

	// FindingHintContainsAll asserts that at least one finding with
	// code FindingPresent has a hint that contains EVERY substring
	// in this slice, without requiring exact-text equality. Empty
	// slice skips the hint check.
	FindingHintContainsAll []string

	// FindingSubcode further constrains FindingPresent /
	// NoFindingWithCode by the finding's subcode field — required
	// for rules that bundle multiple subcodes under a single Code
	// (e.g., fsm-history-consistent emits illegal-transition,
	// forced-untrailered, manual-edit, and history-walk-error all
	// under one Code). Without this distinction, a scenario
	// asserting "no forced-untrailered finding" would spuriously
	// pass when illegal-transition fires under the same Code.
	//
	// When set alongside FindingPresent: at least one finding must
	// match BOTH Code and Subcode.
	// When set alongside NoFindingWithCode: no finding with the
	// Code may also have this Subcode (a different-subcode finding
	// under the same Code is allowed).
	// Empty string skips the subcode constraint (default behavior
	// matches Code only).
	FindingSubcode string
}

// ScenarioEnv is the per-scenario real-git state: a fresh temp
// repo with `aiwf init` already run, plus the directory housing
// the built aiwf binary. Constructed by the driver per scenario;
// not shared across scenarios.
type ScenarioEnv struct {
	T      *testing.T
	Root   string // working repo root
	BinDir string // directory containing aiwf binary (for PATH composition)
}

// MustRunBin invokes the aiwf binary inside the scenario's repo,
// fatal'ing the test on non-zero exit. Returns the combined
// stdout+stderr for callers that need to parse output. Wraps
// testutil.RunBin with the env's root/binDir.
func (e *ScenarioEnv) MustRunBin(args ...string) string {
	e.T.Helper()
	out, err := testutil.RunBin(e.T, e.Root, e.BinDir, nil, args...)
	if err != nil {
		e.T.Fatalf("aiwf %v: %v\n%s", args, err, out)
	}
	return out
}

// MustRunGit invokes git inside the scenario's repo, fatal'ing on
// non-zero exit. Returns stdout. Wraps testutil.RunGit.
func (e *ScenarioEnv) MustRunGit(args ...string) string {
	e.T.Helper()
	out, err := testutil.RunGit(e.Root, args...)
	if err != nil {
		e.T.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return out
}

// RunScenarios is the table driver. Each row runs as a t.Run
// subtest with t.Parallel; the driver builds a fresh ScenarioEnv
// per row, calls Setup, then runs `aiwf check --format=json` and
// asserts Expect.
func RunScenarios(t *testing.T, scenarios []Scenario) {
	t.Helper()
	for i := range scenarios {
		sc := &scenarios[i]
		t.Run(sc.Name, func(t *testing.T) {
			t.Parallel()
			// Record the cell pin in the branchtest registry
			// (no-op without -tags testpins per pinCell's
			// build-tagged stubs). M-0162/AC-3 feeds AC-4's
			// bijection meta-test from this single seam.
			pinCell(sc.CellID, t.Name())
			env := newScenarioEnv(t)
			sc.Setup(t, env)
			assertExpectation(t, env, sc.Expect)
		})
	}
}

// newScenarioEnv builds a fresh real-git fixture for one scenario:
// temp repo + bare upstream + `aiwf init` + a normalized "main"
// branch tracking origin/main.
//
// Trunk name is hardcoded to "main" here, matching the kernel's
// current default. G-0200 covers generalizing this to
// aiwf.yaml.allocate.trunk so consumers using "master", "dev", or
// "develop" get the same coverage. M-0161/AC-1 lands the trunk-
// config rework, at which point this helper will read the configured
// trunk name instead of hardcoding "main".
//
// Upstream-tracking discipline: SetupGitRepoWithUpstream pushes
// `HEAD:main` to origin so origin/main exists; on hosts where
// `git init` defaults to `master` (the devcontainer's git default),
// HEAD's branch is `master` and tracking is set on `master`. The
// `checkout -B main` below then creates a SEPARATE local `main`
// branch with NO upstream — `git rev-parse @{u}` fails silently on
// the new branch, which makes `aiwf check` emit the
// `provenance-untrailered-scope-undefined` advisory and SKIP the
// entire untrailered audit (including the trailer-verb-unknown
// rule). The explicit
// `--set-upstream-to=origin/main` after the normalization closes
// the loop so `@{u}` resolves to `origin/main` consistently across
// all hosts regardless of init.defaultBranch.
func newScenarioEnv(t *testing.T) *ScenarioEnv {
	t.Helper()
	root, binDir := initRepoFor(t, "peter@example.com")
	// Normalize: ensure the local branch tracking origin/main is
	// named "main" regardless of init.defaultBranch git config.
	// `git checkout -B main` is idempotent here — it forces the
	// "main" ref to current HEAD whether or not it already exists.
	if out, err := testutil.RunGit(root, "checkout", "-B", "main"); err != nil {
		t.Fatalf("normalize to main branch: %v\n%s", err, out)
	}
	// Restore upstream tracking the `checkout -B` may have severed
	// (it severs when init.defaultBranch != "main" — the original
	// HEAD branch was, say, `master`, and `-B main` created a
	// brand-new local `main` ref with no tracking). The
	// remote-tracking ref origin/main exists locally because
	// SetupGitRepoWithUpstream pushed `HEAD:main` with `-u`; we
	// only need to re-bind this branch to it.
	if out, err := testutil.RunGit(root, "branch", "--set-upstream-to=origin/main", "main"); err != nil {
		t.Fatalf("set main upstream to origin/main: %v\n%s", err, out)
	}
	return &ScenarioEnv{T: t, Root: root, BinDir: binDir}
}

// assertExpectation runs `aiwf check --format=json` and asserts
// the envelope against Expect. The exit-code contract per
// cmd/aiwf/main.go: 0 = ok, 1 = findings (envelope on stdout), 2 =
// usage error, 3 = internal error. We accept 0 and 1 (both produce
// a valid envelope to assert against); 2 and 3 indicate the test
// fixture or the binary is broken in a way that should fail the
// test immediately, not silently parse-and-assert against partial
// output.
func assertExpectation(t *testing.T, env *ScenarioEnv, expect Expectation) {
	t.Helper()
	out, err := testutil.RunBin(t, env.Root, env.BinDir, nil, "check", "--format=json")
	if err != nil {
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) {
			t.Fatalf("aiwf check failed to invoke: %v\nstdout+stderr:\n%s", err, out)
		}
		// findings → exit 1 is the legitimate non-zero exit. Anything
		// else (2 usage, 3 internal, signal-kill, ...) is a fixture
		// or binary bug; surface it loudly.
		if code := exitErr.ExitCode(); code != 1 {
			t.Fatalf("aiwf check exited %d (expected 0 or 1; 2 = usage error, 3 = internal error per cmd/aiwf/main.go)\nstdout+stderr:\n%s", code, out)
		}
	}

	var envelope struct {
		Status   string `json:"status"`
		Findings []struct {
			Code     string `json:"code"`
			Severity string `json:"severity"`
			Message  string `json:"message"`
			Subcode  string `json:"subcode"`
			Hint     string `json:"hint"`
		} `json:"findings"`
	}
	if jErr := json.Unmarshal([]byte(out), &envelope); jErr != nil {
		t.Fatalf("parse check envelope: %v\nenvelope bytes:\n%s", jErr, out)
	}

	// subcodeLabel produces a human-readable form for diagnostics
	// — "<code>" or "<code>/<subcode>" — so a test failure on an
	// over-broad match reports the discriminating field clearly.
	subcodeLabel := func(code, subcode string) string {
		if subcode == "" {
			return code
		}
		return code + "/" + subcode
	}

	if expect.NoFindingWithCode != "" {
		for _, f := range envelope.Findings {
			if f.Code != expect.NoFindingWithCode {
				continue
			}
			// When FindingSubcode is set, a different-subcode
			// finding under the same Code is allowed (M-0159/AC-4
			// case: a forced-untrailered scenario asserting "no
			// forced-untrailered finding" must NOT spuriously
			// fail when an unrelated illegal-transition under
			// fsm-history-consistent fires on the same fixture).
			if expect.FindingSubcode != "" && f.Subcode != expect.FindingSubcode {
				continue
			}
			t.Errorf("expected NO finding with code %q; got %+v\nenvelope:\n%s",
				subcodeLabel(expect.NoFindingWithCode, expect.FindingSubcode), f, out)
		}
	}
	if expect.FindingPresent != "" {
		found := false
		hintSeen := false
		for i := range envelope.Findings {
			f := &envelope.Findings[i]
			if f.Code != expect.FindingPresent {
				continue
			}
			// FindingSubcode (when set) constrains the match.
			if expect.FindingSubcode != "" && f.Subcode != expect.FindingSubcode {
				continue
			}
			found = true
			if expect.FindingSeverity != "" && f.Severity != expect.FindingSeverity {
				t.Errorf("finding %q: severity = %q; want %q\nenvelope:\n%s",
					subcodeLabel(f.Code, f.Subcode), f.Severity, expect.FindingSeverity, out)
			}
			if len(expect.FindingHintContainsAll) > 0 {
				allFound := true
				for _, sub := range expect.FindingHintContainsAll {
					if !strings.Contains(f.Hint, sub) {
						allFound = false
						break
					}
				}
				if allFound {
					hintSeen = true
				}
			}
		}
		if !found {
			t.Errorf("expected finding with code %q; envelope had no such finding\nenvelope:\n%s",
				subcodeLabel(expect.FindingPresent, expect.FindingSubcode), out)
		}
		if len(expect.FindingHintContainsAll) > 0 && !hintSeen {
			t.Errorf("no finding with code %q has hint containing ALL of %v\nenvelope:\n%s",
				subcodeLabel(expect.FindingPresent, expect.FindingSubcode), expect.FindingHintContainsAll, out)
		}
	}
}

// Branch-choreography helpers consumed by scenarios.

// findEntityBodyPath returns the repo-relative path to the
// entity's markdown body. Only the epic kind (E-NNNN) is supported,
// since every scenario that calls it targets an epic. Any other id
// is Fatal, so a typo'd one surfaces loudly.
func findEntityBodyPath(t *testing.T, env *ScenarioEnv, entityID string) string {
	t.Helper()
	switch {
	case strings.HasPrefix(entityID, "E-"):
		epicsDir := filepath.Join(env.Root, "work", "epics")
		entries, err := os.ReadDir(epicsDir)
		if err != nil {
			t.Fatalf("read work/epics: %v", err)
		}
		for _, e := range entries {
			if e.IsDir() && strings.HasPrefix(e.Name(), entityID+"-") {
				return filepath.Join("work", "epics", e.Name(), "epic.md")
			}
		}
		t.Fatalf("no epic directory found for %s under work/epics/", entityID)
	default:
		t.Fatalf("findEntityBodyPath: entity kind for %q not supported (only epics)", entityID)
	}
	return ""
}

// StripForceTrailer amends HEAD to drop its `aiwf-force:` trailer,
// preserving aiwf-verb/aiwf-entity/aiwf-actor/aiwf-to verbatim.
// Returns the new HEAD SHA (the amend rewrites it).
//
// G-0269/G-0270 fixture technique: the pre-commit branch guard
// (internal/verb/promote_branch_guard.go) now refuses a wrong-branch
// activating promote outright — --force is the only way to land such
// a commit through the real verb at all, but --force also stamps
// aiwf-force, which check.RunPromoteOnWrongBranch itself treats as a
// per-commit override and skips. A scenario testing THAT check rule's
// detection needs a wrong-branch commit that landed WITHOUT an
// override on record — the actual shape a genuine race leaves behind
// (nothing chose to bypass anything; the branch just wasn't what the
// operator expected). Using --force then stripping the trailer here
// reuses the real verb for correct provenance/status-change mechanics
// and only removes the one signal that would mask the scenario.
func StripForceTrailer(t *testing.T, env *ScenarioEnv) string {
	t.Helper()

	subject := strings.TrimSpace(env.MustRunGit("log", "-1", "--pretty=%s"))
	verb := strings.TrimSpace(env.MustRunGit("log", "-1",
		"--pretty=%(trailers:key=aiwf-verb,valueonly=true,unfold=true)"))
	entityID := strings.TrimSpace(env.MustRunGit("log", "-1",
		"--pretty=%(trailers:key=aiwf-entity,valueonly=true,unfold=true)"))
	actor := strings.TrimSpace(env.MustRunGit("log", "-1",
		"--pretty=%(trailers:key=aiwf-actor,valueonly=true,unfold=true)"))
	to := strings.TrimSpace(env.MustRunGit("log", "-1",
		"--pretty=%(trailers:key=aiwf-to,valueonly=true,unfold=true)"))

	if verb == "" || entityID == "" || actor == "" {
		t.Fatalf("StripForceTrailer: HEAD commit missing a required aiwf-* trailer (verb=%q entity=%q actor=%q)", verb, entityID, actor)
	}

	newMsg := fmt.Sprintf("%s\n\naiwf-verb: %s\naiwf-entity: %s\naiwf-actor: %s\n", subject, verb, entityID, actor)
	if to != "" {
		newMsg += fmt.Sprintf("aiwf-to: %s\n", to)
	}

	if out, err := testutil.RunGit(env.Root, "commit", "--amend", "-m", newMsg); err != nil {
		t.Fatalf("git commit --amend: %v\n%s", err, out)
	}
	return strings.TrimSpace(env.MustRunGit("rev-parse", "HEAD"))
}

// AC-2 helpers — stubs in red phase, implemented in green.

// SimulateForcedUntrailedActivate constructs a raw git commit
// that promotes the named epic from `proposed` to `active`
// (the kernel's canonical sovereign-act-shape transition) by
// hand-editing the frontmatter status field and committing
// with aiwf-actor: ai/claude — but WITHOUT an aiwf-force
// trailer. This is exactly the shape that fires
// fsm-history-consistent's forced-untrailered subcode: a
// sovereign-act-shape transition by a non-human actor without
// the override trailer.
//
// No verb records a non-human actor, so only a raw-git
// fabrication can reach the rule's predicate end-to-end; this
// helper produces that fabrication for AC-4's forced-untrailered
// scenarios.
//
// Returns the commit SHA. The entity must already exist at
// status=proposed (call env.MustRunBin("add", "epic", ...)
// first); only epics today (matching findEntityBodyPath's
// kind support).
func SimulateForcedUntrailedActivate(t *testing.T, env *ScenarioEnv, entityID string) string {
	t.Helper()
	bodyPath := findEntityBodyPath(t, env, entityID)
	abs := filepath.Join(env.Root, bodyPath)
	content, err := os.ReadFile(abs)
	if err != nil {
		t.Fatalf("read %s: %v", abs, err)
	}
	// Replace `status: proposed` with `status: active` SCOPED
	// to the YAML frontmatter block. A naive
	// strings.Replace on the full file body would silently
	// mutate the wrong line if a future scenario seeded body
	// content containing the literal "status: proposed" (e.g.
	// in a code fence or quoted example). Per M-0159/AC-4
	// refactor #74 (first/second reviewer note N2).
	//
	// Frontmatter shape per internal/entity/serialize.go: starts
	// with `---\n` (or `---\r\n`); ends at the next `\n---` line
	// boundary. Same recognition logic the kernel's
	// parseStatusFromFrontmatter uses.
	updated, err := replaceStatusInFrontmatter(content, "proposed", "active")
	if err != nil {
		t.Fatalf("SimulateForcedUntrailedActivate(%s): %v", bodyPath, err)
	}
	if err := os.WriteFile(abs, updated, 0o644); err != nil {
		t.Fatalf("write %s: %v", abs, err)
	}
	if out, err := testutil.RunGit(env.Root, "add", bodyPath); err != nil {
		t.Fatalf("git add %s: %v\n%s", bodyPath, err, out)
	}
	msg := fmt.Sprintf("simulate AI promote %s without aiwf-force (M-0159/AC-4 fixture)\n\naiwf-verb: promote\naiwf-entity: %s\naiwf-actor: ai/claude\n",
		entityID, entityID)
	// --no-verify: a simulator that bypasses aiwf verb-time
	// discipline bypasses commit-time hooks too for fixture
	// consistency.
	if out, err := testutil.RunGit(env.Root, "commit", "--no-verify", "-m", msg); err != nil {
		t.Fatalf("simulate forced-untrailered activate (raw git commit): %v\n%s", err, out)
	}
	return strings.TrimSpace(env.MustRunGit("rev-parse", "HEAD"))
}

// replaceStatusInFrontmatter returns content with the
// `status: <prior>` line inside the YAML frontmatter
// (delimited by `---` boundaries at the file start and at the
// next `\n---` line) replaced by `status: <next>`. The
// frontmatter slice is determined first, then the replacement
// is applied inside that slice ONLY — so any literal
// `status: <prior>` appearing in body prose is left untouched.
//
// Returns an error if (a) the file doesn't start with the
// frontmatter opening marker, (b) no closing marker is found,
// or (c) the frontmatter doesn't contain a `status: <prior>`
// line. All three are fixture-shape errors at fabrication
// time, not legitimate edge cases the helper should swallow.
func replaceStatusInFrontmatter(content []byte, prior, next string) ([]byte, error) {
	const opener = "---\n"
	const openerCRLF = "---\r\n"
	const closer = "\n---"

	rest := content
	openerLen := 0
	switch {
	case bytes.HasPrefix(content, []byte(opener)):
		rest = content[len(opener):]
		openerLen = len(opener)
	case bytes.HasPrefix(content, []byte(openerCRLF)):
		rest = content[len(openerCRLF):]
		openerLen = len(openerCRLF)
	default:
		return nil, fmt.Errorf("file does not start with YAML frontmatter opener `---` (got %q...)", firstNBytes(content, 16))
	}
	end := bytes.Index(rest, []byte(closer))
	if end < 0 {
		return nil, fmt.Errorf("frontmatter opener present but no closing `\\n---` found in file")
	}
	frontmatter := rest[:end] // bytes BETWEEN the opener and closer, exclusive
	body := rest[end:]        // bytes from `\n---` onwards, inclusive

	target := []byte("status: " + prior)
	if !bytes.Contains(frontmatter, target) {
		return nil, fmt.Errorf("frontmatter does not contain %q; cannot fabricate the %s -> %s transition", string(target), prior, next)
	}
	mutated := bytes.Replace(frontmatter, target, []byte("status: "+next), 1)

	// Reassemble: original opener + mutated frontmatter + body.
	out := make([]byte, 0, openerLen+len(mutated)+len(body))
	out = append(out, content[:openerLen]...)
	out = append(out, mutated...)
	out = append(out, body...)
	return out, nil
}

// firstNBytes returns the first n bytes of b, or all of b if
// shorter. Used for diagnostic context in error messages so a
// fixture-shape error names what the file actually started with.
func firstNBytes(b []byte, n int) []byte {
	if len(b) < n {
		return b
	}
	return b[:n]
}

// SimulateStrayVerbCommit constructs a raw git commit on the
// current branch whose `aiwf-verb:` trailer carries a fabricated
// value — i.e., one not in the running binary's Cobra command
// tree nor in the embedded ritual snapshot's verb set. This is
// the canonical G-0150 shape: an LLM session synthesizing a
// trailer like `aiwf-verb: implement` on a hand-rolled
// Conventional-Commits code commit.
//
// The fabricated commit touches a fresh non-entity file at the
// repo root (`notes-<subjectText-derived>.md`) so the diff is
// real (mirroring G-0150's "hand-rolled code commit" shape, not
// `--allow-empty` synthetic emptiness) WITHOUT also tripping the
// entity-untrailered audit — that audit fires on commits that
// touch entity files without canonical trailers, and would
// otherwise add a competing finding under a different code that
// scenarios would have to filter around. Keeping the touch
// non-entity isolates the trailer-verb-unknown signal.
//
// The trailer set is intentionally minimal: only `aiwf-verb:
// <fabricated>`. No aiwf-entity, no aiwf-actor — the trailer-
// verb-unknown rule's input is the `aiwf-verb:` value alone, and
// the fixture matches the canonical G-0150 shape (a fabricated
// `aiwf-verb:` line on a hand-rolled code commit). Adding
// non-load-bearing trailers would over-fit the fixture and
// conflate this scenario with rules that fire on actor/entity
// trailers — exactly what the per-rule isolation argument in the
// AC-5 file header guards against.
//
// Returns the commit SHA. Used by AC-5's real-git E2E to pin that
// `aiwf acknowledge illegal` silences the finding: stray commit +
// acknowledge-illegal → check silent.
func SimulateStrayVerbCommit(t *testing.T, env *ScenarioEnv, fabricatedVerb, subjectText string) string {
	t.Helper()
	// Per-commit filename derives from the subject text so
	// multiple stray commits in one scenario don't collide on
	// identical file content (which would re-trigger "nothing to
	// commit"). A simple suffix is enough; the file is throw-
	// away fixture content.
	relPath := "notes-" + sanitizeForFilename(subjectText) + ".md"
	abs := filepath.Join(env.Root, relPath)
	body := fmt.Sprintf("# %s\n\nfabricated stray-verb fixture (M-0159/AC-5)\n", subjectText)
	if err := os.WriteFile(abs, []byte(body), 0o644); err != nil {
		t.Fatalf("write %s: %v", abs, err)
	}
	if out, err := testutil.RunGit(env.Root, "add", relPath); err != nil {
		t.Fatalf("git add %s: %v\n%s", relPath, err, out)
	}
	msg := fmt.Sprintf("%s\n\naiwf-verb: %s\n", subjectText, fabricatedVerb)
	// --no-verify bypasses the G-0218 commit-msg hook so this fixture
	// can still author a fabricated-trailer commit — the post-hoc
	// trailer-verb-unknown rule is what we're exercising, the hook
	// is bypassed deliberately to construct the historical shape.
	if out, err := testutil.RunGit(env.Root, "commit", "--no-verify", "-m", msg); err != nil {
		t.Fatalf("simulate stray-verb commit (raw git): %v\n%s", err, out)
	}
	return strings.TrimSpace(env.MustRunGit("rev-parse", "HEAD"))
}

// sanitizeForFilename produces a short, filesystem-safe slug from
// a free-form subject string. Used by SimulateStrayVerbCommit to
// derive per-commit fixture filenames.
//
// Delegates the lowercase-alnum-dash-collapse alphabet to
// entity.Slugify (the kernel's canonical slug producer at
// internal/entity/serialize.go) so drift between the test-helper
// alphabet and production slug rules cannot accumulate silently.
// The fixture-specific concerns layered on top:
//
//  1. 40-char cap so fixture filenames stay short and don't push
//     scenario paths near system limits. The cap belongs at the
//     test-helper layer — entity.Slugify intentionally does not
//     cap because real-entity slugs cap at the configured
//     entities.title_max_length (default 80) via a different
//     write-time chokepoint, and pushing a 40-char cap into the
//     kernel would couple frontmatter slug derivation to
//     filesystem path-length anxiety.
//
//  2. Empty-input fallback to "stray". entity.Slugify returns
//     empty on empty input; real-entity callers reject empties
//     upstream via the title-validation chokepoint, but test
//     fixtures have no such upstream, so the fallback lives here.
//
// The trim-after-cap is explicit: slicing [:maxLen] may land on
// a trailing `-` (entity.Slugify's collapse leaves single-hyphen
// separators), and a trailing hyphen would otherwise read as
// `notes-foo-.md` which is filesystem-safe but ugly.
func sanitizeForFilename(s string) string {
	const maxLen = 40
	slug := entity.Slugify(s)
	if len(slug) > maxLen {
		slug = strings.TrimRight(slug[:maxLen], "-")
	}
	if slug == "" {
		return "stray"
	}
	return slug
}

// AcknowledgeIllegal runs `aiwf acknowledge illegal <targetSHA>
// --reason <reason>` which produces a current-day empty commit
// carrying:
//
//	aiwf-verb: acknowledge-illegal
//	aiwf-force-for: <targetSHA>
//	aiwf-actor: human/peter (from git config)
//	aiwf-reason: <reason>
//
// The gather layer in internal/cli/check walks HEAD's reachable
// history for `aiwf-force-for` trailers (via the M-0159/AC-3
// lifted helper WalkAcknowledgedSHAs) and passes the resulting
// SHA set to every consumer rule. The acknowledged commit's
// SHA appears in that set, so the consuming rule's per-SHA check
// silences any finding against it.
//
// Returns the acknowledgment commit's SHA. The original target
// commit's history is NOT rewritten — the original's author,
// trailers, and SHA are all preserved per M-0136's
// no-history-rewrite principle.
//
// AC-4 uses this helper to set up the real-git E2E for the
// silencing path: acknowledge a forced-untrailered commit, then re-run `aiwf check` and
// verify the previously-firing finding is now silent.
func AcknowledgeIllegal(t *testing.T, env *ScenarioEnv, targetSHA, reason string) string {
	t.Helper()
	env.MustRunBin("acknowledge", "illegal", targetSHA, "--reason", reason)
	return strings.TrimSpace(env.MustRunGit("rev-parse", "HEAD"))
}

// --- Frontmatter / filesystem inspection helpers ---------------
//
// Authored at M-0160/AC-1 for reallocate scenarios; lifted from
// reallocate_scenarios_test.go to this shared file at M-0160/AC-3
// once the second caller (apply_rollback_g0170_test.go) appeared,
// per the AC-1-time docstring promise to lift on the second
// caller.

// findEntityFile returns the repo-relative path of the entity
// matching `entityID` (frontmatter `id:` match), searching under
// work/. Returns "" when not found. Used to locate files whose
// slug may differ from the id (any post-rename, any post-
// retitle). Walks both the active tree AND archive subdirs so
// post-archive entities are still discoverable.
func findEntityFile(t *testing.T, env *ScenarioEnv, entityID string) string {
	t.Helper()
	root := filepath.Join(env.Root, "work")
	var result string
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		if !strings.HasSuffix(path, ".md") {
			return nil
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		// Cheap check on the first 512 bytes — frontmatter only.
		head := body
		if len(head) > 512 {
			head = head[:512]
		}
		idRE := regexp.MustCompile(`(?m)^id:\s*` + regexp.QuoteMeta(entityID) + `\s*$`)
		if idRE.Match(head) {
			rel, err := filepath.Rel(env.Root, path)
			if err == nil {
				result = filepath.ToSlash(rel)
			}
			return filepath.SkipAll
		}
		return nil
	})
	if err != nil {
		// SkipAll returns nil from WalkDir; anything else is a real
		// walk problem worth logging.
		t.Logf("findEntityFile walk: %v", err)
	}
	return result
}

// fileExists returns true when an entity with the given id is
// present in the active tree (or archive subdir). Distinguished
// from findEntityFile when the test wants a boolean rather than
// the path.
func fileExists(t *testing.T, env *ScenarioEnv, entityID string) bool {
	t.Helper()
	return findEntityFile(t, env, entityID) != ""
}

// readFrontmatter returns the YAML frontmatter block of an entity
// file (the content between the first two `---` delimiters),
// without the delimiters. Returns "" on read failure or malformed
// frontmatter. The test caller asserts substring presence (e.g.,
// `id: G-0002`, `G-0001` in prior_ids) against the returned
// string.
//
// Assumes LF line endings (devcontainer / CI Linux). The closer
// detection `strings.Index(rest, "\n---")` is not CRLF-aware
// — on Windows, `\r\n---` would not match and the helper would
// return "". M-0160 runs in the devcontainer per .guidance/project/go-conventions.md; if
// host-side Windows testing is later in scope, port the splitter
// from replaceStatusInFrontmatter above in this file.
func readFrontmatter(t *testing.T, absPath string) string {
	t.Helper()
	body, err := os.ReadFile(absPath)
	if err != nil {
		t.Fatalf("readFrontmatter %s: %v", absPath, err)
	}
	s := string(body)
	if !strings.HasPrefix(s, "---") {
		return ""
	}
	rest := s[3:]
	end := strings.Index(rest, "\n---")
	if end < 0 {
		return ""
	}
	return strings.TrimSpace(rest[:end])
}
