#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
Replace English strings with Chinese in test data SQL file
"""
import re

FILE = r'd:/dev/manufacturing-base-trae/database/test_data_to_run.sql'

# Replacements
REPLACEMENTS = [
    # Carriers
    ("'SF Express'", "'顺丰速运'"),
    ("'DHL'", "'中外运敦豪'"),
    ("'EMS'", "'中国邮政速递'"),
    # Signers
    ("'Mr. Wang'", "'王经理'"),
    ("'Mr. Li'", "'李经理'"),
    ("'Mr. Zhao'", "'赵经理'"),
    ("'Mr. Liu'", "'刘经理'"),
    ("'Mr. Chen'", "'陈经理'"),
    # Locations
    ("'Shenzhen Warehouse'", "'深圳仓库'"),
    ("'Guangzhou Hub'", "'广州转运中心'"),
    ("'Beijing Warehouse'", "'北京仓库'"),
    ("'Shanghai Warehouse'", "'上海仓库'"),
    ("'Hangzhou Hub'", "'杭州转运中心'"),
    # Remarks
    ("'First batch assembly completed'", "'首批装配完成'"),
    ("'Second batch assembly completed'", "'次批装配完成'"),
    ("'Final batch assembly completed'", "'终批装配完成'"),
    ("'First batch production'", "'首批生产完成'"),
    ("'Second batch production'", "'次批生产完成'"),
    ("'Final batch production'", "'终批生产完成'"),
    ("'Finished goods delivery'", "'成品出库配送'"),
    ("'Signed by customer'", "'客户已签收'"),
    ("'Delivery completed, customer signed'", "'配送完成，客户已签收'"),
    ("'Initial inspection passed'", "'首件检验合格'"),
    ("'Process inspection passed'", "'过程检验合格'"),
    ("'Final inspection passed'", "'终检合格'"),
    ("'Initial IQC passed'", "'来料首检合格'"),
    ("'Process IPQC passed'", "'制程巡检合格'"),
    ("'Final OQC passed'", "'出货检验合格'"),
    ("'Pre-shipment inspection'", "'发货前抽检合格'"),
    ("'Onsite quality acceptance'", "'现场质量验收'"),
    ("'Performance test passed'", "'性能测试通过'"),
    ("'Sample inspection passed'", "'抽检合格'"),
    ("'Aging test passed'", "'老化测试通过'"),
    ("'Passed'", "'合格'"),
    ("'Failed'", "'不合格'"),
    ("'pending'", "'待检'"),
    # Materials
    ("'Multi-layer PCB'", "'多层电路板'"),
    ("'Precision Housing'", "'精密铝合金外壳'"),
    ("'Power Module'", "'大功率电源模块'"),
    ("'Sensor Chip'", "'工业级传感芯片'"),
    ("'Cable Assembly'", "'标准线缆组件'"),
    # Approval comments
    ("'Delivery completed'", "'配送完成'"),
    ("'Sales order submitted for approval'", "'销售订单已提交审批'"),
    ("'Purchase order approved'", "'采购订单已审批'"),
    # Work reports
    ("'First phase production'", "'首批生产完成'"),
    ("'Second phase production'", "'次批生产完成'"),
    ("'Upgrade version production'", "'升级版本生产'"),
    ("'Components for upgrade'", "'升级所需元器件'"),
    ("'First integration batch'", "'首批集成完成'"),
    ("'Second integration batch'", "'次批集成完成'"),
    # Payments
    ("'Full payment received'", "'全款已收讫'"),
    # Batch lineage
    ("'Initial batch creation'", "'初始批次创建'"),
    ("'Split for outbound'", "'分批用于出库'"),
    # Verification SELECTs
    ("SELECT 'Goods Batches' as entity", "SELECT '商品批次' as entity"),
    ("SELECT 'Sales Orders' as entity", "SELECT '销售订单' as entity"),
    ("SELECT 'Purchase Orders' as entity", "SELECT '采购订单' as entity"),
    ("SELECT 'Production Orders' as entity", "SELECT '生产工单' as entity"),
    ("SELECT 'Work Reports' as entity", "SELECT '生产报工' as entity"),
    ("SELECT 'Quality Inspections' as entity", "SELECT '质量检验' as entity"),
    ("SELECT 'Outbound Orders' as entity", "SELECT '出库单据' as entity"),
    ("SELECT 'Inventory Transactions' as entity", "SELECT '库存事务' as entity"),
    ("SELECT 'Shipment Tracks' as entity", "SELECT '物流轨迹' as entity"),
    ("SELECT 'Delivery Confirmations' as entity", "SELECT '签收记录' as entity"),
    ("SELECT 'Approval Records' as entity", "SELECT '审批记录' as entity"),
    ("SELECT 'Traceability Events' as entity", "SELECT '追溯事件' as entity"),
    ("SELECT 'Batch Lineage Events' as entity", "SELECT '批次谱系' as entity"),
]

with open(FILE, 'r', encoding='utf-8') as f:
    content = f.read()

original = content
for old, new in REPLACEMENTS:
    if old in content:
        content = content.replace(old, new)
        print(f"Replaced: {old} -> {new}")

if content != original:
    with open(FILE, 'w', encoding='utf-8') as f:
        f.write(content)
    print(f"\nFile updated. {len(REPLACEMENTS)} replacements applied.")
else:
    print("No changes made.")
