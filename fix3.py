import os

src = "d:/dev/manufacturing-base-trae/frontend-vue/src"
total = 0
fc = 0

for root, dirs, files in os.walk(src):
    for f in files:
        if f.endswith((".ts", ".vue")):
            fp = os.path.join(root, f)
            with open(fp, "r", encoding="utf-8") as fh:
                c = fh.read()
            o = c
            c = c.replace("from ''", "from '")
            if c != o:
                with open(fp, "w", encoding="utf-8") as fh:
                    fh.write(c)
                m = o.count("from ''")
                total += m
                fc += 1
                print(f + ": " + str(m))

print("Total: " + str(total) + " in " + str(fc))
