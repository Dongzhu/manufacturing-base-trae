<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  NCard, NSpace, NButton, NTag, NSteps, NStep, NEmpty, NSpin, NDescriptions,
  NDescriptionsItem, NGrid, NGi, NAlert, useMessage,
} from 'naive-ui'
import {
  getContractDetail, getContractSignStatus, listContractSignatures, startContractSign, finishContractSign,
  SIGN_METHOD_LABELS, SIGN_STATUS_LABELS, VERIFY_STATUS_LABELS, SIGN_SERVICE_LABELS,
  PARTY_ROLE_LABELS, CONTRACT_STATUS,
  type Contract, type ContractSignature, type SignFlowStatus,
} from '@/api/contract'
import { useBreakpoints } from '@/composables/useBreakpoints'

const route = useRoute()
const router = useRouter()
const message = useMessage()
const { isMobile } = useBreakpoints()

const contractId = computed(() => route.params.id as string)
const loading = ref(false)
const acting = ref(false)
const contract = ref<Contract | null>(null)
const signStatus = ref<SignFlowStatus | null>(null)
const signatures = ref<ContractSignature[]>([])

const contractStatusInfo = computed(() => {
  const s = contract.value?.status ?? ''
  return CONTRACT_STATUS[s] ?? { label: s, type: 'default' as const }
})

async function load() {
  loading.value = true
  try {
    const [detail, status, sigs] = await Promise.all([
      getContractDetail(contractId.value),
      getContractSignStatus(contractId.value).catch(() => null),
      listContractSignatures(contractId.value),
    ])
    contract.value = detail
    signStatus.value = status
    signatures.value = sigs ?? []
  } catch (e) {
    message.error(e instanceof Error ? e.message : '加载失败')
  } finally {
    loading.value = false
  }
}

async function handleStartSign() {
  acting.value = true
  try {
    await startContractSign(contractId.value)
    message.success('签署流程已启动')
    await load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '启动失败')
  } finally {
    acting.value = false
  }
}

async function handleFinishSign() {
  acting.value = true
  try {
    await finishContractSign(contractId.value)
    message.success('签署已完成')
    await load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '完成失败')
  } finally {
    acting.value = false
  }
}

async function refreshStatus() {
  try {
    signStatus.value = await getContractSignStatus(contractId.value)
    signatures.value = (await listContractSignatures(contractId.value)) ?? []
    message.success('已刷新')
  } catch (e) {
    message.error(e instanceof Error ? e.message : '刷新失败')
  }
}

function formatDateTime(s?: string) {
  if (!s) return '-'
  return new Date(s).toLocaleString('zh-CN')
}

onMounted(load)
</script>

