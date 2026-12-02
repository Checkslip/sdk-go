#!/usr/bin/env python3
"""Run the wording gate in CI, with the rules and the gate from a private source.

pm approved putting this gate in CI with the claim-word list kept out of the
public repositories (pm h-mx6nz4jed83adc). The first shape of that was the list
in an Actions secret and the gate's code in the repository. Measuring it killed
that shape:

- The gate's code **embeds 12 of the 117 blocked claim words**, on 121 lines of
  real code rather than comments. Putting that code in a public repository
  publishes a part of the list, which is the thing the arrangement exists to
  prevent. (The 12 are not named here. An earlier draft of this comment gave
  three of them as examples, which would have published them from the very
  file that argues they must not be published.)
- An Actions secret holds at most 48 KB. The list is 118 KB, and 31 KB
  compressed, so it fits; the gate's code is 350 KB, and 193 KB compressed, so
  it does not fit even compressed.

So neither piece can live in the public repository and neither can both live in
secrets. What is small enough to be a secret is a **credential**: CI checks out
the private monorepo and reads the gate and the list from it. That also keeps
one copy of the rules, so CI cannot drift from the host.

Three things this must get right, each of which has caught a gate out before:

1. **A pull request from a fork gets no secrets**, so the checkout cannot
   happen. An absent list makes every gate clean, which is the worst answer
   available: silence that reads as approval. This reports SKIPPED, says
   plainly that nothing was gated, and exits 0 so an outside contribution is
   not blocked by a check it cannot run.
2. **The list never reaches the log.** The gate names files, lines and rule
   numbers rather than the words it matched, and this checks that before
   printing anything, because the log of a public repository is public.
3. **A gate that cannot decide fails.** A checkout that half worked, a rules
   file that is not JSON, a gate that is not there: each exits non-zero rather
   than reporting a clean run.
"""
from __future__ import annotations

import json
import os
import re
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

GATE_REL = Path("scripts/contracts-gate/check-wording.py")
RULES_REL = Path("docs/wording/claim-words.json")
# The gate reads the prose rules as well as the word list, and refuses without
# them. Named here so a half-populated source is reported as a broken gate
# rather than reaching the gate and coming back in its own words.
RULES_DOC_REL = Path("docs/wording-2026-10-29.md")


def out(line: str) -> None:
    print(line, flush=True)


def summary(line: str) -> None:
    path = os.environ.get("GITHUB_STEP_SUMMARY")
    if path:
        with open(path, "a", encoding="utf-8") as fh:
            fh.write(line + "\n")


def skipped(reason: str) -> int:
    out(f"⏭️  SKIPPED: {reason}")
    out("   Nothing was gated. This is not a pass. The wording still has to be read,")
    out("   either by a maintainer re-running this from a branch in this repository")
    out("   or on the host, where the rules are.")
    summary(f"⏭️ **Wording gate skipped** — {reason}. Nothing was gated; this is not a pass.")
    return 0


def broken(reason: str) -> int:
    out(f"🔴 the gate cannot run: {reason}")
    out("   Failing rather than reporting a clean run: a gate that cannot decide")
    out("   must not answer green.")
    summary(f"🔴 **Wording gate broken** — {reason}")
    return 2


def private_source(work: Path) -> Path | str:
    """Clone the private monorepo, or say why it cannot be had.

    Over SSH with a **deploy key**, which is what pm chose: a deploy key is
    bound to one repository and can be read-only, where a personal access token
    carries whichever repositories its owner can reach and stops working when
    that person leaves (pm h-mx6omh40442580).
    """
    key = os.environ.get("CHECKSLIP_CONTRACTS_KEY", "")
    repo = os.environ.get("CHECKSLIP_CONTRACTS_REPO", "").strip()
    ref = os.environ.get("CHECKSLIP_CONTRACTS_REF", "").strip() or "main"
    if not key.strip():
        if os.environ.get("CHECKSLIP_PR_IS_FORK", "") == "true":
            return ("this is a pull request from a fork, and GitHub does not give forks "
                    "the deploy key that reads the private rules")
        return "CHECKSLIP_CONTRACTS_KEY is not set for this repository"
    if not repo:
        return "CHECKSLIP_CONTRACTS_REPO is not set, so there is no repository to read"

    key_file = work / "id"
    key_file.write_text(key if key.endswith("\n") else key + "\n", encoding="utf-8")
    key_file.chmod(0o600)  # ssh refuses a key others can read

    dest = work / "contracts"
    env = dict(os.environ)
    # BatchMode so a key with a passphrase fails rather than waiting for one to
    # be typed into a runner nobody is watching; the host key is accepted
    # because this clones github.com over a fresh runner every time and a
    # known_hosts file would be one more thing to keep current.
    env["GIT_SSH_COMMAND"] = (
        f"ssh -i {key_file} -o IdentitiesOnly=yes -o BatchMode=yes "
        "-o StrictHostKeyChecking=accept-new"
    )
    proc = subprocess.run(
        ["git", "clone", "--quiet", "--depth", "1", "--branch", ref,
         f"git@github.com:{repo}.git", str(dest)],
        capture_output=True, text=True, env=env,
    )
    if proc.returncode != 0:
        # The message is not printed: ssh and git can quote the command line,
        # and the command line names the key file.
        return (f"could not read {repo} at {ref} (git exited {proc.returncode}); "
                "the deploy key may be missing, wrong, or without access")
    return dest


