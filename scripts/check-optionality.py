#!/usr/bin/env python3
"""ด่าน: ฟีลด์ที่เอกสารบังคับต้องไม่ถูกสะกดให้ว่างได้ และฟีลด์ที่เอกสารยอม null ต้องสะกดให้ว่างได้

ห้อง sdk ขอมา (h-mx6gdfwg22d05a) · สองทางที่พังคนละแบบ:
  ① หลวมเกิน — เอกสารบังคับ+ไม่ยอม null แต่ SDK สะกดเป็น optional ⇒ เซิร์ฟเวอร์เลิกส่ง ลูกค้าได้ค่าว่างเงียบ ๆ
  ② แน่นเกิน — เอกสารยอม null แต่ SDK สะกดเป็นชนิดบังคับ ⇒ ข้อมูลจริงที่เป็น null ทำ decode ล้ม (php/rust)
     หมายเหตุ go: null ลงฟีลด์ที่ไม่ใช่พอยน์เตอร์ encoding/json ปล่อยเป็นค่าศูนย์ ไม่ error ⇒ ของ go คือ "เงียบ" ไม่ใช่ "ล้ม"

🔴 ทำไมไม่ใช้ (demanded, known) ของ check-models.py ตรง ๆ: มันตอบคำถามนี้ไม่ได้ —
   go_models เขียนไว้เองว่า "Go demands nothing" ⇒ demanded ว่างทุกฟีลด์ ⇒ ทุกฟีลด์ของ go จะอ่านว่า optional
   และ rust_models นับ #[serde(default)] (เช่น Vec ที่ขาดแล้วเป็นลิสต์ว่าง) รวมกับ Option<T> ซึ่งเป็นการตัดสินใจคนละเรื่อง
   ⇒ ตัวนี้อ่าน **ชนิดที่ประกาศจริง** เอง และแยก "คอลเลกชันที่ขาดได้แล้วเป็นค่าว่าง" ออกเป็นชั้นที่สาม ไม่นับเป็นของเสีย

🔴 เส้นแบ่งของข้อ ② ที่คมกว่า "nullable ⇒ ต้องพอยน์เตอร์" (ห้อง sdk เสนอ · qa ให้เขียนทับกฎเดิม):
   nullable ที่สะกดเป็นค่า **เป็นของเสียเมื่อค่าศูนย์ของมันแยกไม่ออกจากข้อมูลจริง**
   · เสีย: go Party.Bank เป็น Bank ⇒ null มาถึงเป็น Bank ว่างที่ Code เป็นสตริงเปล่า
     ซึ่งเหมือนธนาคารที่ API ส่ง code ว่างมาจริง ⇒ แยกไม่ออก และฝั่งเว็บพังด้วยเหตุนี้จริง
   · ไม่เสีย: string enum ที่สตริงเปล่าไม่ใช่คำของมันเลย (Endpoint.disabled_reason ·
     Order.payment_method) ⇒ ค่าศูนย์มีความหมายเดียวคือ "ไม่มี" · และฟีลด์ที่มีตัวแปลง
     null เป็น nil อยู่แล้ว (DeliveryDetail.payload เป็น json.RawMessage)
   ⇒ waiver จึงต้องบอกเหตุต่อบรรทัด ไม่ใช่แค่ชื่อฟีลด์ เพื่อให้ตรวจซ้ำได้ว่าเหตุนั้นยังจริง

รหัสจบ: 0 = ไม่เจอ · 1 = เจอ · 2 = วัดไม่ได้
"""
import json, re, sys, importlib.util
from pathlib import Path


def nullable_deep(node, schemas, seen=()):
    """ยอม null ไหม โดย **ไล่ $ref และ allOf ลงไปด้วย**

    ข้อจำกัดที่ผมบอกห้อง sdk ไว้เองรอบแรก (ข้อ ก) แล้วปิดในรอบนี้: nullable() ของ check-parity.py
    ดูแค่ node ตรงหน้า ⇒ ฟีลด์ที่เขียนเป็น $ref ไปยัง schema ที่ยอม null อยู่ข้างใน จะถูกอ่านว่า
    'ไม่ยอม null' ⇒ ฟีลด์ที่ SDK สะกดเป็น optional ถูกตัดสินว่าหลวมเกินทั้งที่เอกสารยอม null จริง
    (ทิศภาพหลอน) และฟีลด์ที่สะกดแน่นจะไม่ถูกจับ (ทิศพลาดของจริง)
    """
    if not isinstance(node, dict):
        return False
    t = node.get('type')
    if t == 'null' or (isinstance(t, list) and 'null' in t):
        return True
    if node.get('nullable') is True:          # รูป OpenAPI 3.0
        return True
    ref = node.get('$ref')
    if isinstance(ref, str):
        name = ref.split('/')[-1]
        if name in seen:
            return False
        return nullable_deep(schemas.get(name, {}), schemas, seen + (name,))
    for branch in node.get('anyOf', []) + node.get('oneOf', []) + node.get('allOf', []):
        if nullable_deep(branch, schemas, seen):
            return True
    return False

