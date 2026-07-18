#!/usr/bin/env python3
"""Fix Mermaid blocks in docs/架构设计 for broad MD preview compatibility."""
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1] / "docs" / "架构设计"


def fix_block(body: str) -> str:
    body = body.replace(r"\n", "<br>")
    body = re.sub(r"-\.->\|([^|]+)\|", r'-. "\1" .->', body)
    body = re.sub(r"-->\|([^|]+)\|", r'-- "\1" -->', body)
    body = re.sub(r'subgraph\s+(\w+)\s*\["([^"]+)"\]', r"subgraph \1[\2]", body)
    return body


def fix_file(path: Path) -> bool:
    text = path.read_text(encoding="utf-8")
    changed = False

    def repl(m: re.Match) -> str:
        nonlocal changed
        new_body = fix_block(m.group(1))
        if new_body != m.group(1):
            changed = True
        return "```mermaid\n" + new_body + "```"

    new_text = re.sub(r"```mermaid\n(.*?)```", repl, text, flags=re.DOTALL)
    if changed:
        path.write_text(new_text, encoding="utf-8")
    return changed


def main() -> None:
    for path in sorted(ROOT.glob("*.md")):
        if fix_file(path):
            print(f"fixed: {path.name}")


if __name__ == "__main__":
    main()
