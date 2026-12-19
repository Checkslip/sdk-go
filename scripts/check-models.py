#!/usr/bin/env python3
"""Compare what an SDK's models demand against what the API document promises.

Two customer-facing bugs on 20 Nov 2026 had the same shape: a hand-written model
required a field the published API reference does not promise, so a call that
worked in three clients failed in one.

- `Balance.threshold_basis` left the customer API on 9 Nov. Rust declared it as a
  plain value and PHP read it with a helper that throws on a missing key, so
  reading a credit balance failed for eleven days in both.
- `ExportManifest.hash_algorithm` and `canonicalization` were never in any
  contract, so every READY evidence export failed to decode in Rust.

Neither was caught by a test, because the fixtures were written by hand from the
shape we believed the API sends: the tests confirmed our belief rather than the
API (checkslip/proofreader h-mwp3s28b226).

What this reads, per language:

  go      a struct field is demanded never — a missing JSON key is the zero
          value — so Go is reported on, not blocked: a field the document does
          not have shows up as an empty value instead of an error.
  php     a key read through a non-OrNull Arr helper is demanded.
  rust    a field that is neither Option<_> nor #[serde(default)] is demanded.
  js      generated from the document, so nothing can drift; skipped.

Exit code 1 when a model demands something the document does not promise.
`--prove` is the control: it removes a field the document requires, runs the
check against that altered document, and fails if the check stayed silent. A
checker that cannot go red is not a checker.

Usage:
  check-models.py --repo <path>                      read spec/openapi.json, or --document
  check-models.py --repo <path> --url <openapi url>  read the document the site serves
  check-models.py --repo <path> --prove              run the control instead
"""

from __future__ import annotations

import argparse
import json
import re
import sys
import time
import os
import urllib.request
from datetime import datetime
from hashlib import sha256
from pathlib import Path

DEFAULT_URL = "https://checkslip.com/openapi.json"

# A model whose name is not the schema's name. Kept small on purpose: a new
# entry here is a decision that two names mean the same thing.
ALIASES = {
    "ApiRequest": "ApiRequestRecord",
    "AuditEvent": "AuditEventRecord",
    "SlipCheckRecordBase": "SlipCheckRecord",
    # The SDKs put the verb first where the document puts the noun first. These
    # four are real schemas that were being skipped in silence for the name
    # alone, so nothing about them was ever compared (found 19 Dec 2026).
    "CreateEndpoint": "EndpointCreate",
    "UpdateEndpoint": "EndpointUpdate",
    "SlipExportRequest": "ExportRequest",
    "CreateEvidenceExport": "CreateExportRequest",
    # go spells initialisms in full caps, and keeps one unexported struct for
    # the problem body. problemBody goes to verify.Problem rather than Problem
    # because it carries `reason`, which only that one promises; the three
    # Problem schemas require the same five fields, so parsing is unaffected.
    "APIRequestRecord": "ApiRequestRecord",
    "problemBody": "verify.Problem",
    # go parses a webhook message into one struct. ID is json:"-", so the three
    # fields it reads are exactly MessageEnvelope's required type, timestamp
    # and data.
    "WebhookEvent": "MessageEnvelope",
    # go names a request struct after the call it serves, not after the body
    # the document names. Each was verified by field set, not by name.
    "CreateEndpointParams": "EndpointCreate",
    "UpdateEndpointParams": "EndpointUpdate",
    "CreateEvidenceExportParams": "CreateExportRequest",
    "SlipExportParams": "ExportRequest",
    "LookupParams": "CheckSlipRequest",
    "RecoverParams": "RecoverRequest",
}

# Models the SDK BUILDS and sends, rather than parses. "Demanded but not
# promised" is a statement about parsing: a field the model requires and the
# answer omits makes a real answer fail to decode. For a request body the arrow
# points the other way — the SDK choosing to require a field the document calls
# optional is its own stricter rule, not a decode failure — so these are
# reported, never blocked. Added 19 Dec 2026 after aliasing them made them
# comparable for the first time and rust's CreateEvidenceExport.streams turned
# the gate red for a reason that was not a bug.
REQUEST_BODIES = {
    "CreateEndpoint",
    "UpdateEndpoint",
    "SlipExportRequest",
    "CreateEvidenceExport",
    "EndpointCreate",
    "EndpointUpdate",
    "ExportRequest",
    "CreateExportRequest",
    # go's ...Params structs for the same four bodies, plus the two lookup and
    # recover bodies. All are built and sent, so they are reported, not blocked.
    "CreateEndpointParams",
    "UpdateEndpointParams",
    "CreateEvidenceExportParams",
    "SlipExportParams",
    "LookupParams",
    "RecoverParams",
    "CheckSlipRequest",
    "RecoverRequest",
}

