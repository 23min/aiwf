package check

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"github.com/23min/aiwf/internal/gitops"
)

// head_history.go — E-0053 / M-0216 AC-5: the shared per-check
// HEAD-reachable history walk.
//
// WalkHeadCommits walks HEAD's reachable history ONCE into a typed
// slice; the gathers that read it (WalkAcknowledgedSHAs,
// WalkAcknowledgedSHAEntities, walkAuditOnlyAcksByEntity and the
// provenance commits) derive their results from the slice in memory.
// The CLI gather layer computes the slice once per check invocation and
// threads it through, as it does the ackedSHAs map (the acks_helper_lift
// policy pins WalkAcknowledgedSHAs as that map's single source).

// headRecMarker delimits per-commit records in WalkHeadCommits' git
// output. A printable marker (rather than a control byte) so the
// stream is debuggable; the collision risk against legitimate body
// content is the same negligible, accepted risk gitops.BulkRevwalk
// takes with its own markers (an aiwf body never contains this line).
const headRecMarker = "===AIWF-HEADREC==="

// CodeShallowHistory warns that the clone is shallow: git keeps no commit beyond
// the shallow boundary, so no rule that reads history judged one.
const CodeShallowHistory = "shallow-history"

// HeadCommit is one HEAD-reachable commit captured by WalkHeadCommits:
// the union of fields the trailer-reading gathers need, plus
// the author date and subject the render single pass (M-0221) reads.
//
// Trailers is parsed once (from `%(trailers:unfold=true)`) and shared;
// Body feeds the provenance aiwf-trailer grep.
//
// AuthorDate (%aI) and Subject (%s) are additive (M-0221): no check
// consumer reads them, so extending the record leaves every check
// gather byte-identical. render's single pass uses them to reproduce
// entityview.HistoryEvent (Date + Detail) and to date scope open/end
// events without the per-SHA `git show` the scope views used. Body
// is %B (the full raw message), which that grep needs; the render
// bucketer derives the prose body from it.
//
// Trailer-shape assumption (M-0216 AC-5): the provenance gather replaced
// `%(trailers:only=true,unfold=true)` with this `%(trailers:unfold=true)`
// block, which is byte-identical ONLY while no commit's trailer block
// carries a non-trailer, colon-bearing line (e.g. `Note: see http://…`)
// that `gitops.ParseTrailers` would read as a trailer. That holds for
// every aiwf-produced commit and was verified across the whole kernel
// tree; a consumer commit that violated it could synthesize a trailer
// the `only=true` path dropped. A latent constraint, not a structural
// invariant.
type HeadCommit struct {
	SHA        string
	Trailers   []gitops.Trailer
	AuthorDate string
	Subject    string
	Body       string
}

// WalkHeadCommits walks HEAD's reachable history once, oldest-first,
// and returns one HeadCommit per commit. Oldest-first matches the
// `--reverse` order readProvenanceCommits depends on; the map-building
// consumers (acks, audit-only) are order-insensitive.
//
// Returns (nil, nil) for an empty root, a non-git directory, or a repo
// with no commits yet — the consumers treat a nil slice as "no commits
// / no exemptions".
//
// Fail-loud contract (M-0216 Finding 1): a catastrophic `git log HEAD`
// failure — a repo whose HEAD resolves (so hasGitCommits is true) but
// whose reachable history cannot be read, e.g. a corrupt object store
// or a partial/blobless clone missing a reachable commit — returns a
// non-nil error. The sole production caller (internal/cli/check) fails
// the whole check with ExitInternal on that error rather than reading
// the unreadable history as "no commits": a walk that silently returned
// nil here would disable the provenance checks on a degraded repo with
// no signal at all.
//
// One `git log --reverse HEAD` subprocess serves every gather.
func WalkHeadCommits(ctx context.Context, root string) ([]HeadCommit, error) {
	if root == "" || !hasGitCommits(ctx, root) {
		return nil, nil
	}
	// Marker-first, then US-separated fixed fields, with %B (the body,
	// which carries newlines) LAST so a SplitN on the unit separator
	// keeps the body intact. Field order: SHA, author-date, subject,
	// trailers, body. The two multi-line fields (trailers, body) sit last; author-date and
	// subject are single-line, so they add no ambiguity to the split.
	format := "tformat:" + headRecMarker + "%n%H%x1f%aI%x1f%s%x1f%(trailers:unfold=true)%x1f%B"
	cmd := exec.CommandContext(ctx, "git", "log", "--reverse", "--pretty="+format, "HEAD")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("walking HEAD history in %s: %w", root, err)
	}
	return parseHeadCommits(string(out)), nil
}

// parseHeadCommits splits WalkHeadCommits' marker-delimited output into
// HeadCommit values. Each record is the text between two marker lines:
//
//	<SHA><US><author-date><US><subject><US><trailers…><US><body…>
//
// Trailers and body may both span multiple lines; SplitN with a limit
// of 5 keeps the body (the last field) whole. author-date and subject
// are single-line fields added for the render single pass (M-0221).
func parseHeadCommits(out string) []HeadCommit {
	var commits []HeadCommit
	for _, chunk := range splitOnLineMarker(out, headRecMarker) {
		chunk = strings.TrimPrefix(chunk, "\n")
		fields := strings.SplitN(chunk, "\x1f", 5)
		if len(fields) < 5 {
			continue
		}
		sha := strings.TrimSpace(fields[0])
		if sha == "" {
			continue
		}
		commits = append(commits, HeadCommit{
			SHA:        sha,
			AuthorDate: strings.TrimSpace(fields[1]),
			Subject:    strings.TrimSpace(fields[2]),
			Trailers:   gitops.ParseTrailers(fields[3]),
			Body:       fields[4],
		})
	}
	return commits
}

// splitOnLineMarker splits raw into the chunks that follow each line
// exactly equal to marker (content before the first marker is
// discarded — tformat emits the marker first). Only a whole-line match
// counts as a boundary, so a marker substring embedded in body prose
// does not split the stream (same robustness as
// gitops.BulkRevwalk's splitter).
func splitOnLineMarker(raw, marker string) []string {
	var chunks []string
	var cur strings.Builder
	started := false
	for _, line := range strings.Split(raw, "\n") {
		if line == marker {
			if started {
				chunks = append(chunks, cur.String())
				cur.Reset()
			}
			started = true
			continue
		}
		if started {
			cur.WriteString(line)
			cur.WriteByte('\n')
		}
	}
	if started && cur.Len() > 0 {
		chunks = append(chunks, cur.String())
	}
	return chunks
}
