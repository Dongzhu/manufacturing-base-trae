#!/usr/bin/env python3
"""Fix widespread encoding/syntax corruption in frontend-vue source files."""
import os
import re

ROOT = r'd:\dev\manufacturing-base-trae\frontend-vue\src'

# Literal string / HTML fixes (order matters — longer patterns first)
LITERAL_REPLACEMENTS = [
    # Broken HTML closing tags
    ('结算总金额/div>', '结算总金额</div>'),
    ('已开票金额/div>', '已开票金额</div>'),
    ('待开票金额/div>', '待开票金额</div>'),
    ('已付款金额/div>', '已付款金额</div>'),
    ('条数据/NButton>', '条数据</NButton>'),
    ('销项发货/NButton>', '销项发票</NButton>'),
    ('登记海关缴款条/NButton>', '登记海关缴款书</NButton>'),
    ('批量开户/NButton>', '批量开票</NButton>'),
    ('海关缴款条/ 外币发票', '海关缴款书 / 外币发票'),
    ('进口货物海关缴款书登记与进口增值税抵扣、外币发票管理/p>', '进口货物海关缴款书登记与进口增值税抵扣、外币发票管理</p>'),
    ('海关缴款条', '海关缴款书'),
    ('缴款书号规', '缴款书号码'),
    ('凭证号规', '凭证号'),
    ('号规', '号码'),
    ('凭证金', '凭证号'),
    ('创建议', '创建人'),
    ('原产品', '原产国'),
    ('可抗', '可选'),
    ('交易流水印', '交易流水号'),
    ('银行流水印', '银行流水号'),
    ('外币发票已登录', '外币发票已登记'),
    ('已作日', '已作废'),
    ('已记录', '已记账'),
    ('已驳回', '已驳回'),
    ('已提交审核', '已提交审核'),
    ('货物结算发票已创建', '货物结算发票已创建'),
    ('请输入大写0 的金额', '请输入大于 0 的金额'),
    ('确认撤销抵扣减', '确认撤销抵扣？'),
    ('记账后将生成凭证号', '记账后将生成凭证号'),
    ('作废后不可恢复制', '作废后不可恢复'),
    ('已批量提供', '已批量提交'),
    ('批量开户', '批量开票'),
    ('搜索发票客户名称', '搜索发票号、客户名称'),
    ('搜索单据源/', '搜索单据号 /'),
    ('请输入模板编辑', '请输入模板编码'),
    ('外国发票需要填写国家代表', '外国发票需要填写国家代码'),
    ('员工编号或身份证金', '员工编号或身份证号'),
    ('如：质量负责人签收', '如：质量负责人签名'),
    ('合同标的简单', '合同标的描述'),
    ('请填写销毁原因（依据档案管理规范，销毁需记录原因不', '请填写销毁原因（依据档案管理规范，销毁需记录原因）'),
    ('全宗', '全宗号'),
    ('输入全局 CSS，如下section', '输入全局 CSS，如 .section'),
    ('暂 无项目结算记录', '暂无项目结算记录'),
    ('label="状态 style=', 'label="状态" style='),
    ('发票,', '发票号",'),
    ("title: '发票,", "title: '发票号',"),
    ('已选{{ checkedRowKeys.length }} ', '已选 {{ checkedRowKeys.length }} 项'),
    ('已选择 <b>{{ checkedRowKeys.length }}</b> /span>', '已选择 <b>{{ checkedRowKeys.length }}</b> 项</span>'),
    ('<!-- 批量操作日-->', '<!-- 批量操作栏 -->'),
    ('<!-- 筛选条款-->', '<!-- 筛选条件 -->'),
    ('// 筛选条款', '// 筛选条件'),
    ('// 表格多个', '// 表格多选'),
    ('// 创建海关缴款书表人', '// 创建海关缴款书表单'),
    ('NFormItem label="往来单位名称 required>', 'NFormItem label="往来单位名称" required>'),
    ('NFormItem label="交易流水印>', 'NFormItem label="交易流水号">'),
    ('subtitle="搜索发票', 'placeholder="搜索发票'),
]