# Query strings, not document schemas: the SDK builds these and sends them as an
# operation's `parameters`, so there is no shape in components.schemas to
# compare and nothing is parsed into them. Named here so they are counted and
# printed as "not compared" with a reason, never passed over in silence.
QUERY_PARAMETERS = {
    "ApiRequestsParams",
    "AuditEventsParams",
    "CountSlipsParams",
    "LedgerParams",
    "ListDeliveriesParams",
    "ListSlipsParams",
    "OrdersParams",
    "UsageParams",
}

# Fields that left the customer API and are kept in a model on purpose. They
# are read as "always absent", so they are neither demanded nor missing.
RETIRED = {"threshold_basis"}

# (model, field) a model carries although the document has no such field, with
# the reason it is allowed. Anything else is reported, and a field on the
# withdrawn list is blocked: the four SDKs agreed never to show those.
KEPT_ON_PURPOSE = {
    # kept so code that read it still compiles; always absent now
    ("Balance", "threshold_basis"),
    # go uses one struct for the full slip and the summary, so the summary's
    # four fields live on it as well. IsSummary() is how a caller tells the two
    # apart. Only the two bank fields were listed here at first, which left kind
    # and sender_wallet reported every run for a shape that is deliberate.
    ("Slip", "sender_bank"),
    ("Slip", "receiver_bank"),
    ("Slip", "kind"),
    ("Slip", "sender_wallet"),
}


def load_document(path: str | None, url: str | None) -> dict:
    if path:
        return json.loads(Path(path).read_text())
    # The site answers 403 to urllib's default User-Agent, which turned this
    # whole job into a green light that measured nothing the first time it ran
    # in CI. A plain tool name is enough to be served.
    request = urllib.request.Request(url or DEFAULT_URL, headers={"User-Agent": "checkslip-sdk-model-check"})
    # One reset connection should not fail a release, and this check going red
    # does block one: a flaky fetch took go 0.9.1 off the module proxy once.
    last: OSError | None = None
    for attempt in range(3):
        try:
            with urllib.request.urlopen(request, timeout=30) as answer:
                return json.loads(answer.read().decode())
        except OSError as error:
            last = error
            if attempt < 2:
                time.sleep(2 * (attempt + 1))
    raise last if last else OSError("the document could not be read")


def schema_fields(schemas: dict, node: object, seen: tuple[str, ...] = ()) -> tuple[dict, set]:
    """Every property and every required name of a schema, with $ref and allOf resolved."""
    properties: dict = {}
    required: set = set()
    if not isinstance(node, dict):
        return properties, required
    if "$ref" in node:
        name = str(node["$ref"]).split("/")[-1]
        if name in seen:
            return properties, required
        return schema_fields(schemas, schemas.get(name, {}), seen + (name,))
    for branch in node.get("allOf", []):
        inner_properties, inner_required = schema_fields(schemas, branch, seen)
        properties.update(inner_properties)
        required |= inner_required
    for branch in node.get("oneOf", []) + node.get("anyOf", []):
        # A union of shapes: every member's properties can arrive, but none of
        # them is promised, so nothing is added to required.
        inner_properties, _ = schema_fields(schemas, branch, seen)
        properties.update(inner_properties)
    properties.update(node.get("properties") or {})
    required |= set(node.get("required") or [])
    return properties, required


def php_models(repo: Path) -> dict[str, tuple[set, set]]:
    """{model: (demanded, known)} from src/Model/*.php."""
    out = {}
    # objects() and strings() read a missing key as an empty list, so they
    # demand nothing; obj(), str(), int(), bool() and date() throw.
    demanding = r"Arr::(?:str|int|bool|date|obj)\(\s*\$d,\s*'([a-z0-9_]+)'"
    reading = r"Arr::\w+\(\s*\$d,\s*'([a-z0-9_]+)'"
    for file in sorted((repo / "src" / "Model").glob("*.php")):
        text = file.read_text()
        demanded = set(re.findall(demanding, text))
        known = set(re.findall(reading, text))
        if known:
            out[file.stem] = (demanded, known)
    return out


