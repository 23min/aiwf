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
SB = "spec/scope/readings/reading-b.yaml"
SS = "spec/scope/spine.yaml"
OS = "spec/operation/spine.yaml"
SD = "spec/scope/audit/decisions.md"
OC = "spec/operation/conform.md"
OTHER_CHAPTER = "<other chapter>"  # replaced by the hash of a chapter.md committed only on another branch


def sub(pattern, repl):
    """An edit replacing the one match of a pattern, for text the records change, such as hashes."""
    def edit(text, clone):
        assert len(re.findall(pattern, text)) == 1, f"{pattern} does not match exactly once"
        return re.sub(pattern, repl, text)
    return edit


def in_q(n, old, new):
    """An edit replacing text that occurs once in question n of a decisions file."""
    def edit(text, clone):
        start = text.index(f"\n## Q{n}. ")
        end = text.find("\n## Q", start + 1)
        end = len(text) if end < 0 else end
        section = text[start:end]
        assert section.count(old) == 1, f"Q{n}: the text to replace occurs {section.count(old)} times"
        return text[:start] + section.replace(old, new) + text[end:]
    return edit


def answers_named_by_a_file(text, clone):
    """A spine header citing a commit for the answers, where a file of that name exists."""
    (clone / "a9d53417a").write_text("not the answers\n", encoding="utf-8")
    return text.replace("answers in spec/scope/answers.md:", "answers in a9d53417a:")


def swap_last_two_fields(text, clone):
    """conform.md with its Expected and Observed bullets in each other's place."""
    i, j = text.index("\n- **Expected"), text.index("\n- **Observed")
    return text[:i] + text[j:].rstrip("\n") + text[i:j] + "\n"


def same_model(text, clone):
    model = re.search(r"by ([^,]+), \d{4}", (clone / A).read_text())[1]
    return re.sub(r"by ([^,]+), (\d{4})", lambda m: f"by {model}, {m[2]}", text, count=1)


