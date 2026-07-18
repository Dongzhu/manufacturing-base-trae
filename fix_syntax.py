import os
import re

root = r'd:\dev\manufacturing-base-trae\frontend-vue\src'

# 需要修复的文件列表
files_to_fix = [
    'views/finance/ProjectSettlementListView.vue',
    'views/finance/GoodsSettlementListView.vue',
    'views/finance/PurchaseInvoiceListView.vue',
    'views/finance/CashReceiptList.vue',
    'views/finance/InvoiceTemplateListView.vue',
    'views/finance/CustomsPaymentListView.vue',
    'views/contracts/ContractArchiveView.vue',
    'views/contracts/ContractEditorView.vue',
    'views/contracts/ContractScanView.vue',
    'views/settings/SignatureManageView.vue',
    'components/LayoutDesigner.vue',
    'components/HtmlCodeEditor.vue',
    'components/PresetTemplateGallery.vue',
    'components/TemplateEditorBridge.vue',
    'components/ReportTemplateSelector.vue',
    'components/WorkflowActions.vue',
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
    
    # 修复 || 运算符变成空格的问题
    # 模式: 变量或表达式后面跟着空格然后是另一个变量
    # 例如: "r.total_amount  0" 应该是 "r.total_amount ?? 0" 或 "r.total_amount || 0"
    
    # 常见的损坏模式
    patterns = [
        # ?? 运算符
        (r'\b(\w+(\.\w+)*|\w+\.\w+)\s+\b(\d+|null|undefined|\'[^\']*\'|"[^"]*")\b', r'\1 ?? \3'),
        # || 运算符在条件表达式中
        (r'e instanceof Error\s+e\.message\s+\'[^\']*\'', 'e instanceof Error ? e.message : \'加载失败\''),
        (r'e instanceof Error\s+e\.message\s+"[^\"]*"', 'e instanceof Error ? e.message : "加载失败"'),
    ]
    
    for pattern, replacement in patterns:
        content = re.sub(pattern, replacement, content)
    
    # 移除剩余的乱码字符（替换成空格或合适的字符）
    content = content.replace('', '')
    
    # 修复常见的损坏字符串
    replacements = [
        ('发票', '发票号'),
        ('搜索发票客户名称', '搜索发票号、客户名称'),
        ('已选{{ checkedRowKeys.length }} ', '已选 {{ checkedRowKeys.length }} 项'),
        ('项目"为结算单位', '"项目"为结算单位'),
        ('结算总金额/div>', '结算总金额</div>'),
        ('已开票金额/div>', '已开票金额</div>'),
        ('待开票金额/div>', '待开票金额</div>'),
        ('已付款金额/div>', '已付款金额</div>'),
        ('条数据/NButton', '条数据</NButton>'),
        ('暂 无项目结算记录', '暂无项目结算记录'),
        (' 请输入客户名称 />', '请输入客户名称" />'),
        ('简要说 明业务内容 />', '简要说明业务内容" />'),
    ]
    
    for old, new in replacements:
        content = content.replace(old, new)
    
    if content != original:
        with open(fp, 'w', encoding='utf-8') as f:
            f.write(content)
        print(f'FIXED: {rel_path}')
        fixed_count += 1
    else:
        print(f'NO CHANGE: {rel_path}')

print(f'\nTotal files fixed: {fixed_count}')