import os
import re

src = "d:/dev/manufacturing-base-trae/frontend-vue/src"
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
                orig = line
                # Fix: value: ' at end of line (should be value: '')
                # But NOT: value: 'something'
                line = re.sub(r"(\w+):\s+'(\s*[)\]},/])", r"\1: ''\2", line)
                # Fix: ?? ' followed by ) } ] ,
                line = re.sub(r"\?\?\s+'([)\]},])", r"?? ''\1", line)
                # Fix: .replace(pattern, ') -> .replace(pattern, '')
                line = re.sub(r"\.replace\(([^,]+),\s+'([)\]}])", r".replace(\1, ''\2", line)
                # Fix: return ' at line end with no content (should be return '')
                line = re.sub(r"return\s+'(\s*[)\]}])", r"return ''\1", line)
                # Fix: id: ' at line end
                line = re.sub(r"\bid:\s+'(\s*[)\]},])", r"id: ''\1", line)
                # Fix: ' x (ternary like ? 'xxx' : '') -> 'xxx' : ''
                line = re.sub(r"\?\s+'(\s*:\s*)", r"? ''\1", line)
                # Fix: || ' at end of line/expression
                line = re.sub(r"\|\|\s+'(\s*[)\]},])", r"|| ''\1", line)
                if line != orig:
                    changed = True
                new_lines.append(line)
            if changed:
                with open(fp, "w", encoding="utf-8") as fh:
                    fh.writelines(new_lines)
                fc += 1
                print(f + ": fixed")

print("Total files: " + str(fc))
