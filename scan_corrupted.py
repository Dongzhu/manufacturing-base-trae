import os
import re

root = r'd:\dev\manufacturing-base-trae\frontend-vue\src'

corrupted_files = []

for dirpath, dirnames, filenames in os.walk(root):
    for fn in filenames:
        if fn.endswith(('.vue', '.ts', '.js', '.tsx', '.jsx')):
            fp = os.path.join(dirpath, fn)
            try:
                with open(fp, 'r', encoding='utf-8') as f:
                    content = f.read()
                if '�' in content or '�?' in content:
                    count = content.count('�') + content.count('�?')
                    corrupted_files.append((fp, count))
            except Exception as e:
                print(f'Error reading {fp}: {e}')

print(f'Found {len(corrupted_files)} files with corrupted characters:')
for fp, count in sorted(corrupted_files, key=lambda x: -x[1]):
    rel = fp.replace(root + '\\', '')
    print(f'  {count} chars: {rel}')
