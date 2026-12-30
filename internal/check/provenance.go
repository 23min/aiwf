package check

import (
	"fmt"
	"regexp"
	"strings"

	// Aliased: the check package has a top-level codes() test helper that
	// would clash with a plain `codes` import name.
	codespkg "github.com/23min/aiwf/internal/codes"
	"github.com/23min/aiwf/internal/entity"
	"github.com/23min/aiwf/internal/gitops"
	"github.com/23min/aiwf/internal/scope"
	"github.com/23min/aiwf/internal/tree"
)

// squashMergeSubjectRE matches GitHub's default squash-merge
// commit subject pattern: any prose followed by ` (#NNN)` at end.
// Used to specialize the untrailered-entity-commit warning so the
// hint can point at the merge-strategy gotcha and the audit-only
// repair path (G31). False positives are commits whose subject
// genuinely ends with a parenthesised issue number; the bare
// warning would fire on them anyway, so the worst case is a
// slightly-too-specific hint, not a missed finding.
var squashMergeSubjectRE = regexp.MustCompile(`\s\(#\d+\)$`)

// Provenance finding codes. Each fires on commit history, not on tree state.
const (
	CodeProvenanceActorMalformed = "provenance-actor-malformed"
	CodeProvenanceNoHumanActor   = "provenance-no-human-actor"

	// I2.5 step 7b: pre-push trailer audit (G24). Surfaces the
	// audit-trail hole when a manual `git commit` lands on entity
	// files without an aiwf-verb: trailer. Warning, not error: the
	// user's intended response is `aiwf <verb> --audit-only --reason
	// "..."` which fills the hole without rewriting history.
	CodeProvenanceUntrailedEntityCommit = "provenance-untrailered-entity-commit"

	// Companion to the above: emitted once when the untrailered-
	// audit scope cannot be determined (the branch has no upstream
	// and the operator passed no `--since <ref>`). The audit is
	// skipped — scanning all of HEAD on a long-lived branch with
	// many merges from trunk produces a flood of warnings against
	// commits that are someone else's responsibility. The hint
	// names the two opt-in paths (configure upstream, or pass
	// --since) so the operator can re-enable a deliberate scan.
	CodeProvenanceUntrailedScopeUndefined = "provenance-untrailered-scope-undefined"
)

// CodeProvenanceAuthorizationOutOfScope is the typed kernel-code
// descriptor the global scope-reach spec rule names (ADR-0013, E-0037), and
// declares [codes.ClassLegality] so the legality set holds it (D-0011 /
// ADR-0012). Nothing raises it: no verb runs as an agent, and no check judges a
// scope (ADR-0059).
var CodeProvenanceAuthorizationOutOfScope = codespkg.Code{ID: "provenance-authorization-out-of-scope", Class: codespkg.ClassLegality}

// RunProvenance reports each commit whose aiwf-actor trailer does not name the
// human accountable for it (ADR-0059).
//
// A commit aiwf made carries aiwf-verb, and one that overrode a rule carries
// aiwf-force; those two mark the commits that must name an actor, and one that
// names none is reported. An older release let an agent run a verb for a human
// and recorded both, so an agent beside a human aiwf-principal passes. What else those older trailers say, about
// scopes and who opened them, is not judged.
//
// ackedSHAs holds the commits a human has ratified (M-0292). They report nothing:
// docs/design/provenance-model.md §Ratification says why the exemption belongs to
// the commit and not to one code.
//
// The function is pure; the caller gathers the commits and hands them in.
func RunProvenance(commits []scope.Commit, ackedSHAs map[string]bool) []Finding {
	var findings []Finding
	for i := range commits {
		c := &commits[i]
		if ackedSHAs[c.SHA] {
			continue
		}
		if f := actorFinding(c); f != nil {
			findings = append(findings, *f)
		}
	}
	return findings
}