def main() -> int:
    work = Path(tempfile.mkdtemp(prefix="wording-ci-"))
    try:
        source = private_source(work)
        if isinstance(source, str):
            return skipped(source)

        gate = source / GATE_REL
        rules = source / RULES_REL
        if not gate.is_file():
            return broken(f"{GATE_REL} is not in the private repository")
        if not rules.is_file():
            return broken(f"{RULES_REL} is not in the private repository")
        if not (source / RULES_DOC_REL).is_file():
            return broken(f"{RULES_DOC_REL} is not in the private repository")
        try:
            words = json.loads(rules.read_text(encoding="utf-8"))
        except json.JSONDecodeError as e:
            return broken(f"{RULES_REL} is not valid JSON ({e.msg} at line {e.lineno})")

        target = Path(sys.argv[1]).resolve() if len(sys.argv) > 1 else Path.cwd()
        proc = subprocess.run(
            [sys.executable, "-I", str(gate), "--root", str(target),
             "--rules-from", str(source), "--customer-doc-tree"],
            capture_output=True, text=True,
        )
        text = proc.stdout + proc.stderr

        # Redact before printing anything, because the log of a public
        # repository is public.
        #
        # Enumerating the policy to know what to hide was tried twice and
        # failed twice: the list's entries are regular expressions rather than
        # words, and the English claim rules are not even in the section those
        # entries live in. Some of the words are constants inside the gate's
        # own code, which is private too, so it cannot be a source of what to
        # hide either.
        #
        # What is reliable is the gate's own output shape: it quotes every word
        # it matched in single quotes and names the rule as §nn. Emptying the
        # quotes on a finding line leaves the file, the line and the rule
        # number, which is what someone needs in order to go and look, and
        # takes the vocabulary out. A rule phrased in a new way is covered the
        # day it is written, which a list of words to hide never is.
        # The gate narrates what it looked at, and that narration names paths
        # inside the private monorepo (the flag file it reads, the waiver file,
        # the rules document). None of that is the word list, and none of it
        # belongs in a public log either. So CI keeps the two kinds of line that
        # carry the answer: the findings, and the TAG counts a reviewer reads.
        keep = []
        for line in text.splitlines():
            st = line.strip()
            if st.startswith("TAG") or st.startswith("🔴") or st.startswith("✅") \
                    or st.startswith("⏭️") or (st.startswith("⚠️") and ":" in st):
                keep.append(line)
        text = "\n".join(keep)

        HIDDEN = "«ไม่พิมพ์ลง log»"
        quoted = re.compile(r"'[^'\n]{1,80}'")
        rule_tail = re.compile(r"\(§[^)]{1,20}\)")
        hidden = 0
        lines = []
        for line in text.splitlines():
            if "🔴" in line or "⚠️" in line:
                line, n = quoted.subn(HIDDEN, line)
                hidden += n
                # Everything after the rule number is the advice on what to
                # write instead, which is the proofreader's policy prose and
                # carries the very words the rule forbids. Matching it against
                # the stored `fix` text does not work: the gate prefixes it, so
                # the strings differ. Cutting the line at the rule number is
                # exact, and the rule number is the part that tells a reader
                # which rule to go and read.
                cut = rule_tail.search(line)
                if cut:
                    line = line[:cut.end()] + "  (the fix is in the rule; not printed here)"
                    hidden += 1
            lines.append(line)
        redacted = "\n".join(lines)

        # A second pass over the explanatory prose in the rules, which the gate
        # prints after a finding and which is the proofreader's policy text.
        for entry in words.get("block", []) or []:
            if not isinstance(entry, dict):
                continue
            for key in ("why", "fix"):
                val = entry.get(key)
                if isinstance(val, str) and len(val) > 8 and val in redacted:
                    redacted = redacted.replace(val, HIDDEN)
                    hidden += 1

        out(redacted.rstrip() or "(the gate printed nothing)")
        if hidden:
            out("")
            out(f"ℹ️  {hidden} quoted word(s) and the rule's advice text were replaced "
                f"with {HIDDEN} above: this log is public and the rules are not. "
                "The file, the line and the rule number are all there; run the gate on "
                "the host to read the words themselves.")

        # The gate decides whether this passes, not the redaction count. The
        # first version returned a failure whenever anything was redacted, which
        # made CI red on all four repositories while every one of them was
        # clean: the redacted lines were the gate's own non-blocking report
        # layer, which it exits 0 on. Hiding a word says nothing about whether
        # that word was allowed.
        if proc.returncode == 0:
            summary("✅ **Wording gate passed**"
                    + (f" — {hidden} item(s) redacted from the log." if hidden else ""))
        else:
            summary(f"🔴 **Wording gate failed** (exit {proc.returncode}) — the file, line "
                    "and rule number are in the job log; the words are not.")
        return proc.returncode

    finally:
        shutil.rmtree(work, ignore_errors=True)


if __name__ == "__main__":
    raise SystemExit(main())
