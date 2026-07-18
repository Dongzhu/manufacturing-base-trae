#!/usr/bin/env python3
"""Fix '??' that replaced newlines in code (not nullish coalescing)."""
import os
import re

ROOT = r'd:\dev\manufacturing-base-trae\frontend-vue\src'

# Keywords that start a new statement when preceded by corrupted ??
STMT = (
    r'(?:let|const|var|return|export|import|async\s+function|function|if|for|while|'
    r'switch|try|class|interface|type|enum|watch|case|break|continue|throw|await|typeof|//)'
)

# ?? keyword -> newline + keyword
RE_STMT = re.compile(rf'\s+\?\?\s+({STMT})')

# optional props on same line: style?: string ?? className?:
RE_OPT_PROP = re.compile(
    r'(\?\:\s*\S+)\s+\?\?\s+(\w+\?\:)',
)

# type ?? optionalProp:
RE_TYPE_OPT = re.compile(
    r'(\)|string|number|boolean|null|undefined|\w+)\s+\?\?\s+(\w+\?\:)\s*',
)

# HTML/Vue attr corruption
LITERAL = [
    ('<NInput ?? type', '<NInput type'),
    (': value=', ':value='),
    ('form.template_schema ?? watch', 'form.template_schema\nwatch'),
    ('form.template_vars ?? watch', 'form.template_vars\nwatch'),
    ('UI 表单 ↔ form.template_schema ?? watch', 'UI 表单 ↔ form.template_schema\nwatch'),
    ('UI 表单 ↔ form.template_vars ?? watch', 'UI 表单 ↔ form.template_vars\nwatch'),
]


def fix_content(text: str) -> str:
    for old, new in LITERAL:
        text = text.replace(old, new)

    text = RE_STMT.sub(r'\n\1', text)

    for pat in (RE_OPT_PROP, RE_TYPE_OPT):
        for _ in range(50):
            new = pat.sub(r'\1\n  \2 ', text)
            if new == text:
                break
            text = new

    # Fix chained: "true ?? const passMax" in same expression block
    text = re.sub(
        r'(true|false|null|undefined|\))\s+\?\?\s+(const|let)\s+',
        r'\1\n\2 ',
        text,
    )

    # Fix: "16 ?? let html" 
    text = re.sub(
        r'(\d+|\'[^\']*\'|"[^"]*")\s+\?\?\s+(let|const)\s+',
        r'\1\n\2 ',
        text,
    )

    # Fix export at module level: "99 ?? export function"
    text = re.sub(r'(\d+)\s+\?\?\s+(export\s+)', r'\1\n\2', text)

    # Fix return chains: "baseStyle ?? return"
    text = re.sub(r'(\w+)\s+\?\?\s+(return\s+)', r'\1\n\2', text)

    # Fix donut/line: "? donut : line ?? return"
    text = re.sub(r'(\S)\s+\?\?\s+(return\s+)', r'\1\n\2', text)

    # Fix min != null ?? f.min (corrupted ternary)
    text = re.sub(
        r"(\?\s+\([^)]+\))\s+\?\?\s+(const|let)\s+",
        r'\1\n\2 ',
        text,
    )

    # Fix placeholder unclosed in LayoutDesigner
    text = re.sub(
        r':placeholder="([^"\n]+)\n',
        r':placeholder="\1"\n',
        text,
    )

    return text


def main():
    n = 0
    for dirpath, _, files in os.walk(ROOT):
        for fn in files:
            if not fn.endswith(('.ts', '.vue', '.tsx')):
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
    print(f'fixed {n} files')


if __name__ == '__main__':
    main()
