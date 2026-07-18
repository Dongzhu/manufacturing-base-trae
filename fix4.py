import os
import re

src = "d:/dev/manufacturing-base-trae/frontend-vue/src"
# Pattern: return ' at end of line (truncated - should be return '' or return 'something')
# Also: return ' followed by newline and then just closing
total = 0
fc = 0

for root, dirs, files in os.walk(src):
    for f in files:
        if f.endswith((".ts", ".vue")):
            fp = os.path.join(root, f)
            try:
                with open(fp, "r", encoding="utf-8") as fh:
                    lines = fh.readlines()
            except:
                continue
            changed = False
            new_lines = []
            for line in lines:
                stripped = line.rstrip("\n\r")
                # Fix: return ' at end of line with no closing quote on same line
                # Pattern: line ends with return ' (just the opening quote, no content, no closing)
                if re.match(r".*return\s+'$", stripped):
                    # Check if next line is just }
                    new_lines.append(stripped + "'\n")
                    changed = True
                    continue
                # Fix: line has return ' but no matching closing ' before line end
                # e.g., return '<p style=...>...'
                # Count quotes - odd number means truncated
                # Actually, let me just look for patterns like: return ' with text but no closing quote before newline
                # Pattern: contains return ' but the string literal is not properly closed
                new_lines.append(line)
            if changed:
                with open(fp, "w", encoding="utf-8") as fh:
                    fh.writelines(new_lines)
                fc += 1
                print(f + ": fixed truncated returns")

print("Total files fixed: " + str(fc))