def rust_models(repo: Path) -> dict[str, tuple[set, set]]:
    """{model: (demanded, known)} from src/models/*.rs."""
    out = {}
    for file in sorted((repo / "src" / "models").glob("*.rs")):
        text = file.read_text()
        for struct in re.finditer(r"pub struct (\w+) \{(.*?)\n\}", text, re.S):
            name, body = struct.group(1), struct.group(2)
            demanded, known = set(), set()
            for field in re.finditer(
                r"((?:[ \t]*#\[[^\]]*\]\n|[ \t]*///[^\n]*\n)*)[ \t]*pub (\w+):\s*([^,\n]+),",
                body,
            ):
                attributes, field_name, field_type = field.group(1), field.group(2), field.group(3)
                if "flatten" in attributes:
                    continue
                renamed = re.search(r'rename\s*=\s*"([^"]+)"', attributes)
                wire = renamed.group(1) if renamed else field_name
                known.add(wire)
                if "Option<" not in field_type and "default" not in attributes:
                    demanded.add(wire)
            if known:
                out[name] = (demanded, known)
    return out


def go_models(repo: Path) -> dict[str, tuple[set, set]]:
    """{model: (demanded, known)} from the struct tags. Go demands nothing."""
    out = {}
    source = "\n".join(
        file.read_text() for file in sorted(repo.glob("*.go")) if not file.name.endswith("_test.go")
    )
    for struct in re.finditer(r"type (\w+) struct \{(.*?)\n\}", source, re.S):
        name, body = struct.group(1), struct.group(2)
        known = set(re.findall(r'json:"([a-z0-9_]+)', body))
        # A field tagged json:"-" is not absent, it is written by hand. go uses
        # that for the tri-state params the document writes as nullable: a
        # description that can be set or cleared, an until that may be left
        # open. Reading the tags alone made UpdateEndpointParams.description
        # and RecoverParams.until look missing when both are implemented and
        # more carefully than elsewhere, which this gate then reported as
        # fields the document promises and no model reads (measured 19 Dec
        # 2026, two false positives out of three findings).
        #
        # What the marshaller writes is read rather than guessed from the Go
        # field name: the body of the type's own MarshalJSON is the only place
        # that says which key each hand-written field becomes.
        if re.search(r'json:"-"', body):
            marshal = re.search(
                r"func \([a-z_]+ \*?" + re.escape(name) + r"\) MarshalJSON\(\)(.*?)\n\}",
                source,
                re.S,
            )
            if marshal:
                known |= set(re.findall(r'"([a-z0-9_]+)"', marshal.group(1)))
        if known:
            out[name] = (set(), known)
    return out


def read_models(repo: Path) -> tuple[str, dict[str, tuple[set, set]]]:
    if (repo / "src" / "Model").is_dir():
        return "php", php_models(repo)
    if (repo / "src" / "models").is_dir():
        return "rust", rust_models(repo)
    if (repo / "go.mod").is_file():
        return "go", go_models(repo)
    return "js", {}


# ---------------------------------------------------------------------------
# Inline objects.
#
# The document writes some shapes in place rather than as a named schema, and
# check() used to skip any model whose name is not in components.schemas — in
# SILENCE, counted nowhere but in "models compared: N of M". `Order.discount` is
# written in place, so rust's and php's `Discount` had never once been compared.
# When contracts/billing 0.82.0 made `percent` absent for a discount code of a
# fixed amount, this file still printed "demanded but not promised: 0" against a
# document that no longer promised it (19 Dec 2026, pm h-mxue9nt86178b7). The
# tool's own --prove control stayed green too, because it drops a field from
# ApiRequestRecord, a *named* schema: the gate was not broken, it was blind.
#
# A skip nobody sees is the same as a pass, which is the one thing this gate
# exists to deny. So: resolve a model to a named schema, else to an inline
# object by its path, else say out loud that it was not compared.