<template>
  <div class="page contract-sign-page">
    <header class="page-header page-header--detail">
      <div class="page-title-block">
        <NButton quaternary class="page-back" @click="router.back()">&larr; 返回</NButton>
        <h2>合同电子签署</h2>
        <NTag v-if="contract" :type="(contractStatusInfo.type as any)" round size="small">
          {{ contractStatusInfo.label }}
        </NTag>
      </div>
      <NSpace :wrap="true" :size="12" class="page-actions sign-actions">
        <NButton @click="router.push({ name: 'contract-editor', params: { id: contractId } })">返回编辑</NButton>
        <NButton @click="refreshStatus">刷新状态</NButton>
        <NButton v-if="contract?.status === 'pending'" type="primary" :loading="acting" @click="handleStartSign">
          启动签署
        </NButton>
        <NButton v-if="contract?.status === 'signing'" type="success" :loading="acting" @click="handleFinishSign">
          完成签署
        </NButton>
      </NSpace>
    </header>

    <NAlert type="info" :show-icon="true" class="sign-hint-alert">
      依据《电子签名法》第十三条可靠电子签名，通过第三方签署服务商完成 SM2 签章 + 时间戳认证
    </NAlert>

    <NSpin :show="loading">
      <div v-if="contract" class="sign-content">
        <div class="glass-card section">
          <h3>合同基本信息</h3>
          <NDescriptions :column="isMobile ? 1 : 3" label-placement="left" bordered size="small">
            <NDescriptionsItem label="合同编号">{{ contract.contract_no }}</NDescriptionsItem>
            <NDescriptionsItem label="合同标题" :span="isMobile ? 1 : 2">{{ contract.title }}</NDescriptionsItem>
            <NDescriptionsItem label="签署方式">
              {{ contract.sign_method ? SIGN_METHOD_LABELS[contract.sign_method] : '-' }}
            </NDescriptionsItem>
            <NDescriptionsItem label="签署日期">{{ contract.sign_date ? contract.sign_date.slice(0, 10) : '-' }}</NDescriptionsItem>
            <NDescriptionsItem label="签约方数量">{{ contract.parties?.length ?? 0 }}</NDescriptionsItem>
          </NDescriptions>
        </div>

        <div v-if="signStatus" class="glass-card section mt-section">
          <h3>签署进度</h3>
          <NDescriptions :column="isMobile ? 1 : 2" label-placement="left" bordered size="small" class="mb-md">
            <NDescriptionsItem label="签署流程ID">
              <span class="mono">{{ signStatus.flow_id }}</span>
            </NDescriptionsItem>
            <NDescriptionsItem label="流程状态">
              <NTag
                :type="signStatus.flow_status === 'completed' ? 'success' : signStatus.flow_status === 'signing' ? 'info' : 'default'"
                size="small"
                round
              >
                {{ signStatus.flow_status }}
              </NTag>
            </NDescriptionsItem>
            <NDescriptionsItem label="创建时间">{{ formatDateTime(signStatus.created_at) }}</NDescriptionsItem>
            <NDescriptionsItem label="完成时间">{{ formatDateTime(signStatus.completed_at) }}</NDescriptionsItem>
          </NDescriptions>

          <div v-if="signStatus.parties?.length" class="sign-steps-container">
            <div class="steps-title">签署方进度</div>
            <div class="steps-wrapper">
              <NSteps :current="signStatus.parties.filter(p => p.sign_status === 'signed').length" size="small" vertical={isMobile}>
                <NStep
                  v-for="(party, idx) in signStatus.parties"
                  :key="idx"
                  :status="party.sign_status === 'signed' ? 'finish' : party.sign_status === 'signing' ? 'process' : 'wait'"
                  :title="`签署方 ${idx + 1}`"
                  :description="`${party.sign_status}${party.signed_at ? ' - ' + formatDateTime(party.signed_at) : '-'}`"
                >
                  <template v-if="party.sign_status === 'signing'" #icon>
                    <div class="signing-pulse"></div>
                  </template>
                </NStep>
              </NSteps>
            </div>
          </div>
        </div>

        <div class="glass-card section mt-section">
          <h3>签署记录 <span class="section-count">({{ signatures.length }})</span></h3>
          <div v-if="signatures.length" class="signatures-list">
            <div v-for="(sig, idx) in signatures" :key="sig.id" class="signature-item">
              <div class="sig-header">
                <div class="sig-role-wrapper">
                  <span class="sig-index">{{ idx + 1 }}</span>
                  <span class="sig-role">
                    {{ PARTY_ROLE_LABELS[sig.sign_role as keyof typeof PARTY_ROLE_LABELS] ?? sig.sign_role }}
                  </span>
                </div>
                <NSpace :size="6">
                  <NTag size="small" :type="SIGN_STATUS_LABELS[sig.sign_status ?? 'pending']?.type ?? 'default'" round>
                    {{ SIGN_STATUS_LABELS[sig.sign_status ?? 'pending']?.label ?? sig.sign_status }}
                  </NTag>
                  <NTag size="small" :type="VERIFY_STATUS_LABELS[sig.verify_status ?? 'unverified']?.type ?? 'default'" round>
                    {{ VERIFY_STATUS_LABELS[sig.verify_status ?? 'unverified']?.label ?? sig.verify_status }}
                  </NTag>
                </NSpace>
              </div>
              <NDescriptions :column="isMobile ? 1 : 2" label-placement="left" size="small" bordered>
                <NDescriptionsItem label="签署方式">{{ SIGN_METHOD_LABELS[sig.sign_method] ?? '-' }}</NDescriptionsItem>
                <NDescriptionsItem label="签署服务商">
                  {{ sig.sign_service ? SIGN_SERVICE_LABELS[sig.sign_service] ?? sig.sign_service : '-' }}
                </NDescriptionsItem>
                <NDescriptionsItem label="证书序列号">
                  <span class="mono">{{ sig.cert_serial ?? '-' }}</span>
                </NDescriptionsItem>
                <NDescriptionsItem label="证书主体">{{ sig.cert_subject ?? '-' }}</NDescriptionsItem>
                <NDescriptionsItem label="印章哈希">
                  <span class="mono text-ellipsis">{{ sig.seal_image_hash ?? '-' }}</span>
                </NDescriptionsItem>
                <NDescriptionsItem label="时间戳 Token">
                  <span class="mono text-ellipsis">{{ sig.tsa_token ?? '-' }}</span>
                </NDescriptionsItem>
                <NDescriptionsItem label="签署时间">{{ formatDateTime(sig.signed_at) }}</NDescriptionsItem>
                <NDescriptionsItem label="验证结果">{{ sig.verify_result ?? '-' }}</NDescriptionsItem>
              </NDescriptions>
            </div>
          </div>
          <NEmpty v-else description="暂无签署记录" class="empty-state" />
        </div>

        <div class="glass-card section mt-section compliance-section">
          <h3>电子签名合规说明</h3>
          <div class="compliance-info">
            <NGrid :cols="isMobile ? 1 : 2" :x-gap="20" :y-gap="12">
              <NGi>
                <div class="compliance-block">
                  <div class="compliance-title">法律依据</div>
                  <p>《中华人民共和国电子签名法》第十三条（可靠电子签名四要件）</p>
                </div>
              </NGi>
              <NGi>
                <div class="compliance-block">
                  <div class="compliance-title">密码标准</div>
                  <p>GM/T 0031-2014（SM2 电子印章）、GB/T 35276-2017（SM2 密码算法签名）</p>
                </div>
              </NGi>
            </NGrid>
            <div class="compliance-block mt-md">
              <div class="compliance-title">四要素</div>
              <ul class="compliance-list">
                <li><span class="element-dot element-dot--primary"></span>专有性：证书序列号（cert_serial）唯一标识签署人</li>
                <li><span class="element-dot element-dot--info"></span>控制性：第三方签署服务商验证签署人身份</li>
                <li><span class="element-dot element-dot--success"></span>签名防改：印章图像哈希（seal_image_hash）+ SM2 数字签名</li>
                <li><span class="element-dot element-dot--warning"></span>内容防改：时间戳（tsa_token）+ CA 时间戳（signed_at）</li>
              </ul>
            </div>
            <div class="compliance-block mt-md">
              <div class="compliance-title">签署服务商</div>
              <p>e签宝 / 法大大 / CFCA / 自建（基于 GM/T 0031-2014 + 时间戳服务器）</p>
            </div>
          </div>
        </div>
      </div>
    </NSpin>
  </div>