// actorFinding returns the finding c's actor draws, or nil. A malformed actor is
// reported on any commit that carries one, and draws nothing further.
func actorFinding(c *scope.Commit) *Finding {
	idx := indexCommitTrailersForProvenance(c.Trailers)
	actor := idx[gitops.TrailerActor]
	if actor != "" && !roleIDOK(actor) {
		return &Finding{
			Code:     CodeProvenanceActorMalformed,
			Severity: SeverityError,
			Message:  fmt.Sprintf("commit %s: aiwf-actor: %q does not match <role>/<id>", short(c.SHA), actor),
			EntityID: idx[gitops.TrailerEntity],
		}
	}
	_, hasVerb := idx[gitops.TrailerVerb]
	_, hasForce := idx[gitops.TrailerForce]
	if !hasVerb && !hasForce {
		return nil
	}
	var message string
	switch {
	case actor == "":
		message = fmt.Sprintf("commit %s: no aiwf-actor: names who made it", short(c.SHA))
	case isHumanRoleID(actor) || isHumanRoleID(idx[gitops.TrailerPrincipal]):
		return nil
	default:
		message = fmt.Sprintf("commit %s: aiwf-actor: %q is not human/<id>, and no aiwf-principal: names a human", short(c.SHA), actor)
	}
	return &Finding{
		Code:     CodeProvenanceNoHumanActor,
		Severity: SeverityError,
		Message:  message,
		EntityID: idx[gitops.TrailerEntity],
	}
}

// resolveViaPriorIDs maps a possibly-old id to the current id of the
// entity whose `prior_ids:` frontmatter lists it. This is the
// tree-side companion to walkRenameChain (which follows
// aiwf-prior-entity commit trailers): together they cover the case
// where a reallocate happened before the audit window so the rename
// trailer isn't in scope but the renumbered entity's frontmatter still
// witnesses the lineage (G-0118).
//
// When id resolves directly to a live entity, that entity is
// authoritative — the bare lookup wins. Only when the id is absent
// from current state, OR when a different entity reclaims the id
// post-rename (the parallel-allocation collision case in G-0118), do
// we fall through to ByPriorID. In the collision case ByID returns
// the wrong entity, so we always check ByPriorID and prefer it when
// it returns a distinct entity that actually claims this id as a
// prior.
//
// Returns id unchanged when t is nil, when id is empty, when no
// entity claims id via prior_ids, or when the prior-id lookup would
// land on the same entity already returned by ByID.
//
// Single-hop by design: each `aiwf reallocate` appends exactly one
// predecessor to the renumbered entity's prior_ids list, so one
// lookup covers the typical rename chain. If double-rename chains
// ever surface as friction the right fix is to accumulate prior_ids
// transitively at write time inside the reallocate verb — not to
// turn this reader into a multi-hop walker. The returned value is
// `prior.ID` verbatim (on-disk width), so callers must canonicalize
// before string-comparing; `Tree.Reaches` already does.
func resolveViaPriorIDs(id string, t *tree.Tree) string {
	if id == "" || t == nil {
		return id
	}
	prior := t.ByPriorID(id)
	if prior == nil {
		return id
	}
	// Prefer the prior-ids match. If ByID returned the same entity,
	// this is a no-op; if ByID returned a different (parallel-
	// allocation collision) entity, the prior-ids match is the
	// renumbered-forward entity G-0118 needs to reach.
	return prior.ID
}

// UntrailedCommit is the input shape for RunUntrailedAudit: the
// commit's SHA, its subject (first line of the message), its
// trailer set, the relative paths it touched (as reported by
// `git diff-tree`), and its parent SHAs (from `git log %P`).
//
// The Subject is consulted to specialize the warning when the
// commit looks like a GitHub squash-merge ("…(#NNN)" suffix) —
// see G31. It can be left empty by callers that don't need that
// specialization; the bare warning still fires.
//
// ParentSHAs distinguishes ordinary `--no-ff` merges (multi-parent,
// no squash-merge subject) from direct edits and squash merges
// (G-0231 item 3). `len(ParentSHAs) > 1` means a real merge whose
// content traces back to feature-branch commits already reachable
// via the second parent — those commits carry their own
// `aiwf-verb:` trailers, so the merge commit's first-parent diff
// is redundant audit material and is skipped by RunUntrailedAudit.
// Callers that don't populate ParentSHAs (zero-length) get the
// pre-G-0231 behavior — every commit is audited regardless of
// merge shape.
type UntrailedCommit struct {
	SHA        string
	Subject    string
	Trailers   []gitops.Trailer
	Paths      []string
	ParentSHAs []string
}

