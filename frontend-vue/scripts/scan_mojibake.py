# -*- coding: utf-8 -*-
import re
from pathlib import Path

root = Path(__file__).resolve().parent.parent / "src"
pat = re.compile(r"""['"](\?{2,})['"]""")
bad = []
for p in root.rglob("*.vue"):
    try:
        text = p.read_text(encoding="utf-8")
    except UnicodeDecodeError:
        bad.append((str(p.relative_to(root)), "INVALID_UTF8"))
        continue
    for m in pat.finditer(text):
        bad.append((str(p.relative_to(root)), m.group(1)))

for rel, s in bad:
    print(f"{rel} -> {s}")
print("TOTAL", len(bad))
