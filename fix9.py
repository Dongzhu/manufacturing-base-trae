import os
import re

src = "d:/dev/manufacturing-base-trae/frontend-vue/src"
# Fix ternary expressions missing colon: xyz ': '' -> xyz : ''
# Pattern: ) ' or " at end, followed by ': '' (missing colon between ternary branches)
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
            # Fix: 'string': '' -> 'string' : '' (ternary missing colon)
            # Pattern: closing quote/backtick followed by ': '' 
            # This catches: text' : '' or text` : ''
            c = c.replace("': ''", " : ''")
            c = c.replace("`: ''", "` : ''")
            if c != o:
                with open(fp, "w", encoding="utf-8") as fh:
                    fh.write(c)
                m = o.count("': ''") + o.count("`: ''")
                total += m
                fc += 1
                print(f + ": " + str(m))

print("Total: " + str(total) + " in " + str(fc))
