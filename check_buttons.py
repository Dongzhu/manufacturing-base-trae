import os
import re

core_views = [
    'views/project/ProjectListView.vue',
    'views/project/ProjectDetailView.vue',
    'views/purchase/PurchaseOrderListView.vue',
    'views/purchase/SupplierListView.vue',
    'views/purchase/MaterialListView.vue',
    'views/production/ProductionOrderListView.vue',
    'views/quality/QualityTemplateListView.vue',
    'views/logistics/SalesOrderListView.vue',
    'views/logistics/ShipmentListView.vue',
    'views/logistics/CustomerListView.vue',
]

root = r'd:\dev\manufacturing-base-trae\frontend-vue\src'

for view in core_views:
    fp = os.path.join(root, view)
    if not os.path.exists(fp):
        print(f'{view}: NOT FOUND')
        print()
        continue
    
    with open(fp, 'r', encoding='utf-8') as f:
        text = f.read()
    
    has_quaternary = 'quaternary' in text
    has_ghost = 'ghost' in text
    
    # 找按钮文字 - h() 函数形式
    buttons_h = re.findall(r"h\(NButton,\s*\{[^}]*\},\s*\(\)\s*=>\s*'([^']+)'\)", text)
    
    # 找模板中的按钮文字
    buttons_template = re.findall(r"<n-button[^>]*>([^<]+)</n-button>", text, re.IGNORECASE)
    buttons_template += re.findall(r"<NButton[^>]*>([^<]+)</NButton>", text)
    
    all_buttons = buttons_h + buttons_template
    
    print(f'{view}:')
    print(f'  quaternary: {has_quaternary}, ghost: {has_ghost}')
    print(f'  Buttons ({len(all_buttons)}): {all_buttons[:10]}')
    print()
