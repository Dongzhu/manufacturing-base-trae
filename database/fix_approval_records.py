#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
Fix approval_records VALUES to include approval_type
Current: ('APR-XXX', 'entity_type', 'entity_id', 'status', @admin_user_id, 'comment', @now)
Target:  ('APR-XXX', 'entity_type', 'entity_id', 'approval_type', 'status', @admin_user_id, 'comment', @now)
We need to derive approval_type from entity_type or from status.
"""
import re

FILE = r'd:/dev/manufacturing-base-trae/database/test_data_to_run.sql'

with open(FILE, 'r', encoding='utf-8') as f:
    content = f.read()

# Map entity_type to a default approval_type
ENTITY_TO_APPROVAL_TYPE = {
    'sales_order': '销售订单审批',
    '生产': '生产启动',
    'shipment': '发货审批',
    'purchase': '采购审批',
    'contract': '合同审批',
    'invoice': '发票审批',
    'payment': '付款审批',
    'production_order': '生产工单审批',
    'project': '项目审批',
}

pattern = re.compile(
    r"\('(APR-[\d\-A-Z]+)',\s*'([^']+)',\s*'([^']+)',\s*'([^']*)',\s*(@admin_user_id),\s*('(?:[^']|'')*'),\s*(@now)\)([,;])"
)

def repl(m):
    apr_id = m.group(1)
    entity_type = m.group(2)
    entity_id = m.group(3)
    status = m.group(4)
    approver_id = m.group(5)
    comment = m.group(6)
    now = m.group(7)
    term = m.group(8)
    approval_type = ENTITY_TO_APPROVAL_TYPE.get(entity_type, '通用审批')
    return f"('{apr_id}', '{entity_type}', '{entity_id}', '{approval_type}', '{status}', {approver_id}, {comment}, {now}){term}"

new_content, count = pattern.subn(repl, content)
print(f"Replaced {count} approval_records VALUES rows")

with open(FILE, 'w', encoding='utf-8') as f:
    f.write(new_content)