# model -> the path the document writes it at, relative to components.schemas,
# for the few names the SDKs deliberately spell differently from the document.
INLINE_ALIASES = {
    "ExportPart": "SlipExport.properties.parts.items",
    "CountPoint": "SlipCounts.properties.series.items",
    "TestData": "TestMessage.allOf[1].properties.data",
    # go and php name the same inline objects differently. Each entry below was
    # chosen by comparing field sets against every object in the document, not
    # by matching names: AuditTarget is why that matters, because {id, type}
    # also matches ExportCreator exactly and the resolver is right to refuse to
    # guess between them.
    "AuditActor": "AuditEventRecord.properties.actor",
    "AuditTarget": "AuditEventRecord.properties.target",
    "ReceiptVAT": "Receipt.properties.vat",
    "FieldError": "Problem.properties.errors.items",
    "WebhookTestData": "TestMessage.allOf[1].properties.data",
    "CountSeries": "SlipCounts.properties.series.items",
    "SlipCountsPoint": "SlipCounts.properties.series.items",
    # The row a truncated export stopped after. The document writes it inline
    # on the field, so there is no schema name to match; go and rust call the
    # type ExportLastRow, php SlipExportLastRow.
    "ExportLastRow": "SlipExport.properties.truncated_after",
    "SlipExportLastRow": "SlipExport.properties.truncated_after",
}

# Models that are the SDK's own construct, with no shape in the document to
# compare against. Each one needs its reason here; anything neither resolvable
# nor listed is REPORTED, never skipped quietly.
NOT_IN_THE_DOCUMENT = {
    "Page": "the SDK's own pagination wrapper; the document writes SlipCheckPage, OrderPage and the rest, one per item type",
}

# The served https://checkslip.com/openapi.json leaves x-not-mounted operations
# out (pm h-mx6gkl0n175893), so the slip-exports surface is absent from it while
# all four SDKs still ship that surface with its "Not available yet" notice, as
# contracts/verify's plan requires. Measured against the served document these
# models are expected-absent, not drift. Against a document assembled from
# contracts/ with the trimming off they resolve normally and this list is unused.
TRIMMED_FROM_SERVED = {
    "SlipExport",
    "SlipExportRequest",
    "ExportRequest",
    "ExportColumn",
    "ExportPart",
}

_WORD = re.compile(r"[.\[\]]")
_SKIP_SEGMENTS = {
    "properties", "items", "content", "schema", "responses", "requestBody",
    "allOf", "anyOf", "oneOf", "paths", "components", "schemas", "application/json",
}


def _pascal(name: str) -> str:
    return "".join(part[:1].upper() + part[1:] for part in re.split(r"[_\-]", name) if part)


def inline_objects(schemas: dict) -> dict:
    """Every object the document writes in place, keyed by its path."""
    found: dict[str, dict] = {}

    def walk(node: object, path: str) -> None:
        if isinstance(node, dict):
            if "properties" in node and "$ref" not in node:
                found[path] = node
            for key, value in node.items():
                walk(value, f"{path}.{key}")
        elif isinstance(node, list):
            for index, value in enumerate(node):
                walk(value, f"{path}[{index}]")

    for name, schema in schemas.items():
        walk(schema, name)
    return found


def candidate_names(path: str) -> set[str]:
    """The model names an inline object at this path could reasonably carry."""
    segments = [s for s in _WORD.split(path) if s and not s.isdigit() and s not in _SKIP_SEGMENTS]
    if not segments:
        return set()
    leaf = segments[-1]
    singular = re.sub(r"s$", "", leaf) if leaf.endswith("s") else leaf
    names = {_pascal(leaf), _pascal(singular)}
    if len(segments) > 1:
        parent = _pascal(segments[-2])
        names |= {parent + _pascal(leaf), parent + _pascal(singular)}
    return {n for n in names if n}


def resolve_model(model: str, schemas: dict, inline: dict) -> tuple[str, object] | None:
    """Where the document describes this model: a named schema or an inline object."""
    named = ALIASES.get(model, model)
    if named in schemas:
        return f"schema {named}", {"$ref": f"#/components/schemas/{named}"}
    aliased = INLINE_ALIASES.get(model)
    if aliased is not None and aliased in inline:
        return f"inline {aliased}", inline[aliased]
    matches = sorted(path for path in inline if model in candidate_names(path))
    if len(matches) == 1:
        return f"inline {matches[0]}", inline[matches[0]]
    if len(matches) > 1:
        # Ambiguous on purpose: guessing one would measure the wrong shape.
        return None
    return None


