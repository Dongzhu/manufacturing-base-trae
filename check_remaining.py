import os

root = r'd:\dev\manufacturing-base-trae\frontend-vue\src'

files = [
    'components/LayoutDesigner.vue',
    'views/settings/SignatureManageView.vue',
    'views/contracts/ContractArchiveView.vue',
    'views/finance/ProjectSettlementListView.vue',
]

for rel_path in files:
    fp = os.path.join(root, rel_path)
    if not os.path.exists(fp):
        continue
    
    with open(fp, 'r', encoding='utf-8') as f:
        content = f.read()
    
    print(f'\n=== {rel_path} ===')
    for i, line in enumerate(content.split('\n'), 1):
        if '' in line or '?' in line:
            # 显示上下文
            print(f'L{i}: {repr(line[:100])}')