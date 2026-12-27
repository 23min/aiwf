"""Breaks each machine's records one at a time on a throwaway copy of this repository, runs
spec/check.py on it, and checks that the one check the break aims at fails and no other does,
and that check.py ends its report rather than stopping with an error. A part of check.py that
stops on a record it cannot read, after the failure the break aims at, is set aside.

Run from the repository root, with the verifier-kit checkout spec/README.md names:

    python3 spec/check_test.py "$VK"

It clones this repository's history into a temporary folder and copies the working tree's spec/ and
conformance/ into it, so it tests check.py and the records as they are now. It prints one line per
break and exits 1 when a break is caught by no check, by another, or by more than one. An edit to a
spine.yaml also changes its hash, so for such a break conform.md's inputs check must report it too,
though a part before it has stopped. A break whose expected result is None must leave every other
check passing.
"""
import os
import re
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

UNREADABLE = "decisions: stopped, on a record it cannot read: ValueError: spec/"
A = "spec/operation/readings/reading-a.yaml"
B = "spec/operation/readings/reading-b.yaml"
SB = "spec/scope/readings/reading-b.yaml"
SS = "spec/scope/spine.yaml"
OS = "spec/operation/spine.yaml"
SD = "spec/scope/audit/decisions.md"
SE = "spec/scope/conform.expected"
OC = "spec/operation/conform.md"
# Replaced by the hash of an operation chapter.md that make_clone commits on a branch other than HEAD's.
OTHER_CHAPTER = "<other chapter>"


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


def margins(given, shown):
    """An edit to operation's conform.md: the margin its command gives, or no --margin for None, and
    the one its coverage line shows."""
    def edit(text, clone):
        assert text.count(" --margin 3`") == 1 and text.count("margin 3: ") == 1
        return text.replace(" --margin 3`", f" --margin {given}`" if given else "`").replace("margin 3: ", f"margin {shown}: ")
    return edit