// RunUntrailedAudit returns
// `provenance-untrailered-entity-commit` findings — one per
// (commit, entity) pair — for every untrailered commit in the
// supplied slice that touched an entity file. The caller is
// expected to scope `commits` to the unpushed range (typically
// `@{u}..HEAD`, less the commits already on the remote's trunk) so
// history on the upstream or the trunk is silently ignored.
//
// One finding per entity, not per commit: a manual commit that
// touches three entity files emits three findings, each tagged
// with the entity id. This is what makes per-entity audit-only
// suppression work — `aiwf <verb> M-001 --audit-only` clears the
// M-001 finding without affecting the others on the same commit.
// Each finding's message names exactly one entity, which keeps
// individual lines short even when commits touch many entity
// files (matters for squash, merge, and bulk-import commits).
//
// The finding is an ERROR (G-0231 item 3, bumped from WARNING after
// the merge-commit carveout cleared the historical noise and the
// remaining direct-edit findings were SHA-verified-acked via
// `aiwf acknowledge illegal --for-entity`).
//
// Two coverage mechanisms suppress findings:
//
//  1. audit-only — when a later commit in the same range carries
//     `aiwf-audit-only:` and its `aiwf-entity:` matches the entity id,
//     the finding for that (commit, entity) pair is suppressed.
//     Composite ids on audit-only commits roll up to the parent
//     milestone for matching, mirroring how composite ids on manual
//     commits resolve to the parent file. Per-entity blanket — clears
//     ALL prior untrailered findings for the entity. Operator-attested
//     reason; no SHA binding. Intended for entity status flips that
//     bypassed `aiwf promote`.
//
//  2. acknowledge-illegal --for-entity (G-0231 item 3) — when an ack
//     commit carries BOTH `aiwf-force-for: <sha>` AND
//     `aiwf-entity: <id>` trailers, the finding for that exact
//     (sha, id) pair is suppressed. Per-(SHA, entity) precision; the
//     verb verifies at WRITE time that <sha>'s diff actually touches
//     <id>'s file (kernel walks git diff-tree; operator-attested
//     bindings are refused without mechanical evidence). Intended for
//     historical body edits where the SHA is real but the kernel
//     should still be able to verify the binding.
//
// Mechanism 2 is the tighter mechanism. The audit-only path remains
// for the per-entity blanket case (status flips); the
// acknowledge-illegal path is the SHA-verified case (body edits).
//
// Defensive fallback: if a commit touched paths that PathKind
// recognizes but IDFromPath cannot parse to an id (a bug in the
// path scheme would be the only realistic cause), one
// path-tagged finding fires per such path. EntityID is empty in
// that branch.
func RunUntrailedAudit(commits []UntrailedCommit, ackedSHAEntities map[string]map[string]bool) []Finding {
	// Build entityID → latest chrono index of an audit-only commit
	// that backfills it. Composite ids roll up to the parent so the
	// match works against manual commits that touch the parent file.
	// Keys are canonicalized so a narrow legacy trailer
	// (`aiwf-entity: G-001`) covers a manual commit that touched the
	// canonical-shape path (`G-0001-leak.md`) and vice versa
	// (AC-2/AC-4 in M-081).
	auditAt := map[string]int{}
	for i := range commits {
		idx := indexCommitTrailersForProvenance(commits[i].Trailers)
		if strings.TrimSpace(idx[gitops.TrailerAuditOnly]) == "" {
			continue
		}
		entID := strings.TrimSpace(idx[gitops.TrailerEntity])
		if entID == "" {
			continue
		}
		entID = entity.Canonicalize(entity.CompositeRoot(entID))
		auditAt[entID] = i
	}

	var findings []Finding
	for i := range commits {
		c := &commits[i]
		idx := indexCommitTrailersForProvenance(c.Trailers)
		if idx[gitops.TrailerVerb] != "" {
			continue
		}
		// G-0231 item 3 carveout: skip ordinary `--no-ff` merge commits.
		// A multi-parent commit whose subject doesn't look like a
		// GitHub squash-merge ("…(#NNN)") is a real `git merge` whose
		// content traces back to the feature-branch commits reachable
		// via the second parent — those carry their own `aiwf-verb:`
		// trailers and are audited by the feature branch's own pre-push
		// hook before the merge can land. Surfacing the merge commit on
		// first-parent ancestry produces redundant findings (~86% of
		// the trunk window's noise prior to the carveout). Squash
		// merges in the range DO still fire: GitHub strips trailers, so the squash
		// commit is the only audit-trail event the integration branch
		// has for the collapsed work.
		//
		// Callers that leave ParentSHAs empty (the legacy shape) get
		// pre-G-0231 behavior — every commit is audited regardless of
		// merge shape — so existing tests continue to pin their
		// previous expectations without modification.
		if len(c.ParentSHAs) > 1 && !squashMergeSubjectRE.MatchString(c.Subject) {
			continue
		}
		var unresolvedPaths []string
		idSeen := map[string]bool{}
		var touchedIDs []string
		for _, p := range c.Paths {
			kind, ok := entity.PathKind(p)
			if !ok {
				continue
			}
			id, idOK := entity.IDFromPath(p, kind)
			if !idOK {
				unresolvedPaths = append(unresolvedPaths, p)
				continue
			}
			if idSeen[id] {
				continue
			}
			idSeen[id] = true
			touchedIDs = append(touchedIDs, id)
		}
		// Specialize when the commit looks like a GitHub squash-
		// merge — its subject ends with " (#NNN)". Source-commit
		// trailers were dropped by the GitHub UI; the hint should
		// name that explicitly so operators don't think it's a
		// hand-edit they can fix with the same recipe (G31).
		subcode := ""
		if squashMergeSubjectRE.MatchString(c.Subject) {
			subcode = "squash-merge"
		}
		for _, id := range touchedIDs {
			if isEntityCoveredByLaterAudit(id, i, auditAt) {
				continue
			}
			canonID := entity.Canonicalize(id)
			// G-0231 item 3 — per-(SHA, entity) ack via
			// `aiwf acknowledge illegal --for-entity`. SHA + entity
			// both verified by the verb at write time (the verb
			// walks git diff-tree to confirm the SHA touches the
			// entity); the rule trusts that write-time check by
			// keying off the ack-commit trailers here. SHA-only
			// acks (without `aiwf-entity`) do NOT suppress this
			// rule — they cover the SHA-scoped rules, which this one
			// is not.
			if isShaEntityAcked(c.SHA, canonID, ackedSHAEntities) {
				continue
			}
			findings = append(findings, Finding{
				Code:     CodeProvenanceUntrailedEntityCommit,
				Subcode:  subcode,
				Severity: SeverityError,
				EntityID: canonID,
				Message: fmt.Sprintf("commit %s touched %s with no aiwf-verb: trailer",
					short(c.SHA), canonID),
			})
		}
		// Defensive: PathKind matched but IDFromPath did not.
		// Flag each such path once so the gap is visible without
		// flooding the operator's screen.
		for _, p := range unresolvedPaths {
			findings = append(findings, Finding{
				Code:     CodeProvenanceUntrailedEntityCommit,
				Severity: SeverityError,
				Message: fmt.Sprintf("commit %s touched entity-shaped path %q with no resolvable id and no aiwf-verb: trailer",
					short(c.SHA), p),
			})
		}
	}
	return findings
}

