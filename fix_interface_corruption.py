#!/usr/bin/env python3
"""Fix remaining interface/type corruption: 'type ? field?:' patterns."""
import os
import re

ROOT = r'd:\dev\manufacturing-base-trae\frontend-vue\src'

# Types that appear before corrupted ? chains
TYPE_TOKEN = (
    r'(?:string|number|boolean|null|undefined|void|any|unknown|never|Date|UserInfo|'
    r'Record<[^>]+>|Array<[^>]+>|\{[^{}]*\}|\[\]|T|R|Partial<[^>]+>|Promise<[^>]+>|'
    r'SizeConfig|LayoutComponent|BreakpointConfig|PluginDefinition|ContextMenuItem|'
    r'ApprovalRecord|PageResult<[^>]+>|SelectOption|HTMLElement|'
    r"'before' \| 'after' \| 'inside'|'relative' \| 'absolute'|'left' \| 'center' \| 'right'|"
    r"'warning' \| 'error' \| 'info'|'add' \| 'remove' \| 'replace' \| 'move'|"
    r"'text' \| 'number' \| 'date' \| 'select'|'heading' \| 'paragraph' \| 'table')"
)


def fix_content(text: str) -> str:
    # type ? optionalField?: -> newline
    opt_pattern = re.compile(rf'({TYPE_TOKEN})\s+\?\s+(\w+\?\:)', re.MULTILINE)
    for _ in range(100):
        new = opt_pattern.sub(r'\1\n  \2', text)
        if new == text:
            break
        text = new

    # type ? field: -> newline (required next field)
    req_pattern = re.compile(rf'({TYPE_TOKEN})\s+\?\s+(\w+)\s*:', re.MULTILINE)
    for _ in range(100):
        new = req_pattern.sub(r'\1\n  \2:', text)
        if new == text:
            break
        text = new

    # Fix inline comment corruption: "// heading level 1-6 ? text?:"
    text = re.sub(r'(//[^\n]*?) \? (\w+\?:)', r'\1\n  \2', text)

    # Fix chained optional-only on one line: "? email?: string ? roles?:"
    chain_opt = re.compile(r'(\?\:\s+\S+)\s+\?\s+(\w+\?\:)', re.MULTILINE)
    for _ in range(50):
        new = chain_opt.sub(r'\1\n  \2', text)
        if new == text:
            break
        text = new

    # Fix "string | number ? min?:"
    text = re.sub(
        r"(string \| number)\s+\?\s+(\w+\?:)",
        r"\1\n  \2",
        text,
    )

    return text


def main():
    count = 0
    for dirpath, _, filenames in os.walk(ROOT):
        for fn in filenames:
            if not fn.endswith(('.vue', '.ts')):
                continue
            fp = os.path.join(dirpath, fn)
            with open(fp, 'r', encoding='utf-8', errors='replace') as f:
                original = f.read()
            fixed = fix_content(original)
            if fixed != original:
                with open(fp, 'w', encoding='utf-8') as f:
                    f.write(fixed)
                count += 1
                print(f'FIXED: {os.path.relpath(fp, ROOT)}')
    print(f'\nTotal: {count}')


if __name__ == '__main__':
    main()