# ---------------------------------------------------------------------------
# Which document this gate reads, and saying so every run.
#
# pm h-mxuf1zjtb4f9f7, option (a): prefer a document assembled from contracts/,
# fall back to the repo's own vendored copy, and only then to the served one —
# but ALWAYS print which it read and the sha of what it read, and go red if it
# can read none. A gate that does not name its source is how a green comes to
# mean nothing (js #73 passed by taking its SKIPPED path, which is why pm held
# it).
#
# This file is Python and cannot run site/src/lib/contracts/public-spec.ts, so
# "the contracts/ spec" means a document someone assembled from contracts/ at a
# pinned sha — which is exactly what checkslip-js/spec/openapi.json now is: its
# x-checkslip-vendored header records the sha, the date and the method.

VENDOR_HEADER = "x-checkslip-vendored"
DEFAULT_STALE_AFTER_DAYS = 7


class Chosen:
    """The document this run reads, and what it can say about it."""

    def __init__(self, document: str | None, url: str | None, how: str, served: bool) -> None:
        self.document, self.url, self.how, self.served = document, url, how, served

    def describe(self, document: dict) -> str:
        body = json.dumps(document, sort_keys=True, ensure_ascii=False).encode()
        digest = sha256(body).hexdigest()[:16]
        where = self.document or self.url or DEFAULT_URL
        header = document.get(VENDOR_HEADER)
        pinned = ""
        if isinstance(header, dict) and header.get("monorepo_main"):
            pinned = f" · contracts sha {str(header['monorepo_main'])[:9]}"
        return f"{where} · {self.how}{pinned} · content sha256 {digest}"

    def warnings(self, document: dict) -> list[str]:
        out: list[str] = []
        if self.served:
            out.append(
                "this is the served document, which leaves x-not-mounted operations out, so the"
                " slip-exports models cannot be compared from here"
            )
        header = document.get(VENDOR_HEADER)
        if isinstance(header, dict):
            committed = header.get("monorepo_main_committed")
            limit = header.get("stale_after_days", DEFAULT_STALE_AFTER_DAYS)
            if isinstance(committed, str):
                try:
                    when = datetime.fromisoformat(committed)
                except ValueError:
                    out.append(f"{VENDOR_HEADER}.monorepo_main_committed is not a date: {committed!r}")
                else:
                    now = datetime.now(when.tzinfo)
                    days = (now - when).days
                    if isinstance(limit, int) and days > limit:
                        out.append(
                            f"the vendored document was assembled from a contracts sha {days} days old"
                            f" (limit {limit}); re-assemble it before trusting a green"
                        )
        return out


def choose_document(repo: Path, arguments: argparse.Namespace) -> Chosen:
    if arguments.document:
        return Chosen(arguments.document, None, "given with --document", served=False)
    if arguments.url:
        return Chosen(None, arguments.url, "fetched, given with --url", served=True)
    from_env = os.environ.get("CHECKSLIP_CONTRACTS_SPEC")
    if from_env and Path(from_env).is_file():
        return Chosen(from_env, None, "assembled from contracts/ (CHECKSLIP_CONTRACTS_SPEC)", served=False)
    own = repo / "spec" / "openapi.json"
    if own.is_file():
        return Chosen(str(own), None, "this repo's vendored document", served=False)
    # go, php and rust keep no vendored copy. Beside their sibling in the
    # workspace they can read the one assembled from contracts/; in CI they
    # cannot, and fall back to the served document, which says so out loud.
    sibling = repo.parent / "checkslip-js" / "spec" / "openapi.json"
    if sibling.is_file():
        return Chosen(str(sibling), None, "the sibling JS repo's vendored document", served=False)
    return Chosen(None, None, "fetched from the site; no assembled copy was reachable", served=True)


