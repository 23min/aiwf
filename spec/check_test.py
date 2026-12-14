"""Breaks each machine's records one at a time on a throwaway copy of this repository, runs
spec/check.py on it, and checks that the one check the break aims at fails and no other does.

Run from the repository root, with the verifier-kit checkout spec/README.md names:

    python3 spec/check_test.py "$VK"

It clones this repository's history into a temporary folder and copies the working tree's spec/
and conformance/ into it, so it tests check.py and the records as they are now. It prints one
line per break and exits 1 when a break is caught by no check, by another, or by more than one.
An edit to a spine.yaml also changes its hash, which conform.md's inputs check reports beside the
check named. A break whose expected result is None must leave every check passing; one whose
expected result is STOP must stop check.py with its error for a spine it cannot read.
"""
import os
import re
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

STOP = "STOP"
A = "spec/operation/readings/reading-a.yaml"
B = "spec/operation/readings/reading-b.yaml"
SS = "spec/scope/spine.yaml"
OS = "spec/operation/spine.yaml"
SD = "spec/scope/audit/decisions.md"
OC = "spec/operation/conform.md"
OTHER_CHAPTER = "0" * 40  # replaced by the hash of a chapter.md committed only on another branch


def same_model(text, clone):
    model = re.search(r"by ([^,]+), \d{4}", (clone / A).read_text())[1]
    return re.sub(r"by ([^,]+), (\d{4})", lambda m: f"by {model}, {m[2]}", text, count=1)


# (name, machine, file, the text replaced and its replacement or a function of the text and the
# clone, the check that must fail)
BREAKS = [
    ("reading letter", "operation", A, ("# Reading A of", "# Reading B of"),
     "reading-a.yaml's header has the form"),
    ("reading form", "operation", A, ("Made from (git hash-object):", "Made from:"),
     "reading-a.yaml's header has the form"),
    ("reading date that doesn't exist", "operation", A, ("claude-sonnet-5-5, 2026-11-28.", "claude-sonnet-5-5, 2026-13-45."),
     "reading-a.yaml's header has the form"),
    ("chapter hash", "operation", A,
     ("chapter.md c5efaaf6b04eca443d9b6a6ba310d21c053f2f44", "chapter.md " + "a" * 40),
     "reading-a.yaml cites a version of chapter.md"),
    ("chapter hash only on another branch", "operation", A,
     ("chapter.md c5efaaf6b04eca443d9b6a6ba310d21c053f2f44", "chapter.md " + OTHER_CHAPTER),
     "reading-a.yaml cites a version of chapter.md"),
    ("prompt hash", "operation", A,
     ("readings/prompt.md 9f705964c0887cbc431763347a0437590c2f363d", "readings/prompt.md " + "b" * 40),
     "reading-a.yaml cites a version of readings/prompt.md"),
    ("spine-format hash", "operation", A,
     ("spine-format.md 195c96437c338f026e1570510471f2efdafc77f5", "spine-format.md " + "c" * 40),
     "reading-a.yaml cites a version of spine-format.md"),
    ("same model", "operation", B, same_model, "are by different models"),
    ("spine header form", "scope", SS,
     ("Ratified by the reviewed merge of this file.", "Ratified."), "spine.yaml's header has the form"),
    ("answers path", "scope", SS,
     ("answers in spec/scope/answers.md:", "answers in spec/scope/answer.md:"), "are a spec/ file"),
    ("question number twice", "scope", SD, ("## Q4. A second", "## Q3. A second"), "each number once"),
    ("missing field", "scope", SD,
     ("- **Reason:** nothing acts on a done milestone again", "- **Why:** nothing acts on a done milestone again"),
     "six fields"),
    ("date form", "scope", SD,
     ("## Q5. `paused`, then `close`\n\n- **Date:** 2026-11-21.",
      "## Q5. `paused`, then `close`\n\n- **Date:** 21 November 2026."), "six fields"),
    ("case the spine decides otherwise", "scope", SD,
     ("  - ended/rebase: stay\n", "  - ended/rebase: to active\n"), "six fields"),
    ("case with an unknown event", "scope", SD, ("  - paused/close: to closed\n", "  - paused/shut: to closed\n"),
     "six fields"),
    ("case with a value", "scope", SD, ("  - none/act: reject\n", "  - none/act role=agent: reject\n"), "six fields"),
    ("case that sends an output", "scope", SD,
     ("  - ended/rebase: stay\n", "  - ended/rebase: stay, sends [notice]\n"), "six fields"),
    ("unknown state line", "scope", SD,
     ("  - closed: the milestone is done", "  - finished: the milestone is done"), "six fields"),
    ("state line for a state the spine aligns with more spaces", "scope", SD,
     ("  - closed: the milestone is done", "  - ended: the milestone is done"), None),
    ("cases neither none nor a list", "scope", SD,
     ("- **Cases:** none\n- **Reason:** under questions 1–3", "- **Cases:** nothing\n- **Reason:** under questions 1–3"),
     "six fields"),
    ("source without its claim", "scope", SD, ("Step 6 (C86): stays, archived", "Step 6: stays, archived"),
     "six fields"),
    ("source without what happens", "scope", SD,
     ("(C48): stays, addressed and archived", "(C48): addressed and archived"), "six fields"),
    ("bullet with no bold label", "scope", SD,
     ("- **Answer:** `paused, close` moves to `closed`.", "- Answer: `paused, close` moves to `closed`."),
     "six fields"),
    ("claim id that is no row", "scope", SD,
     ("- **Claims settled:** C89, C90 (for the machine).", "- **Claims settled:** C89, C90, C999 (for the machine)."),
     "each claim id cited is a row"),
    ("claim left unsettled", "scope", SD,
     ("- **Claims settled:** C89, C90 (for the machine).", "- **Claims settled:** C89 (for the machine)."),
     "claims is settled by an answer"),
    ("rule with a condition", "scope", SS,
     ("rules:\n", "rules:\n  - {from: none, event: act, reject: true, when: role}\n"), STOP),
    ("spine with variables", "scope", SS, ("initial: none", "vars:\n  role: [human, agent]\ninitial: none"), STOP),
    ("state line it can't read", "operation", OS,
     ("  settled: {kind: fact}", "  settled: {kind: fact, terminal: true}"), STOP),
    ("second section", "operation", OC, lambda text, clone: text + "\n## Classification\n\nA table.\n",
     "its one section is The run"),
    ("field missing", "operation", OC, ("- **Environment:**", "- Environment:"), "bullets are the eight fields"),
    ("conform date form", "operation", OC, ("- **Date:** 2026-12-13,", "- **Date:** 13 December 2026,"),
     "its date is YYYY-MM-DD"),
    ("spine hash", "operation", OC,
     ("`5697047898c2946a1b99a974dc458b7eb6f3623b`", "`" + "d" * 40 + "`"), "inputs give spec/operation/spine.yaml"),
    ("adapter hash", "operation", OC,
     ("`5fb829669664c66dda0949a466c3cc42f49a4890`", "`" + "e" * 40 + "`"),
     "inputs give conformance/adapter_operation.py"),
    ("adapter command", "operation", "conformance/adapter_operation.cmd",
     ("conformance/adapter_operation.py", "conformance/adapter_missing.py"), "names an adapter program"),
]