# (name, machine, file, the edit: the text replaced and its replacement, a function of the text
# and the clone, or None to delete the file; and the text of the failure that must be reported)
BREAKS = [
    ("reading letter", "operation", A, ("# Reading A of", "# Reading B of"),
     "reading-a.yaml's header has the form"),
    ("reading form", "operation", A, ("Made from (git hash-object):", "Made from:"),
     "reading-a.yaml's header has the form"),
    ("reading date that doesn't exist", "operation", A, sub(r"(?<=, )\d{4}-\d{2}-\d{2}(?=\. Made)", "2026-13-45"),
     "reading-a.yaml's header has the form"),
    ("chapter hash", "operation", A, sub(r"(?<=chapter\.md )[0-9a-f]{40}", "a" * 40),
     "reading-a.yaml cites a version of chapter.md"),
    ("chapter hash only on another branch", "operation", A, sub(r"(?<=chapter\.md )[0-9a-f]{40}", OTHER_CHAPTER),
     "reading-a.yaml cites a version of chapter.md"),
    ("chapter hash of no file", "operation", A, sub(r"(?<=chapter\.md )[0-9a-f]{40}", "0" * 40),
     "reading-a.yaml cites a version of chapter.md"),
    ("prompt hash", "operation", A, sub(r"(?<=readings/prompt\.md )[0-9a-f]{40}", "b" * 40),
     "reading-a.yaml cites a version of readings/prompt.md"),
    ("spine-format hash", "operation", A, sub(r"(?<=spine-format\.md )[0-9a-f]{40}", "c" * 40),
     "reading-a.yaml cites a version of spine-format.md"),
    ("same model", "operation", B, same_model, "are by different models, of 3 readings"),
    ("one reading", "scope", SB, None, "are by different models, of 1 readings"),
    ("a fourth reading, D", "operation", "spec/operation/readings/reading-d.yaml",
     lambda text, clone: (clone / A).read_text(encoding="utf-8").replace("# Reading A of", "# Reading D of", 1),
     "reading-d.yaml's header has the form, as reading D"),
    ("spine header form", "scope", SS,
     ("Ratified by the reviewed merge of this file.", "Ratified."), "spine.yaml's header has the form"),
    ("answers path", "scope", SS,
     ("answers in spec/scope/answers.md:", "answers in spec/scope/answer.md:"), "are a spec/ file"),
    ("answers that are no spec/ file", "scope", SS, answers_named_by_a_file,
     "the answers it cites, a9d53417a, are a spec/ file"),
    ("question number twice", "scope", SD, ("## Q4. A second", "## Q3. A second"), "each number once"),
    ("heading not Q<n>.", "scope", SD, in_q(5, "## Q5. ", "## 5. "), "each number once: 5. "),
    ("missing field", "scope", SD, in_q(5, "- **Reason:**", "- **Why:**"), "Q5 has no Reason"),
    ("field given twice", "scope", SD, in_q(1, "- **Cases:**\n", "- **Cases:** none\n- **Cases:**\n"),
     "Q1 gives Cases twice"),
    ("bullet with no bold label", "scope", SD, in_q(5, "\n- **Cases:**", "\n- a note\n- **Cases:**"),
     "Q5 has a bullet with no bold label"),
    ("date not a date", "scope", SD, in_q(5, "- **Date:** 2026-11-21.", "- **Date:** 21 November 2026."),
     "Q5's date is not YYYY-MM-DD"),
    ("date not written YYYY-MM-DD", "scope", SD, in_q(5, "- **Date:** 2026-11-21.", "- **Date:** 2026-W47-6."),
     "Q5's date is not YYYY-MM-DD"),
    ("case the spine decides otherwise", "scope", SD, in_q(1, "  - ended/rebase: stay\n", "  - ended/rebase: to active\n"),
     "Q1: ended/rebase: to active: the spine decides"),
    ("case with an unknown event", "scope", SD, in_q(5, "  - paused/close: to closed\n", "  - paused/shut: to closed\n"),
     "Q5: paused/shut: to closed: the spine decides paused/shut as None"),
    ("case with text after its outcome", "scope", SD, in_q(1, "  - ended/rebase: stay\n", "  - ended/rebase: stay, mostly\n"),
     "Q1: ended/rebase: stay, mostly: the spine decides"),
    ("case with a value", "scope", SD, ("  - none/act: reject\n", "  - none/act role=agent: reject\n"),
     "the spine has no variables"),
    ("case that sends an output", "scope", SD, in_q(1, "  - ended/rebase: stay\n", "  - ended/rebase: stay, sends [notice]\n"),
     "the spine has no outputs"),
    ("unknown state line", "scope", SD,
     ("  - closed: the milestone is done", "  - finished: the milestone is done"), "finished: the milestone is done"),
    ("state line for a state the spine aligns with more spaces", "scope", SD,
     ("  - closed: the milestone is done", "  - ended: the milestone is done"), None),
    ("cases with no list", "scope", SD, in_q(13, "- **Cases:** none\n", "- **Cases:**\n"),
     "Q13's cases are neither none nor a nested list"),
    ("none with a list after it", "scope", SD, in_q(13, "- **Cases:** none\n", "- **Cases:** none\n  - closed/act: reject\n"),
     "Q13's cases are neither none nor a nested list"),
    ("cases with text before the list", "scope", SD, in_q(1, "- **Cases:**\n", "- **Cases:** as follows\n"),
     "Q1's cases are neither none nor a nested list"),
    ("cases with a line that is no item", "scope", SD,
     in_q(21, "  - none/rebase: stay\n", "  - none/rebase: stay\n  and so on\n"),
     "Q21's cases are neither none nor a nested list"),
    ("sources neither none nor a list", "scope", SD,
     in_q(21, "- **Sources this makes wrong:** none", "- **Sources this makes wrong:** nothing"),
     "Q21's sources are neither none nor a nested list"),
    ("source without its claim", "scope", SD, ("Step 6 (C86): stays, archived", "Step 6: stays, archived"),
     "a source made wrong without its claim and what happens to it: `docs/archive"),
    ("source whose claim names no row or section", "scope", SD,
     ("Step 6 (C86): stays, archived", "Step 6 (step six): stays, archived"),
     "a source made wrong without its claim and what happens to it: `docs/archive"),
    ("source without what happens", "scope", SD,
     ("(C48): stays, addressed and archived", "(C48): addressed and archived"),
     "a source made wrong without its claim and what happens to it: G-0119"),
    ("claim settled that is no row", "scope", SD,
     ("- **Claims settled:** C89, C90 (for the machine).", "- **Claims settled:** C89, C90, C999 (for the machine)."),
     "each claim id cited is a row of docs.md or history.md: C999"),
    ("claim cited by a source that is no row", "scope", SD,
     ("(C48): stays, addressed and archived", "(C999): stays, addressed and archived"),
     "each claim id cited is a row of docs.md or history.md: C999"),
    ("claim left unsettled", "scope", SD,
     ("- **Claims settled:** C89, C90 (for the machine).", "- **Claims settled:** C89 (for the machine)."),
     "claims is settled by an answer: C90"),
    ("rule with a condition", "scope", SS,
     ("rules:\n", "rules:\n  - {from: none, event: act, reject: true, when: role}\n"), STOP),
    ("spine with variables", "scope", SS, ("initial: none", "vars:\n  role: [human, agent]\ninitial: none"), STOP),
    ("spine with no states", "operation", OS, sub(r"(?ms)^states:\n.*?(?=^initial:)", ""), STOP),
    ("state of a kind it doesn't read", "operation", OS, ("  settled: {kind: fact}", "  settled: {kind: final}"), STOP),
    ("state line it can't read", "operation", OS,
     ("  settled: {kind: fact}", "  settled: {kind: fact, terminal: true}"), STOP),
    ("second section", "operation", OC, lambda text, clone: text + "\n## Classification\n\nA table.\n",
     "its one section is The run"),
    ("field missing", "operation", OC, ("- **Environment:**", "- **Setting:**"), "'The code', 'Setting'"),
    ("fields out of order", "operation", OC, swap_last_two_fields, "'Observed', 'Expected'"),
    ("label that only starts like a field's", "operation", OC, ("- **Command,**", "- **Commands,**"), "'Commands'"),
    ("field given twice in the run", "operation", OC, ("- **Observed:**", "- **Date:** 2026-12-13.\n- **Observed:**"),
     "and Date given twice"),
    ("bullet with no bold label in the run", "operation", OC, ("- **Observed:**", "- a note\n- **Observed:**"),
     "and a bullet with no bold label"),
    ("conform date form", "operation", OC, sub(r"(?<=- \*\*Date:\*\* )\d{4}-\d{2}-\d{2}", "13 December 2026"),
     "its date is YYYY-MM-DD"),
    ("spine hash", "operation", OC, sub(r"(`spec/operation/spine\.yaml`\s+`)[0-9a-f]{40}", r"\g<1>" + "d" * 40),
     "inputs give spec/operation/spine.yaml"),
    ("adapter hash", "operation", OC, sub(r"(`conformance/adapter_operation\.py`\s+`)[0-9a-f]{40}", r"\g<1>" + "e" * 40),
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
            orig = path.read_text(encoding="utf-8") if path.exists() else None
            if edit is None:
                path.unlink()
            else:
                if callable(edit):
                    text = edit(orig or "", clone)
                else:
                    old, new = edit
                    assert orig.count(old) == 1, f"{name}: the text to replace occurs {orig.count(old)} times in {f}"
                    text = orig.replace(old, new)
                path.write_text(text.replace(OTHER_CHAPTER, other_blob), encoding="utf-8")
            try:
                run = subprocess.run([sys.executable, "-B", "spec/check.py", machine, vk], cwd=clone,
                                     capture_output=True, text=True)
            finally:
                if orig is None:
                    path.unlink()
                else:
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
                ok = len(fails) == 1 and want in fails[0] and "; Q" not in fails[0]
                got = " | ".join(fails) or "no check failed"
            bad += not ok
            print(("ok   " if ok else "FAIL ") + f"{name}: {got[:300]}")
    print(f"{len(BREAKS)} breaks, {bad} not caught as expected")
    return 1 if bad else 0


if __name__ == "__main__":
    if len(sys.argv) != 2:
        sys.exit(__doc__)
    sys.exit(main(sys.argv[1]))