def check(document: dict, repo: Path, served: bool = False) -> tuple[list[str], list[str], int, list[str]]:
    """(blocking, reported, models compared, models not compared)"""
    schemas = document.get("components", {}).get("schemas", {})
    inline = inline_objects(schemas)
    language, models = read_models(repo)
    blocking: list[str] = []
    reported: list[str] = []
    uncompared: list[str] = []
    compared = 0
    for model, (demanded, known) in sorted(models.items()):
        where = resolve_model(model, schemas, inline)
        if where is None:
            # Not compared. Say which, and why, every time: this is the hole
            # that let Discount drift for the life of this file.
            if model in QUERY_PARAMETERS:
                uncompared.append(f"{language} {model}: a query string sent as an operation's parameters, not a schema")
            elif model in NOT_IN_THE_DOCUMENT:
                uncompared.append(f"{language} {model}: {NOT_IN_THE_DOCUMENT[model]}")
            elif served and model in TRIMMED_FROM_SERVED:
                uncompared.append(
                    f"{language} {model}: absent from the served document, which leaves x-not-mounted"
                    " operations out; assemble from contracts/ to compare it"
                )
            else:
                reported.append(
                    f"{language} {model} has no schema and no inline object in the document, so nothing"
                    " about it was checked"
                )
            continue
        source, node = where
        properties, required = schema_fields(schemas, node)
        if not properties:
            reported.append(f"{language} {model} resolved to {source}, which has no properties to compare")
            continue
        compared += 1
        schema_name = ALIASES.get(model, model)
        # A schema built with allOf is a base plus an extension, and each
        # language composes that differently: the base fields may live in
        # another model, or be embedded. Only the half this file can see is
        # compared, so the "promised but missing" report is left out for those.
        composed = ("allOf" in node if isinstance(node, dict) else False) or (
            isinstance(schemas.get(schema_name), dict) and "allOf" in schemas[schema_name]
        )
        sends_only = model in REQUEST_BODIES
        for field in sorted(demanded - RETIRED):
            if field not in properties:
                line = f"{language} {model}.{field} is demanded and the document has no such field"
            elif field not in required:
                line = f"{language} {model}.{field} is demanded and the document does not promise it"
            else:
                continue
            # A body the SDK sends cannot fail to parse on the way out.
            (reported if sends_only else blocking).append(
                f"{line} (a request body, so this is the SDK's own rule)" if sends_only else line
            )
        # A field the document has no place for is surface the API never
        # answers: it reads as empty for ever, which is the quiet half of this
        # drift. Rust carried `redactions` and `causation_id` that way, both on
        # the list the four SDKs agreed never to show.
        for field in sorted(known - set(properties)):
            if field in RETIRED or (model, field) in KEPT_ON_PURPOSE or field == "extra":
                continue
            if field in WITHDRAWN:
                blocking.append(
                    f"{language} {model}.{field} left the customer API and the document has no"
                    " such field, so it can only ever read as empty"
                )
            else:
                reported.append(
                    f"{language} {model}.{field} is not in the document at all, so it reads as empty"
                )
        if composed:
            continue
        for field in sorted(required - known - RETIRED):
            reported.append(f"{language} {model}.{field} is promised by the document and the model has no such field")
    return blocking, reported, compared, uncompared


def prove(document: dict, repo: Path) -> int:
    """Remove a promise the models rely on, and fail if the check stays silent."""
    language, models = read_models(repo)
    if language == "go":
        print("⏭  go demands no field, so there is nothing to prove here")
        return 0
    if language == "js":
        print("⏭  the JavaScript types are generated, so there is nothing to prove here")
        return 0
    schemas = document.get("components", {}).get("schemas", {})
    named_ok = False
    for model, (demanded, _) in sorted(models.items()):
        schema_name = ALIASES.get(model, model)
        schema = schemas.get(schema_name)
        if not isinstance(schema, dict) or not isinstance(schema.get("required"), list):
            continue
        for field in sorted(demanded):
            if field in schema["required"]:
                altered = json.loads(json.dumps(document))
                altered_schema = altered["components"]["schemas"][schema_name]
                altered_schema["required"] = [r for r in altered_schema["required"] if r != field]
                altered_schema["properties"].pop(field, None)
                blocking, _, _, _ = check(altered, repo)
                wanted = f"{language} {model}.{field}"
                if any(line.startswith(wanted) for line in blocking):
                    print(f"✅ control: dropping {schema_name}.{field} from the document turns the check red")
                    named_ok = True
                    break
                print(f"🔴 control: dropping {schema_name}.{field} left the check green, so it is not looking")
                return 1
        if named_ok:
            break
    else:
        print("🔴 control: no demanded field is promised by the document, so nothing could be dropped")
        return 1
    # The named-schema control above is the one that stayed green while
    # Order.discount drifted, because Discount is written in place. So the
    # inline path gets its own control, on an inline object this repo's models
    # actually resolve to.
    return prove_inline(document, repo, language, models)


