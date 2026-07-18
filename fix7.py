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
                    c = fh.read()
            except:
                continue
            o = c

            # Fix: ref(') -> ref('')  (empty string init truncated)
            c = c.replace("ref(')", "ref('')")

            # Fix: '': ' -> ': ' (double quote before colon in object key-value)
            # Only in type annotations like 'Content-Type': '
            c = c.replace("'': '", "': '")

            # Fix: import('./preview') -> import('./preview')
            c = c.replace("import(''./preview')", "import('./preview')")

            # Fix: ?? '}' -> ?? ''}  (empty string in template literal)
            c = c.replace("?? '}", "?? ''}")

            # Fix: ?? '  -> ?? ''  (empty string after ?? at end of expression)
            c = re.sub(r"\?\?\s+'(\s*[)\]},;])", r"?? ''\1", c)

            # Fix: join(') -> join('')  (empty separator)
            c = c.replace(".join(')", ".join('')")

            # Fix: .replace(x, ') -> .replace(x, '')  (empty replacement string)
            c = re.sub(r"\.replace\(([^,]+),\s+'(\s*[)])\)", r".replace(\1, ''\2)", c)

            # Fix: includes(x ?? ') -> includes(x ?? '')
            c = re.sub(r"includes\(([^)]+)\?\?\s+'\)", r"includes(\1 ?? '')", c)

            # Fix: value: ' (end of line, should be value: '')
            c = re.sub(r":\s+'$", "': ''", c, flags=re.MULTILINE)

            if c != o:
                with open(fp, "w", encoding="utf-8") as fh:
                    fh.write(c)
                fc += 1
                print(f + ": fixed")

print("Total files: " + str(fc))
