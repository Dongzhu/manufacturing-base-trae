import os
import re

root = r'd:\dev\manufacturing-base-trae\frontend-vue\src'

# 乱码映射表 - 根据上下文推断正确的字符
replacements = [
    # 常见的乱码模式
    ('?"', '"'),
    ('"?', '"'),
    ('?', ''),
    ('?/span>', '</span>'),
    ('?      ', ''),
    ('第一方', '第一页'),
    ('上一方', '上一页'),
    ('下一方', '下一页'),
    ('最后一方', '最后一页'),
    ('aria-label="第一页\n', 'aria-label="第一页"'),
    ('aria-label="上一页\n', 'aria-label="上一页"'),
    ('aria-label="下一页\n', 'aria-label="下一页"'),
    ('aria-label="最后一页\n', 'aria-label="最后一页"'),
    ('已发', '已选'),
    ('显全部', '显示全部'),
    ('输入库', '输入框'),
    ('总页面', '总页数'),
    ('总信息文本', '总信息文本'),
]

# 需要修复的文件列表
files_to_fix = [
    'components/LayoutDesigner.vue',
    'components/HtmlCodeEditor.vue',
    'components/PresetTemplateGallery.vue',
    'components/TemplateEditorBridge.vue',
    'components/ReportTemplateSelector.vue',
    'components/WorkflowActions.vue',
    'views/settings/SignatureManageView.vue',
    'views/contracts/ContractArchiveView.vue',
    'views/contracts/ContractEditorView.vue',
    'views/contracts/ContractScanView.vue',
    'views/finance/ProjectSettlementListView.vue',
    'views/finance/GoodsSettlementListView.vue',
    'views/finance/PurchaseInvoiceListView.vue',
    'views/finance/CashReceiptList.vue',
    'views/finance/InvoiceTemplateListView.vue',
    'views/finance/CustomsPaymentListView.vue',
]

fixed_count = 0
for rel_path in files_to_fix:
    fp = os.path.join(root, rel_path)
    if not os.path.exists(fp):
        print(f'SKIP (not found): {rel_path}')
        continue
    
    with open(fp, 'r', encoding='utf-8') as f:
        content = f.read()
    
    original = content
    
    # 应用所有替换
    for old, new in replacements:
        content = content.replace(old, new)
    
    # 移除剩余的乱码字符
    content = re.sub(r'', '', content)
    
    if content != original:
        with open(fp, 'w', encoding='utf-8') as f:
            f.write(content)
        changes = len(original) - len(content)
        print(f'FIXED ({changes} chars): {rel_path}')
        fixed_count += 1
    else:
        print(f'NO CHANGE: {rel_path}')

print(f'\nTotal files fixed: {fixed_count}')