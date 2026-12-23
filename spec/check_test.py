"""Breaks each machine's records one at a time on a throwaway copy of this repository, runs
spec/check.py on it, and checks that the one check the break aims at fails and no other does,
and that check.py ends its report rather than stopping with an error.

Run from the repository root, with the verifier-kit checkout spec/README.md names:

    python3 spec/check_test.py "$VK"

It clones this repository's history into a temporary folder and copies the working tree's spec/ and
conformance/ into it, so it tests check.py and the records as they are now. It prints one line per
break and exits 1 when a break is caught by no check, by another, or by more than one. An edit to a
spine.yaml also changes its hash, which conform.md's inputs check reports, so that report is set
aside for such a break. A break whose expected result is None must leave every check passing; one
whose expected result is STOP must stop check.py with its error for a spine it cannot read. check.py
runs with git's log.diffMerges set to combined, a user's setting that changes what git log reports
for a merge, so that its search of the history is shown not to depend on that setting. A break's
text is written with surrogateescape, so that \udcff in it is the byte 0xff, which is not UTF-8.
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
SH = "spec/scope/audit/history.md"
SE = "spec/scope/conform.expected"
OD = "spec/operation/audit/decisions.md"
ODOCS = "spec/operation/audit/docs.md"
OC = "spec/operation/conform.md"
# Replaced by the hash of an operation chapter.md that make_clone commits: only on another branch; only
# before the last commit of a branch HEAD merged keeping its own files, as `git merge -s ours` does; and
# only in a merge's result.
OTHER_CHAPTER, OURS_CHAPTER, MERGED_CHAPTER = "<other chapter>", "<chapter merged as ours>", "<merged chapter>"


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


def margins(given, shown):
    """An edit to operation's conform.md: the margin its command gives, or no --margin for None, and
    the one its coverage line shows."""
    def edit(text, clone):
        assert text.count(" --margin 3`") == 1 and text.count("margin 3: ") == 1
        return text.replace(" --margin 3`", f" --margin {given}`" if given else "`").replace("margin 3: ", f"margin {shown}: ")
    return edit


def not_covered_last(text, clone):
    """history.md ending with its Not covered section, which lists a pair no answer names."""
    return text[:text.index("\n## 5. Names that don't fit")] + "- active, act\n"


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
    ("chapter hash only on a branch merged as ours", "operation", A,
     sub(r"(?<=chapter\.md )[0-9a-f]{40}", OURS_CHAPTER), None),
    ("chapter hash only in a merge's result", "operation", A, sub(r"(?<=chapter\.md )[0-9a-f]{40}", MERGED_CHAPTER),
     None),
    ("chapter hash of no file", "operation", A, sub(r"(?<=chapter\.md )[0-9a-f]{40}", "0" * 40),
     "reading-a.yaml cites a version of chapter.md"),
    ("prompt hash", "operation", A, sub(r"(?<=readings/prompt\.md )[0-9a-f]{40}", "b" * 40),
     "reading-a.yaml cites a version of readings/prompt.md"),
    ("spine-format hash", "operation", A, sub(r"(?<=spine-format\.md )[0-9a-f]{40}", "c" * 40),
     "reading-a.yaml cites a version of spine-format.md"),
    ("same model", "operation", B, same_model, "are by different models, of 3 readings"),
    ("one reading", "scope", SB, None, "are by different models, of 1 readings"),
    ("reading not UTF-8", "operation", A, ("# Reading A of", "\udcff# Reading A of"),
     "reading-a.yaml's header has the form, as reading A: 'utf-8' codec can't decode byte 0xff"),
    ("reading A missing beside reading C", "operation", A, None, "of 2 readings: no reading-a.yaml"),
    ("a fourth reading, D", "operation", "spec/operation/readings/reading-d.yaml",
     lambda text, clone: (clone / A).read_text(encoding="utf-8").replace("# Reading A of", "# Reading D of", 1),
     "reading-d.yaml's header has the form, as reading D"),
    ("spine header form", "scope", SS,
     ("Ratified by the reviewed merge of this file.", "Ratified."), "spine.yaml's header has the form"),
    ("spine header with a line after its last sentence", "scope", SS,
     ("Ratified by the reviewed merge of this file.\n", "Ratified by the reviewed merge of this file.\n# Amended since.\n"),
     "spine.yaml's header has the form"),
    ("comment line after the spine header", "scope", SS, ("\nrules:\n", "\n# the rules\nrules:\n"), None),
    ("answers path", "scope", SS,
     ("answers in spec/scope/answers.md:", "answers in spec/scope/answer.md:"), "are a file under spec/scope/"),
    ("answers path too long for a file's name", "scope", SS,
     ("answers in spec/scope/answers.md:", f"answers in spec/scope/{'a' * 300}.md:"), "are a file under spec/scope/"),
    ("answers of another machine", "scope", SS,
     ("answers in spec/scope/answers.md:", "answers in spec/operation/answers.md:"), "are a file under spec/scope/"),
    ("answers that are no spec/ file", "scope", SS, answers_named_by_a_file,
     "the answers it cites, a9d53417a, are a file under spec/scope/"),
    ("question number twice", "scope", SD, ("## Q4. A second", "## Q3. A second"), "each number once"),
    ("heading not Q<n>.", "scope", SD, in_q(5, "## Q5. ", "## 5. "), "each number once: 5. "),
    ("heading with no title", "scope", SD, in_q(5, "## Q5. `paused`, then `close`\n", "## Q5.\n"),
     "each number once: Q5."),
    ("missing field", "scope", SD, in_q(5, "- **Reason:**", "- **Why:**"), "Q5 has no Reason"),
    ("no cases", "scope", SD, in_q(5, "- **Cases:**", "- **Effects:**"), "Q5 has no Cases"),
    ("no sources", "scope", SD, in_q(5, "- **Sources this makes wrong:**", "- **Sources:**"),
     "Q5 has no Sources this makes wrong"),
    ("field given twice", "scope", SD, in_q(1, "- **Cases:**\n", "- **Cases:** none\n- **Cases:**\n"),
     "Q1 gives Cases twice"),
    ("field of its own given twice", "scope", SD, in_q(1, "- **Cases:**\n", "- **Note:** a.\n- **Note:** b.\n- **Cases:**\n"),
     None),
    ("bullet with no bold label", "scope", SD, in_q(5, "\n- **Cases:**", "\n- a note\n- **Cases:**"),
     "Q5 has a line with no bold label"),
    ("line that is no bullet, with an indented line under it", "scope", SD,
     in_q(5, "\n- **Cases:**", "\na note\n  more of it\n- **Cases:**"), "Q5 has a line with no bold label"),
    ("indented line before the first field", "scope", SD, in_q(5, "\n- **Date:**", "\n  a note\n- **Date:**"),
     "Q5 has a line with no bold label"),
    ("date not a date", "scope", SD, in_q(5, "- **Date:** 2026-11-21.", "- **Date:** 21 November 2026."),
     "Q5's date is not YYYY-MM-DD"),
    ("date not written YYYY-MM-DD", "scope", SD, in_q(5, "- **Date:** 2026-11-21.", "- **Date:** 2026-W47-6."),
     "Q5's date is not YYYY-MM-DD"),
    ("date with a digit after the day", "scope", SD, in_q(5, "- **Date:** 2026-11-21.", "- **Date:** 2026-11-213."),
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
    ("claim left unsettled", "scope", SD,
     ("- **Claims settled:** C89, C90 (for the machine).", "- **Claims settled:** C89 (for the machine)."),
     "claims is settled by an answer: C90"),
    ("pair not covered that no answer names", "scope", SD, in_q(9, "§4, `closed, close`.", "§4."),
     "pairs the audit lists as not covered is named in an answer's claims settled: closed, close"),
    ("pair not covered, listed as `state` / events", "operation", OD, in_q(7, "`none, amend`, ", ""),
     "pairs the audit lists as not covered is named in an answer's claims settled: none, amend"),
    ("pair not covered, listed as `state` / any event", "operation", OD, in_q(3, ", `settled, amend`", ""),
     "pairs the audit lists as not covered is named in an answer's claims settled: settled, amend"),
    ("pair not covered, listed in backticks", "scope", SD, in_q(4, "; `docs.md` §3,\n  `paused, authorize`.", "."),
     "pairs the audit lists as not covered is named in an answer's claims settled: paused, authorize"),
    ("pair not covered, named without backticks", "scope", SD, in_q(9, "§4, `closed, close`.", "§4, closed, close."),
     "pairs the audit lists as not covered is named in an answer's claims settled: closed, close"),
    ("Not covered section that ends its file", "scope", SH, not_covered_last,
     "pairs the audit lists as not covered is named in an answer's claims settled: active, act"),
    ("no pair listed as not covered", "operation", ODOCS, ("## 3. Not covered\n", "## 3. Not reached\n"),
     "each of 0 pairs the audit lists as not covered"),
    ("rule with a condition", "scope", SS,
     ("rules:\n", "rules:\n  - {from: none, event: act, reject: true, when: role}\n"), STOP),
    ("spine with variables", "scope", SS, ("initial: none", "vars:\n  role: [human, agent]\ninitial: none"), STOP),
    ("no spine", "operation", OS, None, STOP),
    ("spine with no states", "operation", OS, sub(r"(?ms)^states:\n.*?(?=^initial:)", ""), STOP),
    ("state of a kind it doesn't read", "operation", OS, ("  settled: {kind: fact}", "  settled: {kind: final}"), STOP),
    ("state line it can't read", "operation", OS,
     ("  settled: {kind: fact}", "  settled: {kind: fact, terminal: true}"), STOP),
    ("no conform.md", "operation", OC, None, "conform.md is there, as UTF-8 text: [Errno 2]"),
    ("no section", "operation", OC, ("## The run", "The run"), "its one section is The run"),
    ("no decisions.md", "scope", SD, None, "audit/decisions.md is there, as UTF-8 text: [Errno 2]"),
    ("no claim table of history", "operation", "spec/operation/audit/history.md", None,
     "each claim id cited is a row of docs.md or history.md: H"),
    ("no adapter command", "operation", "conformance/adapter_operation.cmd", None,
     "adapter_operation.cmd names an adapter program"),
    ("adapter command with a word too long for a file's name", "operation", "conformance/adapter_operation.cmd",
     ("conformance/adapter_operation.py", f"conformance/adapter_operation.py {'a' * 300}"), None),
    ("second section", "operation", OC, lambda text, clone: text + "\n## Classification\n\nA table.\n",
     "its one section is The run"),
    ("field missing", "operation", OC, ("- **Environment:**", "- **Setting:**"), "'The code', 'Setting'"),
    ("fields out of order", "operation", OC, swap_last_two_fields, "'Observed', 'Expected'"),
    ("label that only starts like a field's", "operation", OC, ("- **Command,**", "- **Commands,**"), "'Commands'"),
    ("field given twice in the run", "operation", OC, ("- **Observed:**", "- **Date:** 2026-12-13.\n- **Observed:**"),
     "and Date given twice"),
    ("bullet with no bold label in the run", "operation", OC, ("- **Observed:**", "- a note\n- **Observed:**"),
     "and a line with no bold label"),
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
    ("adapter hash", "operation", OC, sub(r"(`conformance/adapter_operation\.py`\s+`)[0-9a-f]{40}", r"\g<1>" + "e" * 40),
     "inputs give conformance/adapter_operation.py"),
    ("adapter command", "operation", "conformance/adapter_operation.cmd",
     ("conformance/adapter_operation.py", "conformance/adapter_missing.py"), "names an adapter program"),
    ("defect that names no gap", "scope", SE, lambda text, clone: text.replace("# defect, G-0460", "# defect, G-NNNN", 1),
     "lines starting `# defect, ` names a gap: # defect, G-NNNN"),
    ("no conform.expected", "scope", SE, None, "conform.expected is there, as UTF-8 text, and each of its 0 lines starting `# defect, ` names a gap: [Errno 2]"),
]


def git(*args, cwd):
    return subprocess.run(["git", *args], cwd=cwd, capture_output=True, text=True, check=True).stdout.strip()


def make_clone(tmp):
    """A clone of this repository's history, with the working tree's spec/ and conformance/, and the
    operation chapter.md versions the placeholders name, by placeholder: one on a branch other than
    HEAD's, and two HEAD's history gains by two merges, one keeping HEAD's files and one making its
    own. The branch the first merges holds its version in the commit before its last, which deletes
    the file, so that a hash of no file is among the hashes git reports."""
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
    other, ours, merged = blob("another chapter\n"), blob("a chapter merged as ours\n"), blob("a merged chapter\n")
    run("update-ref", "refs/heads/check-test-other", commit([head], other))
    side = commit([commit([head], ours)], False)
    kept = commit([head, side])
    run("update-ref", "HEAD", commit([kept, commit([head], blob("a chapter on a merged branch\n"))], merged))
    return clone, {OTHER_CHAPTER: other, OURS_CHAPTER: ours, MERGED_CHAPTER: merged}


def main(vk):
    env = {**os.environ, "GIT_CONFIG_COUNT": "1", "GIT_CONFIG_KEY_0": "log.diffMerges",
           "GIT_CONFIG_VALUE_0": "combined"}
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
                path.write_text(text, encoding="utf-8", errors="surrogateescape")
            try:
                run = subprocess.run([sys.executable, "-B", "spec/check.py", machine, vk], cwd=clone,
                                     env=env, capture_output=True, text=True)
            finally:
                if orig is None:
                    path.unlink()
                else:
                    path.write_text(orig, encoding="utf-8")
            fails = [line for line in run.stdout.splitlines() if line.startswith("FAIL")]
            hashed = f.endswith("spine.yaml")
            fails = [line for line in fails if not (hashed and f"inputs give {f}" in line)]
            error = run.stderr.strip()
            if want is STOP:
                ok = run.returncode == 1 and "cannot read" in error
                got = error or " | ".join(fails) or "no check failed"
            elif want is None:
                ok = run.returncode == int(hashed) and not fails and not error
                got = " | ".join(fails) or error or "all passed"
            else:
                ended = run.returncode == 1 and not error and run.stdout.rstrip().endswith(" failed")
                ok = ended and len(fails) == 1 and want in fails[0] and "; Q" not in fails[0]
                got = " | ".join(fails) + (f", then stopped: {error.splitlines()[-1]}" if error else "")
                got = got or "no check failed"
            bad += not ok
            print(("ok   " if ok else "FAIL ") + f"{name}: {got[:300]}")
    print(f"{len(BREAKS)} breaks, {bad} not caught as expected")
    return 1 if bad else 0


if __name__ == "__main__":
    if len(sys.argv) != 2:
        sys.exit(__doc__)
    sys.exit(main(sys.argv[1]))
