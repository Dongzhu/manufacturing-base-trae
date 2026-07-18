import os
import re

src = "d:/dev/manufacturing-base-trae/frontend-vue/src"
# Find lines with odd number of single quotes (unclosed string literals)
issues = []

for root, dirs, files in os.walk(src):
    for f in files:
        if f.endswith((".ts", ".vue")):
            fp = os.path.join(root, f)
            try:
                with open(fp, "r", encoding="utf-8") as fh:
                    lines = fh.readlines()
            except:
                continue
            for i, line in enumerate(lines, 1):
                stripped = line.rstrip("\n\r")
                # Skip comment lines
                if stripped.strip().startswith("//") or stripped.strip().startswith("*"):
                    continue
                # Count single quotes (simplified - not perfect but catches obvious issues)
                # Exclude template literals with backticks
                if "`" in stripped:
                    continue
                count = stripped.count("'")
                # Odd number of quotes on a line often means truncated string
                # But also check for patterns that legitimately have odd quotes
                # Skip lines with // (comments after code)
                code_part = stripped.split("//")[0] if "//" in stripped else stripped
                code_count = code_part.count("'")
                if code_count % 2 != 0:
                    issues.append((fp.replace(src + "/", ""), i, code_part.strip()))

print("Lines with potentially unmatched quotes:")
for fp, line_num, content in issues:
    print(f"  {fp}:{line_num}: {content[:80]}")

print(f"\nTotal: {len(issues)} potential issues")
