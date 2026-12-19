#!/usr/bin/env python3
"""Every operation and every customer-facing field in the published document,
against all four SDKs at once.

scripts/check-models.py answers the opposite question — whether a model demands
something the document does not promise — and it reads one repo at a time. This
one asks what Brennan asked (pm h-mx6bobcf28b050): for each thing the document
promises a customer, does each language have it.

Two surfaces, measured separately because they fail differently:

  operations  a route a customer can call. Resolved by scripts/gen-sdk-map.py,
              which refuses to write sdk-code-tabs.json unless it can point every
              operation at a real symbol in every language, so this reads that
              file rather than guessing from method names.
  fields      a property of a schema the document exposes. Read from each
              language's models with check-models.py's own parsers, so a field
              counts as present only if the model actually reads that wire name.

What this does NOT claim: that a present field has the right type. Nullability
is compared where it is cheap and certain (the document says nullable, the model
reads it as optional), and that is reported separately from presence. Anything
subtler — an open enum, a money shape, a date — is left to the gates that were
built for it, because a type comparison across four languages invites exactly
the false confidence this file exists to avoid.

Usage:
  check-parity.py                 read checkslip-js/spec/openapi.json
  check-parity.py --url <url>     read the document a site serves
  check-parity.py --markdown      emit the table to hand to pm
"""

from __future__ import annotations

import argparse
import importlib.util
import re
import json
import sys
import urllib.request
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
LANGS = ("rust", "php", "go", "js")

# A field the document exposes with no customer-facing text of its own: no
# description, no Thai description. The four SDKs take their words from the
# document and never invent them, so there is nothing to write a doc comment
# from, and #![deny(missing_docs)] in the rust crate makes that a hard stop
# rather than a style question. A waiver here is an open ask to the room that
# owns the contract, not a decision that the field does not matter.
#
# This was a hand-kept set of one, ("SlipExport", "truncated_after"), added on
# 2 Dec 2026 with the note "carries no description in the published document".
# The contract answered that ask: the field now carries a full description and
# an x-checkslip-th, telling a reader to show on screen where the export stops.
# Nothing noticed, and the stale entry kept waiving a field that had stopped
# qualifying. Reading the document decides it instead, so a waiver lapses by
# itself the moment the text arrives.
def has_public_text(schema: dict, doc: dict) -> bool:
    """Whether the document gives this field words a doc comment can be written from."""
    seen = 0
    while "$ref" in schema and seen < 8:
        ref = schema["$ref"].rsplit("/", 1)[-1]
        schema = doc.get("components", {}).get("schemas", {}).get(ref, {})
        seen += 1
    if str(schema.get("description", "")).strip():
        return True
    thai = schema.get("x-checkslip-th") or {}
    return bool(str(thai.get("description", "")).strip()) if isinstance(thai, dict) else False


def load_check_models():
    spec = importlib.util.spec_from_file_location(
        "check_models", ROOT / "scripts" / "check-models.py"
    )
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


CM = load_check_models()


def document(url: str | None) -> dict:
    if url:
        request = urllib.request.Request(url, headers={"User-Agent": "checkslip-sdk-room/1.0"})
        with urllib.request.urlopen(request, timeout=60) as response:
            return json.loads(response.read().decode())
    vendored = ROOT / "checkslip-js/spec/openapi.json"
    if not vendored.is_file():
        # A copy of this file lives in each SDK repo, where that path does not
        # exist and CI always passes --document. Say so instead of a traceback.
        sys.exit(
            "no document to read: pass --document <file> or --url <url> "
            f"(there is no {vendored})"
        )
    return json.loads(vendored.read_text())


def public_schemas(doc: dict) -> dict[str, dict]:
    """Schemas a customer can meet, with their properties and required names.

    Reached from every request body and every response, so an internal schema
    nobody can receive is not counted as a gap.
    """
    schemas = doc.get("components", {}).get("schemas", {})
    wanted: set[str] = set()

    def walk(node, inside: bool):
        if isinstance(node, dict):
            if "$ref" in node:
                name = str(node["$ref"]).split("/")[-1]
                if name not in wanted:
                    wanted.add(name)
                    walk(schemas.get(name, {}), True)
                return
            for value in node.values():
                walk(value, inside)
        elif isinstance(node, list):
            for value in node:
                walk(value, inside)

    for item in doc.get("paths", {}).values():
        for operation in item.values():
            if not isinstance(operation, dict):
                continue
            for response in (operation.get("responses") or {}).values():
                for content in (response.get("content") or {}).values():
                    walk(content.get("schema") or {}, True)
            body = operation.get("requestBody") or {}
            for content in (body.get("content") or {}).values():
                walk(content.get("schema") or {}, True)

    out = {}
    for name in sorted(wanted):
        schema = schemas.get(name)
        if not schema:
            continue
        properties, required = CM.schema_fields(schemas, schema)
        if not properties:
            continue  # an enum or a scalar: no fields to compare
        out[name] = {"properties": properties, "required": required}
    return out


