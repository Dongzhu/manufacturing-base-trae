#!/usr/bin/env python3
"""Revert over-aggressive ternary regex corruption."""
import os
import re

ROOT = r'd:\dev\manufacturing-base-trae\frontend-vue\src'

TYPE = (
    r'(?:string|number|boolean|null|undefined|void|any|unknown|never|Date|'
    r'Record<[^>]+>|Array<[^>]+>|\{[^{}]*\}|\[\]|T|R|AxiosRequestConfig|'
    r'InternalAxiosRequestConfig|SelectOption|DataTableColumns<[^>]+>|'
    r'CashReceipt|Invoice|CustomsPaymentCertificate|ApprovalRecord|'
    r'CashReceiptDirection|CashReceiptFundType)'
)

STATEMENT_KW = r'(?:const|let|var|export|import|async|function|return|if|for|while|switch|try|class|interface|type|enum|//)'


def revert_content(text: str) -> str:
    original = text

    # Fix statement breaks: "value ? const foo" -> newline + const
    text = re.sub(rf' \? ({STATEMENT_KW})', r'\n\1', text)

    # Fix optional property: "actor? :" -> "actor?:"
    text = re.sub(r'(\w+)\? :', r'\1?:', text)

    # Fix type annotation spacing: "(error : unknown)" -> "(error: unknown)"
    text = re.sub(r'\(\s*(\w+)\s+:\s*', r'(\1: ', text)
    text = re.sub(r'\{\s*(\w+)\s+:\s*', r'{ \1: ', text)

    # Fix corrupted interface/type property chains iteratively
    prop_pattern = re.compile(
        rf'({TYPE})\s+\?\s+(\w+)\s+:\s+({TYPE})',
    )
    for _ in range(50):
        new_text = prop_pattern.sub(r'\1\n  \2: \3', text)
        if new_text == text:
            break
        text = new_text

    # Fix remaining "type ? field : type" with simpler types
    simple_prop = re.compile(
        r'([\w\[\]<>|&,\s{}?]+?)\s+\?\s+(\w+)\s+:\s+(string|number|boolean|null|undefined)\b',
    )
    for _ in range(50):
        new_text = simple_prop.sub(r'\1\n  \2: \3', text)
        if new_text == text:
            break
        text = new_text

    # Fix "comment?: string ? created_at : string" style optional + chain
    text = re.sub(
        r'(\?\:\s+\w+)\s+\?\s+(\w+)\s+:\s+(\w+)',
        r'\1\n  \2: \3',
        text,
    )

    return text


def main():
    count = 0
    for dirpath, _, filenames in os.walk(ROOT):
        for fn in filenames:
            if not fn.endswith(('.vue', '.ts', '.tsx')):
                continue
            fp = os.path.join(dirpath, fn)
            with open(fp, 'r', encoding='utf-8', errors='replace') as f:
                original = f.read()
            fixed = revert_content(original)
            if fixed != original:
                with open(fp, 'w', encoding='utf-8') as f:
                    f.write(fixed)
                count += 1
                print(f'REVERTED: {os.path.relpath(fp, ROOT)}')
    print(f'\nTotal reverted: {count}')


if __name__ == '__main__':
    main()
