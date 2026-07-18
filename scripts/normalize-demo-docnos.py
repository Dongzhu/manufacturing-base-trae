#!/usr/bin/env python3
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]

PATTERNS = [
    (re.compile(r"doc_no: '(DR|OB|INS|ACC|AST)-(SH|SZ|BJ)-(\d{12})'"), r"doc_no: '\1\3'"),
    (re.compile(r"order_no: '(PO|MO|SO|SH|QI|OUT|SHIP|PRD|CON|INV|PAY)-PWR-(\d+)'"), None),
]


def normalize_field_seed(path: Path) -> int:
    text = path.read_text(encoding="utf-8")
    new, n = PATTERNS[0][0].subn(PATTERNS[0][1], text)
    if n:
        path.write_text(new, encoding="utf-8")
    return n


def main() -> None:
    n = normalize_field_seed(ROOT / "frontend-vue" / "src" / "api" / "demo" / "field-seed.ts")
    print(f"field-seed.ts: {n} replacements")


if __name__ == "__main__":
    main()
