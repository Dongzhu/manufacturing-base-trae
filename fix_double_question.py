#!/usr/bin/env python3
"""Fix 'type ?? field: next' corruption from broken encoding repair."""
import os
import re

ROOT = r'd:\dev\manufacturing-base-trae\frontend-vue\src'

# Left token before corrupted ??
LEFT = r"(?:string|number|boolean|null|undefined|\w+\??|\)|\])"

PAT_REQ = re.compile(rf"({LEFT})\s+\?\?\s+(\w+)\s*:\s*")
PAT_OPT = re.compile(rf"({LEFT})\s+\?\?\s+(\w+\?\?:)\s*")


def fix_content(text: str) -> str:
    for _ in range(100):
        new = PAT_OPT.sub(r"\1\n  \2 ", text)
        if new == text:
            break
        text = new
    for _ in range(100):
        new = PAT_REQ.sub(r"\1\n  \2: ", text)
        if new == text:
            break
        text = new
    return text


def main():
    n = 0
    for dirpath, _, files in os.walk(ROOT):
        for fn in files:
            if not fn.endswith(('.ts', '.vue')):
                continue
            fp = os.path.join(dirpath, fn)
            with open(fp, encoding='utf-8', errors='replace') as f:
                orig = f.read()
            fixed = fix_content(orig)
            if fixed != orig:
                with open(fp, 'w', encoding='utf-8') as f:
                    f.write(fixed)
                n += 1
                print(os.path.relpath(fp, ROOT))
    print(f"fixed {n} files")


if __name__ == '__main__':
    main()
