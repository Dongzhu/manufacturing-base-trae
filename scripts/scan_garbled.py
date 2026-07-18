#!/usr/bin/env python3
"""Scan project for garbled text patterns."""
import os
import re
import sys

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
SKIP = {
    "node_modules", ".git", "encoding-garbled-audit", "storage", ".uploads",
    "_transcript_recovery", ".trae-cn", "dist", "build", "__pycache__",
}
EXTS = {
    ".vue", ".ts", ".tsx", ".js", ".jsx", ".py", ".sql", ".json", ".md",
    ".html", ".csv", ".go", ".yaml", ".yml", ".xml", ".txt", ".ps1",
}

PATTERNS = [
    (r"\ufffd", "REPLACEMENT_CHAR"),
    (r"锟斤拷", "MOJIBAKE"),
    (r"Ã©|Ã¨|Ã¤|Ã¥|Ã§|Ã®|Ã¯|Ã¶|Ã¼|â€™|â€œ|â€\x9d|ï¼Œ|ï¼›|ï¼Ÿ", "LATIN1_MOJI"),
    (r"[\u4e00-\u9fff][\?？](?![\?？])", "CN_BROKEN_END"),
    (r"(?<![<>/])[\u4e00-\u9fff]+/(?:span|div|p|NButton|NFormItem|NTag|NText|template|script|style)>", "BROKEN_HTML_CLOSE"),
    (r"label=\"[^\"]*[^\"](?=\s+required|style=|>)", "UNCLOSED_LABEL"),
    (r"\?\s*\?\s*\?", "TRIPLE_QUESTION"),
    (r"[\u4e00-\u9fff]{1,3}(?:方|条|印|规|金|议|抗|日)(?=[^a-zA-Z\u4e00-\u9fff])", "SUSPICIOUS_TRUNC"),
]

def scan():
    hits = {}
    for dirpath, dirnames, filenames in os.walk(ROOT):
        dirnames[:] = [d for d in dirnames if d not in SKIP]
        for fn in filenames:
            ext = os.path.splitext(fn)[1].lower()
            if ext not in EXTS:
                continue
            fp = os.path.join(dirpath, fn)
            rel = os.path.relpath(fp, ROOT)
            try:
                with open(fp, "r", encoding="utf-8") as f:
                    text = f.read()
            except (UnicodeDecodeError, OSError):
                try:
                    with open(fp, "r", encoding="gbk") as f:
                        text = f.read()
                    hits.setdefault("GBK_FILE", []).append(rel)
                    continue
                except Exception:
                    continue

            for pat, name in PATTERNS:
                for m in re.finditer(pat, text):
                    line = text.count("\n", 0, m.start()) + 1
                    ctx = text[max(0, m.start() - 25) : m.end() + 25].replace("\n", " ")
                    hits.setdefault(name, []).append((rel, line, ctx))
                    break  # one per file per pattern
    return hits


if __name__ == "__main__":
    hits = scan()
    total = sum(len(v) for v in hits.values())
    print(f"Total pattern hits: {total}")
    for name, items in sorted(hits.items(), key=lambda x: -len(x[1])):
        print(f"\n=== {name}: {len(items)} files ===")
        for item in items[:8]:
            if isinstance(item, str):
                print(f"  {item}")
            else:
                rel, line, ctx = item
                print(f"  {rel}:{line}  {ctx[:90]}")