</template>

<style scoped>
.contract-sign-page {
  padding: 0;
}

.sign-hint-alert {
  margin-bottom: var(--space-md);
  border-radius: var(--radius-md);
}

.sign-content {
  display: flex;
  flex-direction: column;
  gap: 0;
}

.mono {
  font-family: 'Cascadia Code', 'Consolas', 'Monaco', monospace;
  font-size: var(--font-size-xs);
  word-break: break-all;
}

.mb-md {
  margin-bottom: var(--space-md);
}

.mt-md {
  margin-top: var(--space-md);
}

.text-ellipsis {
  display: inline-block;
  max-width: 200px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  vertical-align: bottom;
}

.sign-steps-container {
  padding: var(--space-md);
  background: var(--color-bg-hover);
  border-radius: var(--radius-sm);
}

.steps-title {
  font-size: var(--font-size-sm);
  font-weight: 600;
  color: var(--text-secondary);
  margin-bottom: var(--space-md);
}

.steps-wrapper {
  padding-left: var(--space-sm);
}

.signing-pulse {
  width: 100%;
  height: 100%;
  border-radius: 50%;
  background: var(--color-primary);
  animation: pulse 2s infinite;
}

@keyframes pulse {
  0% {
    box-shadow: 0 0 0 0 rgba(22, 93, 255, 0.7);
  }
  70% {
    box-shadow: 0 0 0 10px rgba(22, 93, 255, 0);
  }
  100% {
    box-shadow: 0 0 0 0 rgba(22, 93, 255, 0);
  }
}

.section-count {
  font-size: var(--font-size-sm);
  font-weight: 400;
  color: var(--text-secondary);
  margin-left: var(--space-xs);
}

.signatures-list {
  display: flex;
  flex-direction: column;
  gap: var(--space-md);
}

.signature-item {
  border: 1px solid var(--border-color-light);
  border-radius: var(--radius-md);
  padding: var(--space-md);
  background: var(--color-card-bg);
  transition: border-color 0.2s ease, box-shadow 0.2s ease;
}

.signature-item:hover {
  border-color: var(--border-color);
  box-shadow: var(--shadow-sm);
}

.sig-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: var(--space-sm);
  margin-bottom: var(--space-sm);
  padding-bottom: var(--space-sm);
  border-bottom: 1px solid var(--border-color-light);
}

.sig-role-wrapper {
  display: flex;
  align-items: center;
  gap: var(--space-sm);
}

.sig-index {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  border-radius: 50%;
  background: var(--color-primary-light);
  color: var(--color-primary);
  font-size: var(--font-size-xs);
  font-weight: 600;
}

.sig-role {
  font-weight: 600;
  font-size: var(--font-size-base);
  color: var(--text-primary);
}

.empty-state {
  padding: var(--space-xl) 0;
}

.compliance-section {
  background: linear-gradient(135deg, var(--color-card-bg) 0%, var(--color-primary-light) 200%);
}

.compliance-info {
  font-size: var(--font-size-sm);
  line-height: 1.7;
}

.compliance-block p {
  margin: var(--space-xs) 0 0;
  color: var(--text-secondary);
}

.compliance-title {
  font-weight: 600;
  font-size: var(--font-size-base);
  color: var(--text-primary);
  margin-bottom: var(--space-xs);
}

.compliance-list {
  margin: 0;
  padding: 0;
  list-style: none;
  display: flex;
  flex-direction: column;
  gap: var(--space-sm);
}

.compliance-list li {
  display: flex;
  align-items: flex-start;
  gap: var(--space-sm);
  color: var(--text-secondary);
}

.element-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  margin-top: 6px;
  flex-shrink: 0;
}

.element-dot--primary {
  background: var(--color-primary);
}

.element-dot--info {
  background: var(--color-info);
}

.element-dot--success {
  background: var(--color-success);
}

.element-dot--warning {
  background: var(--color-warning);
}

.sign-actions {
  display: flex;
}

@media (max-width: 767px) {
  .text-ellipsis {
    max-width: 120px;
  }
}
</style>
