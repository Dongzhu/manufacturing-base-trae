# 制造企业生产现场调研手册与工序适配器解决方案

> **版本**: v1.0  
> **日期**: 2026-07-14  
> **用途**: 生产现场调研、信息收集、系统适配、无缝迁移

---

## 目录

### 第一部分：生产现场调研方案
- [调研工作流程](#调研工作流程)
- [A. 企业基础信息调研表](#a-企业基础信息调研表)
- [B. 组织架构与人员调研表](#b-组织架构与人员调研表)
- [C. 产品与BOM结构调研表](#c-产品与bom结构调研表)
- [D. 生产工序与工艺流程调研表](#d-生产工序与工艺流程调研表)
- [E. 设备与工位调研表](#e-设备与工位调研表)
- [F. 物料与仓储调研表](#f-物料与仓储调研表)
- [G. 质量与测试调研表](#g-质量与测试调研表)
- [H. 现有系统与数据调研表](#h-现有系统与数据调研表)
- [I. 报表与看板需求调研表](#i-报表与看板需求调研表)
- [J. 特殊业务逻辑调研表](#j-特殊业务逻辑调研表)
- [调研报告模板](#调研报告模板)

### 第二部分：通用制造工序适配器解决方案
- [适配器整体架构](#适配器整体架构)
- [行业适配层设计](#行业适配层设计)
- [企业自定义层设计](#企业自定义层设计)
- [适配规则引擎](#适配规则引擎)
- [数据转换与映射机制](#数据转换与映射机制)
- [兼容性保障体系](#兼容性保障体系)
- [无缝迁移方案](#无缝迁移方案)

---

# 第一部分：生产现场调研方案

## 调研工作流程

```
第1天: 启动会 → 企业基础信息 → 组织架构 → 现有系统概览
第2天: 产品线梳理 → BOM结构调研 → 工艺路线走查
第3天: 产线实地考察 → 设备/工位调研 → 物料/仓储流程
第4天: 质量/测试流程 → 特殊业务逻辑 → 报表需求
第5天: 调研总结 → 差异分析 → 适配方案确认
```

---

## A. 企业基础信息调研表

| 调研项 | 调研内容 | 记录栏 | 备注/附件 |
|--------|----------|--------|-----------|
| **企业基本信息** | | | |
| A01 | 企业全称 | | |
| A02 | 统一社会信用代码 | | |
| A03 | 所属行业大类 | □ 电子制造 □ 机械加工 □ 汽车零部件 □ 化工 □ 医药 □ 食品饮料 □ 纺织服装 □ 其他:______ | |
| A04 | 细分行业/产品类型 | (如: 安防视频监控、汽车电子、医疗器械等) | |
| A05 | 企业规模 | □ 小型(<200人) □ 中型(200-1000人) □ 大型(>1000人) | |
| A06 | 工厂地址 | | |
| A07 | 联系人/职务/电话 | | |
| **生产概况** | | | |
| A08 | 主要产品系列 | (列3-5个核心产品) | |
| A09 | 年产能/年产值 | | |
| A10 | 生产线数量 | 共____条，其中SMT____条，组装____条，包装____条，其他____条 | |
| A11 | 班次模式 | □ 单班 □ 双班 □ 三班 □ 其他:______ | 每班时长:____小时 |
| A12 | 月均生产工单数量 | 约____张 | |
| A13 | 月均成品产出数量 | 约____台/套/件 | |
| **项目范围** | | | |
| A14 | 本次系统接管范围 | □ 全部产线 □ 部分产线(列明:______) □ 试点产线(列明:______) | |
| A15 | 计划上线时间 | | |
| A16 | 特殊要求说明 | | |

---

## B. 组织架构与人员调研表

| 调研项 | 调研内容 | 记录栏 | 备注/附件 |
|--------|----------|--------|-----------|
| **组织架构** | | | |
| B01 | 生产相关部门设置 | (生产部/质量部/仓储部/工艺部/设备部/IT部等) | 附组织架构图 |
| B02 | 各部门职责边界说明 | | |
| **人员与角色** | | | |
| B03 | 生产相关人员总数 | 共____人，其中: 产线操作员____人，班组长____人，质量检验____人，仓管____人，工艺____人，设备____人，管理____人 | |
| B04 | 关键用户清单 | (列出各部门关键用户及联系方式) | 附清单 |
| **权限体系** | | | |
| B05 | 现有系统角色划分 | (如: 系统管理员/生产主管/班组长/操作员/质检员/仓管员/访客等) | |
| B06 | 各角色权限范围 | (什么角色能看什么/做什么) | 附权限矩阵 |
| B07 | 是否有二级审批/操作密码 | □ 是 □ 否 | 说明: |

---

## C. 产品与BOM结构调研表

| 调研项 | 调研内容 | 记录栏 | 备注/附件 |
|--------|----------|--------|-----------|
| **产品分类** | | | |
| C01 | 产品层级划分 | □ 产品系列 → 产品型号 → 规格版本 □ 其他:______ | |
| C02 | 产品编码规则 | (详细说明编码构成，附示例) | 附编码规则文档 |
| C03 | 产品数量 | 共____个产品系列，____个成品型号 | |
| **BOM结构** | | | |
| C04 | BOM层级深度 | 最多____层: □ 2层 □ 3层 □ 4层 □ 更多:____ | |
| C05 | BOM类型 | □ EBOM(设计) □ PBOM(工艺) □ MBOM(制造) □ 其他:____ | |
| C06 | 是否有工程变更(ECN/ECO) | □ 是 □ 否 | 变更流程说明: |
| C07 | BOM是否区分关键件/关键物料 | □ 是 □ 否 | 关键件判定规则: |
| C08 | 是否有替代料管理 | □ 是 □ 否 | 替代规则: |
| C09 | 是否有虚拟件/辅料/工装 | □ 是 □ 否 | 说明: |
| **BOM字段** | | | |
| C10 | BOM表头字段 | (列出所有BOM表头字段，标注必填/类型/长度) | 附截图/字段清单 |
| C11 | BOM行项目字段 | (列出所有BOM行字段: 物料编码、名称、规格、用量、单位、位号、损耗率、工位等) | 附截图/字段清单 |
| **物料主数据** | | | |
| C12 | 物料编码规则 | (详细说明，附示例) | 附编码规则文档 |
| C13 | 物料分类体系 | (大类→中类→小类) | 附分类表 |
| C14 | 物料总数 | 共____个物料，其中: 原材料____，半成品____，成品____，辅料____，工装____ | |
| C15 | 物料字段清单 | (列出所有物料字段) | 附字段清单 |

---

## D. 生产工序与工艺流程调研表

| 调研项 | 调研内容 | 记录栏 | 备注/附件 |
|--------|----------|--------|-----------|
| **产线与工艺流程** | | | |
| D01 | 核心产品工艺路线 | (针对每个产品系列，列出完整工序流程) | **关键: 走查1-2个完整产品的全流程，记录每一道工序** |
| D02 | 工序总数 | 典型产品有____道工序 | |
| D03 | 是否有并行工序/分支工序 | □ 是 □ 否 | 说明: |
| D04 | 是否有返工/返修工序 | □ 是 □ 否 | 返工流程: |
| D05 | 是否有跳站/越站情况 | □ 是 □ 否 | 什么情况下允许: |
| **工序详细定义** (每道工序填写此表) | | | |
| D06 | 工序编码 | | |
| D07 | 工序名称 | | |
| D08 | 工序类型 | □ 加工 □ 装配 □ 测试 □ 检验 □ 包装 □ 老化 □ 其他:____ | |
| D09 | 所属产线/工位 | | |
| D10 | 标准工时 | ____分钟/台(或秒/点) | |
| D11 | 额定产能 | ____台/小时 | |
| D12 | 是否需要扫码过站 | □ 是 □ 否 | 扫什么码: □ SN □ 工单 □ 物料批次 □ 员工卡 |
| D13 | 是否需要录入数据 | □ 是 □ 否 | 录入哪些字段: |
| D14 | 是否有自检/互检 | □ 自检 □ 互检 □ 专检 □ 无 | |
| D15 | 上工序约束 | (必须完成哪些工序才能到本工序) | |
| D16 | 不良处理方式 | □ 标记不良继续流 □ 锁定 □ 送返修 □ 报废 □ 其他:____ | |
| D17 | 输出物 | □ 成品 □ 半成品 □ 其他:____ | |
| D18 | SOP/作业指导书 | (是否有电子档，文件格式) | |
| **SN与追溯** | | | |
| D19 | SN赋码时机 | □ 首道工序 □ 测试工序 □ 包装工序 □ 其他:____ | |
| D20 | SN编码规则 | (详细说明，附示例) | 附编码规则 |
| D21 | SN标签格式 | (条码/二维码/RFID/其他，贴附位置) | 附照片 |
| D22 | SN过站记录要求 | (每站都扫? 关键站扫? 记录哪些信息?) | |
| D23 | 追溯要求 | 需要追溯到: □ 成品SN □ 关键物料批次 □ 操作员 □ 设备 □ 时间 □ 测试数据 □ 环境参数 | |
| **生产订单** | | | |
| D24 | 工单编码规则 | | |
| D25 | 工单状态流转 | (草稿→下达→生产中→完工→关闭? 其他状态?) | 附状态流转图 |
| D26 | 工单拆分/合并 | □ 允许 □ 不允许 | 规则: |
| D27 | 工单字段清单 | | 附字段清单/截图 |

---

## E. 设备与工位调研表

| 调研项 | 调研内容 | 记录栏 | 备注/附件 |
|--------|----------|--------|-----------|
| **产线布局** | | | |
| E01 | 产线布局图 | (提供产线Layout，标出各工位位置) | 附布局图 |
| E02 | 工位编码规则 | | |
| E03 | 工位数 | 共____个工位，每线____个工位 | |
| **设备清单** (逐台/逐类填写) | | | |
| E04 | 设备名称 | | |
| E05 | 设备型号/品牌 | | |
| E06 | 设备编号 | | |
| E07 | 所属工位 | | |
| E08 | 设备用途 | | |
| E09 | 是否需要数据采集 | □ 是 □ 否 | |
| E10 | 设备通信接口 | □ 网口 □ 串口(RS232/485) □ USB □ GPIB □ OPC UA □ MQTT □ 其他:____ □ 无接口(人工录入) | |
| E11 | 设备数据格式 | (提供设备通信协议文档/数据输出格式) | 附协议文档 |
| E12 | 需要采集的数据项 | (如: 设备状态、运行参数、测试结果、产量计数、报警信息等) | 附数据点表 |
| E13 | 采集频率要求 | ____秒/次，或事件触发 | |
| **SMT/特殊工序设备专项** | | | |
| E14 | 贴片机品牌型号 | | 料站表格式? |
| E15 | AOI/ICT/FCT测试设备 | (测试程序格式、测试结果输出格式) | 附测试报告样例 |
| E16 | 老化房/老化设备 | (温度、时长、数据记录方式) | |
| **工位终端** | | | |
| E17 | 工位终端类型 | □ PC电脑 □ 工业平板 □ PDA手持终端 □ 扫码枪+简单显示屏 □ 触摸屏一体机 □ 其他:____ | |
| E18 | 操作系统 | □ Windows □ Android □ Linux □ 其他:____ | |
| E19 | 扫码设备类型 | □ 有线扫码枪 □ 无线扫码枪 □ 固定扫描器 □ RFID读写器 □ 其他:____ | |
| E20 | 标签打印 | □ 是 □ 否 | 打印机型号:____ |

---

## F. 物料与仓储调研表

| 调研项 | 调研内容 | 记录栏 | 备注/附件 |
|--------|----------|--------|-----------|
| **仓库布局** | | | |
| F01 | 仓库分区 | □ 原料仓 □ 半成品仓 □ 成品仓 □ 不良品仓 □ 辅料仓 □ 暂存区 □ 线边仓 □ 其他:____ | 附仓库布局图 |
| F02 | 库位编码规则 | (区-架-层-位) | |
| F03 | 是否有WMS系统 | □ 有(名称:______) □ 无(Excel/手工) | |
| **物料配送与上线** | | | |
| F04 | 物料配送方式 | □ 推式(计划配送) □ 拉式(看板/Andon呼叫) □ 按时配送 □ 其他:____ | |
| F05 | SMT料站表管理 | □ 系统管理 □ Excel □ 贴片机本地 □ 其他:____ | 附料站表示例 |
| F06 | 上料防错(对料) | □ 扫码对料 □ 人工核对 □ 无防错 | 对料流程: |
| F07 | 齐套性检查 | □ 工单开工前检查 □ 边生产边补 □ 不检查 | 缺料如何处理: |
| F08 | 物料追溯方式 | □ 批次追溯 □ 单品追溯(卷盘/托盘SN) □ 不追溯 | |
| F09 | 退料/换料/补料流程 | | |
| **出入库管理** | | | |
| F10 | 入库流程 | (采购入库/生产入库的步骤，需要扫描/录入什么) | |
| F11 | 出库流程 | (领料/发货的步骤) | |
| F12 | 入库单字段 | | 附截图/字段清单 |
| F13 | 出库单字段 | | 附截图/字段清单 |
| F14 | 库存字段 | (现有量、可用量、在途量、锁定量等) | |
| F15 | 盘点方式 | □ 定期全盘 □ 循环盘点 □ 不定期抽盘 | |
| **线边仓** | | | |
| F16 | 线边仓管理方式 | □ 系统管理 □ 开放式 □ 看板补充 | |
| F17 | 线边物料呼叫方式 | □ 系统呼叫 □ 物理Andon □ 口头呼叫 □ 其他:____ | |

---

## G. 质量与测试调研表

| 调研项 | 调研内容 | 记录栏 | 备注/附件 |
|--------|----------|--------|-----------|
| **检验类型** | | | |
| G01 | IQC来料检验 | □ 有 □ 无 | 检验流程/抽样标准: |
| G02 | IPQC过程检验 | □ 有 □ 无 | 检验点/检验项: |
| G03 | FQC成品检验 | □ 有 □ 无 | |
| G04 | OQC出货检验 | □ 有 □ 无 | |
| G05 | 测试工序 | (AOI/ICT/FCT/老化/校准等) | 列出所有测试工序 |
| **测试数据** | | | |
| G06 | 测试项数量 | 典型产品有____个测试项 | |
| G07 | 测试数据存储方式 | □ 测试设备本地 □ 服务器数据库 □ 文件(CSV/Log) □ 不上传 □ 其他:____ | |
| G08 | 测试数据格式 | (提供测试报告/日志样例) | 附样例文件(极重要) |
| G09 | 测试程序版本管理 | □ 是 □ 否 | |
| G10 | 不良代码体系 | □ 有标准不良代码 □ 自由填写 □ 不记录 | 附不良代码表 |
| G11 | 不良品处理流程 | (返修/报废/特采/挑选返工流程) | |
| G12 | 测试日志是否需要保存 | □ 是，保存____年 □ 否 | 保存原始Log还是仅结果? |
| **质量追溯** | | | |
| G13 | 质量追溯要求 | (发现不良品后如何追溯同批次/同物料/同设备产品) | |
| G14 | SPC统计过程控制 | □ 有需求 □ 暂无 | |

---

## H. 现有系统与数据调研表

| 调研项 | 调研内容 | 记录栏 | 备注/附件 |
|--------|----------|--------|-----------|
| **现有系统清单** | | | |
| H01 | ERP系统 | 名称/版本/厂商/数据库类型: | 使用模块: |
| H02 | MES系统 | 名称/版本/厂商/数据库类型: | 使用模块/年限: |
| H03 | WMS系统 | 名称/版本/厂商/数据库类型: | 使用模块/年限: |
| H04 | QMS/质量管理 | 名称: | |
| H05 | PDM/PLM/BOM系统 | 名称: | |
| H06 | 其他系统 | (OA/CRM/SCM/设备采集/Andon等) | |
| **系统对接要求** | | | |
| H07 | 需要与哪些系统对接 | (列出系统及对接内容) | |
| H08 | 对接方式 | □ 中间表 □ API接口 □ 文件交换 □ 数据库直连 □ 消息队列 □ 其他:____ | |
| H09 | 对接方向 | □ 单向(谁→谁) □ 双向同步 | 同步频率: |
| H10 | 是否需要保留旧系统查询 | □ 是，保留____个月 □ 否 | |
| **数据迁移** | | | |
| H11 | 需要迁移哪些历史数据 | □ 主数据(物料/BOM/客户/供应商) □ 库存余额 □ 未结工单 □ 历史生产记录(____个月) □ 历史测试数据 □ 其他:____ | |
| H12 | 历史数据量估算 | 主数据____条，工单____张，测试记录____条，SN追溯____条 | |
| H13 | 数据质量评估 | (现有数据是否规范，编码是否统一，有无重复) | |
| **数据库与IT环境** | | | |
| H14 | 现有数据库类型 | □ MySQL □ SQL Server □ Oracle □ PostgreSQL □ 其他:____ | |
| H15 | 服务器环境 | □ 物理机 □ 虚拟机 □ 云服务器 □ 现有Docker/K8s环境 | 配置: |
| H16 | 网络环境 | (有线/WiFi覆盖、车间网络隔离情况) | |

---

## I. 报表与看板需求调研表

| 调研项 | 调研内容 | 记录栏 | 备注/附件 |
|--------|----------|--------|-----------|
| **现有报表清单** | | | |
| I01 | 现有日常报表有哪些 | (列出报表名称、使用部门、频率、格式) | 附报表样例(极重要) |
| I02 | 生产进度类报表 | (工单进度表、日/周/月产量报表等) | 附样例 |
| I03 | 质量类报表 | (良率报表、不良分析、PPM统计等) | 附样例 |
| I04 | 物料类报表 | (库存报表、物料耗用、齐套率等) | 附样例 |
| I05 | 效率类报表 | (OEE、工时利用率、稼动率等) | 附样例 |
| I06 | 管理类报表 | (KPI看板、达成率、异常统计等) | 附样例 |
| **看板需求** | | | |
| I07 | 需要哪些电子看板 | □ 产线实时看板 □ 车间综合看板 □ 安灯呼叫看板 □ 质量看板 □ 仓库看板 □ 管理层驾驶舱 | |
| I08 | 看板刷新频率要求 | □ 实时(<3秒) □ 1分钟 □ 5分钟 □ 1小时 | |
| I09 | 看板显示内容 | (每个看板要显示哪些指标/图表) | 附看板草图/参考样例 |
| I10 | 看板部署位置 | (产线旁、会议室、办公室、大屏尺寸) | |
| **报表字段详细清单** | （针对每张报表） | | |
| I11 | 报表名称 | | |
| I12 | 报表用途/使用者 | | |
| I13 | 报表列字段 | (逐列列出字段名、来源、计算方式) | |
| I14 | 查询条件 | (时间范围、产线、工单、产品等) | |
| I15 | 排序/分组/汇总规则 | | |
| I16 | 导出/打印要求 | (Excel/PDF/打印格式) | |

---

## J. 特殊业务逻辑调研表

| 调研项 | 调研内容 | 记录栏 | 备注/附件 |
|--------|----------|--------|-----------|
| J01 | **序列号特殊规则** | (SN除了编码规则外，是否有特殊生成逻辑、校验位、客户特殊要求等) | |
| J02 | **客户定制化需求** | (是否有客户指定的标签格式、包装方式、测试报告格式、特殊SN要求等) | 附客户规范文件 |
| J03 | **批次管理特殊规则** | (批次号规则、批次属性定义、批次有效期、批次追溯要求) | |
| J04 | **包装/装盒/栈板规则** | (单机→盒→箱→栈板的包装层级、标签要求、装箱清单) | |
| J05 | **序列号关联关系** | (是否有父子SN、主件-配件SN绑定关系) | |
| J06 | **特殊工序流程** | (是否有挑选、分批、合批、拆批、并单、拆单等特殊业务) | |
| J07 | **外协/委外加工** | □ 有 □ 无 | 哪些工序外协? 如何管理? |
| J08 | **异常处理流程** | (设备异常、物料异常、质量异常的处理流程和升级机制) | |
| J09 | **Andon安灯系统** | (异常呼叫类型、通知方式、响应时间要求、升级机制) | |
| J10 | **绩效考核/计件工资** | □ 需要对接 □ 不需要 | 计件规则: |
| J11 | **与客户/供应商协同** | (是否需要供应商送货平台、客户查询入口等) | |
| J12 | **合规/审计要求** | (医疗器械/汽车/军工等行业特殊合规要求，如ISO13485/IATF16949等) | |
| J13 | **旧系统兼容特殊需求** | (老系统数据格式兼容、并行运行期间的双写要求等) | |
| J14 | **其他个性化需求** | (任何未在以上分类中的特殊流程、特殊字段、特殊规则) | **此栏务必详细填写** |

---

## 调研报告模板

### 《XX企业生产现场调研报告》

```
一、企业概况
  1.1 企业基本信息
  1.2 生产现状概述
  1.3 项目范围与目标

二、组织与人员
  2.1 组织架构
  2.2 角色与权限矩阵

三、产品与BOM分析
  3.1 产品体系分析
  3.2 BOM结构差异分析
  3.3 物料主数据差异分析
  [附: 字段映射对照表]

四、生产工艺流程分析
  4.1 现有工艺流程图
  4.2 工序节点详细定义
  4.3 与标准流程的差异点
  [附: 工序映射对照表]

五、设备与数据采集
  5.1 设备清单与接口情况
  5.2 数据采集点表
  5.3 对接难点分析
  [附: 设备协议与字段映射]

六、仓储与物流
  6.1 仓库布局与流程
  6.2 物料配送模式
  6.3 字段差异分析

七、质量与测试
  7.1 质量体系概述
  7.2 测试数据格式分析
  7.3 不良代码映射
  [附: 测试数据字段映射]

八、现有IT系统与集成
  8.1 现有系统架构图
  8.2 接口需求分析
  8.3 数据迁移范围与策略

九、报表与看板需求
  9.1 报表需求清单
  9.2 看板需求清单
  [附: 报表字段映射]

十、特殊业务逻辑
  10.1 个性化需求清单
  10.2 兼容性风险点
  10.3 适配器配置需求

十一、差异分析总结
  11.1 标准功能覆盖度评估 (____%)
  11.2 需要行业适配层配置的项 (____项)
  11.3 需要企业自定义的项 (____项)
  11.4 需要二次开发的项 (____项)
  11.5 风险点与应对措施

十二、适配方案建议
  12.1 行业模板选择
  12.2 适配器配置清单
  12.3 数据迁移方案
  12.4 实施计划建议

附录:
  A. 调研签字确认表
  B. 收集的文档/截图/样例清单
  C. 关键字段映射总表
  D. 待确认问题清单
```

---
---

# 第二部分：通用制造工序适配器解决方案

## 适配器整体架构

### 核心设计理念

**"内核稳定 + 外壳灵活"** —— 核心流程引擎100%稳定通用，所有行业差异和企业个性化全部通过适配器层配置实现，零代码/低代码适配，不修改核心系统源码。

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                         企业自定义层 (Enterprise Layer)                      │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐      │
│  │ 企业字段扩展  │  │ 企业工序配置  │  │ 企业报表模板  │  │ 企业流程编排  │      │
│  └──────────────┘  └──────────────┘  └──────────────┘  └──────────────┘      │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐      │
│  │ 特殊规则引擎  │  │ 数据映射脚本  │  │ 外部系统适配  │  │ UI个性化配置  │      │
│  └──────────────┘  └──────────────┘  └──────────────┘  └──────────────┘      │
├─────────────────────────────────────────────────────────────────────────────┤
│                         行业适配层 (Industry Layer)                          │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐      │
│  │ 电子制造模板  │  │ 机械加工模板  │  │ 汽车零部件    │  │ 化工流程模板  │      │
│  └──────────────┘  └──────────────┘  └──────────────┘  └──────────────┘      │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐      │
│  │ 医药食品模板  │  │ 纺织服装模板  │  │ 新能源模板    │  │ 通用离散制造  │      │
│  └──────────────┘  └──────────────┘  └──────────────┘  └──────────────┘      │
│  每个行业模板内置: 标准工序库 + 行业字段 + 典型报表 + 设备驱动                │
├─────────────────────────────────────────────────────────────────────────────┤
│                         适配规则引擎 (Adapter Engine)                        │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐      │
│  │ 工序流程引擎  │  │ 字段映射引擎  │  │ 状态机引擎    │  │ 数据转换引擎  │      │
│  └──────────────┘  └──────────────┘  └──────────────┘  └──────────────┘      │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐      │
│  │ 校验规则引擎  │  │ 编码生成引擎  │  │ 设备协议引擎  │  │ 报表渲染引擎  │      │
│  └──────────────┘  └──────────────┘  └──────────────┘  └──────────────┘      │
├─────────────────────────────────────────────────────────────────────────────┤
│                         核心系统内核 (Core Kernel)           ◄── 稳定不变    │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │  通用领域模型: 工单/SN/物料/BOM/库存/质量/追溯/报表/权限/工作流     │   │
│  │  标准状态机: 全生命周期状态流转                                    │   │
│  │  事件总线: 所有业务操作产生领域事件                                │   │
│  │  追溯内核: 通用链路追溯引擎                                        │   │
│  │  数据安全: 操作密码/审计日志/软删除                                │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 核心数据表设计：适配器元数据

所有适配配置均存入数据库，无需修改代码：

```sql
-- =====================================================
-- 适配器核心元数据表 (不随企业变化，系统内置)
-- =====================================================

-- 行业模板主表
CREATE TABLE industry_templates (
  id VARCHAR(36) PRIMARY KEY,
  template_code VARCHAR(50) NOT NULL UNIQUE COMMENT '行业模板编码: electronics/automotive/machinery/chemical/pharma/food/textile/general',
  template_name VARCHAR(100) NOT NULL COMMENT '模板名称',
  industry_category VARCHAR(50) NOT NULL COMMENT '行业大类',
  version VARCHAR(20) NOT NULL DEFAULT '1.0',
  description TEXT,
  is_active TINYINT(1) DEFAULT 1,
  config JSON NOT NULL COMMENT '模板配置(工序/字段/规则等)',
  created_at DATETIME NOT NULL,
  updated_at DATETIME NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='行业适配模板';

-- 企业适配配置主表
CREATE TABLE enterprise_adapters (
  id VARCHAR(36) PRIMARY KEY,
  enterprise_id VARCHAR(36) NOT NULL COMMENT '企业ID',
  adapter_code VARCHAR(50) NOT NULL UNIQUE COMMENT '适配器编码',
  adapter_name VARCHAR(100) NOT NULL,
  based_on_industry_template VARCHAR(50) COMMENT '基于哪个行业模板',
  version VARCHAR(20) NOT NULL DEFAULT '1.0',
  status VARCHAR(20) NOT NULL DEFAULT 'draft' COMMENT 'draft/active/deprecated',
  description TEXT,
  created_at DATETIME NOT NULL,
  updated_at DATETIME NOT NULL,
  activated_at DATETIME,
  UNIQUE KEY uk_enterprise (enterprise_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='企业适配器配置';

-- 工序定义表 (行业模板预置 + 企业可自定义)
CREATE TABLE adapter_operations (
  id VARCHAR(36) PRIMARY KEY,
  adapter_id VARCHAR(36) NOT NULL COMMENT '适配器ID(关联enterprise_adapters或industry_templates)',
  adapter_type VARCHAR(20) NOT NULL COMMENT 'industry/enterprise',
  operation_code VARCHAR(30) NOT NULL COMMENT '工序编码',
  operation_name VARCHAR(100) NOT NULL COMMENT '工序名称',
  operation_type VARCHAR(30) NOT NULL COMMENT 'process/assembly/test/inspection/packaging/aging/other',
  parent_operation_code VARCHAR(30) COMMENT '父工序(用于工序组)',
  sequence_no INT NOT NULL COMMENT '工序顺序号',
  is_parallel TINYINT(1) DEFAULT 0 COMMENT '是否可并行',
  is_required TINYINT(1) DEFAULT 1 COMMENT '是否必过工序',
  is_key_point TINYINT(1) DEFAULT 0 COMMENT '是否关键工序',
  standard_cycle_time DECIMAL(10,2) COMMENT '标准工时(秒)',
  workstation_pattern VARCHAR(100) COMMENT '工位编码规则',
  scan_config JSON COMMENT '扫码配置: sn/order/material/operator等',
  input_fields JSON COMMENT '本工序需要录入的字段配置',
  output_config JSON COMMENT '本工序产出配置',
  quality_check_config JSON COMMENT '质检配置',
  defect_handling VARCHAR(30) DEFAULT 'lock' COMMENT '不良处理: lock/continue/rework/scrap',
  allowed_next_operations JSON COMMENT '允许流转到的下工序列表(防跳站)',
  required_previous_operations JSON COMMENT '必须完成的前序工序列表',
  sop_url VARCHAR(500) COMMENT '作业指导书URL模板',
  is_active TINYINT(1) DEFAULT 1,
  custom_config JSON COMMENT '自定义配置',
  created_at DATETIME NOT NULL,
  updated_at DATETIME NOT NULL,
  UNIQUE KEY uk_adapter_op (adapter_id, adapter_type, operation_code),
  INDEX idx_sequence (adapter_id, sequence_no)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='适配器-工序定义';

-- 字段扩展配置表
CREATE TABLE adapter_fields (
  id VARCHAR(36) PRIMARY KEY,
  adapter_id VARCHAR(36) NOT NULL,
  adapter_type VARCHAR(20) NOT NULL COMMENT 'industry/enterprise',
  entity_type VARCHAR(50) NOT NULL COMMENT '实体: material/bom/production_order/sn/work_report/warehouse_inbound/quality_inspection等',
  field_key VARCHAR(50) NOT NULL COMMENT '字段key',
  field_name VARCHAR(100) NOT NULL COMMENT '字段显示名',
  field_type VARCHAR(30) NOT NULL COMMENT 'string/int/decimal/datetime/boolean/enum/reference/json',
  field_length INT,
  decimal_precision INT,
  is_required TINYINT(1) DEFAULT 0,
  is_unique TINYINT(1) DEFAULT 0,
  default_value VARCHAR(500),
  enum_values JSON COMMENT '枚举值列表',
  reference_entity VARCHAR(50) COMMENT '引用实体(如物料、用户)',
  validation_rules JSON COMMENT '校验规则(正则/范围/自定义脚本)',
  ui_config JSON COMMENT 'UI配置(控件类型/宽度/是否显示/排序)',
  data_mapping JSON COMMENT '数据映射规则(旧系统字段、计算公式等)',
  is_system_builtin TINYINT(1) DEFAULT 0 COMMENT '系统内置字段',
  is_active TINYINT(1) DEFAULT 1,
  sort_order INT DEFAULT 0,
  created_at DATETIME NOT NULL,
  updated_at DATETIME NOT NULL,
  UNIQUE KEY uk_adapter_field (adapter_id, entity_type, field_key)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='适配器-字段扩展配置';

-- 数据映射规则表
CREATE TABLE adapter_data_mappings (
  id VARCHAR(36) PRIMARY KEY,
  adapter_id VARCHAR(36) NOT NULL,
  mapping_name VARCHAR(100) NOT NULL,
  source_system VARCHAR(50) NOT NULL COMMENT '源系统: old_wms/erp/excel/device等',
  source_entity VARCHAR(50) NOT NULL COMMENT '源实体/表名',
  source_field VARCHAR(100) NOT NULL COMMENT '源字段',
  target_entity VARCHAR(50) NOT NULL COMMENT '目标实体',
  target_field VARCHAR(100) NOT NULL COMMENT '目标字段',
  transform_type VARCHAR(30) NOT NULL DEFAULT 'direct' COMMENT 'direct/copy/convert/formula/script/lookup/split/merge',
  transform_expression TEXT COMMENT '转换表达式/脚本',
  lookup_config JSON COMMENT '查表配置',
  default_value VARCHAR(500),
  is_required TINYINT(1) DEFAULT 0 COMMENT '源字段必填',
  validation_rule VARCHAR(500) COMMENT '校验规则',
  error_handling VARCHAR(20) DEFAULT 'skip' COMMENT 'skip/default/abort',
  sort_order INT DEFAULT 0,
  is_active TINYINT(1) DEFAULT 1,
  created_at DATETIME NOT NULL,
  updated_at DATETIME NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='适配器-数据映射规则';

-- 编码生成规则配置
CREATE TABLE adapter_code_rules (
  id VARCHAR(36) PRIMARY KEY,
  adapter_id VARCHAR(36) NOT NULL,
  rule_name VARCHAR(100) NOT NULL,
  entity_type VARCHAR(50) NOT NULL COMMENT 'sn/production_order/warehouse_inbound/material_batch等',
  rule_config JSON NOT NULL COMMENT '编码规则配置(前缀/日期格式/流水号长度/校验位/分表序列等)',
  example VARCHAR(200) COMMENT '示例',
  is_active TINYINT(1) DEFAULT 1,
  created_at DATETIME NOT NULL,
  updated_at DATETIME NOT NULL,
  UNIQUE KEY uk_adapter_code_rule (adapter_id, entity_type)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='适配器-编码生成规则';

-- 状态机扩展配置
CREATE TABLE adapter_state_machines (
  id VARCHAR(36) PRIMARY KEY,
  adapter_id VARCHAR(36) NOT NULL,
  entity_type VARCHAR(50) NOT NULL COMMENT 'sn/production_order/quality_inspection等',
  states JSON NOT NULL COMMENT '状态列表',
  transitions JSON NOT NULL COMMENT '状态流转规则( from→to, 条件, 前置动作, 后置事件 )',
  is_active TINYINT(1) DEFAULT 1,
  created_at DATETIME NOT NULL,
  updated_at DATETIME NOT NULL,
  UNIQUE KEY uk_adapter_sm (adapter_id, entity_type)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='适配器-状态机配置';

-- 设备驱动配置
CREATE TABLE adapter_device_drivers (
  id VARCHAR(36) PRIMARY KEY,
  adapter_id VARCHAR(36) NOT NULL,
  driver_code VARCHAR(50) NOT NULL UNIQUE COMMENT '驱动编码',
  driver_name VARCHAR(100) NOT NULL,
  device_type VARCHAR(50) NOT NULL COMMENT 'smt/aoi/ict/fct/oven/scale/printer/scanner/plc等',
  brand VARCHAR(50) COMMENT '品牌',
  model VARCHAR(100) COMMENT '型号',
  protocol VARCHAR(50) NOT NULL COMMENT 'tcp/udp/serial/opcua/mqtt/http/file/gcode/custom',
  connection_config JSON COMMENT '连接参数配置',
  data_parse_script TEXT COMMENT '数据解析脚本(JavaScript) 见后文说明',
  command_config JSON COMMENT '命令下发配置',
  test_data_sample TEXT COMMENT '测试数据样例',
  is_active TINYINT(1) DEFAULT 1,
  created_at DATETIME NOT NULL,
  updated_at DATETIME NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='适配器-设备驱动';

-- 自定义业务规则
CREATE TABLE adapter_business_rules (
  id VARCHAR(36) PRIMARY KEY,
  adapter_id VARCHAR(36) NOT NULL,
  rule_name VARCHAR(100) NOT NULL,
  rule_type VARCHAR(30) NOT NULL COMMENT 'validation/trigger/calculation/workflow/alert',
  trigger_point VARCHAR(50) NOT NULL COMMENT '触发点: before_scan/after_scan/before_submit/after_submit/on_status_change/on_timer等',
  entity_scope VARCHAR(50) COMMENT '作用实体',
  operation_scope VARCHAR(30) COMMENT '作用工序',
  condition_expression TEXT COMMENT '条件表达式(JavaScript)',
  action_script TEXT COMMENT '执行动作脚本(JavaScript)',
  error_message VARCHAR(500) COMMENT '不满足时的提示信息',
  priority INT DEFAULT 100,
  is_active TINYINT(1) DEFAULT 1,
  created_at DATETIME NOT NULL,
  updated_at DATETIME NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='适配器-自定义业务规则';

-- 报表模板配置
CREATE TABLE adapter_report_templates (
  id VARCHAR(36) PRIMARY KEY,
  adapter_id VARCHAR(36) NOT NULL,
  report_code VARCHAR(50) NOT NULL,
  report_name VARCHAR(100) NOT NULL,
  report_type VARCHAR(30) NOT NULL COMMENT 'list/detail/pivot/kanban/chart',
  data_source_sql TEXT COMMENT '数据查询SQL(支持模板变量)',
  columns_config JSON NOT NULL COMMENT '列配置(字段名/标题/宽度/格式化/汇总等)',
  query_filters JSON COMMENT '查询条件配置',
  chart_config JSON COMMENT '图表配置',
  export_config JSON COMMENT '导出配置(Excel/PDF)',
  print_template_url VARCHAR(500) COMMENT '打印模板URL',
  is_active TINYINT(1) DEFAULT 1,
  sort_order INT DEFAULT 0,
  created_at DATETIME NOT NULL,
  updated_at DATETIME NOT NULL,
  UNIQUE KEY uk_adapter_report (adapter_id, report_code)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='适配器-报表模板';

-- 外部系统对接配置
CREATE TABLE adapter_integrations (
  id VARCHAR(36) PRIMARY KEY,
  adapter_id VARCHAR(36) NOT NULL,
  integration_name VARCHAR(100) NOT NULL,
  system_type VARCHAR(50) NOT NULL COMMENT 'erp/wms/old_mes/plm/customer/supplier',
  direction VARCHAR(20) NOT NULL COMMENT 'inbound/outbound/bidirectional',
  protocol VARCHAR(30) NOT NULL COMMENT 'restapi/soap/database/kafka/rabbitmq/file/ftp/custom',
  connection_config JSON NOT NULL COMMENT '连接配置',
  sync_config JSON NOT NULL COMMENT '同步配置(频率/触发方式/数据映射规则)',
  error_retry_config JSON COMMENT '错误重试配置',
  is_active TINYINT(1) DEFAULT 0,
  last_sync_at DATETIME,
  last_sync_status VARCHAR(20),
  created_at DATETIME NOT NULL,
  updated_at DATETIME NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='适配器-外部系统集成';
```

---

## 行业适配层设计

### 内置行业模板清单

| 行业模板编码 | 行业名称 | 内置工序数 | 典型特性 |
|--------------|----------|-----------|----------|
| `electronics` | 电子制造(SMT/组装) | 15-25 | SMT/AOI/ICT/FCT/料站表/测试日志/SN追溯/返修 |
| `automotive` | 汽车零部件 | 10-20 | IATF16949/PPAP/防错/批次追溯/Andon/OEE |
| `machinery` | 机械加工 | 8-15 | 机加工序/工装夹具/设备参数采集/工时分摊/图纸管理 |
| `chemical` | 化工流程 | 5-12 | 配方管理/批次反应/工艺参数(温度/压力/时间)/管道输送/DCS对接 |
| `pharma` | 医药制造 | 10-18 | GMP合规/批号管理/有效期/放行审核/电子签名/审计追踪 |
| `food` | 食品饮料 | 6-12 | 配方/批次/保质期/HACCP/温控/称重对接/投料防错 |
| `textile` | 纺织服装 | 8-15 | 裁剪/缝制/整烫/包装/裁片管理/工单拆分/计件 |
| `general` | 通用离散制造 | 可配置 | 基础工序框架，灵活配置 |

### 行业模板示例: 电子制造(electronics)预置工序

```json
{
  "operations": [
    {"code": "OP-010", "name": "IQC来料检验", "type": "inspection", "seq": 10},
    {"code": "OP-020", "name": "物料入库", "type": "other", "seq": 20},
    {"code": "OP-030", "name": "齐套备料", "type": "other", "seq": 30},
    {"code": "OP-040", "name": "SMT贴片", "type": "process", "seq": 40, "is_key_point": true},
    {"code": "OP-050", "name": "AOI检测", "type": "test", "seq": 50},
    {"code": "OP-060", "name": "DIP插件", "type": "assembly", "seq": 60},
    {"code": "OP-070", "name": "波峰焊", "type": "process", "seq": 70},
    {"code": "OP-080", "name": "ICT测试", "type": "test", "seq": 80},
    {"code": "OP-090", "name": "FCT功能测试", "type": "test", "seq": 90, "is_key_point": true},
    {"code": "OP-100", "name": "整机组装", "type": "assembly", "seq": 100},
    {"code": "OP-110", "name": "老化测试", "type": "test", "seq": 110},
    {"code": "OP-120", "name": "成品终测", "type": "test", "seq": 120, "is_key_point": true},
    {"code": "OP-130", "name": "包装贴标", "type": "packaging", "seq": 130},
    {"code": "OP-140", "name": "成品入库", "type": "other", "seq": 140},
    {"code": "OP-150", "name": "OQC出货检", "type": "inspection", "seq": 150},
    {"code": "OP-160", "name": "发货出库", "type": "other", "seq": 160},
    {"code": "OP-RWK", "name": "返修", "type": "process", "seq": 900, "is_required": false}
  ]
}
```

---

## 企业自定义层设计

### 自定义能力范围

企业可通过可视化配置界面（零代码）完成以下适配：

| 自定义类型 | 配置方式 | 说明 |
|------------|----------|------|
| **工序配置** | 拖拽式流程设计器 | 新增/删除/调整工序、设置工序属性、配置流转规则 |
| **字段扩展** | 可视化字段设计器 | 给任意实体新增字段、设置类型/校验/默认值/UI展示 |
| **编码规则** | 规则配置界面 | 配置SN/工单/入库单等各类单号的生成规则 |
| **状态机** | 状态流转设计器 | 增加状态、配置流转条件和触发动作 |
| **打印模板** | 可视化表单设计器 | 设计标签、入库单、出库单、流转卡等打印模板 |
| **报表设计** | 拖拽式报表设计器 | 自定义报表列、查询条件、图表、导出格式 |
| **看板设计** | 可视化看板设计器 | 拖拽配置看板组件、布局、数据源、刷新频率 |
| **业务规则** | 规则编辑器(可选脚本) | 配置校验规则、自动计算、异常预警、消息通知 |
| **设备对接** | 驱动配置界面 | 选择设备驱动、配置连接参数、字段映射 |
| **外部集成** | 集成配置向导 | 配置与ERP/WMS/旧系统的接口和同步规则 |

### 适配器加载与执行流程

```
┌─────────────────────────────────────────────────────────────────┐
│                      系统启动/请求进入                          │
└───────────────────────────┬─────────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────────────┐
│  1. 加载企业适配器配置                                           │
│     - 加载行业模板作为基础                                      │
│     - 叠加企业自定义配置(覆盖/扩展行业模板)                      │
│     - 缓存到内存(AdapterContext)                                │
└───────────────────────────┬─────────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────────────┐
│  2. 动态构建运行时模型                                           │
│     - 合并标准字段 + 扩展字段                                   │
│     - 动态构建DTO/Validator                                     │
│     - 注册工序流转规则                                          │
│     - 编译业务规则脚本(JS沙箱)                                  │
└───────────────────────────┬─────────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────────────┐
│  3. 业务请求处理 (核心引擎 + 适配钩子)                          │
│  ┌─────────────────────────────────────────────────────────┐   │
│  │  核心引擎: 标准CRUD / 标准流程 / 标准追溯 / 标准权限    │   │
│  └──────────────┬──────────────────────────┬───────────────┘   │
│                 │                          │                   │
│     ┌───────────▼──────────┐    ┌──────────▼──────────┐        │
│     │  before* 钩子        │    │  after* 钩子         │        │
│     │  - 字段校验规则      │    │  - 后置业务规则      │        │
│     │  - 自定义逻辑        │    │  - 数据同步触发      │        │
│     │  - 状态机校验        │    │  - 事件通知          │        │
│     └──────────────────────┘    └─────────────────────┘        │
└───────────────────────────┬─────────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────────────┐
│  4. 数据返回 (适配后展示)                                       │
│     - 字段显示名/格式/顺序 按适配配置                           │
│     - 按钮/操作项 按适配配置                                    │
│     - UI布局 按适配配置                                         │
└─────────────────────────────────────────────────────────────────┘
```

---

## 适配规则引擎

### 规则类型详解

#### 1. 工序流转规则引擎
```javascript
// 示例: 防跳站校验规则 (配置在业务规则中, trigger_point: before_scan)
function rule(context) {
    const { sn, currentOperation, snHistory } = context;
    
    // 获取当前工序要求的前序工序
    const requiredOps = currentOperation.required_previous_operations || [];
    
    // 检查每个前序工序是否已完成
    for (const opCode of requiredOps) {
        const hasPassed = snHistory.some(h => 
            h.operation_code === opCode && h.pass_status === 'pass'
        );
        if (!hasPassed) {
            return {
                allow: false,
                message: `请先完成 [${getOperationName(opCode)}] 工序，不能跳站！`
            };
        }
    }
    
    // 检查是否有未处理的不良
    const hasUnresolvedDefect = snHistory.some(h => 
        h.pass_status === 'fail' && !h.rework_closed
    );
    if (hasUnresolvedDefect) {
        return {
            allow: false,
            message: '该产品存在未关闭的不良记录，请先走返修流程！'
        };
    }
    
    return { allow: true };
}
```

#### 2. 字段校验与自动计算规则
```javascript
// 示例: 批次号自动生成规则 (配置在code_rules中)
{
  "entity_type": "material_batch",
  "rule_config": {
    "parts": [
      {"type": "fixed", "value": "B"},
      {"type": "field", "value": "material_code"},
      {"type": "date", "format": "YYMMDD"},
      {"type": "sequence", "length": 3, "scope": "material+date"}
    ],
    "separator": "-",
    "example": "B-MAT-001-260714-001"
  }
}

// 示例: 自定义计算字段 (trigger_point: before_submit)
function calculate(context) {
    const { workReport } = context;
    // 自动计算工时 = 结束时间 - 开始时间 (分钟)
    if (workReport.start_time && workReport.end_time) {
        workReport.duration_minutes = Math.round(
            (new Date(workReport.end_time) - new Date(workReport.start_time)) / 60000
        );
    }
    // 自动计算良率
    if (workReport.input_qty > 0) {
        workReport.first_pass_yield = (
            (workReport.input_qty - workReport.defect_qty) / workReport.input_qty * 100
        ).toFixed(2);
    }
    return { success: true, data: workReport };
}
```

#### 3. 数据映射与转换脚本
```javascript
// 示例: 旧WMS出库单字段映射转换脚本 (配置在data_mappings中)
function transform(oldRecord, context) {
    return {
        outbound_order_no: oldRecord["OutNo"],                    // 直接映射
        project_id: context.lookupProject(oldRecord["PrjCode"]),  // 查表转换
        material_code: oldRecord["MatCode"].trim(),              // 字符串处理
        quantity: parseFloat(oldRecord["Qty"]),                  // 类型转换
        lot_no: oldRecord["BatchNo"] || null,                     // 空值处理
        outbound_date: parseDate(oldRecord["OutDate"], "YYYY/MM/DD"), // 日期格式转换
        operator_name: oldRecord["UserName"],
        remark: oldRecord["Memo"] || "",
        // 拆分值: 旧系统"储位"字段格式 = "区-架-层-位"，拆分为4个字段
        zone_code: oldRecord["Location"].split("-")[0],
        shelf_code: oldRecord["Location"].split("-")[1],
        layer_code: oldRecord["Location"].split("-")[2],
        position_code: oldRecord["Location"].split("-")[3],
        // 枚举值转换
        status: mapStatus(oldRecord["State"], {
            "0": "draft",
            "1": "confirmed",
            "2": "issued",
            "3": "completed"
        })
    };
}
```

#### 4. 设备数据解析脚本
```javascript
// 示例: ICT测试设备数据解析 (配置在device_drivers.data_parse_script)
function parse(rawData, context) {
    // rawData 是设备输出的原始字符串/Buffer
    
    // 1. 解析测试头部信息
    const header = parseHeader(rawData);
    
    // 2. 解析测试项结果
    const testItems = [];
    const lines = rawData.split("\n");
    let sn = null;
    let totalItems = 0;
    let failItems = 0;
    
    for (const line of lines) {
        if (line.startsWith("SN:")) {
            sn = line.substring(3).trim();
        }
        if (line.startsWith("TEST:")) {
            const parts = line.split(",");
            const item = {
                item_code: parts[1].trim(),
                item_name: parts[2].trim(),
                measured_value: parseFloat(parts[3]),
                lower_limit: parseFloat(parts[4]),
                upper_limit: parseFloat(parts[5]),
                unit: parts[6].trim(),
                test_result: parts[7].trim() === "P" ? "pass" : "fail",
                test_duration_ms: parseInt(parts[8])
            };
            testItems.push(item);
            totalItems++;
            if (item.test_result === "fail") failItems++;
        }
    }
    
    // 3. 返回标准化格式
    return {
        device_id: context.deviceId,
        sn_no: sn,
        test_type: "ict",
        test_program: header.programName,
        test_program_version: header.programVersion,
        start_time: header.startTime,
        end_time: header.endTime,
        total_items: totalItems,
        pass_items: totalItems - failItems,
        fail_items: failItems,
        test_result: failItems === 0 ? "pass" : "fail",
        test_values: testItems,
        raw_data: rawData // 保留原始日志
    };
}
```

---

## 数据转换与映射机制

### 数据迁移适配器工作流

```
┌─────────────────────────────────────────────────────────────────┐
│                     旧系统数据 (各种格式)                       │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐        │
│  │ MySQL    │  │ SQLSrv   │  │ Excel    │  │ CSV/TXT  │        │
│  │ 旧MES    │  │ 旧WMS    │  │ 历史数据  │  │ 设备日志  │        │
│  └────┬─────┘  └────┬─────┘  └────┬─────┘  └────┬─────┘        │
└───────┼───────────────┼──────────────┼──────────────┼────────────┘
        │               │              │              │
        └───────────────┴──────┬───────┴──────────────┘
                               │
                               ▼
┌─────────────────────────────────────────────────────────────────┐
│  1. 数据抽取层 (Extract)                                        │
│     - JDBC/ODBC直连 / 文件读取 / API拉取                        │
│     - 增量抽取标识(时间戳/自增ID/CDC)                            │
│     - 断点续传支持                                              │
└───────────────────────────┬─────────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────────────┐
│  2. 数据清洗层 (Clean)                                          │
│     - 去重(主键/唯一键判断)                                     │
│     - 空值/默认值处理                                           │
│     - 字符串trim/编码转换                                       │
│     - 数据类型标准化                                            │
│     - 异常数据标记与隔离                                        │
└───────────────────────────┬─────────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────────────┐
│  3. 数据转换层 (Transform)  ◄── 使用适配器配置的映射规则         │
│     - 字段映射(旧字段→新字段)                                   │
│     - 枚举值转换(旧状态码→新标准状态)                           │
│     - 编码规则转换(旧编码→新编码，或保留映射)                   │
│     - 数据格式转换(日期/数字/单位)                               │
│     - 关联关系重建(旧外键→新外键，通过映射表)                   │
│     - 自定义脚本转换(复杂逻辑)                                  │
│     - 主数据匹配(物料/客户/供应商按编码/名称模糊匹配)           │
└───────────────────────────┬─────────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────────────┐
│  4. 数据校验层 (Validate)                                       │
│     - 字段级校验(类型/长度/必填/格式)                           │
│     - 参照完整性校验(外键存在性)                                │
│     - 业务规则校验(工序流转/状态合法性)                         │
│     - 数据平衡校验(工单投入=产出+在制+不良)                     │
│     - 错误数据写入错误表，不阻塞主流程                          │
└───────────────────────────┬─────────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────────────┐
│  5. 数据加载层 (Load)                                           │
│     - 批量写入(1000条/批)                                       │
│     - 事务保证(单表或多表同事务)                                │
│     - ID映射表维护(旧ID→新ID)                                   │
│     - 写入校验(写入后回查比对)                                  │
└───────────────────────────┬─────────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────────────┐
│  6. 迁移校验报告                                                │
│     - 总记录数 / 成功数 / 失败数                                │
│     - 失败明细(原因+原始数据)                                   │
│     - 数据一致性核对报表                                        │
│     - 迁移前后数据对比                                          │
└─────────────────────────────────────────────────────────────────┘
```

### 新旧系统并行运行方案

在过渡期内实现"双写+校验+对账"，确保零风险切换：

```
                 业务操作
                    │
                    ▼
        ┌───────────────────────┐
        │     新系统(主)        │
        │  执行业务写入/更新    │
        └───────────┬───────────┘
                    │
         ┌──────────┴──────────┐
         │                     │
         ▼                     ▼
┌──────────────────┐  ┌──────────────────┐
│ 写traceability   │  │ 同步写旧系统     │
│ 记录所有操作     │  │ (通过适配器)     │
└────────┬─────────┘  └────────┬─────────┘
         │                     │
         └──────────┬──────────┘
                    │
                    ▼
        ┌───────────────────────┐
        │   T+1 对账校验任务     │
        │  - 新旧系统数据比对   │
        │  - 差异告警与修复     │
        │  - 对账报表           │
        └───────────────────────┘
```

---

## 兼容性保障体系

### 核心系统零侵入原则

| 保障措施 | 实现方式 |
|----------|----------|
| **核心代码不修改** | 所有适配逻辑通过适配器配置+脚本实现，核心系统Git分支保持纯净 |
| **插件化架构** | 适配器作为独立插件加载，不加载适配器时系统仍以通用模式运行 |
| **版本隔离** | 行业模板和企业适配器均有版本号，支持升级/回滚/灰度发布 |
| **沙箱执行** | 自定义规则脚本运行在受限JS沙箱中，无法访问核心系统敏感API |
| **多租户兼容** | 适配器按enterprise_id隔离，不同企业可以有完全不同的配置 |
| **API版本控制** | 适配层提供独立API版本，不影响核心API |

### 数据安全与完整性保障

1. **操作审计**: 所有适配器配置变更均有审计日志
2. **配置回滚**: 适配器配置发布前自动备份，支持一键回滚
3. **预演验证**: 适配器配置变更可先在"测试模式"运行，观察不影响真实数据
4. **灰度发布**: 新配置可先应用到1条产线/1种产品验证，再全量推广
5. **数据校验**: 适配层写入核心库前经过双重校验（适配层校验+核心层校验）

---

## 无缝迁移方案

### 迁移阶段标准动作

| 阶段 | 动作 | 验证标准 | 回滚方案 |
|------|------|----------|----------|
| **1. 调研期** | 使用本手册调研表完成信息收集 | 调研报告签字确认 | - |
| **2. 适配配置期** | 在可视化配置界面完成行业模板选择+企业自定义配置 | 单元测试通过、模拟数据走通 | 重置适配器配置 |
| **3. 数据迁移演练** | 迁移测试环境3次全量+增量迁移演练 | 数据迁移成功率100%、数据对账一致 | 清空测试环境重新来过 |
| **4. 用户培训** | 关键用户+操作员培训+考试 | 考试通过率100% | 加强培训 |
| **5. 并行运行** | 双写+日对账，运行2-4周 | 连续7天对账零差异、用户可独立操作 | 停止新系统写入，继续用旧系统 |
| **6. 试点切换** | 选1条线试点新系统为主、旧系统备份 | 试点线稳定运行2周无P1问题 | 试点线切回旧流程 |
| **7. 全面切换** | 所有产线分批次切换 | 全产线稳定运行 | 全量回滚（切换前完整备份） |
| **8. 旧系统下线** | 旧系统只读保留1-3个月后归档 | 无需要旧系统支持的需求 | 重新开通旧系统只读权限 |

### 切换Checklist模板

```
□ 全量备份旧数据库 (切换前1小时)
□ 最后一次增量数据迁移完成
□ 数据迁移对账报告已签字
□ 适配器配置已发布为active版本
□ 所有设备网络连通性测试通过
□ 所有工位终端测试扫码/提交通过
□ 关键用户现场支持人员已到位
□ 产线主管确认可以开始切换
□ 应急回滚决策人已明确
□ 第一批次工单已准备好测试
□ 异常上报渠道已建立
□ 切换后1小时/4小时/8小时/24小时巡检计划已排
```

---

## 总结

本方案的核心优势：

1. ✅ **内核稳定，外壳灵活** — 通用制造核心引擎永不动摇，行业和企业差异全部通过适配器配置
2. ✅ **零代码/低代码适配** — 90%以上适配工作通过可视化配置完成，复杂逻辑支持JS脚本
3. ✅ **预置行业模板** — 8大主流行业模板开箱即用，快速启动
4. ✅ **设备驱动可插拔** — 设备协议层独立，新设备只需编写解析脚本即可接入
5. ✅ **完整的迁移工具链** — 从调研→配置→迁移→并行→切换的全流程工具体系
6. ✅ **风险可控** — 双写并行、灰度切换、一键回滚，保障生产不中断
7. ✅ **100%扩展能力** — 任何企业的个性化需求都可以通过企业自定义层满足，无需修改核心代码

调研完成后，所有调研表内容将直接录入适配器配置界面，即可完成目标企业的适配工作。
