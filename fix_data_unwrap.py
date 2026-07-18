import os
import re

root = r'd:\dev\manufacturing-base-trae\frontend-vue\src'

# 需要修复的模式
patterns = [
    (r'\.data\?\.items', '.items'),
    (r'\.data\.items', '.items'),
    (r'\.data\?\.total', '.total'),
    (r'\.data\.total', '.total'),
    (r'\.data\?\.code', '.code'),
    (r'\.data\.code', '.code'),
]

files_to_check = []
for dirpath, dirnames, filenames in os.walk(root):
    for fn in filenames:
        if fn.endswith(('.vue', '.ts')):
            fp = os.path.join(dirpath, fn)
            try:
                with open(fp, 'r', encoding='utf-8') as f:
                    content = f.read()
                if any('.data.items' in content or '.data?.items' in content for _ in [1]):
                    files_to_check.append(fp)
            except:
                pass

print(f'Found {len(files_to_check)} files to check')

fixed_count = 0
for fp in files_to_check:
    with open(fp, 'r', encoding='utf-8') as f:
        content = f.read()
    
    original = content
    for old, new in patterns:
        content = re.sub(old, new, content)
    
    if content != original:
        with open(fp, 'w', encoding='utf-8') as f:
            f.write(content)
        rel = fp.replace(root + '\\', '')
        print(f'FIXED: {rel}')
        fixed_count += 1

print(f'\nTotal files fixed: {fixed_count}')