// isEntityCoveredByLaterAudit reports whether id has a strictly-
// later audit-only commit recorded in auditAt. Used by
// RunUntrailedAudit to suppress the warning per (commit, entity)
// pair once the operator has backfilled that entity's audit trail
// with `aiwf <verb> --audit-only`.
//
// Canonicalizes id before lookup so a query at one width matches a
// stored audit-only at another (AC-2 in M-081).
func isEntityCoveredByLaterAudit(id string, manualIdx int, auditAt map[string]int) bool {
	laterIdx, ok := auditAt[entity.Canonicalize(entity.CompositeRoot(id))]
	return ok && laterIdx > manualIdx
}

// isShaEntityAcked reports whether a finding for (commitSHA, entityID)
// is suppressed by a per-(SHA, entity) ack from
// `aiwf acknowledge illegal --for-entity` (G-0231 item 3).
//
// commitSHA is always a full 40-char hex from %H (ParseUntrailedCommits
// populates UntrailedCommit.SHA from `git log %H`). The walker also
// stores full SHAs (resolveFullSHA expands narrow trailer values at
// ingest). Exact-string match is sufficient on the SHA side.
//
// entityID is canonicalized + composite-rolled-up so a query at one
// kernel id width matches a stored ack at another, mirroring
// isEntityCoveredByLaterAudit's canonical-lookup discipline.
func isShaEntityAcked(commitSHA, entityID string, acked map[string]map[string]bool) bool {
	if len(acked) == 0 {
		return false
	}
	inner, ok := acked[commitSHA]
	if !ok {
		return false
	}
	return inner[entity.Canonicalize(entity.CompositeRoot(entityID))]
}

