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

// Provenance finding codes — the I2.5 standing rules from
// docs/design/provenance-model.md §"`aiwf check` rules". Each
// fires on commit-history audit, not on tree state.
const (
	CodeProvenanceTrailerIncoherent     = "provenance-trailer-incoherent"
	CodeProvenanceForceNonHuman         = "provenance-force-non-human"
	CodeProvenanceActorMalformed        = "provenance-actor-malformed"
	CodeProvenancePrincipalNonHuman     = "provenance-principal-non-human"
	CodeProvenanceOnBehalfOfNonHuman    = "provenance-on-behalf-of-non-human"
	CodeProvenanceAuthorizedByMalformed = "provenance-authorized-by-malformed"
	CodeProvenanceAuthorizationMissing  = "provenance-authorization-missing"
	CodeProvenanceAuthorizationEnded    = "provenance-authorization-ended"
	CodeProvenanceAuthorizationPaused   = "provenance-authorization-paused"
	CodeProvenanceNoActiveScope         = "provenance-no-active-scope"
	CodeProvenanceAuditOnlyNonHuman     = "provenance-audit-only-non-human"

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
// descriptor for the out-of-scope refusal: an authorized agent's verb is
// refused when the target is not reachable from the active scope-entity
// via D-0006's three edges. It declares [codes.ClassLegality] (D-0011 /
// ADR-0012) — the marker the legality set is enumerated from — because
// the refusal is a verb-time legality violation named by the global
// scope-reach spec rule (ADR-0013, E-0037).
//
// The code is dual-emitted: the verb-time gate ([verb.ScopeOutOfReachError])
// and this package's check-time audit (below) raise the same code for the
// same violation at two surfaces. Consumers read the [codes.Code.ID]
// string; the .ID suffix at use sites is the only change from the prior
// bare-string-const era.
var CodeProvenanceAuthorizationOutOfScope = codespkg.Code{ID: "provenance-authorization-out-of-scope", Class: codespkg.ClassLegality}

// RunProvenance returns provenance findings for the given commit
// history. commits must be ordered oldest-first (`git log --reverse`)
// and should already be filtered to those carrying any `aiwf-*`
// trailer; pre-aiwf commits are silently skipped by the per-rule
// checks anyway, but pre-filtering keeps the work proportional.
//
// t is the current entity tree, consulted by the
// authorization-out-of-scope rule for reference reachability.
//
// ackedSHAs is the gather-layer-computed set of retroactively
// acknowledged commits (M-0292). A commit it names reports no
// provenance finding at all — the same all-or-nothing scoping every
// other consumer of that map already has.
//
// The guard sits here rather than inside the three rule groups because
// the scoping is per-commit, not per-code. Per-code was considered and
// rejected: one trailer can raise two codes that say the same thing,
// so clearing a chosen subset leaves the push blocked by the objection
// already ratified. docs/design/provenance-model.md §Ratification
// carries the argument and the worked case.
//
// The commit still participates in the cross-commit indexes built
// below — it can open a scope or end one — since those describe
// history rather than judge it. Only its findings are skipped.
//
// The function is pure (no I/O, no git subprocess); the caller
// (cmd/aiwf) gathers commits via gitops and hands them in.
func RunProvenance(commits []scope.Commit, t *tree.Tree, ackedSHAs map[string]bool) []Finding {
	authIndex := buildAuthOpenerIndex(commits)
	chronoIdx := make(map[string]int, len(commits))
	for i, c := range commits {
		chronoIdx[c.SHA] = i
	}
	endedAt := buildEndedAtIndex(commits, chronoIdx)
	endedBy := buildEndedByIndex(commits)
	renameChain := buildRenameChain(commits)
	scopeEvents := buildScopeEventIndex(commits)

	var findings []Finding
	for i := range commits {
		c := &commits[i]
		if ackedSHAs[c.SHA] {
			continue
		}
		idx := indexCommitTrailersForProvenance(c.Trailers)
		findings = append(findings, provenanceShapeFindings(c, idx)...)
		findings = append(findings, provenanceCoherenceFindings(c, idx)...)
		findings = append(findings, provenanceAuthorizationFindings(c, idx, authIndex, endedAt, endedBy, chronoIdx, renameChain, scopeEvents, t)...)
	}
	return findings
}

// provenanceShapeFindings runs the per-trailer shape rules: actor,
// principal, on-behalf-of, authorized-by, plus the human-only
// constraints on aiwf-force / aiwf-audit-only.
//
// Acknowledgment is not consulted here, nor in either sibling group —
// RunProvenance skips an acknowledged commit before reaching any of
// them.
func provenanceShapeFindings(c *scope.Commit, idx map[string]string) []Finding {
	var findings []Finding
	actor := idx[gitops.TrailerActor]
	if actor != "" && !roleIDOK(actor) {
		findings = append(findings, Finding{
			Code:     CodeProvenanceActorMalformed,
			Severity: SeverityError,
			Message:  fmt.Sprintf("commit %s: aiwf-actor: %q does not match <role>/<id>", short(c.SHA), actor),
			EntityID: idx[gitops.TrailerEntity],
		})
	}
	if v := idx[gitops.TrailerPrincipal]; v != "" && !isHumanRoleID(v) {
		findings = append(findings, Finding{
			Code:     CodeProvenancePrincipalNonHuman,
			Severity: SeverityError,
			Message:  fmt.Sprintf("commit %s: aiwf-principal: %q must be human/<id>", short(c.SHA), v),
			EntityID: idx[gitops.TrailerEntity],
		})
	}
	if v := idx[gitops.TrailerOnBehalfOf]; v != "" && !isHumanRoleID(v) {
		findings = append(findings, Finding{
			Code:     CodeProvenanceOnBehalfOfNonHuman,
			Severity: SeverityError,
			Message:  fmt.Sprintf("commit %s: aiwf-on-behalf-of: %q must be human/<id>", short(c.SHA), v),
			EntityID: idx[gitops.TrailerEntity],
		})
	}
	if v := idx[gitops.TrailerAuthorizedBy]; v != "" && !shaOK(v) {
		findings = append(findings, Finding{
			Code:     CodeProvenanceAuthorizedByMalformed,
			Severity: SeverityError,
			Message:  fmt.Sprintf("commit %s: aiwf-authorized-by: %q must be 7–40 hex", short(c.SHA), v),
			EntityID: idx[gitops.TrailerEntity],
		})
	}
	if _, hasForce := idx[gitops.TrailerForce]; hasForce && actor != "" && !strings.HasPrefix(actor, "human/") {
		findings = append(findings, Finding{
			Code:     CodeProvenanceForceNonHuman,
			Severity: SeverityError,
			Message:  fmt.Sprintf("commit %s: aiwf-force: requires aiwf-actor: human/... (got %q)", short(c.SHA), actor),
			EntityID: idx[gitops.TrailerEntity],
		})
	}
	if _, hasAudit := idx[gitops.TrailerAuditOnly]; hasAudit && actor != "" && !strings.HasPrefix(actor, "human/") {
		findings = append(findings, Finding{
			Code:     CodeProvenanceAuditOnlyNonHuman,
			Severity: SeverityError,
			Message:  fmt.Sprintf("commit %s: aiwf-audit-only: requires aiwf-actor: human/... (got %q)", short(c.SHA), actor),
			EntityID: idx[gitops.TrailerEntity],
		})
	}
	return findings
}

// provenanceCoherenceFindings runs the required-together / mutually-
// exclusive rules from provenance-model.md §"Trailer set". Each
// violation surfaces as a single `provenance-trailer-incoherent`
// finding whose message names the specific pair.
//
// Pre-aiwf commits (no aiwf-actor: trailer) are skipped: the
// required-together rule on (principal, non-human actor) would
// otherwise fire on every untrailered commit.
func provenanceCoherenceFindings(c *scope.Commit, idx map[string]string) []Finding {
	actor := idx[gitops.TrailerActor]
	if actor == "" {
		return nil
	}
	_, hasPrincipal := idx[gitops.TrailerPrincipal]
	_, hasOnBehalfOf := idx[gitops.TrailerOnBehalfOf]
	_, hasAuthorizedBy := idx[gitops.TrailerAuthorizedBy]
	_, hasForce := idx[gitops.TrailerForce]

	actorIsHuman := strings.HasPrefix(actor, "human/")
	var findings []Finding

	emit := func(reason string) {
		findings = append(findings, Finding{
			Code:     CodeProvenanceTrailerIncoherent,
			Severity: SeverityError,
			Message:  fmt.Sprintf("commit %s: %s", short(c.SHA), reason),
			EntityID: idx[gitops.TrailerEntity],
		})
	}

	// Required-together: (on-behalf-of, authorized-by).
	switch {
	case hasOnBehalfOf && !hasAuthorizedBy:
		emit("aiwf-on-behalf-of: present without aiwf-authorized-by:")
	case hasAuthorizedBy && !hasOnBehalfOf:
		emit("aiwf-authorized-by: present without aiwf-on-behalf-of:")
	}

	// Required-together: (principal, non-human actor). Symmetric: a
	// non-human actor without principal is unaccountable.
	if !actorIsHuman && !hasPrincipal {
		emit(fmt.Sprintf("actor %q is non-human but aiwf-principal: is missing", actor))
	}

	// Mutually exclusive: (force, on-behalf-of); (principal, human
	// actor); (on-behalf-of, human actor). Force-non-human is reported
	// separately by provenanceShapeFindings; we still report the
	// force+on-behalf-of conflict as incoherent because it's a
	// distinct rule.
	if hasForce && hasOnBehalfOf {
		emit("aiwf-force: and aiwf-on-behalf-of: are mutually exclusive (force is human-only)")
	}
	if actorIsHuman && hasPrincipal {
		emit("aiwf-principal: is forbidden when aiwf-actor: is human/... (humans act directly)")
	}
	if actorIsHuman && hasOnBehalfOf {
		emit("aiwf-on-behalf-of: is forbidden when aiwf-actor: is human/... (humans act directly)")
	}
	return findings
}

// provenanceAuthorizationFindings runs the cross-commit authorization
// rules: -missing / -out-of-scope / -ended / -paused for commits
// carrying aiwf-authorized-by, plus -no-active-scope for non-human
// actors with no authorization.
//
// authIndex maps known authorize-opener SHAs to their opener commit;
// endedAt maps each opener SHA to the chrono index of its first
// scope-end; endedBy maps each opener SHA to the commit that emitted
// the scope-ends trailer; chronoIdx is the position-by-SHA lookup;
// scopeEvents maps each opener SHA to the transitions scope.Replay
// recorded for its scope.
func provenanceAuthorizationFindings(
	c *scope.Commit,
	idx map[string]string,
	authIndex map[string]*scope.Commit,
	endedAt map[string]int,
	endedBy map[string]*scope.Commit,
	chronoIdx map[string]int,
	renameChain map[string]string,
	scopeEvents map[string][]scope.Event,
	t *tree.Tree,
) []Finding {
	actor := idx[gitops.TrailerActor]
	authSHA := idx[gitops.TrailerAuthorizedBy]
	_, hasOnBehalfOf := idx[gitops.TrailerOnBehalfOf]

	var findings []Finding

	// -no-active-scope: a non-human actor with no on-behalf-of trailer.
	// Non-human is any actor that is not human/, the line verb.Allow
	// draws when it refuses an actor with no active scope; a commit with
	// no aiwf-actor is not an agent's and is left alone. Skipped on
	// aiwf-verb: authorize commits — those don't operate inside a scope
	// (the scope is what they open). This surfaces the verb's refusal on
	// hand-edited history.
	if actor != "" && !strings.HasPrefix(actor, "human/") && !hasOnBehalfOf && idx[gitops.TrailerVerb] != "authorize" {
		findings = append(findings, Finding{
			Code:     CodeProvenanceNoActiveScope,
			Severity: SeverityError,
			Message:  fmt.Sprintf("commit %s: aiwf-actor: %q has no aiwf-on-behalf-of: (no active scope authorized this act)", short(c.SHA), actor),
			EntityID: idx[gitops.TrailerEntity],
		})
	}

	if authSHA == "" || !shaOK(authSHA) {
		// Shape rule already reported malformed SHAs; cross-commit
		// rules only run on a well-shaped reference.
		return findings
	}

	opener, ok := resolveAuthSHA(authSHA, authIndex)
	if !ok {
		findings = append(findings, Finding{
			Code:     CodeProvenanceAuthorizationMissing,
			Severity: SeverityError,
			Message:  fmt.Sprintf("commit %s: aiwf-authorized-by: %s does not resolve to an authorize/opened commit", short(c.SHA), short(authSHA)),
			EntityID: idx[gitops.TrailerEntity],
		})
		return findings
	}

	// -authorization-ended: ended at or before this commit's chrono
	// position. Equality is the auto-end edge case (a terminal-promote
	// commit ends its own scope and references it via aiwf-authorized-
	// by); the act is allowed because the scope was active when this
	// commit landed. Strict less-than fires only when an earlier
	// commit already ended the scope.
	//
	// G-0120 exception: a wrap-bundle commit (wrap-epic / wrap-
	// milestone) that lands after a same-entity terminal-promote ended
	// the scope is treated as still within scope — wraps are atomic
	// across commit boundaries even when the ritual order put the
	// promote first (see G-0119 for the forward fix). The exception is
	// narrow on purpose: same entity, wrap verb, terminating verb is
	// `promote`. See isWrapBundleCommit for the full contract.
	endedBefore := false
	if endIdx, ended := endedAt[opener.SHA]; ended {
		thisIdx, ok := chronoIdx[c.SHA]
		if !ok {
			thisIdx = -1
		}
		endedBefore = endIdx < thisIdx
		if endedBefore && !isWrapBundleCommit(idx, opener, endedBy[opener.SHA], renameChain, t) {
			findings = append(findings, Finding{
				Code:     CodeProvenanceAuthorizationEnded,
				Severity: SeverityError,
				Message:  fmt.Sprintf("commit %s: aiwf-authorized-by: %s references a scope that was already ended", short(c.SHA), short(authSHA)),
				EntityID: idx[gitops.TrailerEntity],
			})
		}
	}

	// -authorization-paused: the scope was paused when this commit
	// landed. The state comes from scope.Replay, the replay the verbs
	// and `aiwf show` read a scope's state from. A commit made after
	// its scope ended is left to the -ended rule above.
	if !endedBefore && stateBefore(scopeEvents[opener.SHA], chronoIdx[c.SHA], chronoIdx) == scope.StatePaused {
		findings = append(findings, Finding{
			Code:     CodeProvenanceAuthorizationPaused,
			Severity: SeverityError,
			Message:  fmt.Sprintf("commit %s: aiwf-authorized-by: %s references a scope that was paused", short(c.SHA), short(authSHA)),
			EntityID: idx[gitops.TrailerEntity],
		})
	}

	// -authorization-out-of-scope: the verb's target entity must reach
	// the scope-entity through D-0006's three-edge scope tree
	// (parent-forward / composite-id containment / discovered_in-
	// reverse) — NOT the full reference graph; governance edges do not
	// cross a scope boundary. Same rule as verb.scopeAllowsAct (one
	// predicate, two enforcement times). The scope-entity id is
	// resolved through the rename chain so a reallocated entity keeps
	// its scopes valid.
	openerIdx := indexCommitTrailersForProvenance(opener.Trailers)
	scopeEntity := openerIdx[gitops.TrailerEntity]
	scopeEntity = walkRenameChain(scopeEntity, renameChain)
	scopeEntity = resolveViaPriorIDs(scopeEntity, t)
	target := idx[gitops.TrailerEntity]
	if scopeEntity != "" && target != "" && t != nil {
		from := resolveViaPriorIDs(entity.CompositeRoot(target), t)
		to := entity.CompositeRoot(scopeEntity)
		if from != to && !t.ReachesScope(from, to) {
			findings = append(findings, Finding{
				Code:     CodeProvenanceAuthorizationOutOfScope.ID,
				Severity: SeverityError,
				Message: fmt.Sprintf("commit %s: aiwf-authorized-by: %s — target %s does not reach scope-entity %s",
					short(c.SHA), short(authSHA), target, scopeEntity),
				EntityID: target,
			})
		}
	}
	return findings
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

// buildAuthOpenerIndex maps every authorize-opener commit's SHA to a
// pointer into the supplied slice. Used by the cross-commit rules to
// resolve aiwf-authorized-by: SHAs.
//
// Pause/resume authorize commits are NOT in the index — only openers
// (aiwf-scope: opened) qualify. A reference to a pause/resume SHA
// surfaces as -authorization-missing.
func buildAuthOpenerIndex(commits []scope.Commit) map[string]*scope.Commit {
	out := make(map[string]*scope.Commit)
	for i := range commits {
		c := &commits[i]
		idx := indexCommitTrailersForProvenance(c.Trailers)
		if idx[gitops.TrailerVerb] == "authorize" && idx[gitops.TrailerScope] == "opened" {
			out[c.SHA] = c
		}
	}
	return out
}

// buildEndedAtIndex maps each authorize-opener SHA to the chrono
// position of the first commit carrying `aiwf-scope-ends: <auth-sha>`.
// Openers without an end commit are absent.
func buildEndedAtIndex(commits []scope.Commit, chronoIdx map[string]int) map[string]int {
	out := map[string]int{}
	for i := range commits {
		c := &commits[i]
		for _, tr := range c.Trailers {
			if tr.Key != gitops.TrailerScopeEnds {
				continue
			}
			if _, already := out[tr.Value]; already {
				continue
			}
			if pos, ok := chronoIdx[c.SHA]; ok {
				out[tr.Value] = pos
			}
		}
	}
	return out
}

// buildEndedByIndex maps each authorize-opener SHA to the commit that
// emitted the first `aiwf-scope-ends: <auth-sha>` trailer for it.
// Openers without an end commit are absent. The companion of
// buildEndedAtIndex: that one carries chrono position for the
// -authorization-ended comparison; this one carries the end-commit
// pointer so the wrap-bundle exception (G-0120) can inspect the
// terminating commit's verb and entity.
func buildEndedByIndex(commits []scope.Commit) map[string]*scope.Commit {
	out := map[string]*scope.Commit{}
	for i := range commits {
		c := &commits[i]
		for _, tr := range c.Trailers {
			if tr.Key != gitops.TrailerScopeEnds {
				continue
			}
			if _, already := out[tr.Value]; already {
				continue
			}
			out[tr.Value] = c
		}
	}
	return out
}

// buildScopeEventIndex maps each authorize-opener SHA to the transitions
// scope.Replay records for its scope. Each entity's commits are replayed
// together. A commit is filed under its aiwf-entity trailer, canonicalized
// so an id written at any width files with the rest; a commit carrying
// several is filed under the last.
func buildScopeEventIndex(commits []scope.Commit) map[string][]scope.Event {
	byEntity := map[string][]scope.Commit{}
	for _, c := range commits {
		ent := entity.Canonicalize(indexCommitTrailersForProvenance(c.Trailers)[gitops.TrailerEntity])
		byEntity[ent] = append(byEntity[ent], c)
	}
	out := map[string][]scope.Event{}
	for _, entityCommits := range byEntity {
		for _, s := range scope.Replay(entityCommits) {
			out[s.AuthSHA] = s.Events
		}
	}
	return out
}

// stateBefore returns the state a scope's events, in commit order, leave
// it in before the commit at chrono position pos, or "" when none
// precedes that commit.
func stateBefore(events []scope.Event, pos int, chronoIdx map[string]int) scope.State {
	var state scope.State
	for _, e := range events {
		if chronoIdx[e.SHA] >= pos {
			break
		}
		state = e.State
	}
	return state
}

// wrapBundleVerbs is the closed set of `aiwf-verb:` values that
// participate in a wrap bundle — the post-promote commit window the
// rituals plugin's `aiwfx-wrap-epic` / `aiwfx-wrap-milestone` skills
// produce (wrap.md artefact, CHANGELOG entries, merge trailers). New
// wrap-related verbs must be added here explicitly; the empty / non-
// matching case keeps the exception narrow, per the code-health
// pack's YAGNI.
var wrapBundleVerbs = map[string]bool{
	"wrap-epic":      true,
	"wrap-milestone": true,
}

// isWrapBundleCommit reports whether the commit described by `idx` (its
// trailer map) is a wrap-bundle commit whose scope was terminated by a
// same-entity terminal-promote — the legitimate post-promote pattern
// G-0119's ritual order produces and G-0120 makes audit-tolerant.
//
// Recognition criteria (all must hold):
//   - the commit's aiwf-verb is in wrapBundleVerbs;
//   - the scope was terminated by a known end-commit (endedBy
//     supplies it);
//   - the end-commit's aiwf-verb is `promote` (the canonical
//     terminating step; a scope ended by `aiwf authorize --end` or
//     another verb does NOT enable the window — those terminations
//     were deliberate operator acts outside the wrap path);
//   - the end-commit's aiwf-entity matches this commit's aiwf-entity
//     (after composite-root rollup, rename-chain walk, and prior_ids
//     resolution — same lineage of equivalence the out-of-scope rule
//     uses for the target/scope reachability check).
//
// The same-entity narrowing avoids silently broadening the exception
// to any reachable descendant: a wrap commit on M-0001 under a scope
// ended on the parent epic E-0001 still fires authorization-ended
// because the scope-terminator was a different entity. The forward fix
// (G-0119) keeps the promote at the end of the wrap bundle; this
// exception only forgives the specific post-promote-on-same-entity
// pattern produced by the pre-G-0119 ritual order.
//
// Returns false when any input is missing or any criterion fails —
// the caller's default behavior (firing the finding) is the safe
// fallback.
func isWrapBundleCommit(
	idx map[string]string,
	opener *scope.Commit,
	endCommit *scope.Commit,
	renameChain map[string]string,
	t *tree.Tree,
) bool {
	if endCommit == nil {
		return false
	}
	if !wrapBundleVerbs[idx[gitops.TrailerVerb]] {
		return false
	}
	endIdx := indexCommitTrailersForProvenance(endCommit.Trailers)
	if endIdx[gitops.TrailerVerb] != "promote" {
		return false
	}
	wrapEntity := idx[gitops.TrailerEntity]
	endEntity := endIdx[gitops.TrailerEntity]
	if wrapEntity == "" || endEntity == "" {
		return false
	}
	// Resolve both sides through the same lineage helpers the out-of-
	// scope rule uses, so a reallocate across the wrap window doesn't
	// defeat the same-entity match.
	wrapRoot := resolveViaPriorIDs(walkRenameChain(entity.CompositeRoot(wrapEntity), renameChain), t)
	endRoot := resolveViaPriorIDs(walkRenameChain(entity.CompositeRoot(endEntity), renameChain), t)
	if wrapRoot != endRoot {
		return false
	}
	// Defense-in-depth: the opener's entity should also match (a wrap
	// referencing an opener on an unrelated entity but somehow
	// terminated on the wrap's entity is pathological — the
	// authorization-out-of-scope rule already catches it, but a quick
	// check here keeps the exception's contract crisp).
	if opener != nil {
		openerEnt := indexCommitTrailersForProvenance(opener.Trailers)[gitops.TrailerEntity]
		if openerEnt != "" {
			openerRoot := resolveViaPriorIDs(walkRenameChain(entity.CompositeRoot(openerEnt), renameChain), t)
			if openerRoot != wrapRoot {
				return false
			}
		}
	}
	return true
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

// resolveAuthSHA returns the opener commit for a (possibly short)
// authorized-by SHA. authIndex's keys are full SHAs as recorded in
// commit history; an exact match wins, otherwise we accept any unique
// prefix match (mirroring git's short-SHA resolution).
func resolveAuthSHA(authSHA string, authIndex map[string]*scope.Commit) (*scope.Commit, bool) {
	if c, ok := authIndex[authSHA]; ok {
		return c, true
	}
	var match *scope.Commit
	for full, c := range authIndex {
		if strings.HasPrefix(full, authSHA) {
			if match != nil {
				// Ambiguous prefix: treat as missing rather than
				// silently picking. Hand-edited histories with such
				// collisions are vanishingly rare; the hint will tell
				// the user to use the full SHA.
				return nil, false
			}
			match = c
		}
	}
	if match == nil {
		return nil, false
	}
	return match, true
}

// indexCommitTrailersForProvenance is a local key→value lookup for a
// commit's trailers. Repeating keys (notably aiwf-scope-ends) collapse
// to last-wins; provenance rules iterate the slice directly when they
// need every value.
func indexCommitTrailersForProvenance(trailers []gitops.Trailer) map[string]string {
	out := make(map[string]string, len(trailers))
	for _, tr := range trailers {
		out[tr.Key] = tr.Value
	}
	return out
}

// roleIDOK is the same regex gitops.ValidateTrailer uses, exposed for
// in-package shape checks (gitops keeps the regex unexported).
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

// shaOK reports whether s is 7–40 lowercase hex (the shape git
// rev-parse emits and ValidateTrailer enforces at write time).
func shaOK(s string) bool {
	if len(s) < 7 || len(s) > 40 {
		return false
	}
	for _, r := range s {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') {
			return false
		}
	}
	return true
}

// short truncates a SHA to 7 chars for human-readable messages,
// preserving full precision in the structured EntityID field.
func short(sha string) string {
	if len(sha) <= 7 {
		return sha
	}
	return sha[:7]
}
