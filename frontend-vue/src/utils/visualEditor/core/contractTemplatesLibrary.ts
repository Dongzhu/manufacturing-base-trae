export interface ContractTemplateLibrary {
  id: string
  category: 'electric_power' | 'it_smart' | 'engineering' | 'enterprise' | 'service'
  categoryName: string
  templates: ContractTemplateItem[]
}

export interface ContractTemplateItem {
  id: string
  type: string
  name: string
  description: string
  source: string
  version: string
  publishDate: string
  htmlContent: string
  fieldConfig: string
  isOfficial: boolean
}

export const contractTemplateLibraries: ContractTemplateLibrary[] = [
  {
    id: 'lib-electric-power',
    category: 'electric_power',
    categoryName: '电力电网合同模板库',
    templates: [
      {
        id: 'template-power-equipment-purchase',
        type: 'contract.power_equipment_purchase',
        name: '电力设备采购合同',
        description: '适用于电力公司采购电力设备的标准合同模板，符合《民法典》及电力行业标准',
        source: '电力行业标准',
        version: '2026版',
        publishDate: '2026',
        isOfficial: false,
        fieldConfig: JSON.stringify([
          { key: 'ContractNo', label: '合同编号', type: 'string', required: true, group: '合同信息'},
          { key: 'SignDate', label: '签订日期', type: 'date', required: true, group: '合同信息'},
          { key: 'SignLocation', label: '签订地点', type: 'string', required: true, group: '合同信息'},
          { key: 'ProjectName', label: '项目名称', type: 'string', group: '项目信息'},
          { key: 'PurchaserName', label: '甲方全称（采购方）', type: 'string', required: true, group: '甲方信息'},
          { key: 'PurchaserLegalRep', label: '甲方法定代表人', type: 'string', group: '甲方信息'},
          { key: 'PurchaserAgent', label: '甲方授权代表', type: 'string', group: '甲方信息'},
          { key: 'PurchaserAddress', label: '甲方地址', type: 'string', group: '甲方信息'},
          { key: 'PurchaserPhone', label: '甲方电话', type: 'string', group: '甲方信息'},
          { key: 'PurchaserTaxNo', label: '甲方税号', type: 'string', group: '甲方信息'},
          { key: 'PurchaserBankName', label: '甲方开户银行', type: 'string', group: '甲方信息'},
          { key: 'PurchaserBankAccount', label: '甲方银行账号', type: 'string', group: '甲方信息'},
          { key: 'SupplierName', label: '乙方全称（供应方）', type: 'string', required: true, group: '乙方信息'},
          { key: 'SupplierLegalRep', label: '乙方法定代表人', type: 'string', group: '乙方信息'},
          { key: 'SupplierAgent', label: '乙方授权代表', type: 'string', group: '乙方信息'},
          { key: 'SupplierAddress', label: '乙方地址', type: 'string', group: '乙方信息'},
          { key: 'SupplierPhone', label: '乙方电话', type: 'string', group: '乙方信息'},
          { key: 'SupplierTaxNo', label: '乙方税号', type: 'string', group: '乙方信息'},
          { key: 'SupplierBankName', label: '乙方开户银行', type: 'string', group: '乙方信息'},
          { key: 'SupplierBankAccount', label: '乙方银行账号', type: 'string', group: '乙方信息'},
          { key: 'SupplierQualification', label: '乙方资质等级', type: 'string', group: '乙方信息'},
          { key: 'EquipmentName', label: '设备名称', type: 'string', required: true, group: '设备信息'},
          { key: 'EquipmentModel', label: '设备型号', type: 'string', required: true, group: '设备信息'},
          { key: 'EquipmentSpec', label: '设备规格', type: 'text', required: true, group: '设备信息'},
          { key: 'EquipmentQuantity', label: '设备数量', type: 'number', required: true, group: '设备信息'},
          { key: 'UnitPrice', label: '设备单价', type: 'currency', group: '金额信息'},
          { key: 'TotalAmount', label: '合同总金额', type: 'currency', required: true, group: '金额信息'},
          { key: 'TaxRate', label: '税率(%)', type: 'number', group: '金额信息', default: 13 },
          { key: 'DeliveryTime', label: '交付时间', type: 'date', required: true, group: '交付条款'},
          { key: 'DeliveryLocation', label: '交付地点', type: 'string', required: true, group: '交付条款'},
          { key: 'TransportMethod', label: '运输方式', type: 'string', group: '交付条款'},
          { key: 'ShippingFee', label: '运输费用承担方', type: 'enum', group: '交付条款', options: [{ label: '甲方承担', value: 'purchaser' }, { label: '乙方承担', value: 'supplier' }], default: 'supplier' },
          { key: 'PaymentMethod', label: '付款方式', type: 'text', required: true, group: '付款条款'},
          { key: 'AdvancePaymentRatio', label: '预付款比例(%)', type: 'number', group: '付款条款', default: 30 },
          { key: 'InspectionPaymentRatio', label: '验收款比例(%)', type: 'number', group: '付款条款', default: 65 },
          { key: 'RetentionRatio', label: '质保金比例(%)', type: 'number', group: '付款条款', default: 5 },
          { key: 'WarrantyPeriod', label: '质保期(月)', type: 'number', group: '保修条款', default: 12 },
          { key: 'QualityStandard', label: '质量标准', type: 'text', group: '质量条款', default: '国家及行业现行有效标准'},
          { key: 'AcceptanceCriteria', label: '验收标准', type: 'text', required: true, group: '验收条款'},
          { key: 'LiabilityClause', label: '违约责任', type: 'text', group: '违约条款'},
          { key: 'DisputeResolution', label: '争议解决方式', type: 'enum', group: '争议条款', options: [{ label: '协商解决', value: 'negotiation' }, { label: '仲裁', value: 'arbitration' }, { label: '诉讼', value: 'lawsuit' }], default: 'lawsuit' },
          { key: 'ArbitrationInstitution', label: '仲裁机构', type: 'string', group: '争议条款'},
        ]),
        htmlContent: `
<h1 style="text-align:center;font-size:22px;font-weight:bold;">电力设备采购合同</h1>
<p style="text-align:center;">合同编号：{{ContractNo}}</p>
<p style="text-align:center;">签订地点：{{SignLocation}}</p>
<p style="text-align:center;">签订日期：{{SignDate}}</p>

<p style="text-indent:2em;">甲方（采购方）：</strong>{{PurchaserName}}</strong></p>
<p style="text-indent:2em;">法定代表人：{{PurchaserLegalRep}}</p>
<p style="text-indent:2em;">授权代表：{{PurchaserAgent}}</p>
<p style="text-indent:2em;">地址：{{PurchaserAddress}}</p>
<p style="text-indent:2em;">电话：{{PurchaserPhone}}</p>
<p style="text-indent:2em;">税号：{{PurchaserTaxNo}}</p>
<p style="text-indent:2em;">开户银行：{{PurchaserBankName}}</p>
<p style="text-indent:2em;">银行账号：{{PurchaserBankAccount}}</p>

<p style="text-indent:2em;">乙方（供应方）：</strong>{{SupplierName}}</strong></p>
<p style="text-indent:2em;">法定代表人：{{SupplierLegalRep}}</p>
<p style="text-indent:2em;">授权代表：{{SupplierAgent}}</p>
<p style="text-indent:2em;">地址：{{SupplierAddress}}</p>
<p style="text-indent:2em;">电话：{{SupplierPhone}}</p>
<p style="text-indent:2em;">税号：{{SupplierTaxNo}}</p>
<p style="text-indent:2em;">开户银行：{{SupplierBankName}}</p>
<p style="text-indent:2em;">银行账号：{{SupplierBankAccount}}</p>
<p style="text-indent:2em;">资质等级：{{SupplierQualification}}</p>

<p style="font-weight:bold;">鉴于：</p>
<p style="text-indent:2em;">1. 甲方因</strong>{{ProjectName || '电力项目建设'}}</strong>需要，拟采购一批电力设备；</p>
<p style="text-indent:2em;">2. 乙方是一家具有相应生产/销售资质和能力的电力设备供应商，能够提供甲方所需设备并满足相关技术要求；</p>
<p style="text-indent:2em;">3. 甲乙双方本着平等互利、协商一致的原则，根据《中华人民共和国民法典》及其他有关法律、法规的规定，就甲方向乙方采购电力设备事宜，达成如下协议，以兹共同遵守。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第一条 采购标的</h2>
<p style="text-indent:2em;">1.1 乙方同意按照本合同约定，向甲方供应以下电力设备：</p>
<p style="text-indent:4em;">（1）设备名称：{{EquipmentName}}</p>
<p style="text-indent:4em;">（2）设备型号：{{EquipmentModel}}</p>
<p style="text-indent:4em;">（3）设备规格：{{EquipmentSpec}}</p>
<p style="text-indent:4em;">（4）设备数量：{{EquipmentQuantity}}台（套）</p>
<p style="text-indent:4em;">（5）设备单价：人民币{{UnitPrice}}元/台（套）</p>
<p style="text-indent:2em;">1.2 详细技术参数及性能要求详见本合同</strong>附件一《设备供货清单及技术参数》</strong>。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第二条 合同价款</h2>
<p style="text-indent:2em;">2.1 本合同总价款（含税）为人民币</strong>{{TotalAmount}}元</strong>（大写：</strong>{{formatAmountToChinese(TotalAmount)}}元整</strong>）。</p>
<p style="text-indent:2em;">2.2 上述价格为固定总价，包含乙方为履行本合同项下全部义务所需的一切费用，包括但不限于设备设计、制造、原材料、零部件、包装、运输（含保险）、装卸、仓储、安装指导、调试、技术培训、售后服务、税费及合同包含的所有风险、责任等。除本合同另有明确约定外，甲方无需就本合同设备向乙方支付任何其他费用。</p>
<p style="text-indent:2em;">2.3 税率：{{TaxRate}}%，税额：人民币{{(TotalAmount * TaxRate / 100).toFixed(2)}}元。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第三条 质量标准与技术要求</h2>
<p style="text-indent:2em;">3.1 合同设备的质量标准应符合：</p>
<p style="text-indent:4em;">（1）本合同附件一《设备供货清单及技术参数》的具体约定；</p>
<p style="text-indent:4em;">（2）国家及行业现行有效的最新标准、规范及强制性要求；</p>
<p style="text-indent:4em;">（3）{{QualityStandard}}。</p>
<p style="text-indent:2em;">3.2 乙方保证所提供的合同设备是全新的、未使用过的，采用的是最佳材料和一流工艺，且符合本合同约定的质量、规格和性能要求。</p>
<p style="text-indent:2em;">3.3 乙方应向甲方提供有关设备的出厂合格证明、产品质量检验报告、技术资料（包括但不限于产品说明书、安装手册、维护手册、图纸等）等文件，这些文件应随设备一同交付。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第四条 交付与运输</h2>
<p style="text-indent:2em;">4.1 交付地点：甲方指定的</strong>{{DeliveryLocation}}</strong>。</p>
<p style="text-indent:2em;">4.2 交付时间：合同设备应于</strong>{{DeliveryTime}}</strong>前全部运抵交付地点。</p>
<p style="text-indent:2em;">4.3 运输方式：{{TransportMethod || '由乙方负责组织运输'}}。</p>
<p style="text-indent:2em;">4.4 运输费用：由{{ShippingFee === 'supplier' ? '乙方': '甲方'}}承担，已包含在合同总价中。</p>
<p style="text-indent:2em;">4.5 包装要求：乙方应对合同设备进行妥善包装，以适应长途运输、多次搬运和仓储要求，防止雨水、潮湿、震动、碰撞及其他损坏。每件包装应附有详细的装箱清单和必要的标识。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第五条 验收标准与方法</h2>
<p style="text-indent:2em;">5.1 验收依据：本合同、附件一《设备供货清单及技术参数》、设备装箱单以及相关国家/行业标准。</p>
<p style="text-indent:2em;">5.2 验收程序：</p>
<p style="text-indent:4em;">（1）设备到达交付地点后，乙方应负责卸货并整理；</p>
<p style="text-indent:4em;">（2）甲方应在收到设备后7个工作日内进行现场验收；</p>
<p style="text-indent:4em;">（3）验收内容包括设备的数量、外观、型号码格、关键部件尺寸及性能等是否符合合同要求。</p>
<p style="text-indent:2em;">5.3 验收标准：{{AcceptanceCriteria}}</p>
<p style="text-indent:2em;">5.4 验收合格：若验收结果符合合同约定，甲方应在验收合格后3个工作日内向乙方出具《设备验收合格确认书》。</p>
<p style="text-indent:2em;">5.5 验收不合格：若验收发现设备数量不符、外观损坏、型号码格错误或性能不达标等问题，甲方应在发现后3个工作日内书面通知乙方，并说明具体问题。乙方应在收到通知后7个工作日内予以处理（如更换、修复），直至验收合格。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第六条 付款方式</h2>
<p style="text-indent:2em;">6.1 支付方式：银行转账。</p>
<p style="text-indent:2em;">6.2 支付进度：</p>
<p style="text-indent:4em;">（1）预付款：本合同签订后15个工作日内，甲方支付合同总价款的{{AdvancePaymentRatio}}%作为预付款，即人民币{{(TotalAmount * AdvancePaymentRatio / 100).toFixed(2)}}元（大写：{{formatAmountToChinese(TotalAmount * AdvancePaymentRatio / 100)}}元整）；</p>
<p style="text-indent:4em;">（2）到货验收款：设备运抵交付地点并经甲方验收合格后15个工作日内，甲方支付合同总价款的{{InspectionPaymentRatio}}%，即人民币{{(TotalAmount * InspectionPaymentRatio / 100).toFixed(2)}}元（大写：{{formatAmountToChinese(TotalAmount * InspectionPaymentRatio / 100)}}元整）；</p>
<p style="text-indent:4em;">（3）质保金：剩余合同总价款的{{RetentionRatio}}%作为质量保证金，即人民币{{(TotalAmount * RetentionRatio / 100).toFixed(2)}}元（大写：{{formatAmountToChinese(TotalAmount * RetentionRatio / 100)}}元整），在设备保修期满且无质量问题后15个工作日内无息支付。</p>
<p style="text-indent:2em;">6.3 乙方应在甲方每次付款前提供合法有效的增值税专用发票，否则甲方有权拒绝付款且不承担任何违约责任。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第七条 售后服务与质保</h2>
<p style="text-indent:2em;">7.1 质保期：自设备验收合格之日起{{WarrantyPeriod}}个月。</p>
<p style="text-indent:2em;">7.2 质保期内，非因甲方使用不当或外部原因导致的设备故障，由乙方负责免费维修或更换。</p>
<p style="text-indent:2em;">7.3 质保期外，乙方应继续为甲方提供优质的售后服务，收取合理的成本费用。乙方应在接到甲方维修通知后24小时内做出响应，在48个工作日内到达现场（如遇特殊情况双方另行协商）。</p>
<p style="text-indent:2em;">7.4 乙方应定期回访甲方，了解设备使用情况，提供技术支持和培训等服务。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第八条 双方权利义务</h2>
<p style="text-indent:2em;">8.1 甲方权利义务：</p>
<p style="text-indent:4em;">（1）有权对乙方的供货进度、质量等进行监督检查，提出整改意见；</p>
<p style="text-indent:4em;">（2）按照本合同约定及时支付合同价款；</p>
<p style="text-indent:4em;">（3）向乙方提供施工所需的相关资料和文件。</p>
<p style="text-indent:2em;">8.2 乙方权利义务：</p>
<p style="text-indent:4em;">（1）有权要求甲方按照合同约定支付合同价款；</p>
<p style="text-indent:4em;">（2）按照本合同约定及甲方要求组织供货，确保设备质量和交付进度；</p>
<p style="text-indent:4em;">（3）提供设备的安装指导、调试、培训和售后服务。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第九条 违约责任</h2>
<p style="text-indent:2em;">9.1 若乙方未按照合同约定的时间、地点及质量要求交付设备，每逾期一天，应按照合同总价的0.05%向甲方支付违约金。逾期超过30天的，甲方有权解除合同，乙方应返还甲方已支付的款项，并按照合同总价的5%向甲方支付违约金。如违约金不足以弥补甲方损失的，乙方还应负责赔偿甲方的全部损失。</p>
<p style="text-indent:2em;">9.2 若甲方未按照合同约定的时间付款，每逾期一天，应按照未付款项的0.05%向乙方支付违约金。</p>
<p style="text-indent:2em;">9.3 如设备质量不符合合同约定，乙方应负责更换或维修，直至设备符合要求。因设备质量问题给甲方造成损失的，乙方应承担全部赔偿责任。</p>
<p style="text-indent:2em;">9.4 {{LiabilityClause || ''}}</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十条 争议解决</h2>
<p style="text-indent:2em;">10.1 本合同在履行过程中发生的争议，由双方协商解决；协商不成的，{{DisputeResolution === 'arbitration' ? '提交' + ArbitrationInstitution + '仲裁': '可向有管辖权的人民法院提起诉讼'}}。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十一条 其他条款</h2>
<p style="text-indent:2em;">11.1 本合同自双方签字盖章之日起生效。</p>
<p style="text-indent:2em;">11.2 本合同一式四份，甲乙双方各执两份，具有同等法律效力。</p>
<p style="text-indent:2em;">11.3 本合同未尽事宜，双方可另行签订补充协议，补充协议与本合同具有同等法律效力。</p>
<p style="text-indent:2em;">11.4 本合同附件为本合同不可分割的组成部分，与本合同具有同等法律效力。</p>

<p style="font-weight:bold;margin-top:20px;">附件：</p>
<p style="text-indent:2em;">附件一：《设备供货清单及技术参数》</p>
<p style="text-indent:2em;">附件二：《技术协议》</p>
<p style="text-indent:2em;">附件三：《售后服务承诺》</p>

<div style="margin-top:60px;display:flex;justify-content:space-between;">
  <div style="width:45%;">
    <p style="text-align:left;">甲方（盖章）：______________________</p>
    <p style="text-align:left;">法定代表人（签字）：______________________</p>
    <p style="text-align:left;">授权代表（签字）：______________________</p>
    <p style="text-align:left;">日期：{{SignDate}}</p>
  </div>
  <div style="width:45%;">
    <p style="text-align:left;">乙方（盖章）：______________________</p>
    <p style="text-align:left;">法定代表人（签字）：______________________</p>
    <p style="text-align:left;">授权代表（签字）：______________________</p>
    <p style="text-align:left;">日期：{{SignDate}}</p>
  </div>
</div>
`,
      },
      {
        id: 'template-power-grid-sale',
        type: 'contract.power_grid_sale',
        name: '电网电力购销协议',
        description: '适用于电网企业与用电企业之间的电力购销协议，符合电力行业标准',
        source: '电力行业标准',
        version: '2026版',
        publishDate: '2026',
        isOfficial: false,
        fieldConfig: JSON.stringify([
          { key: 'ContractNo', label: '合同编号', type: 'string', required: true, group: '合同信息'},
          { key: 'SignDate', label: '签订日期', type: 'date', required: true, group: '合同信息'},
          { key: 'SignLocation', label: '签订地点', type: 'string', required: true, group: '合同信息'},
          { key: 'SupplierName', label: '供电方全称（甲方）', type: 'string', required: true, group: '供电方信息'},
          { key: 'SupplierLegalRep', label: '供电方法定代表人', type: 'string', group: '供电方信息'},
          { key: 'SupplierAgent', label: '供电方授权代表', type: 'string', group: '供电方信息'},
          { key: 'SupplierAddress', label: '供电方地址', type: 'string', group: '供电方信息'},
          { key: 'SupplierPhone', label: '供电方电话', type: 'string', group: '供电方信息'},
          { key: 'SupplierTaxNo', label: '供电方税号', type: 'string', group: '供电方信息'},
          { key: 'SupplierBankName', label: '供电方开户银行', type: 'string', group: '供电方信息'},
          { key: 'SupplierBankAccount', label: '供电方银行账号', type: 'string', group: '供电方信息'},
          { key: 'BuyerName', label: '购电方全称（乙方）', type: 'string', required: true, group: '购电方信息'},
          { key: 'BuyerLegalRep', label: '购电方法定代表人', type: 'string', group: '购电方信息'},
          { key: 'BuyerAgent', label: '购电方授权代表', type: 'string', group: '购电方信息'},
          { key: 'BuyerAddress', label: '购电方地址', type: 'string', group: '购电方信息'},
          { key: 'BuyerPhone', label: '购电方电话', type: 'string', group: '购电方信息'},
          { key: 'BuyerTaxNo', label: '购电方税号', type: 'string', group: '购电方信息'},
          { key: 'BuyerBankName', label: '购电方开户银行', type: 'string', group: '购电方信息'},
          { key: 'BuyerBankAccount', label: '购电方银行账号', type: 'string', group: '购电方信息'},
          { key: 'SupplyCapacity', label: '供电容量(kW)', type: 'number', required: true, group: '供电信息'},
          { key: 'ElectricityPrice', label: '电价(元/kWh)', type: 'number', required: true, group: '电价信息'},
          { key: 'TaxRate', label: '税率(%)', type: 'number', group: '电价信息', default: 13 },
          { key: 'SettlementCycle', label: '结算周期', type: 'enum', group: '结算信息', options: [{ label: '月度结算', value: 'monthly' }, { label: '季度结算', value: 'quarterly' }], default: 'monthly' },
          { key: 'PaymentDeadline', label: '付款期限(天)', type: 'number', group: '结算信息', default: 30 },
          { key: 'ContractStartDate', label: '合同生效日期', type: 'date', required: true, group: '合同期限'},
          { key: 'ContractEndDate', label: '合同终止日期', type: 'date', required: true, group: '合同期限'},
          { key: 'PowerQualityStandard', label: '供电质量标准', type: 'text', group: '质量条款', default: '符合GB/T 12325-2008《电能质量 供电电压偏差》及相关国家标准'},
          { key: 'PowerSupplyPoint', label: '供电点', type: 'string', required: true, group: '供电信息'},
          { key: 'PowerSupplyVoltage', label: '供电电压', type: 'string', required: true, group: '供电信息'},
          { key: 'LiabilityClause', label: '违约责任', type: 'text', group: '违约条款'},
          { key: 'DisputeResolution', label: '争议解决方式', type: 'enum', group: '争议条款', options: [{ label: '协商解决', value: 'negotiation' }, { label: '仲裁', value: 'arbitration' }, { label: '诉讼', value: 'lawsuit' }], default: 'lawsuit' },
          { key: 'ArbitrationInstitution', label: '仲裁机构', type: 'string', group: '争议条款'},
        ]),
        htmlContent: `
<h1 style="text-align:center;font-size:22px;font-weight:bold;">电网电力购销协议</h1>
<p style="text-align:center;">合同编号：{{ContractNo}}</p>
<p style="text-align:center;">签订地点：{{SignLocation}}</p>
<p style="text-align:center;">签订日期：{{SignDate}}</p>

<p style="text-indent:2em;">供电方（甲方）：</strong>{{SupplierName}}</strong></p>
<p style="text-indent:2em;">法定代表人：{{SupplierLegalRep}}</p>
<p style="text-indent:2em;">授权代表：{{SupplierAgent}}</p>
<p style="text-indent:2em;">地址：{{SupplierAddress}}</p>
<p style="text-indent:2em;">电话：{{SupplierPhone}}</p>
<p style="text-indent:2em;">税号：{{SupplierTaxNo}}</p>
<p style="text-indent:2em;">开户银行：{{SupplierBankName}}</p>
<p style="text-indent:2em;">银行账号：{{SupplierBankAccount}}</p>

<p style="text-indent:2em;">购电方（乙方）：</strong>{{BuyerName}}</strong></p>
<p style="text-indent:2em;">法定代表人：{{BuyerLegalRep}}</p>
<p style="text-indent:2em;">授权代表：{{BuyerAgent}}</p>
<p style="text-indent:2em;">地址：{{BuyerAddress}}</p>
<p style="text-indent:2em;">电话：{{BuyerPhone}}</p>
<p style="text-indent:2em;">税号：{{BuyerTaxNo}}</p>
<p style="text-indent:2em;">开户银行：{{BuyerBankName}}</p>
<p style="text-indent:2em;">银行账号：{{BuyerBankAccount}}</p>

<p style="font-weight:bold;">鉴于：</p>
<p style="text-indent:2em;">1. 甲方是依法取得供电营业资格的电网企业，具备向乙方供应电力的资质和能力；</p>
<p style="text-indent:2em;">2. 乙方是合法用电主体，有电力消费需求，并已办理相关用电手续；</p>
<p style="text-indent:2em;">3. 甲乙双方本着平等互利、协商一致的原则，根据《中华人民共和国民法典》、《中华人民共和国电力法》及相关法律法规的规定，就电力购销事宜达成如下协议，以兹共同遵守。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第一条 供电范围与方式</h2>
<p style="text-indent:2em;">1.1 供电点：甲方在</strong>{{PowerSupplyPoint}}</strong>向乙方供电。</p>
<p style="text-indent:2em;">1.2 供电电压：</strong>{{PowerSupplyVoltage}}</strong>。</p>
<p style="text-indent:2em;">1.3 供电容量：甲方同意向乙方供应电力，供电容量为</strong>{{SupplyCapacity}}</strong>千瓦。</p>
<p style="text-indent:2em;">1.4 供电方式：甲方通过电网向乙方提供连续、稳定的电力供应。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第二条 电价标准</h2>
<p style="text-indent:2em;">2.1 电价：本合同约定的电价为</strong>{{ElectricityPrice}}</strong>元/千瓦时（含税，税率{{TaxRate}}%）。</p>
<p style="text-indent:2em;">2.2 电价调整：如国家或地方政府对电价政策进行调整，甲方应按照相关规定执行，并及时通知乙方。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第三条 计量与结算</h2>
<p style="text-indent:2em;">3.1 计量方式：甲方在供电点安装电能计量装置，用于计量乙方的用电量。计量装置的安装、校验和维护由甲方负责。</p>
<p style="text-indent:2em;">3.2 计量周期：以自然月为计量周期。</p>
<p style="text-indent:2em;">3.3 结算周期：{{SettlementCycle === 'monthly' ? '月度结算': '季度结算'}}。</p>
<p style="text-indent:2em;">3.4 结算方式：</p>
<p style="text-indent:4em;">（1）甲方应在每月（或每季度）结束后5个工作日内，向乙方提供电费结算单；</p>
<p style="text-indent:4em;">（2）乙方应在收到电费结算单后{{PaymentDeadline}}日内，将电费足额支付至甲方指定账户；</p>
<p style="text-indent:4em;">（3）甲方收到电费后，应向乙方开具合法有效的增值税专用发票。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第四条 供电质量</h2>
<p style="text-indent:2em;">4.1 甲方应保证供电质量符合</strong>{{PowerQualityStandard}}</strong>。</p>
<p style="text-indent:2em;">4.2 因甲方原因造成供电质量不符合标准，给乙方造成损失的，甲方应承担赔偿责任。</p>
<p style="text-indent:2em;">4.3 甲方因检修、维护等原因需要停电的，应提前7个工作日通知乙方，并尽可能减少停电时间。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第五条 合同期限</h2>
<p style="text-indent:2em;">5.1 本合同自</strong>{{ContractStartDate}}</strong>起生效，至</strong>{{ContractEndDate}}</strong>终止。</p>
<p style="text-indent:2em;">5.2 合同期满前30日，双方如无异议，本合同自动延续1年。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第六条 双方权利义务</h2>
<p style="text-indent:2em;">6.1 甲方权利义务：</p>
<p style="text-indent:4em;">（1）按照合同约定向乙方供应电力；</p>
<p style="text-indent:4em;">（2）保证供电质量符合国家相关标准；</p>
<p style="text-indent:4em;">（3）有权按照合同约定收取电费；</p>
<p style="text-indent:4em;">（4）对乙方的用电情况进行监督检查。</p>
<p style="text-indent:2em;">6.2 乙方权利义务：</p>
<p style="text-indent:4em;">（1）按照合同约定使用电力；</p>
<p style="text-indent:4em;">（2）按照合同约定按时支付电费；</p>
<p style="text-indent:4em;">（3）配合甲方进行用电检查和计量装置校验；</p>
<p style="text-indent:4em;">（4）不得擅自改变用电性质或超负荷用电。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第七条 违约责任</h2>
<p style="text-indent:2em;">7.1 甲方违约责任：</p>
<p style="text-indent:4em;">（1）因甲方原因造成停电，每停电1小时，应按照乙方上年度平均小时电费的1倍向乙方支付违约金；</p>
<p style="text-indent:4em;">（2）因供电质量不符合标准给乙方造成损失的，甲方应承担赔偿责任。</p>
<p style="text-indent:2em;">7.2 乙方违约责任：</p>
<p style="text-indent:4em;">（1）乙方未按照合同约定的时间支付电费，每逾期1天，应按照未付款项的0.05%向甲方支付违约金；</p>
<p style="text-indent:4em;">（2）逾期超过30天的，甲方有权采取停电措施，并追缴欠费及违约金；</p>
<p style="text-indent:4em;">（3）乙方擅自改变用电性质或超负荷用电的，甲方有权要求乙方恢复原状，并按照相关规定收取违约金。</p>
<p style="text-indent:2em;">7.3 {{LiabilityClause || ''}}</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第八条 争议解决</h2>
<p style="text-indent:2em;">8.1 本合同在履行过程中发生的争议，由双方协商解决；协商不成的，{{DisputeResolution === 'arbitration' ? '提交' + ArbitrationInstitution + '仲裁': '可向有管辖权的人民法院提起诉讼'}}。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第九条 其他条款</h2>
<p style="text-indent:2em;">9.1 本合同自双方签字盖章之日起生效。</p>
<p style="text-indent:2em;">9.2 本合同一式四份，甲乙双方各执两份，具有同等法律效力。</p>
<p style="text-indent:2em;">9.3 本合同未尽事宜，双方可另行签订补充协议，补充协议与本合同具有同等法律效力。</p>

<div style="margin-top:60px;display:flex;justify-content:space-between;">
  <div style="width:45%;">
    <p style="text-align:left;">供电方（盖章）：______________________</p>
    <p style="text-align:left;">法定代表人（签字）：______________________</p>
    <p style="text-align:left;">授权代表（签字）：______________________</p>
    <p style="text-align:left;">日期：{{SignDate}}</p>
  </div>
  <div style="width:45%;">
    <p style="text-align:left;">购电方（盖章）：______________________</p>
    <p style="text-align:left;">法定代表人（签字）：______________________</p>
    <p style="text-align:left;">授权代表（签字）：______________________</p>
    <p style="text-align:left;">日期：{{SignDate}}</p>
  </div>
</div>
`,
      },
      {
        id: 'template-power-construction',
        type: 'contract.power_construction',
        name: '电力工程施工合同',
        description: '适用于电力工程施工项目，参照GF-2017-0201建设工程施工合同示范文本',
        source: '国家电网标准',
        version: '2026版',
        publishDate: '2026',
        isOfficial: false,
        fieldConfig: JSON.stringify([
          { key: 'ContractNo', label: '合同编号', type: 'string', required: true, group: '合同信息'},
          { key: 'SignDate', label: '签订日期', type: 'date', required: true, group: '合同信息'},
          { key: 'SignLocation', label: '签订地点', type: 'string', required: true, group: '合同信息'},
          { key: 'ProjectName', label: '工程名称', type: 'string', required: true, group: '项目信息'},
          { key: 'ProjectLocation', label: '工程地点', type: 'string', required: true, group: '项目信息'},
          { key: 'ProjectScale', label: '工程规模', type: 'string', group: '项目信息'},
          { key: 'OwnerName', label: '发包人全称', type: 'string', required: true, group: '发包人信息'},
          { key: 'OwnerLegalRep', label: '发包方法定代表人', type: 'string', group: '发包人信息'},
          { key: 'OwnerAgent', label: '发包人授权代表', type: 'string', group: '发包人信息'},
          { key: 'OwnerAddress', label: '发包人地址', type: 'string', group: '发包人信息'},
          { key: 'OwnerPhone', label: '发包人电话', type: 'string', group: '发包人信息'},
          { key: 'OwnerTaxNo', label: '发包人税号', type: 'string', group: '发包人信息'},
          { key: 'OwnerBankName', label: '发包人开户银行', type: 'string', group: '发包人信息'},
          { key: 'OwnerBankAccount', label: '发包人银行账号', type: 'string', group: '发包人信息'},
          { key: 'ContractorName', label: '承包人全称', type: 'string', required: true, group: '承包人信息'},
          { key: 'ContractorLegalRep', label: '承包方法定代表人', type: 'string', group: '承包人信息'},
          { key: 'ContractorAgent', label: '承包人授权代表', type: 'string', group: '承包人信息'},
          { key: 'ContractorAddress', label: '承包人地址', type: 'string', group: '承包人信息'},
          { key: 'ContractorPhone', label: '承包人电话', type: 'string', group: '承包人信息'},
          { key: 'ContractorTaxNo', label: '承包人税号', type: 'string', group: '承包人信息'},
          { key: 'ContractorBankName', label: '承包人开户银行', type: 'string', group: '承包人信息'},
          { key: 'ContractorBankAccount', label: '承包人银行账号', type: 'string', group: '承包人信息'},
          { key: 'ContractorQualification', label: '承包人资质等级', type: 'string', required: true, group: '承包人信息'},
          { key: 'ContractorProjectManager', label: '项目经理姓名', type: 'string', required: true, group: '承包人信息'},
          { key: 'ContractorProjectManagerCert', label: '项目经理证书编号', type: 'string', required: true, group: '承包人信息'},
          { key: 'TotalAmount', label: '合同总金额', type: 'currency', required: true, group: '金额信息'},
          { key: 'TaxRate', label: '税率(%)', type: 'number', group: '金额信息', default: 9 },
          { key: 'ConstructionScope', label: '施工范围', type: 'text', required: true, group: '施工条款'},
          { key: 'ConstructionContent', label: '施工内容', type: 'text', required: true, group: '施工条款'},
          { key: 'StartDate', label: '开工日期', type: 'date', required: true, group: '工期条款'},
          { key: 'EndDate', label: '竣工日期', type: 'date', required: true, group: '工期条款'},
          { key: 'TotalCalendarDays', label: '总工期(日历天)', type: 'number', required: true, group: '工期条款'},
          { key: 'QualityStandard', label: '质量标准', type: 'text', group: '质量条款', default: '合格，符合国家及行业现行有效标准'},
          { key: 'QualityLevel', label: '质量等级', type: 'enum', group: '质量条款', options: [{ label: '合格', value: 'qualified' }, { label: '优良', value: 'excellent' }], default: 'qualified' },
          { key: 'WarrantyPeriod', label: '保修期(月)', type: 'number', group: '保修条款', default: 24 },
          { key: 'PaymentMethod', label: '付款方式', type: 'text', required: true, group: '付款条款'},
          { key: 'AdvancePaymentRatio', label: '预付款比例(%)', type: 'number', group: '付款条款', default: 30 },
          { key: 'ProgressPaymentRatio', label: '进度款比例(%)', type: 'number', group: '付款条款', default: 80 },
          { key: 'RetentionRatio', label: '质保金比例(%)', type: 'number', group: '付款条款', default: 5 },
          { key: 'SupervisorName', label: '监理单位名称', type: 'string', group: '监理信息'},
          { key: 'SupervisorAgent', label: '总监理工程师', type: 'string', group: '监理信息'},
          { key: 'LiabilityClause', label: '违约责任', type: 'text', group: '违约条款'},
          { key: 'DisputeResolution', label: '争议解决方式', type: 'enum', group: '争议条款', options: [{ label: '协商解决', value: 'negotiation' }, { label: '仲裁', value: 'arbitration' }, { label: '诉讼', value: 'lawsuit' }], default: 'lawsuit' },
          { key: 'ArbitrationInstitution', label: '仲裁机构', type: 'string', group: '争议条款'},
        ]),
        htmlContent: `
<h1 style="text-align:center;font-size:22px;font-weight:bold;">电力工程施工合同</h1>
<p style="text-align:center;">合同编号：{{ContractNo}}</p>
<p style="text-align:center;">签订地点：{{SignLocation}}</p>
<p style="text-align:center;">签订日期：{{SignDate}}</p>

<p style="text-indent:2em;">发包人（甲方）：</strong>{{OwnerName}}</strong></p>
<p style="text-indent:2em;">法定代表人：{{OwnerLegalRep}}</p>
<p style="text-indent:2em;">授权代表：{{OwnerAgent}}</p>
<p style="text-indent:2em;">地址：{{OwnerAddress}}</p>
<p style="text-indent:2em;">电话：{{OwnerPhone}}</p>
<p style="text-indent:2em;">税号：{{OwnerTaxNo}}</p>
<p style="text-indent:2em;">开户银行：{{OwnerBankName}}</p>
<p style="text-indent:2em;">银行账号：{{OwnerBankAccount}}</p>

<p style="text-indent:2em;">承包人（乙方）：</strong>{{ContractorName}}</strong></p>
<p style="text-indent:2em;">法定代表人：{{ContractorLegalRep}}</p>
<p style="text-indent:2em;">授权代表：{{ContractorAgent}}</p>
<p style="text-indent:2em;">地址：{{ContractorAddress}}</p>
<p style="text-indent:2em;">电话：{{ContractorPhone}}</p>
<p style="text-indent:2em;">税号：{{ContractorTaxNo}}</p>
<p style="text-indent:2em;">开户银行：{{ContractorBankName}}</p>
<p style="text-indent:2em;">银行账号：{{ContractorBankAccount}}</p>
<p style="text-indent:2em;">资质等级：{{ContractorQualification}}</p>
<p style="text-indent:2em;">项目经理：{{ContractorProjectManager}}（证书编号：{{ContractorProjectManagerCert}}）</p>

<p style="font-weight:bold;">鉴于：</p>
<p style="text-indent:2em;">1. 发包人拟建设</strong>{{ProjectName}}</strong>工程，已具备发包条件；</p>
<p style="text-indent:2em;">2. 承包人具备相应的施工资质和能力，愿意承接本工程施工任务；</p>
<p style="text-indent:2em;">3. 双方根据《中华人民共和国民法典》、《中华人民共和国建筑法》、《中华人民共和国招标投标法》及相关法律法规的规定，遵循平等、自愿、公平和诚实信用的原则，就本工程施工事宜协商一致，订立本合同。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第一条 工程概况</h2>
<p style="text-indent:2em;">1.1 工程名称：</strong>{{ProjectName}}</strong></p>
<p style="text-indent:2em;">1.2 工程地点：</strong>{{ProjectLocation}}</strong></p>
<p style="text-indent:2em;">1.3 工程规模：{{ProjectScale}}</p>
<p style="text-indent:2em;">1.4 施工范围：{{ConstructionScope}}</p>
<p style="text-indent:2em;">1.5 施工内容：{{ConstructionContent}}</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第二条 合同工期</h2>
<p style="text-indent:2em;">2.1 开工日期：</strong>{{StartDate}}</strong></p>
<p style="text-indent:2em;">2.2 竣工日期：</strong>{{EndDate}}</strong></p>
<p style="text-indent:2em;">2.3 总工期：</strong>{{TotalCalendarDays}}</strong>日历天</p>
<p style="text-indent:2em;">2.4 承包人应按照合同约定的工期完成工程施工，确保工程按期竣工。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第三条 质量标准</h2>
<p style="text-indent:2em;">3.1 工程质量应符合</strong>{{QualityStandard}}</strong>。</p>
<p style="text-indent:2em;">3.2 工程质量等级：</strong>{{QualityLevel === 'qualified' ? '合格': '优良'}}</strong>。</p>
<p style="text-indent:2em;">3.3 承包人应建立质量管理体系，严格按照设计文件和施工规范进行施工，确保工程质量。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第四条 合同价款</h2>
<p style="text-indent:2em;">4.1 签约合同价（含税）：人民币</strong>{{TotalAmount}}元</strong>（大写：</strong>{{formatAmountToChinese(TotalAmount)}}元整</strong>）。</p>
<p style="text-indent:2em;">4.2 税率：{{TaxRate}}%，税额：人民币{{(TotalAmount * TaxRate / 100).toFixed(2)}}元。</p>
<p style="text-indent:2em;">4.3 合同价款形式：{{PaymentMethod || '固定总价合同'}}。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第五条 付款方式</h2>
<p style="text-indent:2em;">5.1 支付方式：银行转账。</p>
<p style="text-indent:2em;">5.2 支付进度：</p>
<p style="text-indent:4em;">（1）预付款：合同签订后15个工作日内，发包人支付合同总价款的{{AdvancePaymentRatio}}%作为预付款，即人民币{{(TotalAmount * AdvancePaymentRatio / 100).toFixed(2)}}元（大写：{{formatAmountToChinese(TotalAmount * AdvancePaymentRatio / 100)}}元整）；</p>
<p style="text-indent:4em;">（2）进度款：工程进度达到约定节点后，承包人提交进度款申请，经监理单位审核、发包人确认后15个工作日内，支付至已完成工程量的{{ProgressPaymentRatio}}%；</p>
<p style="text-indent:4em;">（3）竣工结算款：工程竣工验收合格并完成结算审计后15个工作日内，支付至结算总价款的{{100 - RetentionRatio}}%；</p>
<p style="text-indent:4em;">（4）质保金：剩余结算总价款的{{RetentionRatio}}%作为质量保证金，在工程竣工验收合格之日起满{{WarrantyPeriod / 12}}年后15个工作日内，如无质量问题且承包人履行完毕质保义务，发包人无息返还。</p>
<p style="text-indent:2em;">5.3 承包人应在发包人每次付款前提供合法有效的增值税专用发票，否则发包人有权拒绝付款且不承担任何违约责任。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第六条 监理与管理</h2>
<p style="text-indent:2em;">6.1 监理单位：{{SupervisorName || '无'}}</p>
<p style="text-indent:2em;">6.2 总监理工程师：{{SupervisorAgent || '无'}}</p>
<p style="text-indent:2em;">6.3 发包人委托监理单位对工程施工进行监督管理，承包人应接受监理单位的监督和检查。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第七条 双方权利义务</h2>
<p style="text-indent:2em;">7.1 发包人权利义务：</p>
<p style="text-indent:4em;">（1）有权对工程质量、进度、安全进行监督检查；</p>
<p style="text-indent:4em;">（2）按照合同约定及时支付工程款；</p>
<p style="text-indent:4em;">（3）提供施工所需的场地和条件；</p>
<p style="text-indent:4em;">（4）组织工程竣工验收。</p>
<p style="text-indent:2em;">7.2 承包人权利义务：</p>
<p style="text-indent:4em;">（1）有权要求发包人按照合同约定支付工程款；</p>
<p style="text-indent:4em;">（2）按照合同约定完成工程施工，确保工程质量和工期；</p>
<p style="text-indent:4em;">（3）负责施工现场的管理，做好安全生产和文明施工；</p>
<p style="text-indent:4em;">（4）按照国家相关规定及合同约定采购工程所需的材料和设备，确保材料和设备的质量符合要求；</p>
<p style="text-indent:4em;">（5）在工程竣工后，负责整理和提交竣工资料，配合发包人进行竣工验收工作。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第八条 安全文明施工与环境保护</h2>
<p style="text-indent:2em;">8.1 承包人应建立安全生产管理体系，落实安全生产责任制，确保施工现场安全。</p>
<p style="text-indent:2em;">8.2 承包人应遵守国家及地方有关环境保护的规定，采取有效措施减少施工对环境的影响。</p>
<p style="text-indent:2em;">8.3 因承包人原因造成安全事故或环境污染，承包人应承担全部责任和费用。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第九条 材料与设备</h2>
<p style="text-indent:2em;">9.1 承包人负责采购的材料和设备，应符合合同约定的质量标准和规格型号，并在采购前将样品及相关资料提交发包人审核，经发包人确认后方可采购。</p>
<p style="text-indent:2em;">9.2 发包人供应的材料和设备，承包人应负责验收和保管，因承包人保管不善造成损坏的，承包人应承担赔偿责任。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十条 变更与签证</h2>
<p style="text-indent:2em;">10.1 工程变更须经发包人、监理单位和承包人三方确认，并办理书面变更手续。</p>
<p style="text-indent:2em;">10.2 变更价款的确定：按照合同约定的计价方式计算，如合同未约定，则按照国家及行业相关规定执行。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十一条 竣工验收</h2>
<p style="text-indent:2em;">11.1 工程竣工后，承包人应向发包人提交竣工验收申请报告，并提交完整的竣工资料。</p>
<p style="text-indent:2em;">11.2 发包人应在收到承包人竣工验收申请报告及竣工资料后的15个工作日内组织验收。</p>
<p style="text-indent:2em;">11.3 验收合格后，双方应签署竣工验收报告。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十二条 保修条款</h2>
<p style="text-indent:2em;">12.1 保修期：自工程竣工验收合格之日起{{WarrantyPeriod}}个月。</p>
<p style="text-indent:2em;">12.2 保修期内，非因发包人使用不当或外部原因导致的工程质量问题，由承包人负责免费维修或更换。</p>
<p style="text-indent:2em;">12.3 承包人接到发包人保修通知后，应在24小时内响应，在72小时内到达现场进行维修。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十三条 违约责任</h2>
<p style="text-indent:2em;">13.1 发包人违约责任：</p>
<p style="text-indent:4em;">（1）发包人未按照合同约定的时间支付工程款，每逾期1天，应按照未付款项的0.05%向承包人支付违约金；</p>
<p style="text-indent:4em;">（2）因发包人原因造成工期延误，发包人应顺延工期，并承担相应的费用。</p>
<p style="text-indent:2em;">13.2 承包人违约责任：</p>
<p style="text-indent:4em;">（1）承包人未按照合同约定的时间完成工程施工，每逾期1天，应按照合同总价的0.05%向发包人支付违约金；</p>
<p style="text-indent:4em;">（2）工程质量不符合合同约定，承包人应负责无偿返工直至达到合格标准，由此造成的工期延误及经济损失由承包人承担；</p>
<p style="text-indent:4em;">（3）因承包人原因造成安全事故，承包人应承担全部责任和费用，并向发包人支付合同总价5%的违约金。</p>
<p style="text-indent:2em;">13.3 {{LiabilityClause || ''}}</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十四条 争议解决</h2>
<p style="text-indent:2em;">14.1 本合同在履行过程中发生的争议，由双方协商解决；协商不成的，{{DisputeResolution === 'arbitration' ? '提交' + ArbitrationInstitution + '仲裁': '可向有管辖权的人民法院提起诉讼'}}。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十五条 其他条款</h2>
<p style="text-indent:2em;">15.1 本合同自双方签字盖章之日起生效。</p>
<p style="text-indent:2em;">15.2 本合同一式六份，发包人执三份，承包人执三份，具有同等法律效力。</p>
<p style="text-indent:2em;">15.3 本合同未尽事宜，双方可另行签订补充协议，补充协议与本合同具有同等法律效力。</p>
<p style="text-indent:2em;">15.4 本合同附件为本合同不可分割的组成部分，与本合同具有同等法律效力。</p>

<p style="font-weight:bold;margin-top:20px;">附件：</p>
<p style="text-indent:2em;">附件一：《工程量清单》</p>
<p style="text-indent:2em;">附件二：《施工图纸及技术要求》</p>
<p style="text-indent:2em;">附件三：《安全生产协议》</p>

<div style="margin-top:60px;display:flex;justify-content:space-between;">
  <div style="width:45%;">
    <p style="text-align:left;">发包人（盖章）：______________________</p>
    <p style="text-align:left;">法定代表人（签字）：______________________</p>
    <p style="text-align:left;">授权代表（签字）：______________________</p>
    <p style="text-align:left;">日期：{{SignDate}}</p>
  </div>
  <div style="width:45%;">
    <p style="text-align:left;">承包人（盖章）：______________________</p>
    <p style="text-align:left;">法定代表人（签字）：______________________</p>
    <p style="text-align:left;">授权代表（签字）：______________________</p>
    <p style="text-align:left;">日期：{{SignDate}}</p>
  </div>
</div>
`,
      },
    ],
  },
  {
    id: 'lib-it-smart',
    category: 'it_smart',
    categoryName: '智能化信息化合同模板库',
    templates: [
      {
        id: 'template-smart-engineering',
        type: 'contract.smart_engineering',
        name: '智能化工程施工合同',
        description: '适用于智能化系统集成项目的标准合同，符合建筑智能化行业标准',
        source: '行业标准',
        version: '2026版',
        publishDate: '2026',
        isOfficial: false,
        fieldConfig: JSON.stringify([
          { key: 'ContractNo', label: '合同编号', type: 'string', required: true, group: '合同信息'},
          { key: 'SignDate', label: '签订日期', type: 'date', required: true, group: '合同信息'},
          { key: 'SignLocation', label: '签订地点', type: 'string', required: true, group: '合同信息'},
          { key: 'ProjectName', label: '项目名称', type: 'string', required: true, group: '项目信息'},
          { key: 'ProjectLocation', label: '项目地点', type: 'string', required: true, group: '项目信息'},
          { key: 'OwnerName', label: '建设单位全称（甲方）', type: 'string', required: true, group: '甲方信息'},
          { key: 'OwnerLegalRep', label: '甲方法定代表人', type: 'string', group: '甲方信息'},
          { key: 'OwnerAgent', label: '甲方授权代表', type: 'string', group: '甲方信息'},
          { key: 'OwnerAddress', label: '甲方地址', type: 'string', group: '甲方信息'},
          { key: 'OwnerPhone', label: '甲方电话', type: 'string', group: '甲方信息'},
          { key: 'OwnerContact', label: '甲方联系人', type: 'string', group: '甲方信息'},
          { key: 'OwnerTaxNo', label: '甲方税号', type: 'string', group: '甲方信息'},
          { key: 'OwnerBankName', label: '甲方开户银行', type: 'string', group: '甲方信息'},
          { key: 'OwnerBankAccount', label: '甲方银行账号', type: 'string', group: '甲方信息'},
          { key: 'ContractorName', label: '承包单位全称（乙方）', type: 'string', required: true, group: '乙方信息'},
          { key: 'ContractorLegalRep', label: '乙方法定代表人', type: 'string', group: '乙方信息'},
          { key: 'ContractorAgent', label: '乙方授权代表', type: 'string', group: '乙方信息'},
          { key: 'ContractorAddress', label: '乙方地址', type: 'string', group: '乙方信息'},
          { key: 'ContractorPhone', label: '乙方电话', type: 'string', group: '乙方信息'},
          { key: 'ContractorContact', label: '乙方联系人', type: 'string', group: '乙方信息'},
          { key: 'ContractorQualification', label: '乙方资质等级', type: 'string', required: true, group: '乙方信息'},
          { key: 'ContractorProjectManager', label: '项目经理姓名', type: 'string', required: true, group: '乙方信息'},
          { key: 'ContractorProjectManagerCert', label: '项目经理证书编号', type: 'string', group: '乙方信息'},
          { key: 'ContractorTaxNo', label: '乙方税号', type: 'string', group: '乙方信息'},
          { key: 'ContractorBankName', label: '乙方开户银行', type: 'string', group: '乙方信息'},
          { key: 'ContractorBankAccount', label: '乙方银行账号', type: 'string', group: '乙方信息'},
          { key: 'TotalAmount', label: '合同总金额', type: 'currency', required: true, group: '金额信息'},
          { key: 'TaxRate', label: '税率(%)', type: 'number', group: '金额信息', default: 9 },
          { key: 'ConstructionScope', label: '施工范围', type: 'text', required: true, group: '施工条款'},
          { key: 'SystemList', label: '智能化系统清单', type: 'text', required: true, group: '施工条款'},
          { key: 'StartDate', label: '开工日期', type: 'date', required: true, group: '工期条款'},
          { key: 'EndDate', label: '竣工日期', type: 'date', required: true, group: '工期条款'},
          { key: 'TotalCalendarDays', label: '总工期(日历天)', type: 'number', required: true, group: '工期条款'},
          { key: 'QualityStandard', label: '质量标准', type: 'text', group: '质量条款', default: '符合国家及行业现行有效标准，达到合格等级'},
          { key: 'WarrantyPeriod', label: '质保期(月)', type: 'number', group: '保修条款', default: 24 },
          { key: 'PaymentMethod', label: '付款方式', type: 'text', required: true, group: '付款条款'},
          { key: 'AdvancePaymentRatio', label: '预付款比例(%)', type: 'number', group: '付款条款', default: 30 },
          { key: 'ProgressPaymentRatio', label: '进度款比例(%)', type: 'number', group: '付款条款', default: 80 },
          { key: 'RetentionRatio', label: '质保金比例(%)', type: 'number', group: '付款条款', default: 5 },
          { key: 'TrainingContent', label: '培训内容', type: 'text', group: '培训条款'},
          { key: 'TrainingDuration', label: '培训时长(天)', type: 'number', group: '培训条款', default: 3 },
          { key: 'TrainingPersonCount', label: '培训人数', type: 'number', group: '培训条款', default: 5 },
          { key: 'IntellectualProperty', label: '知识产权归属', type: 'enum', group: '知识产权', options: [{ label: '甲方所有', value: 'owner' }, { label: '乙方所有', value: 'contractor' }, { label: '双方共有', value: 'both' }], default: 'owner' },
          { key: 'ConfidentialityTerm', label: '保密期限(年)', type: 'number', group: '保密条款', default: 3 },
          { key: 'LiabilityClause', label: '违约责任', type: 'text', group: '违约条款'},
          { key: 'DisputeResolution', label: '争议解决方式', type: 'enum', group: '争议条款', options: [{ label: '协商解决', value: 'negotiation' }, { label: '仲裁', value: 'arbitration' }, { label: '诉讼', value: 'lawsuit' }], default: 'lawsuit' },
          { key: 'ArbitrationInstitution', label: '仲裁机构', type: 'string', group: '争议条款'},
        ]),
        htmlContent: `
<h1 style="text-align:center;font-size:22px;font-weight:bold;">智能化工程施工合同</h1>
<p style="text-align:center;">合同编号：{{ContractNo}}</p>
<p style="text-align:center;">签订地点：{{SignLocation}}</p>
<p style="text-align:center;">签订日期：{{SignDate}}</p>

<p style="text-indent:2em;">建设单位（甲方）：</strong>{{OwnerName}}</strong></p>
<p style="text-indent:2em;">法定代表人：{{OwnerLegalRep}}</p>
<p style="text-indent:2em;">授权代表：{{OwnerAgent}}</p>
<p style="text-indent:2em;">地址：{{OwnerAddress}}</p>
<p style="text-indent:2em;">电话：{{OwnerPhone}}</p>
<p style="text-indent:2em;">联系人：{{OwnerContact}}</p>
<p style="text-indent:2em;">税号：{{OwnerTaxNo}}</p>
<p style="text-indent:2em;">开户银行：{{OwnerBankName}}</p>
<p style="text-indent:2em;">银行账号：{{OwnerBankAccount}}</p>

<p style="text-indent:2em;">承包单位（乙方）：</strong>{{ContractorName}}</strong></p>
<p style="text-indent:2em;">法定代表人：{{ContractorLegalRep}}</p>
<p style="text-indent:2em;">授权代表：{{ContractorAgent}}</p>
<p style="text-indent:2em;">地址：{{ContractorAddress}}</p>
<p style="text-indent:2em;">电话：{{ContractorPhone}}</p>
<p style="text-indent:2em;">联系人：{{ContractorContact}}</p>
<p style="text-indent:2em;">资质等级：{{ContractorQualification}}</p>
<p style="text-indent:2em;">项目经理：{{ContractorProjectManager}}（证书编号：{{ContractorProjectManagerCert}}）</p>
<p style="text-indent:2em;">税号：{{ContractorTaxNo}}</p>
<p style="text-indent:2em;">开户银行：{{ContractorBankName}}</p>
<p style="text-indent:2em;">银行账号：{{ContractorBankAccount}}</p>

<p style="font-weight:bold;">鉴于：</p>
<p style="text-indent:2em;">1. 甲方拟建设</strong>{{ProjectName}}</strong>智能化系统工程，已具备发包条件；</p>
<p style="text-indent:2em;">2. 乙方是一家具有相应智能化工程施工资质和能力的企业，能够提供甲方所需的智能化系统集成服务并满足相关技术要求；</p>
<p style="text-indent:2em;">3. 甲乙双方本着平等互利、协商一致的原则，根据《中华人民共和国民法典》、《中华人民共和国建筑法》及相关法律法规的规定，就本智能化工程施工事宜达成如下协议，以兹共同遵守。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第一条 合同文件组成</h2>
<p style="text-indent:2em;">1.1 本合同文件组成及解释顺序如下：</p>
<p style="text-indent:4em;">（1）本合同协议书；</p>
<p style="text-indent:4em;">（2）中标通知书（若适用）；</p>
<p style="text-indent:4em;">（3）投标函及投标函附录（若适用）；</p>
<p style="text-indent:4em;">（4）专用合同条款；</p>
<p style="text-indent:4em;">（5）通用合同条款（参照《建设工程施工合同（示范文本）》GF-2017-0201）；</p>
<p style="text-indent:4em;">（6）技术标准和要求（含附件一）；</p>
<p style="text-indent:4em;">（7）工程量清单（含附件二）；</p>
<p style="text-indent:4em;">（8）设计图纸及说明；</p>
<p style="text-indent:4em;">（9）双方确认的洽商、变更等书面文件。</p>
<p style="text-indent:2em;">1.2 上述文件互为补充解释，不一致时以时间在后的文件为准；无时间先后则以本合同协议书为准。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第二条 工程概况</h2>
<p style="text-indent:2em;">2.1 项目名称：</strong>{{ProjectName}}</strong></p>
<p style="text-indent:2em;">2.2 项目地点：</strong>{{ProjectLocation}}</strong></p>
<p style="text-indent:2em;">2.3 施工范围：{{ConstructionScope}}</p>
<p style="text-indent:2em;">2.4 智能化系统清单：</p>
<p style="text-indent:4em;">{{SystemList}}</p>
<p style="text-indent:2em;">2.5 详细工程内容、技术参数及功能要求详见本合同</strong>附件一《智能化系统工程清单及技术要求》</strong>。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第三条 合同工期</h2>
<p style="text-indent:2em;">3.1 开工日期：</strong>{{StartDate}}</strong></p>
<p style="text-indent:2em;">3.2 竣工日期：</strong>{{EndDate}}</strong></p>
<p style="text-indent:2em;">3.3 总工期：</strong>{{TotalCalendarDays}}</strong>日历天</p>
<p style="text-indent:2em;">3.4 乙方应按照合同约定的工期完成工程施工，确保工程按期竣工。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第四条 合同价款</h2>
<p style="text-indent:2em;">4.1 签约合同价（含税）：人民币</strong>{{TotalAmount}}元</strong>（大写：</strong>{{formatAmountToChinese(TotalAmount)}}元整</strong>）。</p>
<p style="text-indent:2em;">4.2 上述价格为固定总价，包含乙方为完成本合同约定的全部工作内容所需的一切费用，包括但不限于深化设计费、设备材料费、运输费、装卸费、安装施工费、调试费、集成费、培训费、管理费、利润、税金、验收费用、售后服务及质保期内的所有费用等。除本合同另有明确约定外，甲方无需再向乙方支付任何其他费用。</p>
<p style="text-indent:2em;">4.3 税率：{{TaxRate}}%，税额：人民币{{(TotalAmount * TaxRate / 100).toFixed(2)}}元。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第五条 付款方式</h2>
<p style="text-indent:2em;">5.1 支付方式：银行转账。</p>
<p style="text-indent:2em;">5.2 支付进度：</p>
<p style="text-indent:4em;">（1）预付款：合同签订生效后15个工作日内，甲方向乙方支付合同总价款的{{AdvancePaymentRatio}}%作为预付款，即人民币{{(TotalAmount * AdvancePaymentRatio / 100).toFixed(2)}}元（大写：{{formatAmountToChinese(TotalAmount * AdvancePaymentRatio / 100)}}元整）；</p>
<p style="text-indent:4em;">（2）进度款：乙方完成主要设备到场并经甲方及监理（如有）验收合格后15个工作日内，甲方向乙方支付合同总价款的{{ProgressPaymentRatio - AdvancePaymentRatio}}%；系统安装调试完成，具备初步验收条件后15个工作日内，甲方向乙方支付至合同总价款的{{ProgressPaymentRatio}}%；</p>
<p style="text-indent:4em;">（3）竣工结算款：工程竣工验收合格并完成结算审计（如有约定）后15个工作日内，甲方向乙方支付至结算总价款的{{100 - RetentionRatio}}%；</p>
<p style="text-indent:4em;">（4）质保金：结算总价款的{{RetentionRatio}}%作为质量保证金，即人民币{{(TotalAmount * RetentionRatio / 100).toFixed(2)}}元（大写：{{formatAmountToChinese(TotalAmount * RetentionRatio / 100)}}元整），在工程竣工验收合格之日起满{{WarrantyPeriod / 12}}年后15个工作日内，如无质量问题且乙方履行完毕质保义务，甲方无息返还。</p>
<p style="text-indent:2em;">5.3 乙方应在甲方每次付款前提供合法有效的增值税专用发票，否则甲方有权拒绝付款且不承担任何违约责任。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第六条 质量标准与验收</h2>
<p style="text-indent:2em;">6.1 工程质量应符合</strong>{{QualityStandard}}</strong>。</p>
<p style="text-indent:2em;">6.2 乙方应建立质量管理体系，严格按照设计文件和施工规范进行施工，确保工程质量。</p>
<p style="text-indent:2em;">6.3 验收标准及程序：</p>
<p style="text-indent:4em;">（1）工程竣工后，乙方应提前7天向甲方提交验收申请报告，并提交完整的竣工资料；</p>
<p style="text-indent:4em;">（2）甲方应在收到乙方验收申请报告及竣工资料后的15个工作日内组织验收；</p>
<p style="text-indent:4em;">（3）如验收合格，双方应签署验收报告；</p>
<p style="text-indent:4em;">（4）如验收不合格，乙方应负责无偿返工直至达到合格标准，由此造成的工期延误及经济损失由乙方承担。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第七条 培训条款</h2>
<p style="text-indent:2em;">7.1 乙方应在工程竣工验收合格后，为甲方提供免费技术培训。</p>
<p style="text-indent:2em;">7.2 培训内容：{{TrainingContent || '智能化系统操作使用、日常维护、故障排查等'}}。</p>
<p style="text-indent:2em;">7.3 培训时长：{{TrainingDuration}}天。</p>
<p style="text-indent:2em;">7.4 培训人数：{{TrainingPersonCount}}人。</p>
<p style="text-indent:2em;">7.5 培训地点：{{ProjectLocation}}。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第八条 售后服务与质保</h2>
<p style="text-indent:2em;">8.1 质保期：自工程竣工验收合格之日起{{WarrantyPeriod}}个月。</p>
<p style="text-indent:2em;">8.2 质保期内，非因甲方使用不当或外部原因导致的系统故障，由乙方负责免费维修或更换。</p>
<p style="text-indent:2em;">8.3 乙方接到甲方报修通知后，应在4小时内响应，在24小时内到达现场进行维修（如遇特殊情况双方另行协商）。</p>
<p style="text-indent:2em;">8.4 质保期外，乙方应继续为甲方提供优质的售后服务，收取合理的成本费用。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第九条 知识产权</h2>
<p style="text-indent:2em;">9.1 本项目知识产权归{{IntellectualProperty === 'owner' ? '甲方': IntellectualProperty === 'contractor' ? '乙方': '双方共有'}}所有。</p>
<p style="text-indent:2em;">9.2 乙方保证所提供的设备、软件及技术不侵犯第三方的知识产权，如发生侵权纠纷，由乙方负责处理并承担全部责任。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十条 保密条款</h2>
<p style="text-indent:2em;">10.1 双方应对本合同内容及履行过程中知悉的对方商业秘密承担保密义务。</p>
<p style="text-indent:2em;">10.2 保密期限为{{ConfidentialityTerm}}年，自合同签订之日起计算。</p>
<p style="text-indent:2em;">10.3 保密义务不因合同终止而解除。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十一条 双方权利义务</h2>
<p style="text-indent:2em;">11.1 甲方权利义务：</p>
<p style="text-indent:4em;">（1）有权对工程质量、进度进行监督检查，提出整改意见，并要求乙方限期整改；</p>
<p style="text-indent:4em;">（2）负责协调与建设单位、监理单位等相关方的关系，为乙方施工创造有利条件；</p>
<p style="text-indent:4em;">（3）按照本合同约定及时支付工程价款；</p>
<p style="text-indent:4em;">（4）向乙方提供施工所需的相关资料和文件。</p>
<p style="text-indent:2em;">11.2 乙方权利义务：</p>
<p style="text-indent:4em;">（1）有权要求甲方按照合同约定支付工程价款；</p>
<p style="text-indent:4em;">（2）按照本合同约定及甲方要求组织施工，确保工程质量、进度和安全；</p>
<p style="text-indent:4em;">（3）负责施工现场的管理，做好环境保护、文明施工等工作，承担因乙方原因造成的环境污染、安全事故等责任；</p>
<p style="text-indent:4em;">（4）遵守国家法律法规及施工现场的各项规章制度，服从甲方的统一管理；</p>
<p style="text-indent:4em;">（5）按照国家相关规定及本合同约定采购工程所需的材料和设备，确保材料和设备的质量符合要求，并提供产品合格证明文件；</p>
<p style="text-indent:4em;">（6）在工程竣工后，负责整理和提交竣工资料，配合甲方进行竣工验收工作；</p>
<p style="text-indent:4em;">（7）质保期内负责对工程进行保修，接到甲方保修通知后，应在约定时间内响应并到达现场进行维修。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十二条 违约责任</h2>
<p style="text-indent:2em;">12.1 若乙方未按照合同约定的时间完成工程施工，每逾期1天，应按照合同总价的0.05%向甲方支付违约金。逾期超过30天的，甲方有权解除合同，乙方应返还甲方已支付的款项，并按照合同总价的5%向甲方支付违约金。如违约金不足以弥补甲方损失的，乙方还应负责赔偿甲方的全部损失。</p>
<p style="text-indent:2em;">12.2 若甲方未按照合同约定的时间支付工程价款，每逾期1天，应按照未付款项的0.05%向乙方支付违约金。</p>
<p style="text-indent:2em;">12.3 如工程质量不符合合同约定，乙方应负责无偿返工直至达到合格标准，由此造成的工期延误及经济损失由乙方承担。</p>
<p style="text-indent:2em;">12.4 {{LiabilityClause || ''}}</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十三条 不可选力</h2>
<p style="text-indent:2em;">13.1 不可选力是指不能预见、不能避免且不能克服的客观情况，包括但不限于地震、台风、洪水、火灾、战争等自然灾害和社会异常事件。</p>
<p style="text-indent:2em;">13.2 因不可选力事件导致合同无法履行或迟延履行的，遭受不可选力的一方应及时通知对方，并在不可选力事件发生后15日内提供相关证明文件。双方应根据不可选力的影响程度，协商决定是否解除合同或部分免除责任。</p>
<p style="text-indent:2em;">13.3 因不可选力事件导致的损失，由各自承担。但遭受不可选力的一方应采取合理措施减少损失，否则应承担扩大的损失责任。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十四条 合同解除</h2>
<p style="text-indent:2em;">14.1 经双方协商一致，可以解除本合同。</p>
<p style="text-indent:2em;">14.2 发生下列情形之一的，一方可以书面通知另一方解除合同：</p>
<p style="text-indent:4em;">（1）因不可选力致使合同目的无法实现的；</p>
<p style="text-indent:4em;">（2）一方明确表示或以行为表明不履行合同主要义务的；</p>
<p style="text-indent:4em;">（3）一方迟延履行主要义务，经催告后在合理期限内仍未履行的；</p>
<p style="text-indent:4em;">（4）一方违约致使合同目的无法实现的。</p>
<p style="text-indent:2em;">14.3 合同解除后，双方应按照法律规定和合同约定处理已履行部分、返还财产、赔偿损失等事宜。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十五条 通知与送达</h2>
<p style="text-indent:2em;">15.1 本合同项下的所有通知、文件、资料等应以书面形式送达。</p>
<p style="text-indent:2em;">15.2 通知可以采用专人送达、邮政快递、电子邮件等方式。以专人送达方式送达的，以对方签收之日为送达之日；以邮政快递方式送达的，以寄出后第5日为送达之日；以电子邮件方式送达的，以发送之日为送达之日。</p>
<p style="text-indent:2em;">15.3 双方确认本合同首部载明的地址、电话、电子邮箱为有效送达地址和联系方式。一方变更送达地址或联系方式的，应及时书面通知对方，否则以原地址和联系方式送达仍视为有效送达。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十六条 反商业贿赂</h2>
<p style="text-indent:2em;">16.1 双方承诺在合同履行过程中严格遵守国家反商业贿赂相关法律法规，不得向对方工作人员提供、承诺提供或暗示提供任何形式的贿赂或不当利益，包括但不限于金钱、礼品、宴请、旅游等。</p>
<p style="text-indent:2em;">16.2 如发现对方工作人员有索贿、受贿或其他不正当行为，应及时向对方举报并提供相关证据。对方应对举报内容进行调查核实，并对违规人员进行处理。</p>
<p style="text-indent:2em;">16.3 如一方违反本条规定，另一方有权解除合同，违约方应承担由此造成的全部损失，并承担相应的法律责任。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十七条 争议解决</h2>
<p style="text-indent:2em;">17.1 本合同在履行过程中发生的争议，由双方协商解决；协商不成的，{{DisputeResolution === 'arbitration' ? '提交' + ArbitrationInstitution + '仲裁': '可向有管辖权的人民法院提起诉讼'}}。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十八条 其他条款</h2>
<p style="text-indent:2em;">18.1 本合同自双方签字盖章之日起生效。</p>
<p style="text-indent:2em;">18.2 本合同一式六份，甲方执三份，乙方执三份，具有同等法律效力。</p>
<p style="text-indent:2em;">18.3 本合同未尽事宜，双方可另行签订补充协议，补充协议与本合同具有同等法律效力。</p>
<p style="text-indent:2em;">18.4 本合同附件为本合同不可分割的组成部分，与本合同具有同等法律效力。</p>
<p style="text-indent:2em;">18.5 本合同任何条款的修改，须经双方书面同意方为有效。</p>

<p style="font-weight:bold;margin-top:20px;">附件：</p>
<p style="text-indent:2em;">附件一：《智能化系统工程清单及技术要求》</p>
<p style="text-indent:2em;">附件二：《施工组织设计方案》</p>
<p style="text-indent:2em;">附件三：《安全生产协议》</p>

<div style="margin-top:60px;display:flex;justify-content:space-between;">
  <div style="width:45%;">
    <p style="text-align:left;">建设单位（盖章）：______________________</p>
    <p style="text-align:left;">法定代表人（签字）：______________________</p>
    <p style="text-align:left;">授权代表（签字）：______________________</p>
    <p style="text-align:left;">日期：{{SignDate}}</p>
  </div>
  <div style="width:45%;">
    <p style="text-align:left;">承包单位（盖章）：______________________</p>
    <p style="text-align:left;">法定代表人（签字）：______________________</p>
    <p style="text-align:left;">授权代表（签字）：______________________</p>
    <p style="text-align:left;">日期：{{SignDate}}</p>
  </div>
</div>
`,
      },
      {
        id: 'template-system-integration',
        type: 'contract.system_integration',
        name: '信息系统集成合同',
        description: '适用于信息系统集成项目，符合政府采购标准',
        source: '政府采购标准',
        version: '2026版',
        publishDate: '2026',
        isOfficial: true,
        fieldConfig: JSON.stringify([
          { key: 'ContractNo', label: '合同编号', type: 'string', required: true, group: '合同信息'},
          { key: 'SignDate', label: '签订日期', type: 'date', required: true, group: '合同信息'},
          { key: 'SignLocation', label: '签订地点', type: 'string', required: true, group: '合同信息'},
          { key: 'ProjectName', label: '项目名称', type: 'string', required: true, group: '项目信息'},
          { key: 'ClientName', label: '委托方全称（甲方）', type: 'string', required: true, group: '甲方信息'},
          { key: 'ClientLegalRep', label: '甲方法定代表人', type: 'string', group: '甲方信息'},
          { key: 'ClientAgent', label: '甲方授权代表', type: 'string', group: '甲方信息'},
          { key: 'ClientAddress', label: '甲方地址', type: 'string', group: '甲方信息'},
          { key: 'ClientPhone', label: '甲方电话', type: 'string', group: '甲方信息'},
          { key: 'ClientContact', label: '甲方联系人', type: 'string', group: '甲方信息'},
          { key: 'ClientTaxNo', label: '甲方税号', type: 'string', group: '甲方信息'},
          { key: 'ClientBankName', label: '甲方开户银行', type: 'string', group: '甲方信息'},
          { key: 'ClientBankAccount', label: '甲方银行账号', type: 'string', group: '甲方信息'},
          { key: 'VendorName', label: '受托方全称（乙方）', type: 'string', required: true, group: '乙方信息'},
          { key: 'VendorLegalRep', label: '乙方法定代表人', type: 'string', group: '乙方信息'},
          { key: 'VendorAgent', label: '乙方授权代表', type: 'string', group: '乙方信息'},
          { key: 'VendorAddress', label: '乙方地址', type: 'string', group: '乙方信息'},
          { key: 'VendorPhone', label: '乙方电话', type: 'string', group: '乙方信息'},
          { key: 'VendorContact', label: '乙方联系人', type: 'string', group: '乙方信息'},
          { key: 'VendorTaxNo', label: '乙方税号', type: 'string', group: '乙方信息'},
          { key: 'VendorBankName', label: '乙方开户银行', type: 'string', group: '乙方信息'},
          { key: 'VendorBankAccount', label: '乙方银行账号', type: 'string', group: '乙方信息'},
          { key: 'VendorQualification', label: '乙方资质等级', type: 'string', group: '乙方信息'},
          { key: 'TotalAmount', label: '合同金额', type: 'currency', required: true, group: '金额信息'},
          { key: 'TaxRate', label: '税率(%)', type: 'number', group: '金额信息', default: 6 },
          { key: 'ServiceContent', label: '服务内容', type: 'text', required: true, group: '服务条款'},
          { key: 'SystemConfig', label: '系统配置', type: 'text', required: true, group: '服务条款'},
          { key: 'DeliveryPeriod', label: '交付期限(日历天)', type: 'number', required: true, group: '交付条款'},
          { key: 'DeliveryLocation', label: '交付地点', type: 'string', required: true, group: '交付条款'},
          { key: 'WarrantyPeriod', label: '质量保证期(月)', type: 'number', group: '质保条款', default: 36 },
          { key: 'QualityStandard', label: '服务质量标准', type: 'text', required: true, group: '质量条款'},
          { key: 'AcceptanceCriteria', label: '验收标准', type: 'text', required: true, group: '验收条款'},
          { key: 'PaymentMethod', label: '付款方式', type: 'text', required: true, group: '付款条款'},
          { key: 'AdvancePaymentRatio', label: '预付款比例(%)', type: 'number', group: '付款条款', default: 30 },
          { key: 'ProgressPaymentRatio', label: '进度款比例(%)', type: 'number', group: '付款条款', default: 80 },
          { key: 'RetentionRatio', label: '质保金比例(%)', type: 'number', group: '付款条款', default: 5 },
          { key: 'IntellectualProperty', label: '知识产权归属', type: 'enum', group: '知识产权', options: [{ label: '甲方所有', value: 'client' }, { label: '乙方所有', value: 'vendor' }, { label: '双方共有', value: 'joint' }], default: 'client' },
          { key: 'ConfidentialityTerm', label: '保密期限(年)', type: 'number', group: '保密条款', default: 3 },
          { key: 'ConfidentialityClause', label: '保密条款', type: 'text', group: '保密条款'},
          { key: 'TrainingContent', label: '培训内容', type: 'text', group: '培训条款'},
          { key: 'LiabilityClause', label: '违约责任', type: 'text', group: '违约条款'},
          { key: 'DisputeResolution', label: '争议解决方式', type: 'enum', group: '争议条款', options: [{ label: '协商解决', value: 'negotiation' }, { label: '仲裁', value: 'arbitration' }, { label: '诉讼', value: 'lawsuit' }], default: 'lawsuit' },
          { key: 'ArbitrationInstitution', label: '仲裁机构', type: 'string', group: '争议条款'},
        ]),
        htmlContent: `
<h1 style="text-align:center;font-size:22px;font-weight:bold;">信息系统集成合同</h1>
<p style="text-align:center;">合同编号：{{ContractNo}}</p>
<p style="text-align:center;">签订地点：{{SignLocation}}</p>
<p style="text-align:center;">签订日期：{{SignDate}}</p>

<p style="text-indent:2em;">委托方（甲方）：</strong>{{ClientName}}</strong></p>
<p style="text-indent:2em;">法定代表人：{{ClientLegalRep}}</p>
<p style="text-indent:2em;">授权代表：{{ClientAgent}}</p>
<p style="text-indent:2em;">地址：{{ClientAddress}}</p>
<p style="text-indent:2em;">电话：{{ClientPhone}}</p>
<p style="text-indent:2em;">联系人：{{ClientContact}}</p>
<p style="text-indent:2em;">税号：{{ClientTaxNo}}</p>
<p style="text-indent:2em;">开户银行：{{ClientBankName}}</p>
<p style="text-indent:2em;">银行账号：{{ClientBankAccount}}</p>

<p style="text-indent:2em;">受托方（乙方）：</strong>{{VendorName}}</strong></p>
<p style="text-indent:2em;">法定代表人：{{VendorLegalRep}}</p>
<p style="text-indent:2em;">授权代表：{{VendorAgent}}</p>
<p style="text-indent:2em;">地址：{{VendorAddress}}</p>
<p style="text-indent:2em;">电话：{{VendorPhone}}</p>
<p style="text-indent:2em;">联系人：{{VendorContact}}</p>
<p style="text-indent:2em;">资质等级：{{VendorQualification}}</p>
<p style="text-indent:2em;">税号：{{VendorTaxNo}}</p>
<p style="text-indent:2em;">开户银行：{{VendorBankName}}</p>
<p style="text-indent:2em;">银行账号：{{VendorBankAccount}}</p>

<p style="font-weight:bold;">鉴于：</p>
<p style="text-indent:2em;">1. 甲方因</strong>{{ProjectName}}</strong>项目需要，拟委托乙方提供信息系统集成服务；</p>
<p style="text-indent:2em;">2. 乙方是一家具有相应资质和能力的信息系统集成服务商，能够提供甲方所需的系统集成服务并满足相关技术要求；</p>
<p style="text-indent:2em;">3. 甲乙双方本着平等互利、协商一致的原则，根据《中华人民共和国民法典》及相关法律法规的规定，就信息系统集成服务事宜达成如下协议，以兹共同遵守。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第一条 服务内容与范围</h2>
<p style="text-indent:2em;">1.1 服务内容：{{ServiceContent}}</p>
<p style="text-indent:2em;">1.2 系统配置：{{SystemConfig}}</p>
<p style="text-indent:2em;">1.3 详细技术参数及功能要求详见本合同</strong>附件一《系统集成技术要求书》</strong>。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第二条 合同价款</h2>
<p style="text-indent:2em;">2.1 本合同金额（含税）为人民币</strong>{{TotalAmount}}元</strong>（大写：</strong>{{formatAmountToChinese(TotalAmount)}}元整</strong>）。</p>
<p style="text-indent:2em;">2.2 上述价格为固定总价，包含乙方为完成本合同约定的全部工作内容所需的一切费用，包括但不限于系统设计费、设备采购费、运输费、安装调试费、集成费、培训费、技术服务费、利润、税金等。除本合同另有明确约定外，甲方无需再向乙方支付任何其他费用。</p>
<p style="text-indent:2em;">2.3 税率：{{TaxRate}}%，税额：人民币{{(TotalAmount * TaxRate / 100).toFixed(2)}}元。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第三条 交付期限与地点</h2>
<p style="text-indent:2em;">3.1 交付期限：合同签订后</strong>{{DeliveryPeriod}}</strong>日历天内完成交付。</p>
<p style="text-indent:2em;">3.2 交付地点：</strong>{{DeliveryLocation}}</strong>。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第四条 付款方式</h2>
<p style="text-indent:2em;">4.1 支付方式：银行转账。</p>
<p style="text-indent:2em;">4.2 支付进度：</p>
<p style="text-indent:4em;">（1）预付款：合同签订生效后15个工作日内，甲方向乙方支付合同总价款的{{AdvancePaymentRatio}}%作为预付款，即人民币{{(TotalAmount * AdvancePaymentRatio / 100).toFixed(2)}}元（大写：{{formatAmountToChinese(TotalAmount * AdvancePaymentRatio / 100)}}元整）；</p>
<p style="text-indent:4em;">（2）进度款：系统安装调试完成，具备初步验收条件后15个工作日内，甲方向乙方支付至合同总价款的{{ProgressPaymentRatio}}%；</p>
<p style="text-indent:4em;">（3）验收款：系统竣工验收合格后15个工作日内，甲方向乙方支付至合同总价款的{{100 - RetentionRatio}}%；</p>
<p style="text-indent:4em;">（4）质保金：剩余合同总价款的{{RetentionRatio}}%作为质量保证金，即人民币{{(TotalAmount * RetentionRatio / 100).toFixed(2)}}元（大写：{{formatAmountToChinese(TotalAmount * RetentionRatio / 100)}}元整），在系统验收合格之日起满{{WarrantyPeriod / 12}}年后15个工作日内，如无质量问题且乙方履行完毕质保义务，甲方无息返还。</p>
<p style="text-indent:2em;">4.3 乙方应在甲方每次付款前提供合法有效的增值税专用发票，否则甲方有权拒绝付款且不承担任何违约责任。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第五条 质量标准与验收</h2>
<p style="text-indent:2em;">5.1 服务质量标准：{{QualityStandard}}</p>
<p style="text-indent:2em;">5.2 验收标准：{{AcceptanceCriteria}}</p>
<p style="text-indent:2em;">5.3 验收程序：</p>
<p style="text-indent:4em;">（1）系统安装调试完成后，乙方应提前7天向甲方提交验收申请报告，并提交完整的技术文档和使用手册；</p>
<p style="text-indent:4em;">（2）甲方应在收到乙方验收申请报告及相关资料后的15个工作日内组织验收；</p>
<p style="text-indent:4em;">（3）如验收合格，双方应签署验收报告；</p>
<p style="text-indent:4em;">（4）如验收不合格，乙方应负责无偿整改直至达到合格标准，由此造成的延误及损失由乙方承担。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第六条 售后服务与质保</h2>
<p style="text-indent:2em;">6.1 质量保证期：自系统验收合格之日起{{WarrantyPeriod}}个月。</p>
<p style="text-indent:2em;">6.2 质保期内，非因甲方使用不当或外部原因导致的系统故障，由乙方负责免费维修或更换。</p>
<p style="text-indent:2em;">6.3 乙方接到甲方报修通知后，应在4小时内响应，在24小时内到达现场进行维修（如遇特殊情况双方另行协商）。</p>
<p style="text-indent:2em;">6.4 质保期外，乙方应继续为甲方提供优质的售后服务，收取合理的成本费用。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第七条 培训条款</h2>
<p style="text-indent:2em;">7.1 乙方应在系统验收合格后，为甲方提供免费技术培训。</p>
<p style="text-indent:2em;">7.2 培训内容：{{TrainingContent || '系统操作使用、日常维护、故障排查等'}}。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第八条 知识产权</h2>
<p style="text-indent:2em;">8.1 本项目知识产权归{{IntellectualProperty === 'client' ? '甲方': IntellectualProperty === 'vendor' ? '乙方': '双方共有'}}所有。</p>
<p style="text-indent:2em;">8.2 乙方保证所提供的软件、技术及服务不侵犯第三方的知识产权，如发生侵权纠纷，由乙方负责处理并承担全部责任。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第九条 保密条款</h2>
<p style="text-indent:2em;">9.1 {{ConfidentialityClause || '双方应对本合同内容及履行过程中知悉的对方商业秘密承担保密义务。'}}</p>
<p style="text-indent:2em;">9.2 保密期限为{{ConfidentialityTerm}}年，自合同签订之日起计算。</p>
<p style="text-indent:2em;">9.3 保密义务不因合同终止而解除。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十条 双方权利义务</h2>
<p style="text-indent:2em;">10.1 甲方权利义务：</p>
<p style="text-indent:4em;">（1）有权对乙方的服务质量、进度进行监督检查；</p>
<p style="text-indent:4em;">（2）按照本合同约定及时支付合同价款；</p>
<p style="text-indent:4em;">（3）提供乙方服务所需的场地和条件。</p>
<p style="text-indent:2em;">10.2 乙方权利义务：</p>
<p style="text-indent:4em;">（1）有权要求甲方按照合同约定支付合同价款；</p>
<p style="text-indent:4em;">（2）按照本合同约定及甲方要求提供系统集成服务；</p>
<p style="text-indent:4em;">（3）提供系统的安装调试、培训和售后服务；</p>
<p style="text-indent:4em;">（4）确保服务质量符合合同约定。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十一条 违约责任</h2>
<p style="text-indent:2em;">11.1 若乙方未按照合同约定的时间完成系统交付，每逾期1天，应按照合同总价的0.05%向甲方支付违约金。逾期超过30天的，甲方有权解除合同，乙方应返还甲方已支付的款项，并按照合同总价的5%向甲方支付违约金。</p>
<p style="text-indent:2em;">11.2 若甲方未按照合同约定的时间支付合同价款，每逾期1天，应按照未付款项的0.05%向乙方支付违约金。</p>
<p style="text-indent:2em;">11.3 如服务质量不符合合同约定，乙方应负责无偿整改直至达到合格标准，由此造成的延误及损失由乙方承担。</p>
<p style="text-indent:2em;">11.4 {{LiabilityClause || ''}}</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十二条 不可选力</h2>
<p style="text-indent:2em;">12.1 不可选力是指不能预见、不能避免且不能克服的客观情况，包括但不限于地震、台风、洪水、火灾、战争等自然灾害和社会异常事件。</p>
<p style="text-indent:2em;">12.2 因不可选力事件导致合同无法履行或迟延履行的，遭受不可选力的一方应及时通知对方，并在不可选力事件发生后15日内提供相关证明文件。双方应根据不可选力的影响程度，协商决定是否解除合同或部分免除责任。</p>
<p style="text-indent:2em;">12.3 因不可选力事件导致的损失，由各自承担。但遭受不可选力的一方应采取合理措施减少损失，否则应承担扩大的损失责任。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十三条 合同解除</h2>
<p style="text-indent:2em;">13.1 经双方协商一致，可以解除本合同。</p>
<p style="text-indent:2em;">13.2 发生下列情形之一的，一方可以书面通知另一方解除合同：</p>
<p style="text-indent:4em;">（1）因不可选力致使合同目的无法实现的；</p>
<p style="text-indent:4em;">（2）一方明确表示或以行为表明不履行合同主要义务的；</p>
<p style="text-indent:4em;">（3）一方迟延履行主要义务，经催告后在合理期限内仍未履行的；</p>
<p style="text-indent:4em;">（4）一方违约致使合同目的无法实现的。</p>
<p style="text-indent:2em;">13.3 合同解除后，双方应按照法律规定和合同约定处理已履行部分、返还财产、赔偿损失等事宜。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十四条 通知与送达</h2>
<p style="text-indent:2em;">14.1 本合同项下的所有通知、文件、资料等应以书面形式送达。</p>
<p style="text-indent:2em;">14.2 通知可以采用专人送达、邮政快递、电子邮件等方式。以专人送达方式送达的，以对方签收之日为送达之日；以邮政快递方式送达的，以寄出后第5日为送达之日；以电子邮件方式送达的，以发送之日为送达之日。</p>
<p style="text-indent:2em;">14.3 双方确认本合同首部载明的地址、电话、电子邮箱为有效送达地址和联系方式。一方变更送达地址或联系方式的，应及时书面通知对方，否则以原地址和联系方式送达仍视为有效送达。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十五条 反商业贿赂</h2>
<p style="text-indent:2em;">15.1 双方承诺在合同履行过程中严格遵守国家反商业贿赂相关法律法规，不得向对方工作人员提供、承诺提供或暗示提供任何形式的贿赂或不当利益，包括但不限于金钱、礼品、宴请、旅游等。</p>
<p style="text-indent:2em;">15.2 如发现对方工作人员有索贿、受贿或其他不正当行为，应及时向对方举报并提供相关证据。对方应对举报内容进行调查核实，并对违规人员进行处理。</p>
<p style="text-indent:2em;">15.3 如一方违反本条规定，另一方有权解除合同，违约方应承担由此造成的全部损失，并承担相应的法律责任。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十六条 争议解决</h2>
<p style="text-indent:2em;">16.1 本合同在履行过程中发生的争议，由双方协商解决；协商不成的，{{DisputeResolution === 'arbitration' ? '提交' + ArbitrationInstitution + '仲裁': '可向有管辖权的人民法院提起诉讼'}}。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十七条 其他条款</h2>
<p style="text-indent:2em;">17.1 本合同自双方签字盖章之日起生效。</p>
<p style="text-indent:2em;">17.2 本合同一式四份，甲方执两份，乙方执两份，具有同等法律效力。</p>
<p style="text-indent:2em;">17.3 本合同未尽事宜，双方可另行签订补充协议，补充协议与本合同具有同等法律效力。</p>
<p style="text-indent:2em;">17.4 本合同附件为本合同不可分割的组成部分，与本合同具有同等法律效力。</p>
<p style="text-indent:2em;">17.5 本合同任何条款的修改，须经双方书面同意方为有效。</p>

<p style="font-weight:bold;margin-top:20px;">附件：</p>
<p style="text-indent:2em;">附件一：《系统集成技术要求书》</p>
<p style="text-indent:2em;">附件二：《系统配置清单》</p>

<div style="margin-top:60px;display:flex;justify-content:space-between;">
  <div style="width:45%;">
    <p style="text-align:left;">委托方（盖章）：______________________</p>
    <p style="text-align:left;">法定代表人（签字）：______________________</p>
    <p style="text-align:left;">授权代表（签字）：______________________</p>
    <p style="text-align:left;">日期：{{SignDate}}</p>
  </div>
  <div style="width:45%;">
    <p style="text-align:left;">受托方（盖章）：______________________</p>
    <p style="text-align:left;">法定代表人（签字）：______________________</p>
    <p style="text-align:left;">授权代表（签字）：______________________</p>
    <p style="text-align:left;">日期：{{SignDate}}</p>
  </div>
</div>
`,
      },
      {
        id: 'template-software-development',
        type: 'contract.software_development',
        name: '软件开发合同',
        description: '适用于委托软件开发项目，符合政府采购标准',
        source: '政府采购标准',
        version: '2026版',
        publishDate: '2026',
        isOfficial: true,
        fieldConfig: JSON.stringify([
          { key: 'ContractNo', label: '合同编号', type: 'string', required: true, group: '合同信息'},
          { key: 'SignDate', label: '签订日期', type: 'date', required: true, group: '合同信息'},
          { key: 'SignLocation', label: '签订地点', type: 'string', required: true, group: '合同信息'},
          { key: 'ProjectName', label: '项目名称', type: 'string', required: true, group: '项目信息'},
          { key: 'ClientName', label: '委托方全称（甲方）', type: 'string', required: true, group: '甲方信息'},
          { key: 'ClientLegalRep', label: '甲方法定代表人', type: 'string', group: '甲方信息'},
          { key: 'ClientAgent', label: '甲方授权代表', type: 'string', group: '甲方信息'},
          { key: 'ClientAddress', label: '甲方地址', type: 'string', group: '甲方信息'},
          { key: 'ClientPhone', label: '甲方电话', type: 'string', group: '甲方信息'},
          { key: 'ClientContact', label: '甲方联系人', type: 'string', group: '甲方信息'},
          { key: 'ClientTaxNo', label: '甲方税号', type: 'string', group: '甲方信息'},
          { key: 'ClientBankName', label: '甲方开户银行', type: 'string', group: '甲方信息'},
          { key: 'ClientBankAccount', label: '甲方银行账号', type: 'string', group: '甲方信息'},
          { key: 'VendorName', label: '受托方全称（乙方）', type: 'string', required: true, group: '乙方信息'},
          { key: 'VendorLegalRep', label: '乙方法定代表人', type: 'string', group: '乙方信息'},
          { key: 'VendorAgent', label: '乙方授权代表', type: 'string', group: '乙方信息'},
          { key: 'VendorAddress', label: '乙方地址', type: 'string', group: '乙方信息'},
          { key: 'VendorPhone', label: '乙方电话', type: 'string', group: '乙方信息'},
          { key: 'VendorContact', label: '乙方联系人', type: 'string', group: '乙方信息'},
          { key: 'VendorTaxNo', label: '乙方税号', type: 'string', group: '乙方信息'},
          { key: 'VendorBankName', label: '乙方开户银行', type: 'string', group: '乙方信息'},
          { key: 'VendorBankAccount', label: '乙方银行账号', type: 'string', group: '乙方信息'},
          { key: 'TotalAmount', label: '合同金额', type: 'currency', required: true, group: '金额信息'},
          { key: 'TaxRate', label: '税率(%)', type: 'number', group: '金额信息', default: 6 },
          { key: 'DevelopmentScope', label: '开发范围', type: 'text', required: true, group: '开发条款'},
          { key: 'DevelopmentMethod', label: '开发方法', type: 'text', group: '开发条款', default: '敏捷开发'},
          { key: 'TechnologyStack', label: '技术栈', type: 'text', required: true, group: '开发条款'},
          { key: 'DeliveryPeriod', label: '交付期限(月)', type: 'number', required: true, group: '交付条款'},
          { key: 'DeliveryLocation', label: '交付地点', type: 'string', required: true, group: '交付条款'},
          { key: 'WarrantyPeriod', label: '质保期(月)', type: 'number', group: '质保条款', default: 12 },
          { key: 'QualityStandard', label: '质量标准', type: 'text', required: true, group: '质量条款'},
          { key: 'AcceptanceCriteria', label: '验收标准', type: 'text', required: true, group: '验收条款'},
          { key: 'PaymentMethod', label: '付款方式', type: 'text', required: true, group: '付款条款'},
          { key: 'AdvancePaymentRatio', label: '预付款比例(%)', type: 'number', group: '付款条款', default: 30 },
          { key: 'ProgressPaymentRatio', label: '进度款比例(%)', type: 'number', group: '付款条款', default: 80 },
          { key: 'RetentionRatio', label: '质保金比例(%)', type: 'number', group: '付款条款', default: 5 },
          { key: 'IntellectualProperty', label: '知识产权归属', type: 'enum', group: '知识产权', options: [{ label: '甲方所有', value: 'client' }, { label: '乙方所有', value: 'vendor' }, { label: '双方共有', value: 'joint' }], default: 'client' },
          { key: 'ConfidentialityTerm', label: '保密期限(年)', type: 'number', group: '保密条款', default: 3 },
          { key: 'ConfidentialityClause', label: '保密条款', type: 'text', group: '保密条款'},
          { key: 'TrainingContent', label: '培训内容', type: 'text', group: '培训条款'},
          { key: 'SourceCodeDelivery', label: '源代码交付', type: 'boolean', group: '交付条款', default: true },
          { key: 'LiabilityClause', label: '违约责任', type: 'text', group: '违约条款'},
          { key: 'DisputeResolution', label: '争议解决方式', type: 'enum', group: '争议条款', options: [{ label: '协商解决', value: 'negotiation' }, { label: '仲裁', value: 'arbitration' }, { label: '诉讼', value: 'lawsuit' }], default: 'lawsuit' },
          { key: 'ArbitrationInstitution', label: '仲裁机构', type: 'string', group: '争议条款'},
        ]),
        htmlContent: `
<h1 style="text-align:center;font-size:22px;font-weight:bold;">软件开发合同</h1>
<p style="text-align:center;">合同编号：{{ContractNo}}</p>
<p style="text-align:center;">签订地点：{{SignLocation}}</p>
<p style="text-align:center;">签订日期：{{SignDate}}</p>

<p style="text-indent:2em;">委托方（甲方）：</strong>{{ClientName}}</strong></p>
<p style="text-indent:2em;">法定代表人：{{ClientLegalRep}}</p>
<p style="text-indent:2em;">授权代表：{{ClientAgent}}</p>
<p style="text-indent:2em;">地址：{{ClientAddress}}</p>
<p style="text-indent:2em;">电话：{{ClientPhone}}</p>
<p style="text-indent:2em;">联系人：{{ClientContact}}</p>
<p style="text-indent:2em;">税号：{{ClientTaxNo}}</p>
<p style="text-indent:2em;">开户银行：{{ClientBankName}}</p>
<p style="text-indent:2em;">银行账号：{{ClientBankAccount}}</p>

<p style="text-indent:2em;">受托方（乙方）：</strong>{{VendorName}}</strong></p>
<p style="text-indent:2em;">法定代表人：{{VendorLegalRep}}</p>
<p style="text-indent:2em;">授权代表：{{VendorAgent}}</p>
<p style="text-indent:2em;">地址：{{VendorAddress}}</p>
<p style="text-indent:2em;">电话：{{VendorPhone}}</p>
<p style="text-indent:2em;">联系人：{{VendorContact}}</p>
<p style="text-indent:2em;">税号：{{VendorTaxNo}}</p>
<p style="text-indent:2em;">开户银行：{{VendorBankName}}</p>
<p style="text-indent:2em;">银行账号：{{VendorBankAccount}}</p>

<p style="font-weight:bold;">鉴于：</p>
<p style="text-indent:2em;">1. 甲方因</strong>{{ProjectName}}</strong>项目需要，拟委托乙方开发定制软件系统；</p>
<p style="text-indent:2em;">2. 乙方是一家具有相应软件开发资质和能力的企业，能够提供甲方所需的软件开发服务并满足相关技术要求；</p>
<p style="text-indent:2em;">3. 甲乙双方本着平等互利、协商一致的原则，根据《中华人民共和国民法典》及相关法律法规的规定，就软件开发事宜达成如下协议，以兹共同遵守。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第一条 开发范围与技术要求</h2>
<p style="text-indent:2em;">1.1 开发范围：{{DevelopmentScope}}</p>
<p style="text-indent:2em;">1.2 开发方法：{{DevelopmentMethod}}</p>
<p style="text-indent:2em;">1.3 技术栈：{{TechnologyStack}}</p>
<p style="text-indent:2em;">1.4 详细功能需求及技术规格详见本合同</strong>附件一《软件开发需求说明书》</strong>。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第二条 合同价款</h2>
<p style="text-indent:2em;">2.1 本合同金额（含税）为人民币</strong>{{TotalAmount}}元</strong>（大写：</strong>{{formatAmountToChinese(TotalAmount)}}元整</strong>）。</p>
<p style="text-indent:2em;">2.2 上述价格为固定总价，包含乙方为完成本合同约定的全部工作内容所需的一切费用，包括但不限于需求分析费、设计费、开发费、测试费、培训费、技术服务费、利润、税金等。除本合同另有明确约定外，甲方无需再向乙方支付任何其他费用。</p>
<p style="text-indent:2em;">2.3 税率：{{TaxRate}}%，税额：人民币{{(TotalAmount * TaxRate / 100).toFixed(2)}}元。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第三条 交付期限与地点</h2>
<p style="text-indent:2em;">3.1 交付期限：合同签订后</strong>{{DeliveryPeriod}}</strong>个月内完成交付。</p>
<p style="text-indent:2em;">3.2 交付地点：</strong>{{DeliveryLocation}}</strong>。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第四条 付款方式</h2>
<p style="text-indent:2em;">4.1 支付方式：银行转账。</p>
<p style="text-indent:2em;">4.2 支付进度：</p>
<p style="text-indent:4em;">（1）预付款：合同签订生效后15个工作日内，甲方向乙方支付合同总价款的{{AdvancePaymentRatio}}%作为预付款，即人民币{{(TotalAmount * AdvancePaymentRatio / 100).toFixed(2)}}元（大写：{{formatAmountToChinese(TotalAmount * AdvancePaymentRatio / 100)}}元整）；</p>
<p style="text-indent:4em;">（2）进度款：软件开发完成，具备测试条件后15个工作日内，甲方向乙方支付至合同总价款的{{ProgressPaymentRatio}}%；</p>
<p style="text-indent:4em;">（3）验收款：软件系统验收合格后15个工作日内，甲方向乙方支付至合同总价款的{{100 - RetentionRatio}}%；</p>
<p style="text-indent:4em;">（4）质保金：剩余合同总价款的{{RetentionRatio}}%作为质量保证金，即人民币{{(TotalAmount * RetentionRatio / 100).toFixed(2)}}元（大写：{{formatAmountToChinese(TotalAmount * RetentionRatio / 100)}}元整），在软件验收合格之日起满{{WarrantyPeriod / 12}}年后15个工作日内，如无质量问题且乙方履行完毕质保义务，甲方无息返还。</p>
<p style="text-indent:2em;">4.3 乙方应在甲方每次付款前提供合法有效的增值税专用发票，否则甲方有权拒绝付款且不承担任何违约责任。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第五条 质量标准与验收</h2>
<p style="text-indent:2em;">5.1 质量标准：{{QualityStandard}}</p>
<p style="text-indent:2em;">5.2 验收标准：{{AcceptanceCriteria}}</p>
<p style="text-indent:2em;">5.3 验收程序：</p>
<p style="text-indent:4em;">（1）软件开发完成后，乙方应提前7天向甲方提交验收申请报告，并提交完整的软件产品、技术文档和使用手册；</p>
<p style="text-indent:4em;">（2）甲方应在收到乙方验收申请报告及相关资料后的15个工作日内组织验收；</p>
<p style="text-indent:4em;">（3）如验收合格，双方应签署验收报告；</p>
<p style="text-indent:4em;">（4）如验收不合格，乙方应负责无偿整改直至达到合格标准，由此造成的延误及损失由乙方承担。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第六条 交付内容</h2>
<p style="text-indent:2em;">6.1 乙方应向甲方交付以下内容：</p>
<p style="text-indent:4em;">（1）完整的软件系统（含可执行程序）；</p>
<p style="text-indent:4em;">（2）{{SourceCodeDelivery ? '完整的源代码': '不含源代码'}}；</p>
<p style="text-indent:4em;">（3）技术文档（包括需求规格说明书、设计文档、测试报告等）；</p>
<p style="text-indent:4em;">（4）用户操作手册和维护手册。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第七条 售后服务与质保</h2>
<p style="text-indent:2em;">7.1 质保期：自软件验收合格之日起{{WarrantyPeriod}}个月。</p>
<p style="text-indent:2em;">7.2 质保期内，乙方负责免费修复软件缺陷和故障，提供技术支持。</p>
<p style="text-indent:2em;">7.3 乙方接到甲方技术支持请求后，应在2小时内响应。</p>
<p style="text-indent:2em;">7.4 质保期外，乙方应继续为甲方提供优质的技术服务，收取合理的成本费用。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第八条 培训条款</h2>
<p style="text-indent:2em;">8.1 乙方应在软件验收合格后，为甲方提供免费技术培训。</p>
<p style="text-indent:2em;">8.2 培训内容：{{TrainingContent || '软件操作使用、系统管理、日常维护等'}}。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第九条 知识产权</h2>
<p style="text-indent:2em;">9.1 本项目知识产权归{{IntellectualProperty === 'client' ? '甲方': IntellectualProperty === 'vendor' ? '乙方': '双方共有'}}所有。</p>
<p style="text-indent:2em;">9.2 乙方保证所开发的软件及使用的技术不侵犯第三方的知识产权，如发生侵权纠纷，由乙方负责处理并承担全部责任。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十条 保密条款</h2>
<p style="text-indent:2em;">10.1 {{ConfidentialityClause || '双方应对本合同内容及履行过程中知悉的对方商业秘密承担保密义务。'}}</p>
<p style="text-indent:2em;">10.2 保密期限为{{ConfidentialityTerm}}年，自合同签订之日起计算。</p>
<p style="text-indent:2em;">10.3 保密义务不因合同终止而解除。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十一条 双方权利义务</h2>
<p style="text-indent:2em;">11.1 甲方权利义务：</p>
<p style="text-indent:4em;">（1）有权对乙方的开发进度、质量进行监督检查；</p>
<p style="text-indent:4em;">（2）按照本合同约定及时支付合同价款；</p>
<p style="text-indent:4em;">（3）提供乙方开发所需的需求资料和配合。</p>
<p style="text-indent:2em;">11.2 乙方权利义务：</p>
<p style="text-indent:4em;">（1）有权要求甲方按照合同约定支付合同价款；</p>
<p style="text-indent:4em;">（2）按照本合同约定及甲方需求进行软件开发；</p>
<p style="text-indent:4em;">（3）提供软件的测试、培训和技术支持服务；</p>
<p style="text-indent:4em;">（4）确保软件质量符合合同约定。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十二条 违约责任</h2>
<p style="text-indent:2em;">12.1 若乙方未按照合同约定的时间完成软件交付，每逾期1天，应按照合同总价的0.05%向甲方支付违约金。逾期超过30天的，甲方有权解除合同，乙方应返还甲方已支付的款项，并按照合同总价的5%向甲方支付违约金。</p>
<p style="text-indent:2em;">12.2 若甲方未按照合同约定的时间支付合同价款，每逾期1天，应按照未付款项的0.05%向乙方支付违约金。</p>
<p style="text-indent:2em;">12.3 如软件质量不符合合同约定，乙方应负责无偿整改直至达到合格标准，由此造成的延误及损失由乙方承担。</p>
<p style="text-indent:2em;">12.4 {{LiabilityClause || ''}}</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十三条 不可选力</h2>
<p style="text-indent:2em;">13.1 不可选力是指不能预见、不能避免且不能克服的客观情况，包括但不限于地震、台风、洪水、火灾、战争等自然灾害和社会异常事件。</p>
<p style="text-indent:2em;">13.2 因不可选力事件导致合同无法履行或迟延履行的，遭受不可选力的一方应及时通知对方，并在不可选力事件发生后15日内提供相关证明文件。双方应根据不可选力的影响程度，协商决定是否解除合同或部分免除责任。</p>
<p style="text-indent:2em;">13.3 因不可选力事件导致的损失，由各自承担。但遭受不可选力的一方应采取合理措施减少损失，否则应承担扩大的损失责任。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十四条 合同解除</h2>
<p style="text-indent:2em;">14.1 经双方协商一致，可以解除本合同。</p>
<p style="text-indent:2em;">14.2 发生下列情形之一的，一方可以书面通知另一方解除合同：</p>
<p style="text-indent:4em;">（1）因不可选力致使合同目的无法实现的；</p>
<p style="text-indent:4em;">（2）一方明确表示或以行为表明不履行合同主要义务的；</p>
<p style="text-indent:4em;">（3）一方迟延履行主要义务，经催告后在合理期限内仍未履行的；</p>
<p style="text-indent:4em;">（4）一方违约致使合同目的无法实现的。</p>
<p style="text-indent:2em;">14.3 合同解除后，双方应按照法律规定和合同约定处理已履行部分、返还财产、赔偿损失等事宜。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十五条 通知与送达</h2>
<p style="text-indent:2em;">15.1 本合同项下的所有通知、文件、资料等应以书面形式送达。</p>
<p style="text-indent:2em;">15.2 通知可以采用专人送达、邮政快递、电子邮件等方式。以专人送达方式送达的，以对方签收之日为送达之日；以邮政快递方式送达的，以寄出后第5日为送达之日；以电子邮件方式送达的，以发送之日为送达之日。</p>
<p style="text-indent:2em;">15.3 双方确认本合同首部载明的地址、电话、电子邮箱为有效送达地址和联系方式。一方变更送达地址或联系方式的，应及时书面通知对方，否则以原地址和联系方式送达仍视为有效送达。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十六条 反商业贿赂</h2>
<p style="text-indent:2em;">16.1 双方承诺在合同履行过程中严格遵守国家反商业贿赂相关法律法规，不得向对方工作人员提供、承诺提供或暗示提供任何形式的贿赂或不当利益，包括但不限于金钱、礼品、宴请、旅游等。</p>
<p style="text-indent:2em;">16.2 如发现对方工作人员有索贿、受贿或其他不正当行为，应及时向对方举报并提供相关证据。对方应对举报内容进行调查核实，并对违规人员进行处理。</p>
<p style="text-indent:2em;">16.3 如一方违反本条规定，另一方有权解除合同，违约方应承担由此造成的全部损失，并承担相应的法律责任。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十七条 争议解决</h2>
<p style="text-indent:2em;">17.1 本合同在履行过程中发生的争议，由双方协商解决；协商不成的，{{DisputeResolution === 'arbitration' ? '提交' + ArbitrationInstitution + '仲裁': '可向有管辖权的人民法院提起诉讼'}}。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十八条 其他条款</h2>
<p style="text-indent:2em;">18.1 本合同自双方签字盖章之日起生效。</p>
<p style="text-indent:2em;">18.2 本合同一式四份，甲方执两份，乙方执两份，具有同等法律效力。</p>
<p style="text-indent:2em;">18.3 本合同未尽事宜，双方可另行签订补充协议，补充协议与本合同具有同等法律效力。</p>
<p style="text-indent:2em;">18.4 本合同附件为本合同不可分割的组成部分，与本合同具有同等法律效力。</p>
<p style="text-indent:2em;">18.5 本合同任何条款的修改，须经双方书面同意方为有效。</p>

<p style="font-weight:bold;margin-top:20px;">附件：</p>
<p style="text-indent:2em;">附件一：《软件开发需求说明书》</p>
<p style="text-indent:2em;">附件二：《软件技术规格书》</p>

<div style="margin-top:60px;display:flex;justify-content:space-between;">
  <div style="width:45%;">
    <p style="text-align:left;">委托方（盖章）：______________________</p>
    <p style="text-align:left;">法定代表人（签字）：______________________</p>
    <p style="text-align:left;">授权代表（签字）：______________________</p>
    <p style="text-align:left;">日期：{{SignDate}}</p>
  </div>
  <div style="width:45%;">
    <p style="text-align:left;">受托方（盖章）：______________________</p>
    <p style="text-align:left;">法定代表人（签字）：______________________</p>
    <p style="text-align:left;">授权代表（签字）：______________________</p>
    <p style="text-align:left;">日期：{{SignDate}}</p>
  </div>
</div>
`,
      },
      {
        id: 'template-video-monitoring-service',
        type: 'contract.video_monitoring_service',
        name: '视频监控服务合同',
        description: '适用于视频监控系统安装、维护服务项目，符合《民法典》及行业标准',
        source: '行业标准',
        version: '2026版',
        publishDate: '2026',
        isOfficial: false,
        fieldConfig: JSON.stringify([
          { key: 'ContractNo', label: '合同编号', type: 'string', required: true, group: '合同信息'},
          { key: 'SignDate', label: '签订日期', type: 'date', required: true, group: '合同信息'},
          { key: 'SignLocation', label: '签订地点', type: 'string', required: true, group: '合同信息'},
          { key: 'ProjectName', label: '项目名称', type: 'string', required: true, group: '项目信息'},
          { key: 'ServiceProviderName', label: '甲方（服务提供方）全称', type: 'string', required: true, group: '甲方信息'},
          { key: 'ServiceProviderLegalRep', label: '甲方法定代表人', type: 'string', group: '甲方信息'},
          { key: 'ServiceProviderAgent', label: '甲方授权代表', type: 'string', group: '甲方信息'},
          { key: 'ServiceProviderAddress', label: '甲方地址', type: 'string', group: '甲方信息'},
          { key: 'ServiceProviderPhone', label: '甲方电话', type: 'string', group: '甲方信息'},
          { key: 'ServiceProviderContact', label: '甲方联系人', type: 'string', group: '甲方信息'},
          { key: 'ServiceProviderTaxNo', label: '甲方税号', type: 'string', group: '甲方信息'},
          { key: 'ServiceProviderBankName', label: '甲方开户银行', type: 'string', group: '甲方信息'},
          { key: 'ServiceProviderBankAccount', label: '甲方银行账号', type: 'string', group: '甲方信息'},
          { key: 'ServiceReceiverName', label: '乙方（服务接受方）全称', type: 'string', required: true, group: '乙方信息'},
          { key: 'ServiceReceiverLegalRep', label: '乙方法定代表人', type: 'string', group: '乙方信息'},
          { key: 'ServiceReceiverAgent', label: '乙方授权代表', type: 'string', group: '乙方信息'},
          { key: 'ServiceReceiverAddress', label: '乙方地址', type: 'string', group: '乙方信息'},
          { key: 'ServiceReceiverPhone', label: '乙方电话', type: 'string', group: '乙方信息'},
          { key: 'ServiceReceiverContact', label: '乙方联系人', type: 'string', group: '乙方信息'},
          { key: 'ServiceReceiverTaxNo', label: '乙方税号', type: 'string', group: '乙方信息'},
          { key: 'ServiceReceiverBankName', label: '乙方开户银行', type: 'string', group: '乙方信息'},
          { key: 'ServiceReceiverBankAccount', label: '乙方银行账号', type: 'string', group: '乙方信息'},
          { key: 'TotalAmount', label: '合同金额', type: 'currency', required: true, group: '金额信息'},
          { key: 'TaxRate', label: '税率(%)', type: 'number', group: '金额信息', default: 6 },
          { key: 'ServiceContent', label: '服务内容', type: 'text', required: true, group: '服务条款'},
          { key: 'ServiceLocation', label: '服务地点', type: 'string', required: true, group: '服务条款'},
          { key: 'ServicePeriod', label: '服务期限(月)', type: 'number', required: true, group: '服务条款'},
          { key: 'ServiceStartDate', label: '服务开始日期', type: 'date', required: true, group: '服务条款'},
          { key: 'ServiceEndDate', label: '服务结束日期', type: 'date', required: true, group: '服务条款'},
          { key: 'EquipmentList', label: '设备清单', type: 'text', group: '设备条款'},
          { key: 'PaymentMethod', label: '付款方式', type: 'text', required: true, group: '付款条款'},
          { key: 'AdvancePaymentRatio', label: '预付款比例(%)', type: 'number', group: '付款条款', default: 30 },
          { key: 'RetentionRatio', label: '质保金比例(%)', type: 'number', group: '付款条款', default: 5 },
          { key: 'WarrantyPeriod', label: '质保期(月)', type: 'number', group: '保修条款', default: 12 },
          { key: 'ResponseTime', label: '响应时间(小时)', type: 'number', group: '服务条款', default: 4 },
          { key: 'MaintenanceFrequency', label: '维护频次', type: 'text', group: '服务条款', default: '每月一次'},
          { key: 'ConfidentialityTerm', label: '保密期限(年)', type: 'number', group: '保密条款', default: 3 },
          { key: 'IntellectualProperty', label: '知识产权归属', type: 'enum', group: '知识产权', options: [{ label: '甲方所有', value: 'provider' }, { label: '乙方所有', value: 'receiver' }, { label: '双方共有', value: 'both' }], default: 'receiver' },
          { key: 'LiabilityClause', label: '违约责任', type: 'text', group: '违约条款'},
          { key: 'DisputeResolution', label: '争议解决方式', type: 'enum', group: '争议条款', options: [{ label: '协商解决', value: 'negotiation' }, { label: '仲裁', value: 'arbitration' }, { label: '诉讼', value: 'lawsuit' }], default: 'lawsuit' },
          { key: 'ArbitrationInstitution', label: '仲裁机构', type: 'string', group: '争议条款'},
        ]),
        htmlContent: `
<h1 style="text-align:center;font-size:22px;font-weight:bold;">视频监控服务合同</h1>
<p style="text-align:center;">合同编号：{{ContractNo}}</p>
<p style="text-align:center;">签订地点：{{SignLocation}}</p>
<p style="text-align:center;">签订日期：{{SignDate}}</p>

<p style="text-indent:2em;">服务提供方（甲方）：</strong>{{ServiceProviderName}}</strong></p>
<p style="text-indent:2em;">法定代表人：{{ServiceProviderLegalRep}}</p>
<p style="text-indent:2em;">授权代表：{{ServiceProviderAgent}}</p>
<p style="text-indent:2em;">地址：{{ServiceProviderAddress}}</p>
<p style="text-indent:2em;">电话：{{ServiceProviderPhone}}</p>
<p style="text-indent:2em;">联系人：{{ServiceProviderContact}}</p>
<p style="text-indent:2em;">税号：{{ServiceProviderTaxNo}}</p>
<p style="text-indent:2em;">开户银行：{{ServiceProviderBankName}}</p>
<p style="text-indent:2em;">银行账号：{{ServiceProviderBankAccount}}</p>

<p style="text-indent:2em;">服务接受方（乙方）：</strong>{{ServiceReceiverName}}</strong></p>
<p style="text-indent:2em;">法定代表人：{{ServiceReceiverLegalRep}}</p>
<p style="text-indent:2em;">授权代表：{{ServiceReceiverAgent}}</p>
<p style="text-indent:2em;">地址：{{ServiceReceiverAddress}}</p>
<p style="text-indent:2em;">电话：{{ServiceReceiverPhone}}</p>
<p style="text-indent:2em;">联系人：{{ServiceReceiverContact}}</p>
<p style="text-indent:2em;">税号：{{ServiceReceiverTaxNo}}</p>
<p style="text-indent:2em;">开户银行：{{ServiceReceiverBankName}}</p>
<p style="text-indent:2em;">银行账号：{{ServiceReceiverBankAccount}}</p>

<p style="font-weight:bold;">鉴于：</p>
<p style="text-indent:2em;">1. 甲方具备提供视频监控系统安装、维护及技术支持服务的专业能力和资质；</p>
<p style="text-indent:2em;">2. 乙方因</strong>{{ProjectName}}</strong>项目需要，拟委托甲方提供视频监控系统相关服务；</p>
<p style="text-indent:2em;">3. 甲乙双方本着平等互利、协商一致的原则，根据《中华人民共和国民法典》及相关法律法规的规定，就视频监控服务事宜达成如下协议，以兹共同遵守。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第一条 服务内容与范围</h2>
<p style="text-indent:2em;">1.1 服务内容：{{ServiceContent}}</p>
<p style="text-indent:2em;">1.2 服务地点：</strong>{{ServiceLocation}}</strong></p>
<p style="text-indent:2em;">1.3 设备清单：{{EquipmentList}}</p>
<p style="text-indent:2em;">1.4 详细服务内容及技术要求详见本合同</strong>附件一《视频监控服务技术要求书》</strong>。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第二条 服务期限</h2>
<p style="text-indent:2em;">2.1 服务期限：自</strong>{{ServiceStartDate}}</strong>起至</strong>{{ServiceEndDate}}</strong>止，共计</strong>{{ServicePeriod}}</strong>个月。</p>
<p style="text-indent:2em;">2.2 服务期满前30日，双方如无异议，本合同自动延续1年。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第三条 合同价款</h2>
<p style="text-indent:2em;">3.1 本合同金额（含税）为人民币</strong>{{TotalAmount}}元</strong>（大写：</strong>{{formatAmountToChinese(TotalAmount)}}元整</strong>）。</p>
<p style="text-indent:2em;">3.2 上述价格为固定总价，包含甲方为完成本合同约定的全部工作内容所需的一切费用，包括但不限于设备安装费、调试费、维护费、技术服务费、培训费、利润、税金等。除本合同另有明确约定外，乙方无需再向甲方支付任何其他费用。</p>
<p style="text-indent:2em;">3.3 税率：{{TaxRate}}%，税额：人民币{{(TotalAmount * TaxRate / 100).toFixed(2)}}元。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第四条 付款方式</h2>
<p style="text-indent:2em;">4.1 支付方式：银行转账。</p>
<p style="text-indent:2em;">4.2 支付进度：</p>
<p style="text-indent:4em;">（1）预付款：合同签订生效后15个工作日内，乙方向甲方支付合同总价款的{{AdvancePaymentRatio}}%作为预付款，即人民币{{(TotalAmount * AdvancePaymentRatio / 100).toFixed(2)}}元（大写：{{formatAmountToChinese(TotalAmount * AdvancePaymentRatio / 100)}}元整）；</p>
<p style="text-indent:4em;">（2）进度款：服务期限过半且经乙方确认服务质量合格后15个工作日内，乙方向甲方支付至合同总价款的{{100 - RetentionRatio}}%；</p>
<p style="text-indent:4em;">（3）质保金：剩余合同总价款的{{RetentionRatio}}%作为质量保证金，即人民币{{(TotalAmount * RetentionRatio / 100).toFixed(2)}}元（大写：{{formatAmountToChinese(TotalAmount * RetentionRatio / 100)}}元整），在服务期满且无质量问题后15个工作日内无息支付。</p>
<p style="text-indent:2em;">4.3 甲方应在乙方每次付款前提供合法有效的增值税专用发票，否则乙方有权拒绝付款且不承担任何违约责任。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第五条 服务标准与要求</h2>
<p style="text-indent:2em;">5.1 响应时间：甲方应在接到乙方报修通知后{{ResponseTime}}小时内响应，并在24小时内到达现场进行维修。</p>
<p style="text-indent:2em;">5.2 维护频次：{{MaintenanceFrequency}}。</p>
<p style="text-indent:2em;">5.3 服务质量标准：甲方应确保视频监控系统正常运行，监控画面清晰、存储完整、报警功能正常。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第六条 售后服务与质保</h2>
<p style="text-indent:2em;">6.1 质保期：自服务开始之日起{{WarrantyPeriod}}个月。</p>
<p style="text-indent:2em;">6.2 质保期内，非因乙方使用不当或外部原因导致的设备故障，由甲方负责免费维修或更换。</p>
<p style="text-indent:2em;">6.3 质保期外，甲方应继续为乙方提供优质的售后服务，收取合理的成本费用。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第七条 知识产权</h2>
<p style="text-indent:2em;">7.1 本项目知识产权归{{IntellectualProperty === 'provider' ? '甲方': IntellectualProperty === 'receiver' ? '乙方': '双方共有'}}所有。</p>
<p style="text-indent:2em;">7.2 甲方保证所提供的设备、软件及技术不侵犯第三方的知识产权，如发生侵权纠纷，由甲方负责处理并承担全部责任。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第八条 保密条款</h2>
<p style="text-indent:2em;">8.1 双方应对本合同内容及履行过程中知悉的对方商业秘密承担保密义务。</p>
<p style="text-indent:2em;">8.2 保密期限为{{ConfidentialityTerm}}年，自合同签订之日起计算。</p>
<p style="text-indent:2em;">8.3 保密义务不因合同终止而解除。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第九条 双方权利义务</h2>
<p style="text-indent:2em;">9.1 甲方权利义务：</p>
<p style="text-indent:4em;">（1）按照合同约定提供视频监控服务；</p>
<p style="text-indent:4em;">（2）确保服务质量符合约定标准；</p>
<p style="text-indent:4em;">（3）负责设备的安装、调试和维护；</p>
<p style="text-indent:4em;">（4）提供必要的技术培训和技术支持；</p>
<p style="text-indent:4em;">（5）遵守国家法律法规及施工现场的各项规章制度。</p>
<p style="text-indent:2em;">9.2 乙方权利义务：</p>
<p style="text-indent:4em;">（1）按照合同约定支付服务费用；</p>
<p style="text-indent:4em;">（2）提供必要的场地和条件；</p>
<p style="text-indent:4em;">（3）配合甲方进行设备安装和维护；</p>
<p style="text-indent:4em;">（4）对甲方的服务质量进行监督检查，提出整改意见。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十条 违约责任</h2>
<p style="text-indent:2em;">10.1 若甲方未按照合同约定的时间响应或完成服务，每逾期1天，应按照合同总价的0.05%向乙方支付违约金。</p>
<p style="text-indent:2em;">10.2 若乙方未按照合同约定的时间支付服务费用，每逾期1天，应按照未付款项的0.05%向甲方支付违约金。</p>
<p style="text-indent:2em;">10.3 如服务质量不符合合同约定，甲方应负责无偿整改直至达到合格标准，由此造成的损失由甲方承担。</p>
<p style="text-indent:2em;">10.4 {{LiabilityClause || ''}}</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十一条 争议解决</h2>
<p style="text-indent:2em;">11.1 本合同在履行过程中发生的争议，由双方协商解决；协商不成的，{{DisputeResolution === 'arbitration' ? '提交' + ArbitrationInstitution + '仲裁': '可向有管辖权的人民法院提起诉讼'}}。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十二条 其他条款</h2>
<p style="text-indent:2em;">12.1 本合同自双方签字盖章之日起生效。</p>
<p style="text-indent:2em;">12.2 本合同一式四份，甲乙双方各执两份，具有同等法律效力。</p>
<p style="text-indent:2em;">12.3 本合同未尽事宜，双方可另行签订补充协议，补充协议与本合同具有同等法律效力。</p>
<p style="text-indent:2em;">12.4 本合同附件为本合同不可分割的组成部分，与本合同具有同等法律效力。</p>

<p style="font-weight:bold;margin-top:20px;">附件：</p>
<p style="text-indent:2em;">附件一：《视频监控服务技术要求书》</p>
<p style="text-indent:2em;">附件二：《设备清单及技术参数》</p>
<p style="text-indent:2em;">附件三：《服务响应流程》</p>

<div style="margin-top:60px;display:flex;justify-content:space-between;">
  <div style="width:45%;">
    <p style="text-align:left;">服务提供方（盖章）：______________________</p>
    <p style="text-align:left;">法定代表人（签字）：______________________</p>
    <p style="text-align:left;">授权代表（签字）：______________________</p>
    <p style="text-align:left;">日期：{{SignDate}}</p>
  </div>
  <div style="width:45%;">
    <p style="text-align:left;">服务接受方（盖章）：______________________</p>
    <p style="text-align:left;">法定代表人（签字）：______________________</p>
    <p style="text-align:left;">授权代表（签字）：______________________</p>
    <p style="text-align:left;">日期：{{SignDate}}</p>
  </div>
</div>
`,
      },
    ],
  },
  {
    id: 'lib-engineering',
    category: 'engineering',
    categoryName: '工程建设合同模板库',
    templates: [
      {
        id: 'template-engineering-consulting',
        type: 'contract.engineering_consulting',
        name: '工程建设全过程咨询服务合同',
        description: '适用于房屋建筑和市政基础设施项目工程建设全过程咨询服务，参照GF-2024-2612示范文本',
        source: '住房城乡建设部、市场监管总局',
        version: 'GF-2024-2612',
        publishDate: '2024',
        isOfficial: true,
        fieldConfig: JSON.stringify([
          { key: 'ContractNo', label: '合同编号', type: 'string', required: true, group: '合同信息'},
          { key: 'SignDate', label: '签订日期', type: 'date', required: true, group: '合同信息'},
          { key: 'SignLocation', label: '签订地点', type: 'string', required: true, group: '合同信息'},
          { key: 'ProjectName', label: '项目名称', type: 'string', required: true, group: '项目概况'},
          { key: 'ProjectLocation', label: '项目地点', type: 'string', required: true, group: '项目概况'},
          { key: 'ProjectScale', label: '项目规模', type: 'text', group: '项目概况'},
          { key: 'ClientName', label: '委托人全称（甲方）', type: 'string', required: true, group: '委托人信息'},
          { key: 'ClientLegalRep', label: '甲方法定代表人', type: 'string', group: '委托人信息'},
          { key: 'ClientAgent', label: '甲方授权代表', type: 'string', group: '委托人信息'},
          { key: 'ClientAddress', label: '甲方地址', type: 'string', group: '委托人信息'},
          { key: 'ClientPhone', label: '甲方电话', type: 'string', group: '委托人信息'},
          { key: 'ClientContact', label: '甲方联系人', type: 'string', group: '委托人信息'},
          { key: 'ClientTaxNo', label: '甲方税号', type: 'string', group: '委托人信息'},
          { key: 'ClientBankName', label: '甲方开户银行', type: 'string', group: '委托人信息'},
          { key: 'ClientBankAccount', label: '甲方银行账号', type: 'string', group: '委托人信息'},
          { key: 'ConsultantName', label: '受托人全称（乙方）', type: 'string', required: true, group: '受托人信息'},
          { key: 'ConsultantLegalRep', label: '乙方法定代表人', type: 'string', group: '受托人信息'},
          { key: 'ConsultantAgent', label: '乙方授权代表', type: 'string', group: '受托人信息'},
          { key: 'ConsultantAddress', label: '乙方地址', type: 'string', group: '受托人信息'},
          { key: 'ConsultantPhone', label: '乙方电话', type: 'string', group: '受托人信息'},
          { key: 'ConsultantContact', label: '乙方联系人', type: 'string', group: '受托人信息'},
          { key: 'ConsultantQualification', label: '乙方资质等级', type: 'string', required: true, group: '受托人信息'},
          { key: 'ConsultantTaxNo', label: '乙方税号', type: 'string', group: '受托人信息'},
          { key: 'ConsultantBankName', label: '乙方开户银行', type: 'string', group: '受托人信息'},
          { key: 'ConsultantBankAccount', label: '乙方银行账号', type: 'string', group: '受托人信息'},
          { key: 'ServiceContent', label: '服务内容', type: 'text', required: true, group: '服务内容'},
          { key: 'ServiceScope', label: '服务范围', type: 'text', group: '服务内容'},
          { key: 'ContractPrice', label: '签约合同价', type: 'currency', required: true, group: '合同价款'},
          { key: 'TaxRate', label: '税率(%)', type: 'number', group: '合同价款', default: 6 },
          { key: 'ServiceStartDate', label: '服务开始日期', type: 'date', required: true, group: '服务期限'},
          { key: 'ServiceEndDate', label: '服务完成日期', type: 'date', required: true, group: '服务期限'},
          { key: 'PaymentMethod', label: '付款方式', type: 'text', required: true, group: '付款条款'},
          { key: 'AdvancePaymentRatio', label: '预付款比例(%)', type: 'number', group: '付款条款', default: 20 },
          { key: 'ProgressPaymentRatio', label: '进度款比例(%)', type: 'number', group: '付款条款', default: 80 },
          { key: 'RetentionRatio', label: '质保金比例(%)', type: 'number', group: '付款条款', default: 5 },
          { key: 'WarrantyPeriod', label: '服务质保期(月)', type: 'number', group: '质保条款', default: 12 },
          { key: 'IntellectualProperty', label: '知识产权归属', type: 'enum', group: '知识产权', options: [{ label: '甲方所有', value: 'client' }, { label: '乙方所有', value: 'consultant' }, { label: '双方共有', value: 'both' }], default: 'client' },
          { key: 'ConfidentialityTerm', label: '保密期限(年)', type: 'number', group: '保密条款', default: 5 },
          { key: 'ForceMajeure', label: '不可选力条款', type: 'text', group: '不可选力'},
          { key: 'LiabilityClause', label: '违约责任', type: 'text', group: '违约条款'},
          { key: 'DisputeResolution', label: '争议解决方式', type: 'enum', group: '争议条款', options: [{ label: '协商解决', value: 'negotiation' }, { label: '仲裁', value: 'arbitration' }, { label: '诉讼', value: 'lawsuit' }], default: 'lawsuit' },
          { key: 'ArbitrationInstitution', label: '仲裁机构', type: 'string', group: '争议条款'},
        ]),
        htmlContent: `
<h1 style="text-align:center;font-size:22px;font-weight:bold;">工程建设全过程咨询服务合同</h1>
<p style="text-align:center;">示范文本编号：GF-2024-2612</p>
<p style="text-align:center;">合同编号：{{ContractNo}}</p>
<p style="text-align:center;">签订地点：{{SignLocation}}</p>
<p style="text-align:center;">签订日期：{{SignDate}}</p>

<p style="text-indent:2em;">委托人（甲方）：</strong>{{ClientName}}</strong></p>
<p style="text-indent:2em;">法定代表人：{{ClientLegalRep}}</p>
<p style="text-indent:2em;">授权代表：{{ClientAgent}}</p>
<p style="text-indent:2em;">地址：{{ClientAddress}}</p>
<p style="text-indent:2em;">电话：{{ClientPhone}}</p>
<p style="text-indent:2em;">联系人：{{ClientContact}}</p>
<p style="text-indent:2em;">税号：{{ClientTaxNo}}</p>
<p style="text-indent:2em;">开户银行：{{ClientBankName}}</p>
<p style="text-indent:2em;">银行账号：{{ClientBankAccount}}</p>

<p style="text-indent:2em;">受托人（乙方）：</strong>{{ConsultantName}}</strong></p>
<p style="text-indent:2em;">法定代表人：{{ConsultantLegalRep}}</p>
<p style="text-indent:2em;">授权代表：{{ConsultantAgent}}</p>
<p style="text-indent:2em;">地址：{{ConsultantAddress}}</p>
<p style="text-indent:2em;">电话：{{ConsultantPhone}}</p>
<p style="text-indent:2em;">联系人：{{ConsultantContact}}</p>
<p style="text-indent:2em;">资质等级：{{ConsultantQualification}}</p>
<p style="text-indent:2em;">税号：{{ConsultantTaxNo}}</p>
<p style="text-indent:2em;">开户银行：{{ConsultantBankName}}</p>
<p style="text-indent:2em;">银行账号：{{ConsultantBankAccount}}</p>

<p style="font-weight:bold;">鉴于：</p>
<p style="text-indent:2em;">1. 甲方拟建设</strong>{{ProjectName}}</strong>项目，已具备委托咨询服务的条件；</p>
<p style="text-indent:2em;">2. 乙方是一家具有相应工程咨询资质和能力的企业，能够提供甲方所需的工程建设全过程咨询服务并满足相关技术要求；</p>
<p style="text-indent:2em;">3. 根据《中华人民共和国民法典》、《中华人民共和国建筑法》及相关法律法规的规定，甲乙双方遵循平等、自愿、公平和诚实信用的原则，就工程建设全过程咨询服务事宜协商一致，订立本合同。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第一条 项目概况</h2>
<p style="text-indent:2em;">1.1 项目名称：</strong>{{ProjectName}}</strong></p>
<p style="text-indent:2em;">1.2 项目地点：</strong>{{ProjectLocation}}</strong></p>
<p style="text-indent:2em;">1.3 项目规模：{{ProjectScale}}</p>
<p style="text-indent:2em;">1.4 项目概况详见本合同</strong>附件一《项目概况说明》</strong>。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第二条 服务内容与范围</h2>
<p style="text-indent:2em;">2.1 服务内容：{{ServiceContent}}</p>
<p style="text-indent:2em;">2.2 服务范围：{{ServiceScope}}</p>
<p style="text-indent:2em;">2.3 详细服务内容及技术要求详见本合同</strong>附件二《咨询服务大纲》</strong>。</p>
<p style="text-indent:2em;">2.4 服务方式：{{PaymentMethod || '全过程咨询，包括项目策划、可行性研究、勘察设计管理、招标采购管理、合同管理、投资控制、进度控制、质量控制、安全管理、信息管理、风险管理、竣工验收管理等阶段的咨询服务'}}。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第三条 服务期限</h2>
<p style="text-indent:2em;">3.1 服务开始日期：</strong>{{ServiceStartDate}}</strong></p>
<p style="text-indent:2em;">3.2 服务完成日期：</strong>{{ServiceEndDate}}</strong></p>
<p style="text-indent:2em;">3.3 服务期限可根据项目实际进展情况经双方协商一致后调整。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第四条 合同价款</h2>
<p style="text-indent:2em;">4.1 签约合同价（含税）：人民币</strong>{{ContractPrice}}元</strong>（大写：</strong>{{formatAmountToChinese(ContractPrice)}}元整</strong>）。</p>
<p style="text-indent:2em;">4.2 上述价格为固定总价，包含乙方为完成本合同约定的全部工作内容所需的一切费用，包括但不限于咨询费、管理费、利润、税金等。除本合同另有明确约定外，甲方无需再向乙方支付任何其他费用。</p>
<p style="text-indent:2em;">4.3 税率：{{TaxRate}}%，税额：人民币{{(ContractPrice * TaxRate / 100).toFixed(2)}}元。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第五条 付款方式</h2>
<p style="text-indent:2em;">5.1 支付方式：银行转账。</p>
<p style="text-indent:2em;">5.2 支付进度：</p>
<p style="text-indent:4em;">（1）预付款：合同签订生效后15个工作日内，甲方向乙方支付合同总价款的{{AdvancePaymentRatio}}%作为预付款，即人民币{{(ContractPrice * AdvancePaymentRatio / 100).toFixed(2)}}元（大写：{{formatAmountToChinese(ContractPrice * AdvancePaymentRatio / 100)}}元整）；</p>
<p style="text-indent:4em;">（2）进度款：根据项目进展情况，乙方提交进度款申请，经甲方审核确认后15个工作日内支付。累计支付至合同总价款的{{ProgressPaymentRatio}}%时暂停支付；</p>
<p style="text-indent:4em;">（3）结算款：服务全部完成并经甲方验收合格后15个工作日内，甲方向乙方支付至结算总价款的{{100 - RetentionRatio}}%；</p>
<p style="text-indent:4em;">（4）质保金：剩余结算总价款的{{RetentionRatio}}%作为质量保证金，即人民币{{(ContractPrice * RetentionRatio / 100).toFixed(2)}}元（大写：{{formatAmountToChinese(ContractPrice * RetentionRatio / 100)}}元整），在服务完成之日起满{{WarrantyPeriod / 12}}年后15个工作日内，如无质量问题且乙方履行完毕质保义务，甲方无息返还。</p>
<p style="text-indent:2em;">5.3 乙方应在甲方每次付款前提供合法有效的增值税专用发票，否则甲方有权拒绝付款且不承担任何违约责任。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第六条 服务质量标准</h2>
<p style="text-indent:2em;">6.1 乙方应按照国家及行业现行有效的标准、规范及本合同约定提供咨询服务。</p>
<p style="text-indent:2em;">6.2 服务质量标准：符合国家及行业现行有效标准，达到合格等级。</p>
<p style="text-indent:2em;">6.3 乙方应建立质量管理体系，确保咨询服务质量。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第七条 双方权利义务</h2>
<p style="text-indent:2em;">7.1 甲方权利义务：</p>
<p style="text-indent:4em;">（1）有权对乙方的服务质量、进度进行监督检查，提出整改意见；</p>
<p style="text-indent:4em;">（2）按照合同约定及时支付服务费用；</p>
<p style="text-indent:4em;">（3）提供乙方服务所需的项目资料和配合；</p>
<p style="text-indent:4em;">（4）负责协调与项目相关单位的关系。</p>
<p style="text-indent:2em;">7.2 乙方权利义务：</p>
<p style="text-indent:4em;">（1）有权要求甲方按照合同约定支付服务费用；</p>
<p style="text-indent:4em;">（2）按照合同约定及项目要求提供全过程咨询服务；</p>
<p style="text-indent:4em;">（3）确保服务质量符合合同约定；</p>
<p style="text-indent:4em;">（4）定期向甲方提交咨询服务报告；</p>
<p style="text-indent:4em;">（5）遵守国家法律法规及项目相关规章制度。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第八条 知识产权</h2>
<p style="text-indent:2em;">8.1 本项目知识产权归{{IntellectualProperty === 'client' ? '甲方': IntellectualProperty === 'consultant' ? '乙方': '双方共有'}}所有。</p>
<p style="text-indent:2em;">8.2 乙方保证所提供的咨询服务及使用的技术不侵犯第三方的知识产权，如发生侵权纠纷，由乙方负责处理并承担全部责任。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第九条 保密条款</h2>
<p style="text-indent:2em;">9.1 双方应对本合同内容及履行过程中知悉的对方商业秘密和项目信息承担保密义务。</p>
<p style="text-indent:2em;">9.2 保密期限为{{ConfidentialityTerm}}年，自合同签订之日起计算。</p>
<p style="text-indent:2em;">9.3 保密义务不因合同终止而解除。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十条 不可选力</h2>
<p style="text-indent:2em;">10.1 {{ForceMajeure || '因不可选力导致本合同无法履行或部分无法履行的，受不可选力影响的一方应及时通知对方，并在合理期限内提供相关证明。双方应根据不可选力的影响程度协商决定是否继续履行合同或解除合同。因不可选力造成的损失，由双方合理分担。'}}</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十一条 违约责任</h2>
<p style="text-indent:2em;">11.1 若乙方未按照合同约定的时间提供咨询服务，每逾期1天，应按照合同总价的0.05%向甲方支付违约金。</p>
<p style="text-indent:2em;">11.2 若甲方未按照合同约定的时间支付服务费用，每逾期1天，应按照未付款项的0.05%向乙方支付违约金。</p>
<p style="text-indent:2em;">11.3 如服务质量不符合合同约定，乙方应负责无偿整改直至达到合格标准，由此造成的损失由乙方承担。</p>
<p style="text-indent:2em;">11.4 {{LiabilityClause || ''}}</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十二条 争议解决</h2>
<p style="text-indent:2em;">12.1 本合同在履行过程中发生的争议，由双方协商解决；协商不成的，{{DisputeResolution === 'arbitration' ? '提交' + ArbitrationInstitution + '仲裁': '可向有管辖权的人民法院提起诉讼'}}。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十三条 其他条款</h2>
<p style="text-indent:2em;">13.1 本合同自双方签字盖章之日起生效。</p>
<p style="text-indent:2em;">13.2 本合同一式六份，甲方执三份，乙方执三份，具有同等法律效力。</p>
<p style="text-indent:2em;">13.3 本合同未尽事宜，双方可另行签订补充协议，补充协议与本合同具有同等法律效力。</p>
<p style="text-indent:2em;">13.4 本合同附件为本合同不可分割的组成部分，与本合同具有同等法律效力。</p>

<p style="font-weight:bold;margin-top:20px;">附件：</p>
<p style="text-indent:2em;">附件一：《项目概况说明》</p>
<p style="text-indent:2em;">附件二：《咨询服务大纲》</p>
<p style="text-indent:2em;">附件三：《咨询服务成果清单》</p>

<div style="margin-top:60px;display:flex;justify-content:space-between;">
  <div style="width:45%;">
    <p style="text-align:left;">委托人（盖章）：______________________</p>
    <p style="text-align:left;">法定代表人（签字）：______________________</p>
    <p style="text-align:left;">授权代表（签字）：______________________</p>
    <p style="text-align:left;">日期：{{SignDate}}</p>
  </div>
  <div style="width:45%;">
    <p style="text-align:left;">受托人（盖章）：______________________</p>
    <p style="text-align:left;">法定代表人（签字）：______________________</p>
    <p style="text-align:left;">授权代表（签字）：______________________</p>
    <p style="text-align:left;">日期：{{SignDate}}</p>
  </div>
</div>
`,
      },
    ],
  },
]

export function getLibraries(): ContractTemplateLibrary[] {
  return contractTemplateLibraries
}

export function getLibraryByCategory(category: string): ContractTemplateLibrary | undefined {
  return contractTemplateLibraries.find((lib) => lib.category === category)
}

export function getLibraryById(id: string): ContractTemplateLibrary | undefined {
  return contractTemplateLibraries.find((lib) => lib.id === id)
}

export function getTemplateById(templateId: string): ContractTemplateItem | undefined {
  for (const lib of contractTemplateLibraries) {
    const template = lib.templates.find((t) => t.id === templateId)
    if (template) return template
  }
  return undefined
}

export function getTemplatesByCategory(category: string): ContractTemplateItem[] {
  const lib = getLibraryByCategory(category)
  return lib ? lib.templates : []
}

export function getAllTemplates(): ContractTemplateItem[] {
  return contractTemplateLibraries.flatMap((lib) => lib.templates)
}

export function getOfficialTemplates(): ContractTemplateItem[] {
  return getAllTemplates().filter((t) => t.isOfficial)
}