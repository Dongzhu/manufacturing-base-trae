# -*- coding: utf-8 -*-
"""Scan frontend src for mojibake: consecutive ? in strings, invalid UTF-8, replacement char."""
import re
from pathlib import Path

root = Path(__file__).resolve().parent.parent / "src"
q_pat = re.compile(r"""['"](\?{2,})['"]|>\?{2,}<|label="(\?{2,})"|title="(\?{2,})"|description="(\?{2,})"|placeholder="(\?{2,})"|tab="(\?{2,})"|action-label="(\?{2,})"|subtitle">(\?{2,})<""")
rep_pat = re.compile(r"[\ufffd\u0080-\u009f]")

bad: list[tuple[str, str, int]] = []
for p in sorted(root.rglob("*")):
    if p.suffix not in {".vue", ".ts", ".tsx"}:
        continue
    try:
        text = p.read_text(encoding="utf-8")
    except UnicodeDecodeError as e:
        bad.append((str(p.relative_to(root)), f"INVALID_UTF8: {e}", 0))
        continue
    for i, line in enumerate(text.splitlines(), 1):
        if rep_pat.search(line):
            bad.append((str(p.relative_to(root)), "REPLACEMENT_CHAR", i))
        for m in q_pat.finditer(line):
            frag = next(g for g in m.groups() if g)
            if frag and not line.strip().startswith("//"):
                bad.append((str(p.relative_to(root)), frag, i))

seen = set()
for rel, frag, ln in bad:
    key = (rel, ln, frag)
    if key in seen:
        continue
    seen.add(key)
    print(f"{rel}:{ln} -> {frag}")

print("TOTAL", len(seen))
