import re

filepath = r'd:\dev\manufacturing-base-trae\frontend-vue\src\api\demo\seed-data.ts'

with open(filepath, 'r', encoding='utf-8') as f:
    text = f.read()

original = text

# 修复 tags: '中文', '中文',  -> tags: ['中文', '中文'],
text = re.sub(r"tags:\s*'([^']+)',\s*'([^']+)',", r"tags: ['\1', '\2'],", text)

# 修复 video-power-grid-data.ts
filepath2 = r'd:\dev\manufacturing-base-trae\frontend-vue\src\api\demo\video-power-grid-data.ts'
with open(filepath2, 'r', encoding='utf-8') as f:
    text2 = f.read()

original2 = text2
text2 = re.sub(r"tags:\s*'([^']+)',\s*'([^']+)',", r"tags: ['\1', '\2'],", text2)

if text != original:
    with open(filepath, 'w', encoding='utf-8') as f:
        f.write(text)
    print('Fixed seed-data.ts')
else:
    print('No changes to seed-data.ts')

if text2 != original2:
    with open(filepath2, 'w', encoding='utf-8') as f:
        f.write(text2)
    print('Fixed video-power-grid-data.ts')
else:
    print('No changes to video-power-grid-data.ts')
