import os
import re

core_files = [
    'views/project/ProjectListView.vue',
    'views/project/ProjectDetailView.vue',
    'views/project/BatchDetailView.vue',
    'views/purchase/PurchaseOrderListView.vue',
    'views/purchase/PurchaseOrderDetailView.vue',
    'views/purchase/SupplierListView.vue',
    'views/purchase/MaterialListView.vue',
    'views/production/ProductionOrderListView.vue',
    'views/production/ProductListView.vue',
    'views/production/ProductDetailView.vue',
    'views/quality/QualityTemplateListView.vue',
    'views/logistics/SalesOrderListView.vue',
    'views/logistics/ShipmentListView.vue',
    'views/logistics/CustomerListView.vue',
    'views/finance/InvoiceListView.vue',
    'views/finance/PaymentListView.vue',
    'views/field/FieldRecordListView.vue',
    'views/settings/UserListView.vue',
    'views/templates/CustomTemplateListView.vue',
    'components/EntityLinkagePanel.vue',
    'components/ProcessFlowTracker.vue',
    'components/ReportActions.vue',
    'components/ContractRelatedPanel.vue',
    'views/contracts/ContractHubView.vue',
    'components/WorkContextBar.vue',
]

root = r'd:\dev\manufacturing-base-trae\frontend-vue\src'

for rel_path in core_files:
    fp = os.path.join(root, rel_path)
    if not os.path.exists(fp):
        print(f'SKIP (not found): {rel_path}')
        continue
    
    with open(fp, 'r', encoding='utf-8') as f:
        content = f.read()
    
    original = content
    
    # 1. 替换 h() 函数中的 quaternary: true -> ghost: true, size: 'small'
    # 模式: quaternary: true, type: 'xxx'
    content = re.sub(
        r"quaternary:\s*true,\s*type:\s*'([^']+)'",
        r"ghost: true, size: 'small', type: '\1'",
        content
    )
    
    # 模式: quaternary: true （没有type的）
    content = re.sub(
        r"quaternary:\s*true(?![^}]*size:)",
        r"ghost: true, size: 'small'",
        content
    )
    
    # 2. 替换模板中的 quaternary -> ghost （模板写法）
    # 模式: <NButton quaternary type="xxx"
    content = re.sub(
        r'<NButton\s+quaternary(\s+type="([^"]*)")?',
        lambda m: f'<NButton ghost size="small" type="{m.group(2)}"' if m.group(2) else '<NButton ghost size="small"',
        content
    )
    
    # 模式: <n-button quaternary
    content = re.sub(
        r'<n-button\s+quaternary(\s+type="([^"]*)")?',
        lambda m: f'<n-button ghost size="small" type="{m.group(2)}"' if m.group(2) else '<n-button ghost size="small"',
        content,
        flags=re.IGNORECASE
    )
    
    if content != original:
        with open(fp, 'w', encoding='utf-8') as f:
            f.write(content)
        # 统计修改数量
        count = content.count('ghost: true') + content.count('ghost size=')
        print(f'MODIFIED ({count} buttons): {rel_path}')
    else:
        print(f'NO CHANGE: {rel_path}')

print('\nDone!')
