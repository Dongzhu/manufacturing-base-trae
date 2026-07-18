#!/usr/bin/env python3
"""Fix type-definition corruption without breaking runtime ternaries."""
import os
import re

ROOT = r'd:\dev\manufacturing-base-trae\frontend-vue\src'
TERNARY_OPS = ('===', '!==', '==', '!=', '&&', '||', '??', '>=', '<=')
TYPE_AFTER = re.compile(
    r'^(string|number|boolean|null|undefined|void|any|unknown|never|Date|T|R\b|'
    r"'[\w-]+'|\"[\w-]+\"|\{|Array|Record|Partial|Promise|HTMLElement|"
    r'PartyRole|SignMethod|VerifyStatus|ItemType|SignService|\()',
)


def is_simple_expr(s: str) -> bool:
    s = s.strip()
    return bool(re.match(r'^[\w.$\[\]()]+$', s))


def looks_like_ternary(before: str, after: str) -> bool:
    b = before.strip()
    if any(op in b for op in TERNARY_OPS):
        return True
    if is_simple_expr(b):
        return True
    a = after.lstrip()
    if a.startswith(('h(', 'new ', 'await ', '`', '+', '-', '!', '[', '(()', 'Math.')):
        return True
    if re.match(r'^[\d.]', a):
        return True
    return False


def is_type_field(after: str) -> bool:
    a = after.lstrip()
    if TYPE_AFTER.match(a):
        return True
    if re.match(r'^\w+\??(\[\])?(?=\s|$|;|,|\})', a):
        return True
    return False


def fix_content(text: str) -> str:
    opt_pat = re.compile(r'([^\n;]+?) \? (\w+\?\:)\s*([^\n]*)')
    for _ in range(200):
        changed = False
        def opt_repl(m):
            nonlocal changed
            before, field, rest = m.group(1), m.group(2), m.group(3)
            if looks_like_ternary(before, rest) or not is_type_field(rest):
                return m.group(0)
            changed = True
            return f'{before.rstrip()}\n  {field} {rest}'
        text = opt_pat.sub(opt_repl, text)
        if not changed:
            break

    req_pat = re.compile(r'([^\n;]+?) \? (\w+)\s*:\s*([^\n]*)')
    for _ in range(200):
        changed = False
        def req_repl(m):
            nonlocal changed
            before, field, rest = m.group(1), m.group(2), m.group(3)
            if field.endswith('?'):
                return m.group(0)
            if looks_like_ternary(before, rest) or not is_type_field(rest):
                return m.group(0)
            changed = True
            return f'{before.rstrip()}\n  {field}: {rest}'
        text = req_pat.sub(req_repl, text)
        if not changed:
            break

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