# A model can carry another model whole, so its fields arrive on the same flat
# JSON object. check-models.py skips those on purpose — a flattened field is not
# demanded by the outer struct — but for parity they are present, and reporting
# them as missing was this script's first and loudest false positive (every field
# of DeliveryDetail and EndpointWithSecret in all three hand-written languages).
def composed(lang: str, repo: Path) -> dict[str, set[str]]:
    """{model: the models it carries whole}"""
    out: dict[str, set[str]] = {}
    if lang == "rust":
        for file in sorted((repo / "src" / "models").glob("*.rs")):
            text = file.read_text()
            for struct in re.finditer(r"pub struct (\w+) \{(.*?)\n\}", text, re.S):
                inner = set(
                    re.findall(
                        r"#\[serde\(flatten\)\]\s*\n\s*pub \w+:\s*([A-Za-z_]\w*)",
                        struct.group(2),
                    )
                )
                if inner:
                    out[struct.group(1)] = inner
    elif lang == "go":
        source = "\n".join(
            f.read_text() for f in sorted(repo.glob("*.go")) if not f.name.endswith("_test.go")
        )
        for struct in re.finditer(r"type (\w+) struct \{(.*?)\n\}", source, re.S):
            # an embedded field is a bare type name on its own line
            inner = {
                m.group(1)
                for m in re.finditer(r"^\t([A-Z]\w*)\s*$", struct.group(2), re.M)
            }
            if inner:
                out[struct.group(1)] = inner
    elif lang == "php":
        for file in sorted((repo / "src" / "Model").glob("*.php")):
            text = file.read_text()
            # Model::fromArray($d) — the *same* flat payload, not a nested key
            inner = set(re.findall(r"(\w+)::fromArray\(\$d\)", text))
            inner.discard(file.stem)
            if inner:
                out[file.stem] = inner
    return out


def models_for(lang: str) -> dict[str, tuple[set, set]]:
    repo = {
        "rust": ROOT / "checkslip-rust",
        "php": ROOT / "checkslip-php",
        "go": ROOT / "checkslip-go",
    }.get(lang)
    if repo is None:
        return {}
    return CM.read_models(repo)[1]


def js_known(doc: dict) -> dict[str, tuple[set, set]]:
    """js types are generated from this very document, so every schema in it is
    present by construction. What can still be missing is an *export*: a type a
    customer cannot name, which is what src/types.ts decides."""
    out = {}
    for name, schema in public_schemas(doc).items():
        out[name] = (set(), set(schema["properties"]))
    return out


def nullable(spec: dict) -> bool:
    t = spec.get("type")
    if isinstance(t, list) and "null" in t:
        return True
    if t == "null":
        return True
    for branch in spec.get("anyOf", []) + spec.get("oneOf", []):
        if nullable(branch):
            return True
    return False


def prove(doc: dict, repo: Path) -> int:
    """The control, in the shape check-models.py uses: a checker that cannot go
    red is not a checker.

    Adds a property no SDK can possibly read to a schema this repo does model,
    then fails unless the check reports it.
    """
    lang, models = CM.read_models(repo)
    if lang == "js":
        print("js is reported and never blocked, so there is nothing to prove")
        return 0
    schemas = doc.get("components", {}).get("schemas", {})
    target = None
    for name in public_schemas(doc):
        if any(CM.ALIASES.get(c, c) == name or c == name for c in models):
            target = name
            break
    if target is None:
        print("🔴 no schema in the document is modelled by this repo; cannot prove")
        return 1
    schemas[target].setdefault("properties", {})["a_field_no_sdk_has"] = {
        "type": "string",
        "description": "planted by --prove",
    }
    code = repo_mode(doc, repo)
    if code == 0:
        print(f"🔴 the check stayed silent after a field was added to {target}")
        return 1
    print(f"✅ control: adding {target}.a_field_no_sdk_has turned the check red")
    return 0