# Regex-based fixes
def fix_content(text: str) -> str:
    original = text

    for old, new in LITERAL_REPLACEMENTS:
        text = text.replace(old, new)

    # Remove replacement char U+FFFD where it corrupts text
    text = text.replace('\ufffd', '')

    # Fix unclosed single-quoted Chinese strings: '中文) or '中文\n
    text = re.sub(r"'([\u4e00-\u9fff][^'\n]{0,30})\)", r"'\1')", text)
    text = re.sub(r"'([\u4e00-\u9fff][^'\n]{0,30})\n", r"'\1'\n", text)
    text = re.sub(r"'([\u4e00-\u9fff][^'\n]{0,30}),", r"'\1',", text)

    # Fix unclosed placeholder="..." attributes ending with />
    text = re.sub(
        r'placeholder="([\u4e00-\u9fff][^"\n]{0,40}) />',
        r'placeholder="\1" />',
        text,
    )
    # placeholder="..." missing quote before newline + attribute
    text = re.sub(
        r'placeholder="([\u4e00-\u9fff][^"\n]{0,40})\n(\s+(?:clearable|:min|:precision|style|@))',
        r'placeholder="\1"\n\2',
        text,
    )

    # Fix ternary: `expr  value : other` -> `expr ? value : other`
    # Pattern: comparison or identifier followed by spaces then value before `:`
    text = re.sub(
        r"(\w[\w.'\"]*)\s{2,}((?:'[^']*'|\"[^\"]*\"|\`[^\`]*\`|[^\s:?][^\n:]{0,80}))\s*:\s*",
        r"\1 ? \2 : ",
        text,
    )

    # Fix nullish coalescing in template literals: `.toFixed(2) : '-'}`
    text = re.sub(
        r'(\w+\([^)]+\))\s*:\s*([\'"]-?[\'"])\}',
        r'\1 ?? \2}',
        text,
    )
    # Actually the pattern is `r.dutiable_value.toFixed(2) : '-'` should be ternary
    text = re.sub(
        r'`¥\$\{(\w+\.\w+)\.toFixed\(2\)\s*:\s*([\'"][^\'"]*[\'"])\}`',
        r'`¥${\1 != null ? \1.toFixed(2) : \2}`',
        text,
    )

    # Fix h() ternary: `condition  h(` -> `condition ? h(`
    text = re.sub(
        r"(=== '[^']+'|=== \"[^\"]+\"|> 0|\.length > 0)\s{2,}(h\()",
        r"\1 ? \2",
        text,
    )
    text = re.sub(
        r"(b\.action === 'edit')\s+(h\()",
        r"\1 ? \2",
        text,
    )

    # Fix voucher template literal
    text = re.sub(r'`\$\{Date\.now\(\)\}`', r'`PZ-${Date.now()}`', text)
    text = re.sub(r'`\$\{Date\.now\(\)\}`', r'`PZ-${Date.now()}`', text)
    text = re.sub(r'`[^`]*\$\{Date\.now\(\)\}`', r'`PZ-${Date.now()}`', text)

    # Fix modal title ternary
    text = re.sub(
        r"formMode === 'create'\s+\(direction === 'receivable'\s+'([^']+)'\s*:\s*'([^']+)'\)",
        r"formMode === 'create' ? (direction === 'receivable' ? '\1' : '\2')",
        text,
    )

    # Fix fundType ?? 'goods'
    text = re.sub(
        r':value="fundType\s+\'goods\'"',
        r':value="fundType ?? \'goods\'"',
        text,
    )

    # Fix typeof ternary
    text = re.sub(
        r"typeof formData\.value\.receipt_date === 'number'\s+new Date",
        r"typeof formData.value.receipt_date === 'number' ? new Date",
        text,
    )

    # Fix dialog content missing quotes
    text = re.sub(
        r"content: '([^']*?)记账\?, positiveText:",
        r"content: '\1记账？', positiveText:",
        text,
    )
    text = re.sub(
        r"content: '([^']*?)恢复制, positiveText:",
        r"content: '\1恢复。', positiveText:",
        text,
    )

    # Fix subtitle garbled quotes
    text = re.sub(
        r"subtitle='项目\"为结算单位",
        r"subtitle='以\"项目\"为结算单位",
        text,
    )
    text = re.sub(
        r'本系统支付项目结算"货物结算"',
        r'本系统支持\"项目结算\"与\"货物结算\"',
        text,
    )
    text = re.sub(
        r'本页面仅展示"项目标开票记录',
        r'本页面仅展示\"项目\"维度开票记录',
        text,
    )
    text = re.sub(
        r'货物结算管理</NButton>',
        r'货物结算管理</NButton>',
        text,
    )

    # Fix percentage ternary: totalAmount  ((x / totalAmount)
    text = re.sub(
        r'\{\{\s*totalAmount\s+\(\(',
        r'{{ totalAmount ? ((',
        text,
    )

    # Fix {{ direction === 'receivable'  '新增收款'
    text = re.sub(
        r"\{\{\s*direction === 'receivable'\s+'([^']+)'\s*:\s*'([^']+)'\s*\}\}",
        r"{{ direction === 'receivable' ? '\1' : '\2' }}",
        text,
    )

    # Fix moreBtns spread ternary
    text = re.sub(
        r'\.\.\.\(moreBtns\.length > 0\s+\[',
        r'...(moreBtns.length > 0 ? [',
        text,
    )

    # Fix title broken string in columns
    text = re.sub(
        r"title: '发票,\n",
        r"title: '发票号',\n",
        text,
    )
    text = re.sub(
        r"title: '发票[^\n]*\n",
        lambda m: "title: '发票号',\n" if '发票' in m.group(0) and '发票号' not in m.group(0) else m.group(0),
        text,
    )

    return text


def main():
    fixed_files = []
    for dirpath, _, filenames in os.walk(ROOT):
        for fn in filenames:
            if not fn.endswith(('.vue', '.ts')):
                continue
            fp = os.path.join(dirpath, fn)
            with open(fp, 'r', encoding='utf-8', errors='replace') as f:
                original = f.read()
            fixed = fix_content(original)
            if fixed != original:
                with open(fp, 'w', encoding='utf-8') as f:
                    f.write(fixed)
                rel = os.path.relpath(fp, ROOT)
                fixed_files.append(rel)
                print(f'FIXED: {rel}')
    print(f'\nTotal: {len(fixed_files)} files')


if __name__ == '__main__':
    main()
