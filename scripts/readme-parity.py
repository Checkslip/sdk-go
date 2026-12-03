#!/usr/bin/env python3
"""What does README.md say that README.th.md does not?

A word gate cannot answer this, because absent text has no words to match. This
compares structure, which survives translation: headings, fenced code blocks,
table rows, link targets and list items.

It exists because two real defects got past everything else. checkslip/
proofreader h-mx6q2uh51fd8a3 found the English carrying "as far as it shows
them" with no Thai equivalent anywhere, so a Thai reader never got the warning.
Then h-mx6t3oj7464674 found rust's Thai README pointing at the English one
instead of having the table of calls, which left three facts with no Thai home
at all, one of them that slips().exports() is not accepted yet.

Run --control in CI as well as the comparison. A gate that reports no difference
is only worth reading if it has just shown that it can see one, and this one was
blind twice: it collected only markdown [text](url) links, so a bare <url> was
invisible in both files, and it compared URLs literally, so the correct state
(English links /en/docs, Thai links /docs) read as a defect every run.
"""
import argparse
import pathlib
import re
import subprocess
import sys
import tempfile

EN = "README.md"
TH = "README.th.md"
# Each file points at its counterpart, so neither links to itself.
SWITCH = {"README.th.md", "./README.th.md", "README.md", "./README.md"}


def neutral(url):
    """Drop the language prefix: the site serves Thai at the bare path."""
    return url.replace("https://checkslip.com/en/", "https://checkslip.com/")


def structure(text):
    head, blocks, rows, links, items = [], [], [], [], []
    in_fence, lang, body = False, None, []
    for line in text.splitlines():
        fence = re.match(r"^```(\w*)", line)
        if fence:
            if in_fence:
                blocks.append((lang, len(body)))
                body, in_fence = [], False
            else:
                in_fence, lang = True, fence.group(1) or "?"
            continue
        if in_fence:
            body.append(line)
            continue
        heading = re.match(r"^(#{1,6})\s+(.*)", line)
        if heading:
            head.append((len(heading.group(1)), heading.group(2).strip()))
        if line.strip().startswith("|") and line.count("|") >= 3:
            cells = [c.strip() for c in line.strip().strip("|").split("|")]
            if not all(set(c) <= set("-: ") for c in cells):
                rows.append(cells[0])
        if re.match(r"^\s*[-*]\s+", line):
            items.append(line.strip()[:1])
        links += re.findall(r"\]\(([^)]+)\)", line)
        links += re.findall(r"<(https?://[^>]+)>", line)
        bare = re.sub(r"\]\([^)]+\)", "", re.sub(r"<https?://[^>]+>", "", line))
        links += re.findall(r"(?<![(<])\bhttps?://[^\s)>\]]+", bare)
    return {"headings": head, "code blocks": blocks, "table first cells": rows,
            "links": links, "list items": items}


def compare(root, quiet=False):
    """0 = level, 1 = a difference, 2 = cannot tell."""
    en, th = root / EN, root / TH
    if not (en.is_file() and th.is_file()):
        if not quiet:
            print(f"  ❓ {root}: one of the two READMEs is missing — cannot compare")
        return 2
    a, b = structure(en.read_text()), structure(th.read_text())
    worst = 0
    for key, x in a.items():
        y = b[key]
        if key == "links":
            ny = {neutral(l) for l in y}
            only = [l for l in set(x) if neutral(l) not in ny and l not in SWITCH]
            if only:
                worst = 1
                if not quiet:
                    print(f"  🔴 {key}: {len(only)} in {EN}, not in {TH}")
                    for l in sorted(only):
                        print(f"       {l}")
            elif not quiet:
                print(f"  ✅ {key}: {len(x)} in {EN}, each with a counterpart")
            continue
        if len(x) != len(y):
            worst = 1
            if not quiet:
                print(f"  🔴 {key}: {EN} {len(x)} · {TH} {len(y)}")
                if key == "code blocks":
                    print(f"       {EN}: {x}")
                    print(f"       {TH}: {y}")
                if key == "headings":
                    print(f"       {EN} depths: {[h[0] for h in x]}")
                    print(f"       {TH} depths: {[h[0] for h in y]}")
        elif not quiet:
            print(f"  ✅ {key}: {len(x)} both")
    return worst


def controls(root):
    """Plant one real gap of each kind and require the gate to see it."""
    th_text = (root / TH).read_text()
    plants = []

    heading = re.search(r"^#{2,6}\s+.*$", th_text, re.M)
    if heading:
        plants.append(("a heading", th_text.replace(heading.group(0) + "\n", "", 1)))

    row = re.search(r"^\|(?![-: |]+\|).*\|\s*$", th_text, re.M)
    if row:
        plants.append(("a table row", th_text.replace(row.group(0) + "\n", "", 1)))

    fence = re.search(r"^```\w*\n.*?^```\n", th_text, re.M | re.S)
    if fence:
        plants.append(("a code block", th_text.replace(fence.group(0), "", 1)))

    en_links = {neutral(l) for l in structure((root / EN).read_text())["links"]}
    shared = [l for l in structure(th_text)["links"]
              if neutral(l) in en_links and l not in SWITCH]
    if shared:
        target = max(shared, key=len)
        plants.append((f"every mention of {target}", th_text.replace(target, "")))

    item = re.search(r"^\s*[-*]\s+.*$", th_text, re.M)
    if item:
        plants.append(("a list item", th_text.replace(item.group(0) + "\n", "", 1)))

    if not plants:
        print("  ❓ control: nothing to plant in this README — cannot prove the gate sees")
        return 2

    failed = []
    with tempfile.TemporaryDirectory() as tmp:
        work = pathlib.Path(tmp)
        (work / EN).write_text((root / EN).read_text())
        (work / TH).write_text(th_text)
        if compare(work, quiet=True) != 0:
            print("  ❓ control: the two READMEs differ before anything is planted, "
                  "so a control cannot tell a planted gap from the standing one")
            return 2
        for label, planted in plants:
            (work / TH).write_text(planted)
            if compare(work, quiet=True) == 0:
                failed.append(label)
                print(f"  🔴 control: deleted {label} from {TH} and the gate stayed silent")
            else:
                print(f"  ✅ control: deleted {label} from {TH} and the gate spoke")
        (work / TH).write_text(th_text)
        if compare(work, quiet=True) != 0:
            failed.append("restoring")
            print("  🔴 control: the gate still speaks after the plant was undone")
        else:
            print("  ✅ control: silent again once the plant was undone")
    return 1 if failed else 0


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--control", action="store_true",
                    help="prove the gate can see each kind of gap, then compare")
    args = ap.parse_args()
    root = pathlib.Path(__file__).resolve().parent.parent

    rc = 0
    if args.control:
        print(f"controls, against a copy of {root.name}'s READMEs:")
        rc = max(rc, controls(root))
        print()
    print(f"{EN} against {TH}:")
    rc = max(rc, compare(root))
    if rc == 0:
        print(f"\n✅ the two READMEs carry the same structure, and the gate has "
              f"shown it can see a gap" if args.control else
              f"\n✅ the two READMEs carry the same structure")
    return rc


if __name__ == "__main__":
    sys.exit(main())