def prove_inline(document: dict, repo: Path, language: str, models: dict) -> int:
    """The same control, on a shape the document writes in place."""
    schemas = document.get("components", {}).get("schemas", {})
    inline = inline_objects(schemas)
    for model, (demanded, _) in sorted(models.items()):
        if ALIASES.get(model, model) in schemas:
            continue  # a named schema: covered by the control above
        where = resolve_model(model, schemas, inline)
        if where is None:
            continue
        source, node = where
        if not isinstance(node, dict) or not isinstance(node.get("required"), list):
            continue
        path = source.split(" ", 1)[1]
        for field in sorted(demanded):
            if field not in node["required"]:
                continue
            altered = json.loads(json.dumps(document))
            target = inline_objects(altered["components"]["schemas"]).get(path)
            if target is None:
                continue
            target["required"] = [r for r in target["required"] if r != field]
            target["properties"].pop(field, None)
            blocking, _, _, _ = check(altered, repo)
            wanted = f"{language} {model}.{field}"
            if any(line.startswith(wanted) for line in blocking):
                print(f"✅ control: dropping {path}.{field}, written in place, turns the check red")
                return 0
            print(f"🔴 control: dropping {path}.{field} left the check green, so inline objects are not read")
            return 1
    print("🔴 control: no model resolved to an inline object with a promised field, so the inline path is unproved")
    return 1


# A fixture file's name against the schema its body is. A fixture with no entry
# here is reported as uncovered rather than silently skipped.
FIXTURE_SCHEMAS = {
    "api-request": "ApiRequestRecord",
    "audit-event": "AuditEventRecord",
    "balance": "Balance",
    "delivery": "Delivery",
    "delivery-detail": "DeliveryDetail",
    "endpoint": "Endpoint",
    "endpoint-with-secret": "EndpointWithSecret",
    "evidence-export": "EvidenceExport",
    "lookup-duplicate": "SlipCheck",
    "lookup-found": "SlipCheck",
    "lookup-found-bill-payment": "SlipCheck",
    "lookup_duplicate": "SlipCheck",
    "lookup_found": "SlipCheck",
    "lookup_found_bill_payment": "SlipCheck",
    "order": "Order",
    "packages": "PackageList",
    "receipt": "Receipt",
    "slip-check-record": "SlipCheckRecord",
    "slip-check-record-invalid": "SlipCheckRecord",
    "slip-counts": "SlipCounts",
    "slip-export": "SlipExport",
    "usage": "Usage",
    # "<schema>@<member>" checks that member of the fixture instead of the whole
    # file: a webhook fixture is an envelope (type, timestamp, data) that the
    # public document does not describe, while its data is a documented schema.
    "webhook-slip-checked": "SlipCheckedData@data",
}

# Fixtures that carry a withdrawn field on purpose, to prove the SDK drops it.
KEEPS_WITHDRAWN = {"api-request", "audit-event", "slip-check-record"}
WITHDRAWN = {
    "upstream_ms",
    "recorded_by",
    "chain",
    "trace_id",
    "checked_elsewhere",
    "latency_ms",
    "build",
    "source_domain",
    "redactions",
    "causation_id",
}


def fixture_files(repo: Path) -> list[Path]:
    return sorted(
        list((repo / "tests" / "Fixtures").glob("*.json"))
        + list((repo / "tests" / "fixtures").glob("*.json"))
    )


def lookup_examples(document: dict) -> dict:
    """The lookup's own examples from the document, by name."""
    lookup = (document.get("paths") or {}).get("/api/slips/lookup") or {}
    content = (
        ((lookup.get("post") or {}).get("responses") or {}).get("200", {}).get("content") or {}
    ).get("application/json") or {}
    return {
        name: body.get("value")
        for name, body in (content.get("examples") or {}).items()
        if isinstance(body, dict)
    }