def padded_row(text, clone):
    """docs.md with a claim row no answer settles after its last, its id padded as an aligned table pads it."""
    last = re.findall(r"(?m)^\| C\d+ \|.*$", text)[-1]
    return text.replace(last, last + "\n|  C999  | any | x | y | undated | z |", 1)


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
    ("reading with text between its date and Made from", "operation", A,
     sub(r"(?<=\d{4}-\d{2}-\d{2})\. Made from", ", from the chapter. Made from"), "reading-a.yaml's header has the form"),
    ("chapter hash", "operation", A, sub(r"(?<=chapter\.md )[0-9a-f]{40}", "a" * 40),
     "reading-a.yaml cites a version of chapter.md"),
    ("chapter hash only on another branch", "operation", A, sub(r"(?<=chapter\.md )[0-9a-f]{40}", OTHER_CHAPTER),
     "reading-a.yaml cites a version of chapter.md"),
    ("chapter hash of no file", "operation", A, sub(r"(?<=chapter\.md )[0-9a-f]{40}", "0" * 40),
     "reading-a.yaml cites a version of chapter.md"),
    ("prompt hash", "operation", A, sub(r"(?<=readings/prompt\.md )[0-9a-f]{40}", "b" * 40),
     "reading-a.yaml cites a version of readings/prompt.md"),
    ("spine-format hash of an earlier verifier-kit", "operation", A,
     sub(r"(?<=spine-format\.md )[0-9a-f]{40}", "04b4b857832084ae13468238fb9936cc80832262"),
     "reading-a.yaml cites spine-format.md as it is in the verifier-kit checkout"),
    ("same model", "operation", B, same_model, "are by different models"),
    ("one reading", "scope", SB, None, "readings: no reading-b.yaml"),
    ("reading A missing beside reading C", "operation", A, None, "readings: no reading-a.yaml"),
    ("a fourth reading, D", "operation", "spec/operation/readings/reading-d.yaml",
     lambda text, clone: (clone / A).read_text(encoding="utf-8").replace("# Reading A of", "# Reading D of", 1),
     "reading-d.yaml's header has the form, as reading D"),
    ("spine header form", "scope", SS,
     ("Ratified by the reviewed merge of this file.", "Ratified."), "spine.yaml's header has the form"),
    ("spine header with a line after its last sentence", "scope", SS,
     ("Ratified by the reviewed merge of this file.\n", "Ratified by the reviewed merge of this file.\n# Amended since.\n"),
     "spine.yaml's header has the form"),
    ("spine header's answers with no path from the root", "scope", SS, ("answers in spec/scope/answers.md", "answers in answers.md"),
     "spine.yaml's header has the form"),
    ("comment line after the spine header", "scope", SS, ("\nrules:\n", "\n# the rules\nrules:\n"), None),
    ("no decisions.md", "scope", SD, None, "decisions: stopped, on a record it cannot read: FileNotFoundError"),
    ("question number twice", "scope", SD, ("## Q4. A second", "## Q3. A second"), "each number once"),
    ("heading not Q<n>.", "scope", SD, in_q(5, "## Q5. ", "## 5. "), "each number once: 5. "),
    ("heading with no title", "scope", SD, in_q(5, "## Q5. `paused`, then `close`\n", "## Q5.\n"),
     "each number once: Q5."),
    ("missing field", "scope", SD, in_q(5, "- **Reason:**", "- **Why:**"), "Q5 has no Reason"),
    ("no cases", "scope", SD, in_q(13, "- **Cases:**", "- **Effects:**"), "Q13 has no Cases"),
    ("no sources", "scope", SD, in_q(5, "- **Sources this makes wrong:**", "- **Sources:**"),
     "Q5 has no Sources this makes wrong"),
    ("empty field", "scope", SD, in_q(5, "- **Answer:** `paused, close` moves to `closed`.", "- **Answer:**"), "Q5's Answer is empty"),
    ("field given twice", "scope", SD, in_q(13, "- **Cases:** none\n", "- **Cases:** none\n- **Cases:** none\n"),
     "Q13 gives Cases twice"),
    ("field of its own given twice", "scope", SD, in_q(1, "- **Cases:**\n", "- **Note:** a.\n- **Note:** b.\n- **Cases:**\n"),
     None),
    ("date not written YYYY-MM-DD", "scope", SD, in_q(5, "- **Date:** 2026-11-21.", "- **Date:** 2026-W47-6."),
     "Q5's date is not YYYY-MM-DD"),
    ("date with a digit after the day", "scope", SD, in_q(5, "- **Date:** 2026-11-21.", "- **Date:** 2026-11-213."),
     "Q5's date is not YYYY-MM-DD"),
    ("case the spine decides otherwise", "scope", SD, in_q(1, "  - ended/rebase: stay\n", "  - ended/rebase: to active\n"),
     "Q1: ended/rebase: to active: the spine decides"),
    ("case with an unknown event", "scope", SD, in_q(11, "  - closed/authorize: reject\n", "  - closed/authorize: reject\n  - closed/shut: reject\n"),
     "Q11: closed/shut: reject: the spine decides closed/shut as None"),
    ("case with text after its outcome", "scope", SD, in_q(1, "  - ended/rebase: stay\n", "  - ended/rebase: stay, mostly\n"),
     "Q1: ended/rebase: stay, mostly: the spine decides"),
    ("case with a value", "scope", SD, ("  - none/act: reject\n", "  - none/act role=agent: reject\n"),
     "the spine has no variables"),
    ("case that sends an output", "scope", SD, in_q(1, "  - ended/rebase: stay\n", "  - ended/rebase: stay, sends [notice]\n"),
     "the spine has no outputs"),
    ("unknown state line", "scope", SD,
     ("  - closed: the milestone is done", "  - finished: the milestone is done"), "finished: the milestone is done"),
    ("cases with no list", "scope", SD, in_q(13, "- **Cases:** none\n", "- **Cases:**\n"),
     "Q13's cases are neither none nor a nested list"),
    ("none with a list after it", "scope", SD, in_q(13, "- **Cases:** none\n", "- **Cases:** none\n  - closed/act: reject\n"),
     "Q13's cases are neither none nor a nested list"),
    ("cases with text before the list", "scope", SD, in_q(11, "- **Cases:**\n", "- **Cases:** as follows\n"),
     "Q11's cases are neither none nor a nested list"),
    ("cases with a line that is no item", "scope", SD,
     in_q(11, "  - closed/authorize: reject\n", "  - closed/authorize: reject\n  and so on\n"),
     "Q11's cases are neither none nor a nested list"),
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
    ("source that stays, without a comma", "scope", SD, ("(C48): stays, addressed", "(C48): stays. Addressed"),
     "a source made wrong without its claim and what happens to it: G-0119"),
    ("source corrected by nothing", "scope", SD, ("(C45): corrected by G-0782", "(C45): corrected by"),
     "a source made wrong without its claim and what happens to it: the provenance model"),
    ("claim settled that is no row", "scope", SD,
     ("- **Claims settled:** C89, C90 (for the machine).", "- **Claims settled:** C89, C90, C999 (for the machine)."),
     "each claim id cited is a row of docs.md or history.md: C999"),
    ("claim range longer than any claim table", "scope", SD,
     ("- **Claims settled:** C89, C90 (for the machine).", "- **Claims settled:** C89, C90–C2000 (for the machine)."),
     "each claim id cited is a row of docs.md or history.md: C2000"),
    ("claim cited by a source that is no row", "scope", SD,
     ("(C48): stays, addressed and archived", "(C999): stays, addressed and archived"),
     "each claim id cited is a row of docs.md or history.md: C999"),
    ("claim row written with padding", "scope", "spec/scope/audit/docs.md", padded_row, "claims is settled by an answer: C999"),
    ("claim left unsettled", "scope", SD,
     ("- **Claims settled:** C89, C90 (for the machine).", "- **Claims settled:** C89 (for the machine)."),
     "claims is settled by an answer: C90"),
    ("case of the spine no answer decides", "scope", SD, in_q(10, "  - none/close: to closed\n", ""),
     "cases: none/close"),
    ("rule with a condition", "scope", SS,
     ("rules:\n", "rules:\n  - {from: none, event: act, reject: true, when: role}\n"), UNREADABLE),
    ("spine with variables", "scope", SS, ("initial: none", "vars:\n  role: [human, agent]\ninitial: none"), UNREADABLE),
    ("spine with no states", "operation", OS, sub(r"(?ms)^states:\n.*?(?=^initial:)", ""), UNREADABLE),
    ("state of a kind it doesn't read", "operation", OS, ("  settled: {kind: fact}", "  settled: {kind: final}"), UNREADABLE),
    ("state line it can't read", "operation", OS,
     ("  settled: {kind: fact}", "  settled: {kind: fact, terminal: true}"), UNREADABLE),
    ("no section", "operation", OC, ("## The run", "The run"), "its one section is The run"),
    ("no claim table of history", "operation", "spec/operation/audit/history.md", None,
     "each claim id cited is a row of docs.md or history.md: H"),
    ("second section", "operation", OC, lambda text, clone: text + "\n## Classification\n\nA table.\n",
     "its one section is The run"),
    ("field missing", "operation", OC, ("- **Environment:**", "- **Setting:**"), "'The code', 'Setting'"),
    ("label that only starts like a field's", "operation", OC, ("- **Command,**", "- **Commands,**"), "'Commands'"),
    ("field given twice in the run", "operation", OC, ("- **Observed:**", "- **Date:** 2026-12-13.\n- **Observed:**"),
     "and Date given twice"),
    ("conform date form", "operation", OC, sub(r"(?<=- \*\*Date:\*\* )\d{4}-\d{2}-\d{2}", "13 December 2026"),
     "its date is YYYY-MM-DD"),
    ("run at margin 1", "operation", OC, margins(1, 1), "its command gives a --margin of 2 or more"),
    ("run at margin 2", "operation", OC, margins(2, 2), None),
    ("command with no --margin", "operation", OC, margins(None, 1),
     "its command gives a --margin of 2 or more, and Observed shows that margin: the command gives no --margin"),
    ("margin the coverage line doesn't show", "operation", OC, margins(2, 3),
     "its command gives a --margin of 2 or more, and Observed shows that margin: the command gives --margin 2"),
    ("spine hash", "operation", OC, sub(r"(`spec/operation/spine\.yaml`\s+`)[0-9a-f]{40}", r"\g<1>" + "d" * 40),
     "inputs give spec/operation/spine.yaml"),
    ("spine hash beside another file's path", "operation", OC,
     sub(r"(`spec/operation/spine\.yaml`)(\s+`[0-9a-f]{40}`)", r"\1, `spec/operation/chapter.md`\2"),
     "inputs give spec/operation/spine.yaml"),
    ("adapter hash", "operation", OC, sub(r"(`conformance/adapter_operation\.py`\s+`)[0-9a-f]{40}", r"\g<1>" + "e" * 40),
     "inputs give conformance/adapter_operation.py"),
    ("adapter command", "operation", "conformance/adapter_operation.cmd",
     ("conformance/adapter_operation.py", "conformance/adapter_missing.py"), "names an adapter program"),
    ("defect that names no gap", "scope", SE, lambda text, clone: text + "# defect, G-NNNN, #41\n",
     "lines starting `# defect, ` names a gap: # defect, G-NNNN, #41"),
    ("indented defect that names no gap", "scope", SE, lambda text, clone: text + "  # defect, #41\n",
     "lines starting `# defect, ` names a gap:   # defect, #41"),
]