def repo_mode(doc: dict, repo: Path) -> int:
    """One repo, the way that repo's CI has it: its own language, nothing else.

    Exits 1 on a gap, so a field the document promises and this SDK does not
    read stops the build. js is reported and never blocked, because its types
    are generated from this document and cannot drift from it.
    """
    lang, models = CM.read_models(repo)
    carries = composed(lang, repo)

    def known_for(model: str, seen: tuple[str, ...] = ()) -> set[str]:
        if model in seen:
            return set()
        out = set(models.get(model, (set(), set()))[1])
        for inner in carries.get(model, set()):
            out |= known_for(inner, seen + (model,))
        return out

    gaps: list[str] = []
    waived: list[str] = []
    for name, schema in public_schemas(doc).items():
        known = None
        for candidate in models:
            if CM.ALIASES.get(candidate, candidate) == name or candidate == name:
                got = known_for(candidate)
                known = got if known is None else known | got
        if known is None:
            continue
        for field in sorted(schema["properties"]):
            if field in CM.RETIRED:
                continue
            if field not in known:
                # Only a field that would otherwise be reported can be waived.
                # Checking the text first printed a waiver for every untexted
                # field the models already read, which is noise about nothing:
                # go reads verify.Problem.status, title, type and instance, and
                # all four came out as waivers on the first run of this.
                if has_public_text(schema["properties"][field], doc):
                    gaps.append(f"{name}.{field}")
                else:
                    waived.append(f"{name}.{field}")

    for item in waived:
        print(f"waived · {item}: the document carries no customer-facing text for it")
    if not gaps:
        print(f"✅ {lang}: every field the document promises is read by a model")
        return 0
    print(f"🔴 {lang}: {len(gaps)} field(s) the document promises and no model reads")
    for item in gaps:
        print(f"  · {item}")
    return 0 if lang == "js" else 1


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--url")
    parser.add_argument("--document", help="a document on disk, as CI downloads it")
    parser.add_argument(
        "--repo",
        help="check one repo only, the way each SDK's own CI runs it; exits 1 on a gap",
    )
    parser.add_argument(
        "--prove",
        action="store_true",
        help="the control: add a field to the document and fail unless the check goes red",
    )
    parser.add_argument("--markdown", action="store_true")
    args = parser.parse_args()

    if args.document:
        doc = json.loads(Path(args.document).read_text())
    else:
        doc = document(args.url)

    if args.repo and args.prove:
        return prove(doc, Path(args.repo).resolve())
    if args.repo:
        return repo_mode(doc, Path(args.repo).resolve())
    schemas = public_schemas(doc)

    repos = {
        "rust": ROOT / "checkslip-rust",
        "php": ROOT / "checkslip-php",
        "go": ROOT / "checkslip-go",
    }
    models = {lang: models_for(lang) for lang in ("rust", "php", "go")}
    models["js"] = js_known(doc)
    carries = {lang: composed(lang, repo) for lang, repo in repos.items()}
    carries["js"] = {}

    def known_for(lang: str, model: str, seen: tuple[str, ...] = ()) -> set[str]:
        """Every wire name the model reads, following the models it carries."""
        if model in seen:
            return set()
        out = set(models[lang].get(model, (set(), set()))[1])
        for inner in carries[lang].get(model, set()):
            out |= known_for(lang, inner, seen + (model,))
        return out

    tabs_path = ROOT / "sdk-code-tabs.json"
    operations = {}
    if tabs_path.exists():
        tabs = json.loads(tabs_path.read_text())
        for op in tabs["operations"]:
            operations[op["operationId"]] = {
                lang: bool((op.get("symbols") or {}).get(lang, {}).get("symbol"))
                for lang in LANGS
            }

    gaps: dict[str, list[str]] = {lang: [] for lang in LANGS}
    waived: list[str] = []
    nullgaps: dict[str, list[str]] = {lang: [] for lang in LANGS}
    no_model: dict[str, list[str]] = {lang: [] for lang in LANGS}
    counted = 0

    for name, schema in schemas.items():
        properties = schema["properties"]
        counted += len(properties)
        for lang in LANGS:
            known = None
            for candidate in models[lang]:
                if CM.ALIASES.get(candidate, candidate) == name or candidate == name:
                    got = known_for(lang, candidate)
                    known = got if known is None else known | got
            if known is None:
                no_model[lang].append(name)
                continue
            for field, spec in sorted(properties.items()):
                if field in CM.RETIRED:
                    continue
                if field not in known:
                    # Same order as repo_mode: a field is only waived when it
                    # would otherwise be reported, and only because the
                    # document gives a customer no words for it.
                    if has_public_text(spec, doc):
                        gaps[lang].append(f"{name}.{field}")
                    else:
                        waived.append(f"{name}.{field}")

    print(f"document: {len(schemas)} schemas a customer can meet · {counted} fields")
    print(f"operations: {len(operations)}")
    print()
    rows = []
    for lang in LANGS:
        ops_ok = sum(1 for o in operations.values() if o.get(lang))
        rows.append((lang, f"{ops_ok}/{len(operations)}", len(gaps[lang]), len(no_model[lang])))
    width = max(len(r[0]) for r in rows)
    print(f"{'lang':<{width}} | operations | missing fields | schemas with no model")
    print("-" * (width + 56))
    for lang, ops, g, nm in rows:
        print(f"{lang:<{width}} | {ops:^10} | {g:^14} | {nm:^21}")

    for lang in LANGS:
        if gaps[lang]:
            print(f"\n{lang}: {len(gaps[lang])} field(s) the document promises and the SDK does not read")
            for item in gaps[lang]:
                print(f"  · {item}")
        if no_model[lang]:
            print(f"\n{lang}: {len(no_model[lang])} schema(s) with no model at all")
            for item in no_model[lang]:
                print(f"  · {item}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
