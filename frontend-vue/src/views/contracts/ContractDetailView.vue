<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  NDescriptions, NDescriptionsItem, NTag, NButton, NSpace, NPopconfirm, NTabs, NTabPane,
  NSpin, useMessage,
} from 'naive-ui'
import {
  getContract, contractAction, deleteContract,
  CONTRACT_TYPES, CONTRACT_STATUS, type Contract,
} from '@/api/contract'
import { formatEntityType, formatLinkCode } from '@/config/displayLabels'
import ContractRelatedPanel from '@/components/ContractRelatedPanel.vue'
import FileAttachments from '@/components/FileAttachments.vue'
import { useBreakpoints } from '@/composables/useBreakpoints'

const route = useRoute()
const router = useRouter()
const message = useMessage()
const { isMobile } = useBreakpoints()

const loading = ref(true)
const acting = ref(false)
const contract = ref<Contract | null>(null)

const contractId = computed(() => route.params.id as string)

const statusInfo = computed(() => {
  const s = contract.value?.status ?? ''
  return CONTRACT_STATUS[s] ?? { label: s, type: 'default' as const }
})

const canEdit = computed(() => ['draft', 'pending'].includes(contract.value?.status ?? ''))

const actions = computed(() => {
  const s = contract.value?.status
  const map: Record<string, { key: string; label: string; type: 'primary' | 'warning' | 'error' }[]> = {
    draft: [{ key: 'submit', label: '提交', type: 'primary' }],
    pending: [{ key: 'sign', label: '签署', type: 'primary' }],
    signed: [{ key: 'execute', label: '开始执行', type: 'primary' }],
    executing: [{ key: 'complete', label: '完成', type: 'primary' }],
  }
  return map[s ?? ''] ?? []
})

async function load() {
  loading.value = true
  try {
    const res = await getContract(contractId.value)
    contract.value = res
  } catch (e) {
    message.error(e instanceof Error ? e.message : '加载失败')
  } finally {
    loading.value = false
  }
}

async function doAction(action: string) {
  acting.value = true
  try {
    const res = await contractAction(contractId.value, action as 'submit' | 'sign' | 'execute' | 'complete' | 'terminate')
    contract.value = res.contract
    if (action === 'sign' && res.report?.pdf_report_url) {
      message.success('签署成功，合同 PDF 已自动生成')
    } else {
      message.success('操作成功')
    }
    await load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '操作失败')
  } finally {
    acting.value = false
  }
}

async function handleEdit() {
  try {
    await router.push({ name: 'contract-detail', params: { id: contractId.value }, query: { edit: '1' } })
  } catch (e) {
    message.error(e instanceof Error ? e.message : '跳转失败')
  }
}

async function handleDelete() {
  acting.value = true
  try {
    await deleteContract(contractId.value)
    message.success('已删除')
    router.push({ name: 'contracts' })
  } catch (e) {
    message.error(e instanceof Error ? e.message : '删除失败')
  } finally {
    acting.value = false
  }
}

onMounted(load)
</script>

<template>
  <NSpin :show="loading">
    <div v-if="contract" class="page contract-detail-page">
      <header class="page-header page-header--detail">
        <div class="page-title-block">
          <NButton quaternary class="page-back" @click="router.back()">&larr; 返回</NButton>
          <h2>{{ contract.contract_no }}</h2>
          <NTag :type="(statusInfo.type as any)" round size="small">
            {{ statusInfo.label }}
          </NTag>
        </div>
        <NSpace :vertical="isMobile" class="page-actions">
          <NButton v-if="canEdit" @click="handleEdit">编辑</NButton>
          <NButton
            v-for="act in actions"
            :key="act.key"
            :type="act.type"
            :loading="acting"
            @click="doAction(act.key)"
          >
            {{ act.label }}
          </NButton>
          <NPopconfirm v-if="['draft', 'pending'].includes(contract.status)" @positive-click="handleDelete">
            <template #trigger>
              <NButton quaternary type="error" :loading="acting">删除</NButton>
            </template>
            确认删除该合同？
          </NPopconfirm>
        </NSpace>
      </header>

      <div class="detail-grid">
        <div class="glass-card section">
          <h3>基本信息</h3>
          <NDescriptions :column="isMobile ? 1 : 2" label-placement="left" bordered>
            <NDescriptionsItem label="合同名称">{{ contract.title }}</NDescriptionsItem>
            <NDescriptionsItem label="合同编号">{{ contract.contract_no }}</NDescriptionsItem>
            <NDescriptionsItem label="合同类型">{{ CONTRACT_TYPES[contract.contract_type] ?? contract.contract_type }}</NDescriptionsItem>
            <NDescriptionsItem label="状态">
              <NTag :type="(statusInfo.type as any)" size="small" round>{{ statusInfo.label }}</NTag>
            </NDescriptionsItem>
            <NDescriptionsItem label="合同金额">
              <span class="amount-text">¥{{ contract.total_amount.toLocaleString() }}</span>
            </NDescriptionsItem>
            <NDescriptionsItem label="签约日期">{{ contract.sign_date?.slice(0, 10) ?? '-' }}</NDescriptionsItem>
            <NDescriptionsItem label="生效日期">{{ contract.effective_date?.slice(0, 10) ?? '-' }}</NDescriptionsItem>
            <NDescriptionsItem label="到期日期">{{ contract.expiry_date?.slice(0, 10) ?? '-' }}</NDescriptionsItem>
            <NDescriptionsItem label="签约方">{{ contract.party_name ?? '-' }}</NDescriptionsItem>
            <NDescriptionsItem label="签约方类型">{{ contract.party_type ?? '-' }}</NDescriptionsItem>
            <NDescriptionsItem label="关联合同类型">{{ formatEntityType(contract.reference_type ?? '') }}</NDescriptionsItem>
            <NDescriptionsItem label="链路标识">{{ formatLinkCode(contract.correlation_id) }}</NDescriptionsItem>
            <NDescriptionsItem v-if="contract.remark" label="备注" :span="isMobile ? 1 : 2">{{ contract.remark }}</NDescriptionsItem>
            <NDescriptionsItem label="创建时间">{{ contract.created_at?.slice(0, 19) }}</NDescriptionsItem>
          </NDescriptions>
        </div>
      </div>

      <div class="glass-card section mt-section">
        <NTabs type="line" animated class="page-tabs">
          <NTabPane name="related" tab="关联信息">
            <ContractRelatedPanel
              :reference-type="contract.reference_type"
              :reference-id="contract.reference_id"
              :correlation-id="contract.correlation_id"
              :project-id="contract.project_id"
              :batch-id="contract.batch_id"
              :exclude-id="contract.id"
            />
          </NTabPane>
          <NTabPane name="attachments" tab="附件">
            <FileAttachments
              entity-type="contract"
              :entity-id="contract.id"
              title=""
            />
          </NTabPane>
        </NTabs>
      </div>
    </div>
  </NSpin>
</template>

<style scoped>
.contract-detail-page {
  padding: 0;
}

.amount-text {
  font-weight: 600;
  color: var(--color-primary);
  font-size: var(--font-size-lg);
}

.page-tabs {
  margin-top: 0;
}

.page-tabs :deep(.n-tabs-pane) {
  padding-top: var(--space-md);
}
</style>
