export interface ContractTemplate {
  id: string
  type: string
  name: string
  description: string
  category: string
  htmlContent: string
  fieldConfig: string
  isStandard: boolean
  createdAt: string
}

export const standardContractTemplates: ContractTemplate[] = [
  {
    id: 'contract-standard-purchase',
    type: 'contract.purchase',
    name: '采购合同（标准）',
    description: '符合《民法典》规定的标准采购合同模板，包含必备法律条款',
    category: '合同',
    isStandard: true,
    createdAt: '2024-01-01T00:00:00Z',
    fieldConfig: JSON.stringify([
      { key: 'ContractNo', label: '合同编号', type: 'string', required: true, group: '合同信息'},
      { key: 'Title', label: '合同名称', type: 'string', required: true, group: '合同信息'},
      { key: 'SignLocation', label: '签订地点', type: 'string', required: true, group: '合同信息'},
      { key: 'SignDate', label: '签订日期', type: 'date', required: true, group: '合同信息'},
      { key: 'ProjectName', label: '项目名称', type: 'string', group: '项目信息'},
      { key: 'PartyAName', label: '甲方（采购方）全称', type: 'string', required: true, group: '甲方信息'},
      { key: 'PartyATaxNo', label: '甲方税号', type: 'string', group: '甲方信息'},
      { key: 'PartyALegalRep', label: '甲方法定代表人', type: 'string', group: '甲方信息'},
      { key: 'PartyAAgent', label: '甲方授权代表', type: 'string', group: '甲方信息'},
      { key: 'PartyABankName', label: '甲方开户银行', type: 'string', group: '甲方信息'},
      { key: 'PartyABankAccount', label: '甲方银行账号', type: 'string', group: '甲方信息'},
      { key: 'PartyAAddress', label: '甲方地址', type: 'string', group: '甲方信息'},
      { key: 'PartyAPhone', label: '甲方电话', type: 'string', group: '甲方信息'},
      { key: 'PartyBName', label: '乙方（供应方）全称', type: 'string', required: true, group: '乙方信息'},
      { key: 'PartyBTaxNo', label: '乙方税号', type: 'string', group: '乙方信息'},
      { key: 'PartyBLegalRep', label: '乙方法定代表人', type: 'string', group: '乙方信息'},
      { key: 'PartyBAgent', label: '乙方授权代表', type: 'string', group: '乙方信息'},
      { key: 'PartyBBankName', label: '乙方开户银行', type: 'string', group: '乙方信息'},
      { key: 'PartyBBankAccount', label: '乙方银行账号', type: 'string', group: '乙方信息'},
      { key: 'PartyBAddress', label: '乙方地址', type: 'string', group: '乙方信息'},
      { key: 'PartyBPhone', label: '乙方电话', type: 'string', group: '乙方信息'},
      { key: 'TotalAmount', label: '合同总金额', type: 'currency', required: true, group: '金额信息'},
      { key: 'TaxRate', label: '税率(%)', type: 'number', group: '金额信息', default: 13 },
      { key: 'EffectiveDate', label: '生效日期', type: 'date', required: true, group: '日期信息'},
      { key: 'ExpiryDate', label: '终止日期', type: 'date', group: '日期信息'},
      { key: 'DeliveryAddress', label: '交付地址', type: 'string', required: true, group: '交付条款'},
      { key: 'DeliveryDate', label: '交付日期', type: 'date', required: true, group: '交付条款'},
      { key: 'DeliveryMethod', label: '交付方式', type: 'string', group: '交付条款'},
      { key: 'ShippingFee', label: '运费承担方', type: 'enum', group: '交付条款', options: [{ label: '甲方承担', value: 'party_a' }, { label: '乙方承担', value: 'party_b' }], default: 'party_b' },
      { key: 'PaymentTerm', label: '付款条件', type: 'text', required: true, group: '付款条款'},
      { key: 'QualityStandard', label: '质量标准', type: 'text', group: '质量条款', default: '国家及行业现行有效标准'},
      { key: 'WarrantyPeriod', label: '质保期(月)', type: 'number', group: '质量条款', default: 12 },
      { key: 'InspectionPeriod', label: '验收期限(天)', type: 'number', group: '验收条款', default: 7 },
      { key: 'ConfidentialityTerm', label: '保密期限(年)', type: 'number', group: '保密条款', default: 3 },
      { key: 'IntellectualProperty', label: '知识产权归属', type: 'enum', group: '知识产权', options: [{ label: '甲方所有', value: 'party_a' }, { label: '乙方所有', value: 'party_b' }, { label: '双方共有', value: 'both' }], default: 'party_b' },
      { key: 'LiabilityClause', label: '违约责任', type: 'text', group: '违约条款'},
      { key: 'DisputeResolution', label: '争议解决方式', type: 'enum', group: '争议条款', options: [{ label: '协商解决', value: 'negotiation' }, { label: '仲裁', value: 'arbitration' }, { label: '诉讼', value: 'lawsuit' }], default: 'lawsuit' },
      { key: 'ArbitrationInstitution', label: '仲裁机构', type: 'string', group: '争议条款'},
      { key: 'GoverningLaw', label: '适用法律', type: 'string', group: '争议条款', default: '中华人民共和国法律'},
    ]),
    htmlContent: `
<h1 style="text-align:center;font-size:22px;font-weight:bold;">{{Title}}</h1>
<p style="text-align:center;">合同编号：{{ContractNo}}</p>
<p style="text-align:center;">签订地点：{{SignLocation}}</p>
<p style="text-align:center;">签订日期：{{SignDate}}</p>

<p style="text-indent:2em;">采购方（甲方）：</strong>{{PartyAName}}</strong></p>
<p style="text-indent:2em;">法定代表人：{{PartyALegalRep}}</p>
<p style="text-indent:2em;">授权代表：{{PartyAAgent}}</p>
<p style="text-indent:2em;">地址：{{PartyAAddress}}</p>
<p style="text-indent:2em;">电话：{{PartyAPhone}}</p>
<p style="text-indent:2em;">税号：{{PartyATaxNo}}</p>
<p style="text-indent:2em;">开户银行：{{PartyABankName}}</p>
<p style="text-indent:2em;">银行账号：{{PartyABankAccount}}</p>

<p style="text-indent:2em;">供应方（乙方）：</strong>{{PartyBName}}</strong></p>
<p style="text-indent:2em;">法定代表人：{{PartyBLegalRep}}</p>
<p style="text-indent:2em;">授权代表：{{PartyBAgent}}</p>
<p style="text-indent:2em;">地址：{{PartyBAddress}}</p>
<p style="text-indent:2em;">电话：{{PartyBPhone}}</p>
<p style="text-indent:2em;">税号：{{PartyBTaxNo}}</p>
<p style="text-indent:2em;">开户银行：{{PartyBBankName}}</p>
<p style="text-indent:2em;">银行账号：{{PartyBBankAccount}}</p>

<p style="font-weight:bold;">鉴于：</p>
<p style="text-indent:2em;">1. 甲方因</strong>{{ProjectName || '生产经营'}}</strong>需要，拟向乙方采购货物；</p>
<p style="text-indent:2em;">2. 乙方具备供应甲方所需货物的能力和资质；</p>
<p style="text-indent:2em;">3. 甲乙双方本着平等互利、协商一致的原则，根据《中华人民共和国民法典》及相关法律法规的规定，就采购事宜达成如下协议，以兹共同遵守。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第一条 采购标的</h2>
<p style="text-indent:2em;">1.1 甲方同意向乙方采购，乙方同意向甲方供应本合同附件所列的货物。</p>
<p style="text-indent:2em;">1.2 详细货物清单及技术要求详见本合同</strong>附件一《采购货物清单》</strong>。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第二条 合同金额</h2>
<p style="text-indent:2em;">2.1 本合同总金额（含税）为人民币</strong>{{TotalAmount}}元</strong>（大写：</strong>{{formatAmountToChinese(TotalAmount)}}元整</strong>）。</p>
<p style="text-indent:2em;">2.2 税率：{{TaxRate}}%，税额：人民币{{(TotalAmount * TaxRate / 100).toFixed(2)}}元。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第三条 交付条款</h2>
<p style="text-indent:2em;">3.1 交付日期：乙方应于</strong>{{DeliveryDate}}</strong>前将货物交付至指定地点。</p>
<p style="text-indent:2em;">3.2 交付地址：</strong>{{DeliveryAddress}}</strong></p>
<p style="text-indent:2em;">3.3 交付方式：{{DeliveryMethod || '送货上门'}}</p>
<p style="text-indent:2em;">3.4 运输费用：由{{ShippingFee === 'party_a' ? '甲方': '乙方'}}承担。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第四条 质量标准</h2>
<p style="text-indent:2em;">4.1 乙方所供货物应符合</strong>{{QualityStandard}}</strong>标准。</p>
<p style="text-indent:2em;">4.2 乙方应提供产品合格证、质检报告等相关证明文件。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第五条 验收条款</h2>
<p style="text-indent:2em;">5.1 甲方应在收到货物后{{InspectionPeriod}}日内进行验收。</p>
<p style="text-indent:2em;">5.2 验收内容包括货物的数量、外观、型号码格、性能等是否符合合同要求。</p>
<p style="text-indent:2em;">5.3 如发现质量问题，甲方有权拒收并要求乙方更换或退货。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第六条 付款条件</h2>
<p style="text-indent:2em;">6.1 {{PaymentTerm}}</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第七条 质保期</h2>
<p style="text-indent:2em;">7.1 本合同项下货物的质保期为</strong>{{WarrantyPeriod}}</strong>个月，自验收合格之日起计算。</p>
<p style="text-indent:2em;">7.2 质保期内，非因甲方使用不当导致的质量问题，乙方负责免费维修或更换。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第八条 知识产权</h2>
<p style="text-indent:2em;">8.1 本合同项下货物的知识产权归{{IntellectualProperty === 'party_a' ? '甲方': IntellectualProperty === 'party_b' ? '乙方': '双方共有'}}所有。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第九条 保密条款</h2>
<p style="text-indent:2em;">9.1 双方应对本合同内容及履行过程中知悉的对方商业秘密承担保密义务。</p>
<p style="text-indent:2em;">9.2 保密期限为{{ConfidentialityTerm}}年，自合同签订之日起计算。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十条 违约责任</h2>
<p style="text-indent:2em;">10.1 {{LiabilityClause || '若乙方未按照合同约定的时间交付货物，每逾期1天，应按照合同总价的0.05%向甲方支付违约金。若甲方未按照合同约定的时间付款，每逾期1天，应按照未付款项的0.05%向乙方支付违约金。'}}</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十一条 风险转移与所有权保留</h2>
<p style="text-indent:2em;">11.1 风险转移：货物毁损、灭失的风险，在货物交付给甲方并经甲方验收合格之前由乙方承担，验收合格之后由甲方承担。</p>
<p style="text-indent:2em;">11.2 所有权保留：甲方付清全部合同价款后，货物所有权转移给甲方。在甲方付清全部价款之前，乙方保留货物所有权。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十二条 不可选力</h2>
<p style="text-indent:2em;">12.1 不可选力是指不能预见、不能避免且不能克服的客观情况，包括但不限于自然灾害（如地震、洪水、台风）、战争、政府行为、公共卫生事件等。</p>
<p style="text-indent:2em;">12.2 因不可选力导致合同无法履行或延期履行的，受影响方应及时通知对方，并在合理期限内提供证明。双方可协商延期履行或解除合同，互不承担违约责任。</p>
<p style="text-indent:2em;">12.3 不可选力事件发生后，双方应采取合理措施减少损失。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十三条 合同解除</h2>
<p style="text-indent:2em;">13.1 合同解除条件：</p>
<p style="text-indent:4em;">（1）双方协商一致解除；</p>
<p style="text-indent:4em;">（2）一方严重违约，另一方有权解除；</p>
<p style="text-indent:4em;">（3）因不可选力导致合同无法履行；</p>
<p style="text-indent:4em;">（4）法律法规规定的其他解除情形。</p>
<p style="text-indent:2em;">13.2 解合程序：解除合同应书面通知对方，并说明解除原因。合同解除后，双方应按约定处理已交付货物和已支付款项。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十四条 通知与送达</h2>
<p style="text-indent:2em;">14.1 双方之间的一切通知、文件、资料等，均可通过专人送达、邮寄、电子邮件等方式进行。</p>
<p style="text-indent:2em;">14.2 甲方送达地址：{{PartyAAddress}}，联系电话：{{PartyAPhone}}。</p>
<p style="text-indent:2em;">14.3 乙方送达地址：{{PartyBAddress}}，联系电话：{{PartyBPhone}}。</p>
<p style="text-indent:2em;">14.4 任何一方变更送达地址或联系方式，应及时书面通知对方，否则按原地址送达视为有效送达。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十五条 反商业贿赂</h2>
<p style="text-indent:2em;">15.1 双方承诺严格遵守《反不正当竞争法》等法律法规，不得有任何形式的商业贿赂行为。</p>
<p style="text-indent:2em;">15.2 乙方不得向甲方工作人员提供回扣、礼品、现金、有价证券等不正当利益，不得宴请甲方工作人员或提供娱乐活动。</p>
<p style="text-indent:2em;">15.3 如乙方存在商业贿赂行为，甲方有权立即解除合同，不予支付任何款项，并要求乙方支付合同总金额10%的违约金。</p>
<p style="text-indent:2em;">15.4 甲方工作人员索要财物的，乙方应立即向甲方举报。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十六条 争议解决</h2>
<p style="text-indent:2em;">16.1 本合同在履行过程中发生的争议，由双方协商解决；协商不成的，{{DisputeResolution === 'arbitration' ? '提交' + ArbitrationInstitution + '仲裁': '可向有管辖权的人民法院提起诉讼'}}。</p>
<p style="text-indent:2em;">16.2 本合同适用{{GoverningLaw}}。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十七条 其他条款</h2>
<p style="text-indent:2em;">17.1 本合同自双方签字盖章之日起生效{{ExpiryDate ? '，至' + ExpiryDate + '终止' : ''}}。</p>
<p style="text-indent:2em;">17.2 本合同一式四份，甲乙双方各执两份，具有同等法律效力。</p>
<p style="text-indent:2em;">17.3 本合同未尽事宜，双方可另行签订补充协议，补充协议与本合同具有同等法律效力。</p>
<p style="text-indent:2em;">17.4 本合同附件为本合同不可分割的组成部分，与本合同具有同等法律效力。</p>
<p style="text-indent:2em;">17.5 本合同任何条款的修改，须经双方书面同意方为有效。</p>

<p style="font-weight:bold;margin-top:20px;">附件：</p>
<p style="text-indent:2em;">附件一：《采购货物清单》</p>
<p style="text-indent:2em;">附件二：《技术协议》</p>

<div style="margin-top:60px;display:flex;justify-content:space-between;">
  <div style="width:45%;">
    <p style="text-align:left;">采购方（盖章）：______________________</p>
    <p style="text-align:left;">法定代表人（签字）：______________________</p>
    <p style="text-align:left;">授权代表（签字）：______________________</p>
    <p style="text-align:left;">日期：{{SignDate}}</p>
  </div>
  <div style="width:45%;">
    <p style="text-align:left;">供应方（盖章）：______________________</p>
    <p style="text-align:left;">法定代表人（签字）：______________________</p>
    <p style="text-align:left;">授权代表（签字）：______________________</p>
    <p style="text-align:left;">日期：{{SignDate}}</p>
  </div>
</div>
`,
  },
  {
    id: 'contract-standard-sales',
    type: 'contract.sales',
    name: '销售合同（标准）',
    description: '符合《民法典》规定的标准销售合同模板，包含必备法律条款',
    category: '合同',
    isStandard: true,
    createdAt: '2024-01-01T00:00:00Z',
    fieldConfig: JSON.stringify([
      { key: 'ContractNo', label: '合同编号', type: 'string', required: true, group: '合同信息'},
      { key: 'Title', label: '合同名称', type: 'string', required: true, group: '合同信息'},
      { key: 'SignLocation', label: '签订地点', type: 'string', required: true, group: '合同信息'},
      { key: 'SignDate', label: '签订日期', type: 'date', required: true, group: '合同信息'},
      { key: 'ProjectName', label: '项目名称', type: 'string', group: '项目信息'},
      { key: 'PartyAName', label: '甲方（卖方）全称', type: 'string', required: true, group: '甲方信息'},
      { key: 'PartyATaxNo', label: '甲方税号', type: 'string', group: '甲方信息'},
      { key: 'PartyALegalRep', label: '甲方法定代表人', type: 'string', group: '甲方信息'},
      { key: 'PartyAAgent', label: '甲方授权代表', type: 'string', group: '甲方信息'},
      { key: 'PartyABankName', label: '甲方开户银行', type: 'string', group: '甲方信息'},
      { key: 'PartyABankAccount', label: '甲方银行账号', type: 'string', group: '甲方信息'},
      { key: 'PartyAAddress', label: '甲方地址', type: 'string', group: '甲方信息'},
      { key: 'PartyAPhone', label: '甲方电话', type: 'string', group: '甲方信息'},
      { key: 'PartyBName', label: '乙方（买方）全称', type: 'string', required: true, group: '乙方信息'},
      { key: 'PartyBTaxNo', label: '乙方税号', type: 'string', group: '乙方信息'},
      { key: 'PartyBLegalRep', label: '乙方法定代表人', type: 'string', group: '乙方信息'},
      { key: 'PartyBAgent', label: '乙方授权代表', type: 'string', group: '乙方信息'},
      { key: 'PartyBBankName', label: '乙方开户银行', type: 'string', group: '乙方信息'},
      { key: 'PartyBBankAccount', label: '乙方银行账号', type: 'string', group: '乙方信息'},
      { key: 'PartyBAddress', label: '乙方地址', type: 'string', group: '乙方信息'},
      { key: 'PartyBPhone', label: '乙方电话', type: 'string', group: '乙方信息'},
      { key: 'TotalAmount', label: '合同总金额', type: 'currency', required: true, group: '金额信息'},
      { key: 'TaxRate', label: '税率(%)', type: 'number', group: '金额信息', default: 13 },
      { key: 'EffectiveDate', label: '生效日期', type: 'date', required: true, group: '日期信息'},
      { key: 'DeliveryDate', label: '交付日期', type: 'date', required: true, group: '交付条款'},
      { key: 'DeliveryAddress', label: '交付地址', type: 'string', required: true, group: '交付条款'},
      { key: 'ShippingMethod', label: '运输方式', type: 'enum', group: '交付条款', options: [{ label: '快递', value: 'express' }, { label: '物流', value: 'logistics' }, { label: '自提', value: 'self_pickup' }], default: 'logistics' },
      { key: 'PaymentTerm', label: '付款条件', type: 'text', required: true, group: '付款条款'},
      { key: 'PaymentMethod', label: '付款方式', type: 'enum', group: '付款条款', options: [{ label: '银行转账', value: 'bank_transfer' }, { label: '承兑汇票', value: 'acceptance' }, { label: '电汇', value: 'wire_transfer' }], default: 'bank_transfer' },
      { key: 'DepositAmount', label: '预付款金额', type: 'currency', group: '付款条款'},
      { key: 'DepositRatio', label: '预付款比例(%)', type: 'number', group: '付款条款', default: 30 },
      { key: 'WarrantyPeriod', label: '质保期(月)', type: 'number', group: '售后条款', default: 12 },
      { key: 'AfterSalesService', label: '售后服务内容', type: 'text', group: '售后条款'},
      { key: 'ServiceResponseTime', label: '服务响应时间(小时)', type: 'number', group: '售后条款', default: 24 },
      { key: 'QualityStandard', label: '质量标准', type: 'text', group: '质量条款', default: '国家及行业现行有效标准'},
      { key: 'InspectionPeriod', label: '验收期限(天)', type: 'number', group: '验收条款', default: 7 },
      { key: 'ConfidentialityTerm', label: '保密期限(年)', type: 'number', group: '保密条款', default: 3 },
      { key: 'IntellectualProperty', label: '知识产权归属', type: 'enum', group: '知识产权', options: [{ label: '甲方所有', value: 'party_a' }, { label: '乙方所有', value: 'party_b' }, { label: '双方共有', value: 'both' }], default: 'party_a' },
      { key: 'LiabilityClause', label: '违约责任', type: 'text', group: '违约条款'},
      { key: 'DisputeResolution', label: '争议解决方式', type: 'enum', group: '争议条款', options: [{ label: '协商解决', value: 'negotiation' }, { label: '仲裁', value: 'arbitration' }, { label: '诉讼', value: 'lawsuit' }], default: 'lawsuit' },
      { key: 'ArbitrationInstitution', label: '仲裁机构', type: 'string', group: '争议条款'},
    ]),
    htmlContent: `
<h1 style="text-align:center;font-size:22px;font-weight:bold;">{{Title}}</h1>
<p style="text-align:center;">合同编号：{{ContractNo}}</p>
<p style="text-align:center;">签订地点：{{SignLocation}}</p>
<p style="text-align:center;">签订日期：{{SignDate}}</p>

<p style="text-indent:2em;">卖方（甲方）：</strong>{{PartyAName}}</strong></p>
<p style="text-indent:2em;">法定代表人：{{PartyALegalRep}}</p>
<p style="text-indent:2em;">授权代表：{{PartyAAgent}}</p>
<p style="text-indent:2em;">地址：{{PartyAAddress}}</p>
<p style="text-indent:2em;">电话：{{PartyAPhone}}</p>
<p style="text-indent:2em;">税号：{{PartyATaxNo}}</p>
<p style="text-indent:2em;">开户银行：{{PartyABankName}}</p>
<p style="text-indent:2em;">银行账号：{{PartyABankAccount}}</p>

<p style="text-indent:2em;">买方（乙方）：</strong>{{PartyBName}}</strong></p>
<p style="text-indent:2em;">法定代表人：{{PartyBLegalRep}}</p>
<p style="text-indent:2em;">授权代表：{{PartyBAgent}}</p>
<p style="text-indent:2em;">地址：{{PartyBAddress}}</p>
<p style="text-indent:2em;">电话：{{PartyBPhone}}</p>
<p style="text-indent:2em;">税号：{{PartyBTaxNo}}</p>
<p style="text-indent:2em;">开户银行：{{PartyBBankName}}</p>
<p style="text-indent:2em;">银行账号：{{PartyBBankAccount}}</p>

<p style="font-weight:bold;">鉴于：</p>
<p style="text-indent:2em;">1. 甲方具有销售本合同项下产品的合法资质和能力；</p>
<p style="text-indent:2em;">2. 乙方因</strong>{{ProjectName || '生产经营'}}</strong>需要，拟向甲方购买产品；</p>
<p style="text-indent:2em;">3. 甲乙双方本着平等互利、协商一致的原则，根据《中华人民共和国民法典》及相关法律法规的规定，就销售事宜达成如下协议，以兹共同遵守。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第一条 销售标的</h2>
<p style="text-indent:2em;">1.1 甲方同意向乙方出售，乙方同意向甲方购买本合同附件所列的产品。</p>
<p style="text-indent:2em;">1.2 详细产品清单及技术要求详见本合同</strong>附件一《销售产品清单》</strong>。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第二条 合同金额</h2>
<p style="text-indent:2em;">2.1 本合同总金额（含税）为人民币</strong>{{TotalAmount}}元</strong>（大写：</strong>{{formatAmountToChinese(TotalAmount)}}元整</strong>）。</p>
<p style="text-indent:2em;">2.2 税率：{{TaxRate}}%，税额：人民币{{(TotalAmount * TaxRate / 100).toFixed(2)}}元。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第三条 交付条款</h2>
<p style="text-indent:2em;">3.1 交付日期：甲方应于</strong>{{DeliveryDate}}</strong>前将产品交付至指定地点。</p>
<p style="text-indent:2em;">3.2 交付地址：</strong>{{DeliveryAddress}}</strong></p>
<p style="text-indent:2em;">3.3 运输方式：{{ShippingMethod === 'express' ? '快递': ShippingMethod === 'logistics' ? '物流': '自提'}}</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第四条 付款条件</h2>
<p style="text-indent:2em;">4.1 付款方式：{{PaymentMethod === 'bank_transfer' ? '银行转账': PaymentMethod === 'acceptance' ? '承兑汇票': '电汇'}}</p>
<p style="text-indent:2em;">4.2 {{PaymentTerm}}</p>
<p style="text-indent:2em;">4.3 {{DepositAmount ? '预付款金额为人民币' + DepositAmount + '元（大写：' + DepositAmount + '元整）' : ''}}</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第五条 质量标准</h2>
<p style="text-indent:2em;">5.1 甲方所售产品应符合</strong>{{QualityStandard}}</strong>标准。</p>
<p style="text-indent:2em;">5.2 甲方应提供产品合格证、质检报告等相关证明文件。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第六条 验收条款</h2>
<p style="text-indent:2em;">6.1 乙方应在收到产品后{{InspectionPeriod}}日内进行验收。</p>
<p style="text-indent:2em;">6.2 验收内容包括产品的数量、外观、型号码格、性能等是否符合合同要求。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第七条 售后服务</h2>
<p style="text-indent:2em;">7.1 本合同项下产品的质保期为</strong>{{WarrantyPeriod}}</strong>个月，自验收合格之日起计算。</p>
<p style="text-indent:2em;">7.2 {{AfterSalesService || '质保期内，非因乙方使用不当导致的质量问题，甲方负责免费维修或更换。'}}</p>
<p style="text-indent:2em;">7.3 服务响应时间：甲方应在接到乙方报修通知后{{ServiceResponseTime}}小时内响应。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第八条 知识产权</h2>
<p style="text-indent:2em;">8.1 本合同项下产品的知识产权归{{IntellectualProperty === 'party_a' ? '甲方': IntellectualProperty === 'party_b' ? '乙方': '双方共有'}}所有。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第九条 保密条款</h2>
<p style="text-indent:2em;">9.1 双方应对本合同内容及履行过程中知悉的对方商业秘密承担保密义务。</p>
<p style="text-indent:2em;">9.2 保密期限为{{ConfidentialityTerm}}年，自合同签订之日起计算。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十条 违约责任</h2>
<p style="text-indent:2em;">10.1 {{LiabilityClause || '若甲方未按照合同约定的时间交付产品，每逾期1天，应按照合同总价的0.05%向乙方支付违约金。若乙方未按照合同约定的时间付款，每逾期1天，应按照未付款项的0.05%向甲方支付违约金。'}}</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十一条 风险转移与所有权保留</h2>
<p style="text-indent:2em;">11.1 风险转移：货物毁损、灭失的风险，在货物交付给乙方并经乙方验收合格之前由甲方承担，验收合格之后由乙方承担。</p>
<p style="text-indent:2em;">11.2 所有权保留：乙方付清全部合同价款后，货物所有权转移给乙方。在乙方付清全部价款之前，甲方保留货物所有权。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十二条 不可选力</h2>
<p style="text-indent:2em;">12.1 不可选力是指不能预见、不能避免且不能克服的客观情况，包括但不限于自然灾害（如地震、洪水、台风）、战争、政府行为、公共卫生事件等。</p>
<p style="text-indent:2em;">12.2 因不可选力导致合同无法履行或延期履行的，受影响方应及时通知对方，并在合理期限内提供证明。双方可协商延期履行或解除合同，互不承担违约责任。</p>
<p style="text-indent:2em;">12.3 不可选力事件发生后，双方应采取合理措施减少损失。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十三条 合同解除</h2>
<p style="text-indent:2em;">13.1 合同解除条件：</p>
<p style="text-indent:4em;">（1）双方协商一致解除；</p>
<p style="text-indent:4em;">（2）一方严重违约，另一方有权解除；</p>
<p style="text-indent:4em;">（3）因不可选力导致合同无法履行；</p>
<p style="text-indent:4em;">（4）法律法规规定的其他解除情形。</p>
<p style="text-indent:2em;">13.2 解合程序：解除合同应书面通知对方，并说明解除原因。合同解除后，双方应按约定处理已交付货物和已支付款项。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十四条 通知与送达</h2>
<p style="text-indent:2em;">14.1 双方之间的一切通知、文件、资料等，均可通过专人送达、邮寄、电子邮件等方式进行。</p>
<p style="text-indent:2em;">14.2 甲方送达地址：{{PartyAAddress}}，联系电话：{{PartyAPhone}}。</p>
<p style="text-indent:2em;">14.3 乙方送达地址：{{PartyBAddress}}，联系电话：{{PartyBPhone}}。</p>
<p style="text-indent:2em;">14.4 任何一方变更送达地址或联系方式，应及时书面通知对方，否则按原地址送达视为有效送达。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十五条 反商业贿赂</h2>
<p style="text-indent:2em;">15.1 双方承诺严格遵守《反不正当竞争法》等法律法规，不得有任何形式的商业贿赂行为。</p>
<p style="text-indent:2em;">15.2 乙方不得向甲方工作人员提供回扣、礼品、现金、有价证券等不正当利益，不得宴请甲方工作人员或提供娱乐活动。</p>
<p style="text-indent:2em;">15.3 如存在商业贿赂行为，另一方有权立即解除合同，不予支付任何款项，并要求违约方支付合同总金额10%的违约金。</p>
<p style="text-indent:2em;">15.4 任何一方工作人员索要财物的，另一方应立即向对方举报。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十六条 争议解决</h2>
<p style="text-indent:2em;">16.1 本合同在履行过程中发生的争议，由双方协商解决；协商不成的，{{DisputeResolution === 'arbitration' ? '提交' + ArbitrationInstitution + '仲裁': '可向有管辖权的人民法院提起诉讼'}}。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十七条 其他条款</h2>
<p style="text-indent:2em;">17.1 本合同自双方签字盖章之日起生效。</p>
<p style="text-indent:2em;">17.2 本合同一式四份，甲乙双方各执两份，具有同等法律效力。</p>
<p style="text-indent:2em;">17.3 本合同未尽事宜，双方可另行签订补充协议，补充协议与本合同具有同等法律效力。</p>
<p style="text-indent:2em;">17.4 本合同附件为本合同不可分割的组成部分，与本合同具有同等法律效力。</p>
<p style="text-indent:2em;">17.5 本合同任何条款的修改，须经双方书面同意方为有效。</p>

<p style="font-weight:bold;margin-top:20px;">附件：</p>
<p style="text-indent:2em;">附件一：《销售产品清单》</p>
<p style="text-indent:2em;">附件二：《技术协议》</p>

<div style="margin-top:60px;display:flex;justify-content:space-between;">
  <div style="width:45%;">
    <p style="text-align:left;">卖方（盖章）：______________________</p>
    <p style="text-align:left;">法定代表人（签字）：______________________</p>
    <p style="text-align:left;">授权代表（签字）：______________________</p>
    <p style="text-align:left;">日期：{{SignDate}}</p>
  </div>
  <div style="width:45%;">
    <p style="text-align:left;">买方（盖章）：______________________</p>
    <p style="text-align:left;">法定代表人（签字）：______________________</p>
    <p style="text-align:left;">授权代表（签字）：______________________</p>
    <p style="text-align:left;">日期：{{SignDate}}</p>
  </div>
</div>
`,
  },
  {
    id: 'contract-standard-service',
    type: 'contract.service',
    name: '服务合同（标准）',
    description: '符合《民法典》规定的标准服务合同模板，包含必备法律条款',
    category: '合同',
    isStandard: true,
    createdAt: '2024-01-01T00:00:00Z',
    fieldConfig: JSON.stringify([
      { key: 'ContractNo', label: '合同编号', type: 'string', required: true, group: '合同信息'},
      { key: 'Title', label: '合同名称', type: 'string', required: true, group: '合同信息'},
      { key: 'SignLocation', label: '签订地点', type: 'string', group: '合同信息'},
      { key: 'PartyAName', label: '甲方名称', type: 'string', required: true, group: '甲方信息'},
      { key: 'PartyATaxNo', label: '甲方税号', type: 'string', group: '甲方信息'},
      { key: 'PartyALegalRep', label: '甲方法定代表人', type: 'string', group: '甲方信息'},
      { key: 'PartyAAgent', label: '甲方授权代表', type: 'string', group: '甲方信息'},
      { key: 'PartyBName', label: '乙方名称', type: 'string', required: true, group: '乙方信息'},
      { key: 'PartyBTaxNo', label: '乙方税号', type: 'string', group: '乙方信息'},
      { key: 'PartyBLegalRep', label: '乙方法定代表人', type: 'string', group: '乙方信息'},
      { key: 'PartyBAgent', label: '乙方授权代表', type: 'string', group: '乙方信息'},
      { key: 'ServiceScope', label: '服务范围', type: 'text', required: true, group: '服务条款'},
      { key: 'ServiceContent', label: '服务内容', type: 'text', required: true, group: '服务条款'},
      { key: 'ServiceStandard', label: '服务标准', type: 'text', required: true, group: '服务条款'},
      { key: 'ServiceMethod', label: '服务方式', type: 'enum', group: '服务条款', options: [{ label: '现场服务', value: 'on_site' }, { label: '远程服务', value: 'remote' }, { label: '混合服务', value: 'hybrid' }] },
      { key: 'ServiceLocation', label: '服务地点', type: 'string', group: '服务条款'},
      { key: 'ServicePersonnel', label: '服务人员', type: 'string', group: '服务条款'},
      { key: 'ServiceFee', label: '服务费用', type: 'currency', required: true, group: '金额信息'},
      { key: 'Currency', label: '货币类型', type: 'enum', group: '金额信息', options: [{ label: '人民币', value: 'CNY' }, { label: '美元', value: 'USD' }] },
      { key: 'TaxRate', label: '税率(%)', type: 'number', group: '金额信息', default: 6 },
      { key: 'PaymentTerm', label: '付款条件', type: 'text', required: true, group: '付款条款'},
      { key: 'SignDate', label: '签订日期', type: 'date', required: true, group: '日期信息'},
      { key: 'EffectiveDate', label: '生效日期', type: 'date', required: true, group: '日期信息'},
      { key: 'ExpiryDate', label: '终止日期', type: 'date', required: true, group: '日期信息'},
      { key: 'ServiceStartDate', label: '服务开始日期', type: 'date', group: '日期信息'},
      { key: 'ServiceEndDate', label: '服务结束日期', type: 'date', group: '日期信息'},
      { key: 'AcceptanceStandard', label: '验收标准', type: 'text', required: true, group: '验收条款'},
      { key: 'AcceptanceMethod', label: '验收方式', type: 'text', group: '验收条款'},
      { key: 'AcceptanceDeadline', label: '验收期限(天)', type: 'number', group: '验收条款'},
      { key: 'LiabilityClause', label: '违约责任', type: 'text', group: '违约条款'},
      { key: 'DisputeResolution', label: '争议解决方式', type: 'enum', group: '争议条款', options: [{ label: '协商解决', value: 'negotiation' }, { label: '仲裁', value: 'arbitration' }, { label: '诉讼', value: 'lawsuit' }] },
      { key: 'ConfidentialityTerm', label: '保密期限(年)', type: 'number', group: '保密条款', default: 3 },
      { key: 'ConfidentialScope', label: '保密范围', type: 'text', group: '保密条款'},
      { key: 'IntellectualProperty', label: '知识产权归属', type: 'enum', group: '知识产权', options: [{ label: '甲方所有', value: 'party_a' }, { label: '乙方所有', value: 'party_b' }, { label: '双方共有', value: 'both' }] },
      { key: 'ForceMajeure', label: '不可选力条款', type: 'text', group: '其他条款'},
      { key: 'TerminationClause', label: '合同终止条款', type: 'text', group: '其他条款'},
    ]),
    htmlContent: `
<h1 style="text-align:center;font-size:22px;font-weight:bold;">{{Title}}</h1>
<p style="text-align:center;">合同编号：{{ContractNo}}</p>
<p style="text-align:center;">签订地点：{{SignLocation}}</p>
<p style="text-align:center;">签订日期：{{SignDate}}</p>

<p style="text-indent:2em;">委托方（甲方）：</strong>{{PartyAName}}</strong></p>
<p style="text-indent:2em;">法定代表人：{{PartyALegalRep}}</p>
<p style="text-indent:2em;">授权代表：{{PartyAAgent}}</p>
<p style="text-indent:2em;">税号：{{PartyATaxNo}}</p>

<p style="text-indent:2em;">服务方（乙方）：</strong>{{PartyBName}}</strong></p>
<p style="text-indent:2em;">法定代表人：{{PartyBLegalRep}}</p>
<p style="text-indent:2em;">授权代表：{{PartyBAgent}}</p>
<p style="text-indent:2em;">税号：{{PartyBTaxNo}}</p>

<p style="font-weight:bold;">鉴于：</p>
<p style="text-indent:2em;">1. 甲方因业务发展需要，拟委托乙方提供专业服务；</p>
<p style="text-indent:2em;">2. 乙方具备提供本合同项下服务的资质和能力，愿意接受甲方委托；</p>
<p style="text-indent:2em;">3. 甲乙双方本着平等互利、协商一致的原则，根据《中华人民共和国民法典》及相关法律法规的规定，就服务事宜达成如下协议，以兹共同遵守。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第一条 服务范围</h2>
<p style="text-indent:2em;">1.1 乙方同意按照本合同约定，为甲方提供以下服务：</p>
<p style="text-indent:2em;">{{ServiceScope}}</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第二条 服务内容与标准</h2>
<p style="text-indent:2em;">2.1 服务内容：{{ServiceContent}}</p>
<p style="text-indent:2em;">2.2 服务标准：{{ServiceStandard}}</p>
<p style="text-indent:2em;">2.3 服务方式：{{ServiceMethod === 'on_site' ? '现场服务': ServiceMethod === 'remote' ? '远程服务': '混合服务'}}{{ServiceLocation ? '，服务地点：' + ServiceLocation: ''}}</p>
<p style="text-indent:2em;">2.4 服务人员：{{ServicePersonnel}}</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第三条 服务期限</h2>
<p style="text-indent:2em;">3.1 本合同服务期限自</strong>{{ServiceStartDate || EffectiveDate}}</strong>起至</strong>{{ServiceEndDate || ExpiryDate}}</strong>止。</p>
<p style="text-indent:2em;">3.2 本合同自</strong>{{EffectiveDate}}</strong>起生效，至</strong>{{ExpiryDate}}</strong>终止。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第四条 服务费用</h2>
<p style="text-indent:2em;">4.1 本合同服务费用（含税）为</strong>{{Currency === 'CNY' ? '人民币': '美元'}}{{ServiceFee}}元</strong>（大写：</strong>{{formatAmountToChinese(ServiceFee)}}元整</strong>）。</p>
<p style="text-indent:2em;">4.2 税率：{{TaxRate}}%，税额：{{Currency === 'CNY' ? '人民币': '美元'}}{{(ServiceFee * TaxRate / 100).toFixed(2)}}元。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第五条 付款条件</h2>
<p style="text-indent:2em;">5.1 {{PaymentTerm}}</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第六条 验收条款</h2>
<p style="text-indent:2em;">6.1 验收标准：{{AcceptanceStandard}}</p>
<p style="text-indent:2em;">6.2 验收方式：{{AcceptanceMethod}}</p>
<p style="text-indent:2em;">6.3 验收期限：甲方应在乙方完成服务后{{AcceptanceDeadline || 7}}日内进行验收。</p>
<p style="text-indent:2em;">6.4 验收合格后，双方应签署验收合格确认书。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第七条 保密条款</h2>
<p style="text-indent:2em;">7.1 双方应对本合同内容及履行过程中知悉的对方商业秘密承担保密义务。</p>
<p style="text-indent:2em;">7.2 保密范围：{{ConfidentialScope || '包括但不限于技术资料、经营信息、客户信息等'}}。</p>
<p style="text-indent:2em;">7.3 保密期限为{{ConfidentialityTerm}}年，自合同签订之日起计算。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第八条 知识产权</h2>
<p style="text-indent:2em;">8.1 本合同项下服务所产生的知识产权归{{IntellectualProperty === 'party_a' ? '甲方': IntellectualProperty === 'party_b' ? '乙方': '双方共有'}}所有。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第九条 违约责任</h2>
<p style="text-indent:2em;">9.1 {{LiabilityClause || '若乙方未按照合同约定提供服务或服务质量不符合标准，甲方有权要求乙方整改或退还相应服务费用。若甲方未按照合同约定支付服务费用，每逾期1天，应按照未付款项的0.05%向乙方支付违约金。'}}</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十条 不可选力</h2>
<p style="text-indent:2em;">10.1 {{ForceMajeure || '因不可选力导致合同无法履行的，受影响方应及时通知对方，并在合理期限内提供证明。双方可协商延期履行或解除合同，互不承担违约责任。'}}</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十一条 合同终止</h2>
<p style="text-indent:2em;">11.1 {{TerminationClause || '合同期满自动终止。一方违约导致合同无法继续履行的，另一方有权解除合同，并要求违约方承担相应责任。'}}</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十四条 争议解决</h2>
<p style="text-indent:2em;">14.1 本合同在履行过程中发生的争议，由双方协商解决；协商不成的，{{DisputeResolution === 'arbitration' ? '提交' + ArbitrationInstitution + '仲裁': '可向有管辖权的人民法院提起诉讼'}}。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十五条 通知与送达</h2>
<p style="text-indent:2em;">15.1 双方之间的一切通知、文件、资料等，均可通过专人送达、邮寄、电子邮件等方式进行。</p>
<p style="text-indent:2em;">15.2 委托方送达地址：{{PartyAAddress}}。</p>
<p style="text-indent:2em;">15.3 服务方送达地址：{{PartyBAddress}}。</p>
<p style="text-indent:2em;">15.4 任何一方变更送达地址或联系方式，应及时书面通知对方，否则按原地址送达视为有效送达。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十六条 反商业贿赂</h2>
<p style="text-indent:2em;">16.1 双方承诺严格遵守《反不正当竞争法》等法律法规，不得有任何形式的商业贿赂行为。</p>
<p style="text-indent:2em;">16.2 服务方不得向委托方工作人员提供回扣、礼品、现金、有价证券等不正当利益，不得宴请委托方工作人员或提供娱乐活动。</p>
<p style="text-indent:2em;">16.3 如存在商业贿赂行为，另一方有权立即解除合同，不予支付任何款项，并要求违约方支付合同总金额10%的违约金。</p>

<h2 style="font-size:16px;font-weight:bold;border-bottom:1px solid #000;padding-bottom:4px;">第十七条 其他条款</h2>
<p style="text-indent:2em;">17.1 本合同自双方签字盖章之日起生效。</p>
<p style="text-indent:2em;">17.2 本合同一式四份，甲乙双方各执两份，具有同等法律效力。</p>
<p style="text-indent:2em;">17.3 本合同未尽事宜，双方可另行签订补充协议，补充协议与本合同具有同等法律效力。</p>
<p style="text-indent:2em;">17.4 本合同附件为本合同不可分割的组成部分，与本合同具有同等法律效力。</p>
<p style="text-indent:2em;">17.5 本合同任何条款的修改，须经双方书面同意方为有效。</p>

<div style="margin-top:60px;display:flex;justify-content:space-between;">
  <div style="width:45%;">
    <p style="text-align:left;">委托方（盖章）：______________________</p>
    <p style="text-align:left;">法定代表人（签字）：______________________</p>
    <p style="text-align:left;">授权代表（签字）：______________________</p>
    <p style="text-align:left;">日期：{{SignDate}}</p>
  </div>
  <div style="width:45%;">
    <p style="text-align:left;">服务方（盖章）：______________________</p>
    <p style="text-align:left;">法定代表人（签字）：______________________</p>
    <p style="text-align:left;">授权代表（签字）：______________________</p>
    <p style="text-align:left;">日期：{{SignDate}}</p>
  </div>
</div>
`,
  },
]

export function getStandardTemplatesByType(type: string): ContractTemplate[] {
  return standardContractTemplates.filter((t) => t.type === type)
}

export function getStandardTemplateById(id: string): ContractTemplate | undefined {
  return standardContractTemplates.find((t) => t.id === id)
}

export function getAllStandardTemplates(): ContractTemplate[] {
  return standardContractTemplates
}