def git(*args, cwd):
    return subprocess.run(["git", *args], cwd=cwd, capture_output=True, text=True, check=True).stdout.strip()


def make_clone(tmp):
    """A clone of this repository's history, with the working tree's spec/ and conformance/, and an
    operation chapter.md version on a branch other than HEAD's, by its placeholder. HEAD gains a commit
    that deletes that file and one that restores it, so that a hash of no file is among the hashes git
    reports."""
    clone = Path(tmp) / "repo"
    git("clone", "-q", "--shared", "--no-checkout", str(Path.cwd()), str(clone), cwd=tmp)
    for f in git("ls-files", "-co", "--exclude-standard", "spec", "conformance", cwd=".").splitlines():
        (clone / f).parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(f, clone / f)
    env = {**os.environ, "GIT_INDEX_FILE": str(Path(tmp) / "index")}
    run = lambda *a, text=None: subprocess.run(["git", *a], cwd=clone, env=env, input=text, capture_output=True,
                                               text=True, check=True).stdout.strip()
    blob = lambda text: run("hash-object", "-w", "--stdin", text=text)

    def commit(parents, chapter=None):
        """A commit of the first parent's files, with chapter as the operation chapter.md if given, or
        without that file if chapter is False."""
        run("read-tree", parents[0])
        if chapter is False:
            run("update-index", "--force-remove", "spec/operation/chapter.md")
        elif chapter:
            run("update-index", "--add", "--cacheinfo", f"100644,{chapter},spec/operation/chapter.md")
        return run("commit-tree", run("write-tree"), *[a for p in parents for a in ("-p", p)], "-m", "check_test")

    head = run("rev-parse", "HEAD")
    other = blob("another chapter\n")
    run("update-ref", "refs/heads/check-test-other", commit([head], other))
    run("update-ref", "HEAD", commit([commit([head], False)], run("rev-parse", f"{head}:spec/operation/chapter.md")))
    return clone, {OTHER_CHAPTER: other}