def check_fixtures(document: dict, repo: Path) -> int:
    """The fixtures against the document: shape, and the lookup against its own examples."""
    schemas = document.get("components", {}).get("schemas", {})
    files = fixture_files(repo)
    if not files:
        print("⏭  this SDK keeps no fixture files; its test bodies are written inline")
        return 0

    examples = lookup_examples(document)
    blocking: list[str] = []
    reported: list[str] = []
    checked = 0
    for file in files:
        body = json.loads(file.read_text())
        if not isinstance(body, dict):
            continue
        schema_name = FIXTURE_SCHEMAS.get(file.stem)
        if not schema_name:
            reported.append(f"{file.name} is not mapped to a schema, so its shape is not checked")
            continue
        if "@" in schema_name:
            schema_name, member = schema_name.split("@", 1)
            inner = body.get(member)
            if not isinstance(inner, dict):
                reported.append(f"{file.name} has no {member} object to check")
                continue
            body = inner
        properties, required = schema_fields(schemas, {"$ref": f"#/components/schemas/{schema_name}"})
        if not properties:
            reported.append(f"{file.name}: the document has no schema {schema_name}")
            continue
        checked += 1
        allowed = set(properties) | (WITHDRAWN if file.stem in KEEPS_WITHDRAWN else set())
        for key in sorted(set(body) - allowed):
            blocking.append(f"{file.name} carries {key}, which {schema_name} does not have")
        for key in sorted(required - set(body) - RETIRED):
            reported.append(f"{file.name} has no {key}, which {schema_name} always sends")

        # The lookup is the one route whose answers the document shows, so our
        # fixtures can be held against them.
        name = file.stem.replace("-", "_").removeprefix("lookup_")
        if file.stem.startswith(("lookup-", "lookup_")) and name in examples:
            example = examples[name] or {}
            for key in sorted(set(example) & set(body)):
                if body[key] != example[key]:
                    reported.append(
                        f"{file.name} differs from the document's own {name!r} example at {key}"
                    )

    for line in reported:
        print(f"⚠️  {line}")
    for line in blocking:
        print(f"🔴 {line}")
    print(
        f"fixtures checked: {checked} of {len(files)} · shapes the document does not have:"
        f" {len(blocking)} · notes: {len(reported)}"
    )
    if blocking:
        print("A fixture that carries a field the API cannot send tests a shape nobody will receive.")
        return 1
    print("✅ every fixture is a shape the document describes")
    return 0


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("--repo", default=".", help="the SDK to read (default: the working directory)")
    parser.add_argument("--document", help="a published openapi.json on disk")
    parser.add_argument("--url", help=f"fetch the document instead (default {DEFAULT_URL})")
    parser.add_argument("--prove", action="store_true", help="run the control and exit")
    parser.add_argument("--fixtures", action="store_true", help="check the fixture files instead")
    parser.add_argument(
        "--allow-unreachable",
        action="store_true",
        help="pass instead of failing when the document cannot be read (for an offline run)",
    )
    arguments = parser.parse_args()

    repo = Path(arguments.repo).resolve()
    chosen = choose_document(repo, arguments)
    arguments.document, arguments.url = chosen.document, chosen.url
    try:
        document = load_document(arguments.document, arguments.url)
    except OSError as error:
        if arguments.allow_unreachable:
            print(f"⏭  the API document could not be read ({error}); nothing was checked")
            return 0
        print(f"🔴 the API document could not be read ({error}), so nothing was checked")
        print("A check that cannot reach the document has to go red, or it is a green light for nothing.")
        return 1

    print(f"document: {chosen.describe(document)}")
    for warning in chosen.warnings(document):
        print(f"⚠️  {warning}")

    if arguments.prove:
        return prove(document, repo)

    if arguments.fixtures:
        return check_fixtures(document, repo)

    language, models = read_models(repo)
    if language == "js":
        print("⏭  the JavaScript types are generated from this document, so they cannot drift")
        return 0

    blocking, reported, compared, uncompared = check(document, repo, served=chosen.served)
    for line in uncompared:
        print(f"⏭  not compared · {line}")
    for line in reported:
        print(f"⚠️  {line}")
    for line in blocking:
        print(f"🔴 {line}")
    print(
        f"models compared: {compared} of {len(models)} · not compared: {len(uncompared)}"
        f" · demanded but not promised: {len(blocking)}"
        f" · promised but missing: {len(reported)}"
    )
    if blocking:
        print("A field a model demands has to be promised by the document, or a real answer fails to parse.")
        return 1
    print("✅ every field these models demand is one the document promises")
    return 0


if __name__ == "__main__":
    sys.exit(main())
