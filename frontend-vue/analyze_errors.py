import re
from collections import Counter

with open('tsc_out.txt', encoding='utf-8') as f:
    lines = f.read().splitlines()

errs = [l for l in lines if 'error TS' in l and 'contracts' not in l and 'src/api/contract.ts' not in l]

# TS2344 types
print("=== TS2344 Types failing Record<string, unknown> constraint ===")
ts2344 = [l for l in errs if 'error TS2344' in l]
types = []
for l in ts2344:
    m = re.search(r"Type '(\w+)' does not satisfy", l)
    if m:
        types.append(m.group(1))
for k, v in Counter(types).most_common():
    print(f"{v:3d} {k}")

print("\n=== TS2740 RowData missing properties (with file:line) ===")
ts2740 = [l for l in errs if 'error TS2740' in l]
for l in ts2740:
    # Extract the array type
    m = re.search(r"value: (\w+)\[\]", l)
    if m:
        print(l.split(':')[0] + ':' + l.split(':')[1], '->', m.group(1))

print("\n=== TS2304 Cannot find name ===")
ts2304 = [l for l in errs if 'error TS2304' in l]
for l in ts2304:
    print(l)
