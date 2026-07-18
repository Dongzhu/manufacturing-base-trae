import re

fp = r'd:\dev\manufacturing-base-trae\frontend-vue\src\components\PagePaginator.vue'

with open(fp, 'r', encoding='utf-8') as f:
    content = f.read()

# 显示乱码上下文
print('=== Corrupted sections ===')
for i, line in enumerate(content.split('\n'), 1):
    if '�' in line or '�?' in line:
        print(f'L{i}: {repr(line[:120])}')