// buildRenameChain maps prior-entity ids to the new id assigned by
// the most recent reallocate. Cycles (defensive — corrupted history)
// are broken by visit-once.
func buildRenameChain(commits []scope.Commit) map[string]string {
	out := map[string]string{}
	for i := range commits {
		c := &commits[i]
		idx := indexCommitTrailersForProvenance(c.Trailers)
		prior := idx[gitops.TrailerPriorEntity]
		now := idx[gitops.TrailerEntity]
		if prior == "" || now == "" || prior == now {
			continue
		}
		out[prior] = now
	}
	return out
}

// walkRenameChain follows id forward through the rename map until it
// stops moving, with a visit-once cycle guard.
func walkRenameChain(id string, chain map[string]string) string {
	if id == "" {
		return id
	}
	visited := map[string]bool{id: true}
	current := id
	for {
		next, ok := chain[current]
		if !ok || visited[next] {
			return current
		}
		visited[next] = true
		current = next
	}
}

// indexCommitTrailersForProvenance is a local key→value lookup for a
// commit's trailers. A repeated key collapses to its last value.
func indexCommitTrailersForProvenance(trailers []gitops.Trailer) map[string]string {
	out := make(map[string]string, len(trailers))
	for _, tr := range trailers {
		out[tr.Key] = tr.Value
	}
	return out
}

// roleIDOK reports whether s has the <role>/<id> shape: exactly one '/',
// neither side empty, and no space, tab or newline. The pattern a verb writes
// under (gitops) also refuses every other Unicode space and control character.
// History is judged by this looser shape, because the stricter one would report
// commits that pass.
func roleIDOK(s string) bool {
	if s == "" {
		return false
	}
	if strings.ContainsAny(s, " \t\n") {
		return false
	}
	slash := strings.IndexByte(s, '/')
	if slash <= 0 || slash == len(s)-1 {
		return false
	}
	if strings.IndexByte(s[slash+1:], '/') >= 0 {
		return false
	}
	return true
}

// isHumanRoleID checks both the role/id shape and the human/ prefix.
func isHumanRoleID(s string) bool {
	return roleIDOK(s) && strings.HasPrefix(s, "human/")
}

// short truncates a SHA to 7 chars for human-readable messages,
// preserving full precision in the structured EntityID field.
func short(sha string) string {
	if len(sha) <= 7 {
		return sha
	}
	return sha[:7]
}
