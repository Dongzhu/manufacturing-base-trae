#!/usr/bin/env python3
"""
将测试数据SQL中所有英文项目名/字段名/客户名等替换为中文
"""
import re

# 项目名称和客户的翻译
TRANSLATIONS = {
    # 项目名称
    'Smart Controller Production Project': '智能控制器生产项目',
    'Industrial Sensor Terminal Project': '工业传感器终端项目',
    'Smart Controller Upgrade Project': '智能控制器升级项目',
    'Industrial IoT Platform Project': '工业物联网平台项目',
    'Power Module Project': '电源模块开发项目',
    'Sensor Network System': '传感器网络系统',
    'Cable Assembly Project': '线缆组装项目',
    'Housing Assembly Project': '外壳组装项目',
    'Circuit Board Project': '电路板生产项目',
    'Control System Integration': '控制系统集成项目',

    # 客户名
    'Beijing Technology Co.': '北京科技有限公司',
    'Guangzhou Smart Manufacturing': '广州智能制造有限公司',

    # 物料名
    'Smart Controller V3': '智能控制器V3',
    'IoT Smart Controller': '物联网智能控制器',
    'Sensor Terminal Controller': '传感器终端控制器',
    'Smart Controller Upgrade': '智能控制器升级版',
    'Power Module Smart Controller': '电源模块智能控制器',
    'Sensor Network Controller': '传感器网络控制器',
    'Cable Assembly Controller': '线缆组装控制器',
    'Housing Controller': '外壳控制器',
    'Circuit Board Controller': '电路板控制器',
    'Integrated Control System': '集成控制系统',

    # 合同标题
    'Smart Controller Supply Contract': '智能控制器供货合同',
    'Sensor Terminal Supply Contract': '传感器终端供货合同',
    'Controller Upgrade Contract': '控制器升级合同',
    'IoT Platform Supply Contract': '物联网平台供货合同',
    'Power Module Supply Contract': '电源模块供货合同',
    'Sensor Network Contract': '传感器网络合同',
    'Cable Assembly Supply Contract': '线缆组装供货合同',
    'Housing Assembly Contract': '外壳组装合同',
    'Circuit Board Supply Contract': '电路板供货合同',
    'Control System Integration Contract': '控制系统集成合同',

    # 订单备注
    'Smart Controller Batch Order': '智能控制器批量订单',
    'Sensor Terminal Order': '传感器终端订单',
    'Controller Upgrade Order': '控制器升级订单',
    'IoT Platform Order': '物联网平台订单',
    'Power Module Order': '电源模块订单',
    'Sensor Network Order': '传感器网络订单',
    'Cable Assembly Order': '线缆组装订单',
    'Housing Assembly Order': '外壳组装订单',
    'Circuit Board Order': '电路板订单',
    'Control System Integration Order': '控制系统集成订单',

    # 采购备注
    'Electronic Components Procurement': '电子元器件采购',
    'Sensor Components Procurement': '传感器元器件采购',
    'Controller Components': '控制器元器件',
    'IoT Components': '物联网元器件',
    'Power Components': '电源元器件',
    'Sensor Components': '传感器元器件',
    'Cable Materials': '线缆材料',
    'Housing Materials': '外壳材料',
    'PCB Materials': 'PCB板材料',
    'System Components': '系统元器件',

    # 生产备注
    'Smart Controller Production': '智能控制器生产',
    'Sensor Terminal Production': '传感器终端生产',
    'Controller Upgrade Production': '控制器升级生产',
    'IoT Terminal Production': '物联网终端生产',
    'Power Module Production': '电源模块生产',
    'Sensor Network Production': '传感器网络生产',
    'Cable assembly scheduled': '线缆组装排程',
    'Housing production': '外壳生产',
    'Circuit board production': '电路板生产',
    'Control system integration': '控制系统集成',

    # 质检备注
    'Incoming inspection passed': '来料检验合格',
    'Production QC passed with minor defects': '生产质检通过，少量瑕疵',
    'Final inspection passed': '终检合格',
    'Components inspection passed': '元器件检验合格',
    'Mid-production QC': '生产过程质检',
    'Materials inspection passed': '材料检验合格',
    'Final inspection passed': '终检合格',

    # 出库备注
    'Finished goods outbound': '成品出库',
    'Partial delivery': '部分发货',
    'Full delivery completed': '完成全部发货',
    'Full delivery': '完成发货',

    # 配送地址
    'Beijing Warehouse': '北京仓库',
    'Customer Address': '客户地址',
    'Beijing Hub': '北京转运中心',

    # 配送状态
    'Package picked up': '包裹已揽收',
    'Departed origin facility': '离开始发地',
    'Delivered to customer': '已送达客户',

    # 签收备注
    'Signed and received in good condition': '签收，货物完好',
    'All items received in good condition': '所有物品完好签收',
    'Received in good condition': '完好签收',

    # 审批备注
    'Order approved': '订单已审批',
    'Order completed': '订单已完成',
    'Production completed': '生产已完成',
    'Production done, pending QC': '生产完成，待质检',
    'Production in progress': '生产进行中',
    'Production started': '生产已启动',
    'Delivered': '已发货',
    'Sales order approved': '销售订单已审批',
    'Shipment approved': '发货单已审批',
    'Purchase approved': '采购已审批',
}

def translate_sql(input_file, output_file):
    with open(input_file, 'r', encoding='utf-8') as f:
        content = f.read()

    # 应用所有翻译
    for english, chinese in TRANSLATIONS.items():
        content = content.replace(english, chinese)

    # 翻译项目状态/阶段名称
    status_translations = {
        "'in_progress'": "'进行中'",
        "'planning'": "'计划中'",
        "'completed'": "'已完成'",
        "'draft'": "'草稿'",
        "'approved'": "'已审批'",
        "'delivered'": "'已发货'",
        "'in_production'": "'生产中'",
        "'planned'": "'已排程'",
        "'executing'": "'执行中'",
        "'shipped'": "'已发出'",
        "'picked_up'": "'已揽收'",
        "'in_transit'": "'运输中'",
        "'paid'": "'已付款'",
        "'issued'": "'已开具'",
        "'pending'": "'待处理'",
        "'active'": "'活跃'",
        "'incoming'": "'来料'",
        "'production'": "'生产'",
        "'final'": "'终检'",
        "'qc'": "'质检'",
        "'delivery'": "'配送'",
        "'procurement'": "'采购'",
        "'received'": "'已入库'",
        "'in'": "'入库'",
        "'out'": "'出库'",
    }
    for en, cn in status_translations.items():
        content = content.replace(en, cn)

    with open(output_file, 'w', encoding='utf-8') as f:
        f.write(content)
    print(f"已生成 {output_file}")

if __name__ == '__main__':
    translate_sql(
        'database/test_data_10_projects_complete.sql',
        'database/test_data_10_projects_complete_cn.sql'
    )
