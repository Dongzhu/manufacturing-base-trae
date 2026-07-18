import os
import re

src = "d:/dev/manufacturing-base-trae/frontend-vue/src"
# Fix patterns like '草稿'' -> '草稿' (double quote at end of string)
# Also fix '' -> '' where empty string has extra quote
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
            # Fix '' at end of string: text'' -> text'
            # Pattern: non-quote char followed by '' at or near end of string/expression
            # More specifically: x'' where x is the closing quote of a string literal
            c = re.sub(r"''(\s*[,)\]};])", r"'\1", c)
            # Also fix: '' -> '' at end of line (trailing double quote)
            c = re.sub(r"''(\s*)$", r"'\1", c, flags=re.MULTILINE)
            # Fix: '' at end of string in type annotations like 'warning''
            c = re.sub(r"''(\s*\|)", r"'\1", c)
            # Fix: ()'' -> ()
            c = re.sub(r"\)''", ")", c)
            # Fix: string followed by '' then ) like '/path'' )
            c = re.sub(r"''(\s*\))", r"\1", c)
            if c != o:
                with open(fp, "w", encoding="utf-8") as fh:
                    fh.write(c)
                fc += 1
                print(f + ": fixed")

print("Total files: " + str(fc))