# Written by checkslip/qa (their copy lives outside this repo); vendored here so
# the gate runs on every pull request instead of when someone remembers.
# Changes from their version: --repo/--document/--lang so one repo can run its
# own language in CI, and the waiver list below.
#
# ONE SHAPE PER STRUCT IS AN ASSUMPTION, AND go BREAKS IT.
# SlipCheck.slip is oneOf [Slip, SlipSummary]. go decodes both shapes into one
# struct, so a field belonging to only one of them has to be a pointer:
# IsSummary() is literally Sender == nil. Flattening the union makes those
# pointers look loose when a pointer is the only correct spelling. Each waiver
# names the sibling shape that omits the field, so it can be checked rather
# than believed.
WAIVED_MERGED_SHAPES = {
    ("go", "Slip", "sender"): "SlipSummary has no sender; nil is how go says summary",
    ("go", "Slip", "receiver"): "SlipSummary has no receiver",
    ("go", "Slip", "amount"): "amount is optional in SlipSummary",
    ("go", "SlipCheck", "slip"): "slip is one of two shapes, decoded into one struct",
}

# A nullable field spelled as a value type is only a defect when the zero value
# can be mistaken for data. That is what made Party.bank wrong: null arrived as
# an empty Bank, indistinguishable from a bank whose code happened to be blank,
# and it broke a page that read the name off it. These three cannot do that, so
# they stay as they are — each line says why, so the claim can be checked.
WAIVED_ZERO_IS_UNMISTAKABLE = {
    ("go", "DeliveryDetail", "payload"): (
        "json.RawMessage, and Deliveries.Get turns the literal null into nil "
        "(webhooks.go) — the doc comment says 'or nil once it has expired'"),
    ("go", "Endpoint", "disabled_reason"): (
        "a string enum: the empty string is not one of its words, so it can "
        "only mean the endpoint is on, which the doc comment says"),
    ("go", "Order", "payment_method"): (
        "a string enum: the empty string is not CARD or PROMPTPAY, so it can "
        "only mean no method was recorded"),
}

ROOT = Path(__file__).resolve().parent.parent.parent
SPEC = ROOT / 'checkslip-js' / 'spec' / 'openapi.json'
OPTIONAL, DEMANDED, COLLECTION = 'optional', 'demanded', 'collection'


def rust_fields(repo):
    """{struct: {wire: ชั้น}} อ่าน Option< / #[serde(default)] จาก src/models/*.rs"""
    out = {}
    for file in sorted((repo / 'src' / 'models').glob('*.rs')):
        text = file.read_text()
        for struct in re.finditer(r'pub struct (\w+) \{(.*?)\n\}', text, re.S):
            name, body = struct.group(1), struct.group(2)
            fields = {}
            for f in re.finditer(r'((?:[ \t]*#\[[^\]]*\]\n|[ \t]*///[^\n]*\n)*)[ \t]*pub (\w+):\s*([^,\n]+),', body):
                attrs, field, ftype = f.group(1), f.group(2), f.group(3)
                if 'flatten' in attrs:
                    continue
                renamed = re.search(r'rename\s*=\s*"([^"]+)"', attrs)
                wire = renamed.group(1) if renamed else field
                if 'Option<' in ftype:
                    fields[wire] = OPTIONAL
                elif 'default' in attrs:
                    fields[wire] = COLLECTION if ('Vec<' in ftype or 'HashMap' in ftype) else OPTIONAL
                else:
                    fields[wire] = DEMANDED
            if fields:
                out[name] = fields
    return out


def php_fields(repo):
    """{Model: {wire: ชั้น}} จาก Arr:: — *OrNull = ยอมว่าง · objects/strings = คอลเลกชัน"""
    out = {}
    for file in sorted((repo / 'src' / 'Model').glob('*.php')):
        text, fields = file.read_text(), {}
        for m in re.finditer(r"Arr::(\w+)\(\s*\$d,\s*'([a-z0-9_]+)'", text):
            helper, wire = m.group(1), m.group(2)
            if helper in ('objects', 'strings'):
                fields[wire] = COLLECTION
            elif helper.endswith('OrNull'):
                fields[wire] = OPTIONAL
            else:
                fields[wire] = DEMANDED
        if fields:
            out[file.stem] = fields
    return out


