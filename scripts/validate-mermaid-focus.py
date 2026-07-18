#!/usr/bin/env python3
"""Validate focus Mermaid diagrams using mermaid-cli."""
import re
import subprocess
import sys
import tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1] / "docs" / "架构设计"
NPX = r"D:\env\node\node-v24.14.0-win-x64\npx.cmd"
FOCUS_FILES = {
    "02-领域模型与数据流.md": ["5.0 端到端数据流向图"],
    "03-工序流程与业务逻辑.md": ["3.0 双源状态机架构"],
    "04-数据库设计.md": ["1.0 迁移依赖关系图"],
    "06-电力场景测试数据规范.md": ["6.0 验证流程图"],
}


def extract_blocks(path: Path) -> list[tuple[str, str, int]]:
    text = path.read_text(encoding="utf-8")
    blocks: list[tuple[str, str, int]] = []
    for m in re.finditer(r"```mermaid\n(.*?)```", text, re.DOTALL):
        body = m.group(1).strip()
        line = text[: m.start()].count("\n") + 1
        title = ""
        for i in range(line - 1, max(0, line - 15), -1):
            row = text.splitlines()[i] if i < len(text.splitlines()) else ""
            if row.startswith("###") or row.startswith("##"):
                title = row.lstrip("#").strip()
                break
        blocks.append((title, body, line))
    return blocks


def validate(body: str) -> tuple[bool, str]:
    with tempfile.NamedTemporaryFile("w", suffix=".mmd", delete=False, encoding="utf-8") as f:
        f.write(body)
        mmd = f.name
    out = Path(mmd).with_suffix(".svg")
    try:
        r = subprocess.run(
            [NPX, "-y", "@mermaid-js/mermaid-cli@11.4.0", "-i", mmd, "-o", str(out)],
            capture_output=True,
            text=True,
            timeout=180,
            shell=True,
        )
        if r.returncode == 0 and out.exists():
            return True, ""
        return False, (r.stderr or r.stdout or "render failed").strip()[:800]
    finally:
        Path(mmd).unlink(missing_ok=True)
        out.unlink(missing_ok=True)


def main() -> int:
    errors = 0
    for fname, titles in FOCUS_FILES.items():
        path = ROOT / fname
        for title, body, line in extract_blocks(path):
            if title not in titles:
                continue
            ok, msg = validate(body)
            status = "OK" if ok else "FAIL"
            print(f"[{status}] {fname}:{line} ({title})")
            if not ok:
                errors += 1
                print(msg)
    return 1 if errors else 0


if __name__ == "__main__":
    sys.exit(main())
