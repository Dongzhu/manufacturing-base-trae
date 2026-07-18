#!/usr/bin/env python3
"""Extract and validate Mermaid blocks from architecture docs."""
import re
import subprocess
import sys
import tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1] / "docs" / "架构设计"
FOCUS = {
    "02-领域模型与数据流.md": "九步工序数据流",
    "03-工序流程与业务逻辑.md": "状态机",
    "04-数据库设计.md": "迁移",
    "06-电力场景测试数据规范.md": "验证清单",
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


def validate_with_mmdc(body: str) -> tuple[bool, str]:
    npx = os.environ.get("NPX", "npx.cmd")
    with tempfile.NamedTemporaryFile("w", suffix=".mmd", delete=False, encoding="utf-8") as f:
        f.write(body)
        mmd = f.name
    out = Path(mmd).with_suffix(".svg")
    try:
        r = subprocess.run(
            ["npx", "-y", "@mermaid-js/mermaid-cli@11.4.0", "-i", mmd, "-o", str(out)],
            capture_output=True,
            text=True,
            timeout=120,
        )
        if r.returncode == 0:
            return True, ""
        return False, (r.stderr or r.stdout or "render failed").strip()[:500]
    except FileNotFoundError:
        return False, "npx not found"
    except subprocess.TimeoutExpired:
        return False, "timeout"
    finally:
        Path(mmd).unlink(missing_ok=True)
        out.unlink(missing_ok=True)


def main() -> int:
    errors = 0
    for path in sorted(ROOT.glob("*.md")):
        for title, body, line in extract_blocks(path):
            ok, msg = validate_with_mmdc(body)
            status = "OK" if ok else "FAIL"
            marker = ">>>" if path.name in FOCUS and any(k in title for k in FOCUS[path.name].split("/")) else "   "
            print(f"{marker} [{status}] {path.name}:{line} ({title or 'untitled'})")
            if not ok:
                errors += 1
                for row in msg.splitlines()[:8]:
                    print(f"       {row}")
    return 1 if errors else 0


if __name__ == "__main__":
    sys.exit(main())