def git(*args, cwd):
    return subprocess.run(["git", *args], cwd=cwd, capture_output=True, text=True, check=True).stdout.strip()


def make_clone(tmp):
    """A clone of this repository's history, with the working tree's spec/ and conformance/, and a
    branch other than HEAD's whose commit holds a chapter.md no commit of HEAD's history holds."""
    clone = Path(tmp) / "repo"
    git("clone", "-q", "--shared", "--no-checkout", str(Path.cwd()), str(clone), cwd=tmp)
    for f in git("ls-files", "-co", "--exclude-standard", "spec", "conformance", cwd=".").splitlines():
        (clone / f).parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(f, clone / f)
    blob = subprocess.run(["git", "hash-object", "-w", "--stdin"], cwd=clone, input="another chapter\n",
                          capture_output=True, text=True, check=True).stdout.strip()
    env = {**os.environ, "GIT_INDEX_FILE": str(Path(tmp) / "index")}
    run = lambda *a: subprocess.run(["git", *a], cwd=clone, env=env, capture_output=True, text=True,
                                    check=True).stdout.strip()
    run("read-tree", "HEAD")
    run("update-index", "--add", "--cacheinfo", f"100644,{blob},spec/operation/chapter.md")
    commit = run("commit-tree", run("write-tree"), "-p", "HEAD", "-m", "another chapter")
    git("update-ref", "refs/heads/check-test-other", commit, cwd=clone)
    return clone, blob


def main(vk):
    bad = 0
    with tempfile.TemporaryDirectory() as tmp:
        clone, other_blob = make_clone(tmp)
        for name, machine, f, edit, want in BREAKS:
            path = clone / f
            orig = path.read_text(encoding="utf-8")
            if callable(edit):
                text = edit(orig, clone)
            else:
                old, new = edit
                assert orig.count(old) == 1, f"{name}: the text to replace occurs {orig.count(old)} times in {f}"
                text = orig.replace(old, new.replace(OTHER_CHAPTER, other_blob))
            path.write_text(text, encoding="utf-8")
            try:
                run = subprocess.run([sys.executable, "-B", "spec/check.py", machine, vk], cwd=clone,
                                     capture_output=True, text=True)
            finally:
                path.write_text(orig, encoding="utf-8")
            fails = [line for line in run.stdout.splitlines() if line.startswith("FAIL")]
            fails = [line for line in fails if not (f.endswith("spine.yaml") and f"inputs give {f}" in line)]
            if want is STOP:
                ok = run.returncode == 1 and "cannot read" in run.stderr
                got = run.stderr.strip() or " | ".join(fails) or "no check failed"
            elif want is None:
                ok = run.returncode == 0 and not fails
                got = " | ".join(fails) or "all passed"
            else:
                ok = len(fails) == 1 and want in fails[0]
                got = " | ".join(fails) or "no check failed"
            bad += not ok
            print(("ok   " if ok else "FAIL ") + f"{name}: {got[:300]}")
    print(f"{len(BREAKS)} breaks, {bad} not caught as expected")
    return 1 if bad else 0


if __name__ == "__main__":
    if len(sys.argv) != 2:
        sys.exit(__doc__)
    sys.exit(main(sys.argv[1]))