def go_fields(repo):
    """{struct: {wire: ชั้น}} — *T = พอยน์เตอร์ (แยก absent ได้) · slice/map = คอลเลกชัน · อื่น = ค่า"""
    out = {}
    source = '\n'.join(f.read_text() for f in sorted(repo.glob('*.go')) if not f.name.endswith('_test.go'))
    for struct in re.finditer(r'type (\w+) struct \{(.*?)\n\}', source, re.S):
        name, body, fields = struct.group(1), struct.group(2), {}
        for line in body.splitlines():
            m = re.search(r'^\s*\w+\s+([^\s]+)\s+`json:"([a-z0-9_]+)', line)
            if not m:
                continue
            ftype, wire = m.group(1), m.group(2)
            if ftype.startswith('*'):
                fields[wire] = OPTIONAL
            elif ftype.startswith('[]') or ftype.startswith('map['):
                fields[wire] = COLLECTION
            else:
                fields[wire] = DEMANDED
        if fields:
            out[name] = fields
    return out


def main() -> int:
    global ROOT, SPEC
    argv = sys.argv[1:]
    repo_arg = argv[argv.index('--repo') + 1] if '--repo' in argv else None
    doc_arg = argv[argv.index('--document') + 1] if '--document' in argv else None
    lang_arg = argv[argv.index('--lang') + 1] if '--lang' in argv else None
    if doc_arg:
        SPEC = Path(doc_arg)
    if repo_arg:
        ROOT = Path(repo_arg).resolve()
    if not SPEC.is_file():
        print(f'วัดไม่ได้: ไม่เจอเอกสาร {SPEC}')
        return 2
    parity = ROOT / 'scripts' / 'check-parity.py'
    if not parity.is_file():
        parity = Path(__file__).resolve().parent / 'check-parity.py'
    spec = importlib.util.spec_from_file_location('check_parity', parity)
    CP = importlib.util.module_from_spec(spec)
    sys.modules['check_parity'] = CP
    sys.path.insert(0, str(parity.parent))
    spec.loader.exec_module(CP)
    doc = json.loads(SPEC.read_text())
    schemas = doc.get('components', {}).get('schemas', {})
    public = CP.public_schemas(doc)

    readers = {'rust': (rust_fields, 'checkslip-rust'), 'php': (php_fields, 'checkslip-php'), 'go': (go_fields, 'checkslip-go')}
    if lang_arg:
        readers = {lang_arg: readers[lang_arg]}
    loose, tight, compared, waived = [], [], 0, []
    for lang, (reader, repo_name) in readers.items():
        models = reader(ROOT if repo_arg else ROOT / repo_name)
        for schema, info in sorted(public.items()):
            if schema not in models:
                continue
            for prop, node in sorted(info['properties'].items()):
                spelled = models[schema].get(prop)
                if spelled is None:
                    continue
                compared += 1
                required, nullable = prop in info['required'], nullable_deep(node, schemas)
                if required and not nullable and spelled == OPTIONAL:
                    why = WAIVED_MERGED_SHAPES.get((lang, schema, prop))
                    if why:
                        waived.append((lang, schema, prop, why))
                    else:
                        loose.append((lang, schema, prop))
                elif nullable and spelled == DEMANDED:
                    why = WAIVED_ZERO_IS_UNMISTAKABLE.get((lang, schema, prop))
                    if why:
                        waived.append((lang, schema, prop, why))
                    else:
                        tight.append((lang, schema, prop))
    for lang, schema, prop, why in waived:
        print(f'waived · {lang:4s} {schema}.{prop} - {why}')
    for lang, schema, prop in loose:
        print(f'🔴 หลวมเกิน · {lang:4s} {schema}.{prop} — เอกสารบังคับและไม่ยอม null แต่สะกดให้ว่างได้')
    for lang, schema, prop in tight:
        print(f'🔴 แน่นเกิน · {lang:4s} {schema}.{prop} — เอกสารยอม null แต่สะกดเป็นชนิดบังคับ')
    print(f'\nเทียบ {compared} ช่อง (เฉพาะฟีลด์ที่ทั้งสองฝั่งมี) · หลวมเกิน {len(loose)} · แน่นเกิน {len(tight)}'
          f' · คอลเลกชันที่ขาดได้ไม่นับเป็นของเสีย · js ข้ามโดยเจตนา')
    return 1 if (loose or tight) else 0


if __name__ == '__main__':
    sys.exit(main())