def main(vk):
    # A git hook, alias or `rebase -x` sets GIT_DIR, with which every git call here would act on the real repository.
    for name in git("rev-parse", "--local-env-vars", cwd=".").split():
        os.environ.pop(name, None)
    bad = 0
    with tempfile.TemporaryDirectory() as tmp:
        clone, chapters = make_clone(tmp)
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
                for placeholder, h in chapters.items():
                    text = text.replace(placeholder, h)
                path.write_text(text, encoding="utf-8")
            try:
                run = subprocess.run([sys.executable, "-B", "spec/check.py", machine, vk], cwd=clone,
                                     capture_output=True, text=True)
            finally:
                if orig is None:
                    path.unlink()
                else:
                    path.write_text(orig, encoding="utf-8")
            fails = [line for line in run.stdout.splitlines() if line.startswith("FAIL")]
            hashed = [line for line in fails if f.endswith("spine.yaml") and f"inputs give {f}" in line]
            fails = [line for line in fails if line not in hashed]
            error = run.stderr.strip()
            if want is None:
                ok = run.returncode == len(hashed) and not fails and not error
                got = " | ".join(fails) or error or "all passed"
            else:
                if "stopped, on a record" not in want:
                    fails = [line for line in fails if "stopped, on a record" not in line]
                ended = run.returncode == 1 and not error and run.stdout.rstrip().endswith(" failed")
                ok = ended and len(fails) == 1 and want in fails[0] and "; Q" not in fails[0]
                got = " | ".join(fails) + (f", then stopped: {error.splitlines()[-1]}" if error else "")
                got = got or "no check failed"
            ok = ok and len(hashed) == f.endswith("spine.yaml")
            bad += not ok
            print(("ok   " if ok else "FAIL ") + f"{name}: {got[:300]}")
    print(f"{len(BREAKS)} breaks, {bad} not caught as expected")
    return 1 if bad else 0


if __name__ == "__main__":
    if len(sys.argv) != 2:
        sys.exit(__doc__)
    sys.exit(main(sys.argv[1]))
