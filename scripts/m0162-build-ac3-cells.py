#!/usr/bin/env python3
"""Build internal/workflows/spec/branch/rules_m0162_ac3.go from the full E2E pin surface."""
import re
from pathlib import Path

root = Path(__file__).resolve().parents[1]
integration = root / "internal/cli/integration"

pairs = []

# Pass 1: Scenarios-framework stamped CellIDs.
for fp in sorted(integration.glob("*_test.go")):
    text = fp.read_text(encoding="utf-8")
    lines = text.split("\n")
    pending_cellid = None
    for line in lines:
        m_cellid = re.match(r'\s*CellID:\s*"([^"]+)"', line)
        m_name = re.match(r'\s*Name:\s*"([^"]+)"', line)
        if m_cellid:
            pending_cellid = m_cellid.group(1)
        elif m_name and pending_cellid:
            pairs.append((pending_cellid, m_name.group(1), fp.name))
            pending_cellid = None

# Pass 2: inline pinCell calls in non-Scenarios test files.
inline_re = re.compile(r'pinCell\("([^"]+)"')
for fp in sorted(integration.glob("*_test.go")):
    text = fp.read_text(encoding="utf-8")
    for m in inline_re.finditer(text):
        pairs.append((m.group(1), f"inline pin in {fp.name}", fp.name))

# Dedup by cellID (the two passes may double-count).
seen = {}
for cid, name, fname in pairs:
    if cid not in seen:
        seen[cid] = (name, fname)
pairs = [(cid, n, f) for cid, (n, f) in seen.items()]
pairs.sort(key=lambda p: p[0])

out = []
out.append("package branch")
out.append("")
out.append('import "github.com/23min/aiwf/internal/workflows/spec"')
out.append("")
out.append("// ac3ExpandedCells returns the M-0162/AC-3 cell-expansion entries:")
out.append("// one per discriminating E2E subtest across the M-0159 / M-0160 /")
out.append("// M-0161 surfaces. Generated from the CellID/Name pairs stamped into")
out.append("// internal/cli/integration/*_test.go. Each cell is a")
out.append("// catalog-vocabulary entry:")
out.append('// Outcome=Legal means "the test body\'s Expect assertion is the')
out.append('// behavioral pin; this cell exists for the AC-4 bijection mapping."')
out.append("//")
out.append("// The bijection invariant at AC-4 will assert:")
out.append("//  1. Every cell here has at least one Pin (every scenario has a")
out.append("//     CellID referencing it).")
out.append("//  2. Every Pin references an ID present in this list (no orphan")
out.append("//     CellIDs in Scenario literals).")
out.append("//")
out.append("// Maintenance: when a scenario is added, removed, or renamed,")
out.append("// re-stamp via scripts/m0162-stamp-cellid.sh and regenerate")
out.append("// this file via scripts/m0162-build-ac3-cells.py. The bijection test")
out.append("// at internal/policies/m0162_ac4_bijection_test.go pins the")
out.append("// CellID → branch.Rules() consistency.")
out.append("func ac3ExpandedCells() []spec.Rule {")
out.append("\treturn []spec.Rule{")

for cellid, name, fname in pairs:
    src_file = fname.replace("_test.go", "")
    comment_name = name[:80]
    if len(name) > 80:
        comment_name += "…"
    out.append(f"\t\t// {cellid} — {src_file}: {comment_name}")
    out.append("\t\t{")
    out.append(f'\t\t\tID:      "{cellid}",')
    out.append("\t\t\tOutcome: spec.OutcomeLegal,")
    out.append('\t\t\tSources: spec.RuleSource{Decision: "ADR-0010"},')
    out.append("\t\t},")

out.append("\t}")
out.append("}")
out.append("")

target = root / "internal/workflows/spec/branch/rules_m0162_ac3.go"
target.write_text("\n".join(out), encoding="utf-8")
print(f"wrote {target} with {len(pairs)} cells")
