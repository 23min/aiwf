// Package branch holds the layer-4 branch-choreography spec cells per
// [ADR-0011] §"Scope": *"layer 4 — branch choreography — as E-0030's
// scope, deliberately separate because the test fixture shape differs
// (git state, not entity state)"*. Layers 1–3 (FSM, per-verb pre/post,
// cross-verb sequence) live in the parent [spec] package; layer 4 lives
// here in its own sub-package so the closed-set is enumerable
// independently and the meta-policies can scope-match per layer.
//
// # Cell catalog
//
// A cell is named for what it covers: `branch-cell-<finding code>` for a
// branch-choreography finding, `branch-cell-override-<mechanism>` for a row of
// E-0030 §"Sovereign override surface", and `branch-cell-<milestone>-<criterion>-<row>`
// for one scenario of the integration tests.
//
// # Test-naming convention
//
// Per the meta-policy (M-0158/AC-5), every branch cell has at least one
// matching test under `internal/policies/`. For an override that is any test
// naming `Override<mechanism>` or asserting the relevant suppression path. The
// existing tests under `internal/policies/` and the verb/check test packages
// they reference are the source of truth.
//
// # Top-level integration
//
// [Rules] returns `[]spec.Rule` and [AntiRules] returns `[]spec.AntiRule`.
// Consumers union the layer-4 sets with the parent `spec.Rules()` /
// `spec.AntiRules()` at the call site (drift tests, meta-tests, renderers).
// The branch sub-package imports `spec` for the `Rule` / `AntiRule` types,
// so a direct append from spec's aggregator would create an import cycle.
// The consumer-layer union is the pragmatic shape; the spec body's
// "amended to append branch.Rules()" wording is a descriptive intent
// satisfied by the union rather than a literal source edit.
//
// Both Rules and AntiRules are deterministically ordered by cell id
// (M-0158/AC-7) so renderer / diff consumers see stable output.
//
// # Drift policy
//
// A new top-level Cobra verb or a new `ClassBranchChoreography` finding
// code added without a paired cell in this package fails CI (M-0158/AC-6).
// The drift test lives in `internal/policies/` alongside the meta-test
// chain.
//
// [ADR-0011]: ../../../docs/adr/ADR-0011-legal-workflow-spec-methodology.md
package branch
