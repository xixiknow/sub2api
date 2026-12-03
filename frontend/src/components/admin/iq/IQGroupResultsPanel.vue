<template>
  <div class="space-y-4" data-test="iq-group-results-panel">
    <div class="flex flex-wrap items-end gap-3">
      <div class="w-48">
        <Select v-model="filters.groupId" :options="groupOptions" />
      </div>
      <div class="w-36">
        <Select v-model="filters.benchmark" :options="benchmarkOptions" />
      </div>
      <div class="w-36">
        <Select v-model="filters.status" :options="statusOptions" />
      </div>
      <div class="w-36">
        <Select v-model="filters.quality" :options="qualityOptions" />
      </div>
      <button type="button" class="btn btn-secondary btn-sm" :disabled="loading" @click="load()">
        <Icon name="refresh" size="sm" />
        {{ t('admin.iqTest.group.refresh') }}
      </button>
      <span v-if="hasActive" class="text-xs text-primary-600 dark:text-primary-400" data-test="iq-results-auto-refresh">{{ t('admin.iqTest.results.autoRefresh') }}</span>
    </div>

    <div class="card overflow-x-auto">
      <table class="w-full min-w-[900px] text-sm">
        <thead>
          <tr class="border-b border-gray-100 text-left text-xs text-gray-500 dark:border-dark-700 dark:text-dark-400">
            <th class="px-3 py-2 font-medium">{{ t('admin.iqTest.results.colTime') }}</th>
            <th class="px-3 py-2 font-medium">{{ t('admin.iqTest.results.colGroup') }}</th>
            <th class="px-3 py-2 font-medium">{{ t('admin.iqTest.results.colBenchmark') }}</th>
            <th class="px-3 py-2 font-medium">{{ t('admin.iqTest.results.colModel') }}</th>
            <th class="px-3 py-2 font-medium">{{ t('admin.iqTest.results.colStatus') }}</th>
            <th class="px-3 py-2 font-medium">{{ t('admin.iqTest.results.colQuality') }}</th>
            <th class="px-3 py-2 font-medium">{{ t('admin.iqTest.results.colDuration') }}</th>
            <th class="px-3 py-2 font-medium">{{ t('admin.iqTest.results.colTokens') }}</th>
            <th class="px-3 py-2 text-right font-medium">{{ t('admin.iqTest.results.colActions') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-if="!loading && items.length === 0">
            <td colspan="9" class="px-3 py-10 text-center text-gray-500">{{ t('admin.iqTest.results.empty') }}</td>
          </tr>
          <tr
            v-for="(r, index) in items"
            :key="r.id"
            :class="[
              'align-top',
              index > 0 && items[index - 1].round_id === r.round_id ? '' : 'border-t border-gray-100 dark:border-dark-700/60'
            ]"
            data-test="iq-result-row"
          >
            <td class="px-3 py-2 text-xs text-gray-500">
              <span v-if="index === 0 || items[index - 1].round_id !== r.round_id">{{ formatDateTime(r.created_at) }}</span>
            </td>
            <td class="px-3 py-2">
              <div class="text-gray-900 dark:text-white">{{ r.group_name || `#${r.group_id}` }}</div>
              <div class="text-xs text-gray-400">{{ r.api_key_name }}</div>
            </td>
            <td class="px-3 py-2">{{ t(`iqGallery.benchmark.${r.benchmark}`) }}</td>
            <td class="px-3 py-2 text-gray-600 dark:text-gray-300">{{ r.model }}</td>
            <td class="px-3 py-2">
              <span :class="statusClass(r.status)" class="text-xs font-medium">{{ t(`admin.iqTest.status.${r.status}`) }}</span>
              <div v-if="r.phase && !isTerminal(r.status)" class="text-xs text-gray-400">{{ r.phase }}</div>
              <div v-if="r.error_message" class="max-w-[220px] truncate text-xs text-red-500" :title="r.error_message">{{ r.error_message }}</div>
            </td>
            <td class="px-3 py-2">
              <IQQualityBadge v-if="r.status === 'succeeded'" :quality="r.quality" :title="r.label" />
              <span v-else class="text-xs text-gray-400">—</span>
            </td>
            <td class="px-3 py-2 text-xs text-gray-500">{{ r.duration_ms ? `${(r.duration_ms / 1000).toFixed(1)} s` : '—' }}</td>
            <td class="px-3 py-2 text-xs text-gray-500">{{ r.input_tokens || r.output_tokens ? `${formatNumber(r.input_tokens)} / ${formatNumber(r.output_tokens)}` : '—' }}</td>
            <td class="px-3 py-2">
              <div class="flex justify-end gap-1">
                <button type="button" class="btn btn-secondary btn-sm" @click="openDetail(r)">{{ t('admin.iqTest.results.view') }}</button>
                <button v-if="!isTerminal(r.status)" type="button" class="btn btn-secondary btn-sm" @click="cancel(r)">{{ t('admin.iqTest.results.cancel') }}</button>
                <button type="button" class="btn btn-danger btn-sm" :title="t('admin.iqTest.results.delete')" @click="remove(r)">
                  <Icon name="trash" size="xs" />
                </button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <Pagination
      v-if="total > 0"
      :total="total"
      :page="page"
      :page-size="pageSize"
      @update:page="onPage"
      @update:page-size="onPageSize"
    />

    <IQArtworkDetailDialog :show="!!detail || detailLoading" :item="detailCard" :loading="detailLoading" @close="closeDetail">
      <template #extra>
        <dl v-if="detail" class="grid grid-cols-1 gap-x-6 gap-y-2 rounded-lg bg-gray-50 p-3 text-xs dark:bg-dark-900/40 sm:grid-cols-2">
          <div><dt class="text-gray-500">{{ t('admin.iqTest.results.colStatus') }}</dt><dd>{{ t(`admin.iqTest.status.${detail.status}`) }}<span v-if="detail.phase"> · {{ detail.phase }}</span></dd></div>
          <div><dt class="text-gray-500">{{ t('admin.iqTest.results.apiKey') }}</dt><dd>{{ detail.api_key_name || `#${detail.api_key_id}` }}</dd></div>
          <div><dt class="text-gray-500">{{ t('admin.iqTest.results.baseUrl') }}</dt><dd class="break-all">{{ detail.base_url || '—' }}</dd></div>
          <div><dt class="text-gray-500">{{ t('admin.iqTest.results.remoteId') }}</dt><dd class="break-all">{{ detail.remote_id || '—' }}</dd></div>
          <div><dt class="text-gray-500">{{ t('admin.iqTest.results.round') }}</dt><dd class="break-all">{{ detail.round_id }}</dd></div>
          <div><dt class="text-gray-500">{{ t('admin.iqTest.results.assessmentSource') }}</dt><dd class="break-all">{{ detail.assessment_source || '—' }}</dd></div>
          <div><dt class="text-gray-500">{{ t('admin.iqTest.results.submittedAt') }}</dt><dd>{{ detail.submitted_at ? formatDateTime(detail.submitted_at) : '—' }}</dd></div>
          <div><dt class="text-gray-500">{{ t('admin.iqTest.results.finishedAt') }}</dt><dd>{{ detail.finished_at ? formatDateTime(detail.finished_at) : '—' }}</dd></div>
          <div v-if="detail.error_message" class="sm:col-span-2"><dt class="text-gray-500">{{ t('admin.iqTest.results.error') }}</dt><dd class="whitespace-pre-wrap text-red-600">{{ detail.error_message }}</dd></div>
        </dl>
      </template>
    </IQArtworkDetailDialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import Pagination from '@/components/common/Pagination.vue'
import Select, { type SelectOption } from '@/components/common/Select.vue'
import { Icon } from '@/components/icons'
import IQArtworkDetailDialog from '@/components/iq/IQArtworkDetailDialog.vue'
import IQQualityBadge from '@/components/iq/IQQualityBadge.vue'
import type { IQArtworkDetail } from '@/components/iq/types'
import { adminAPI } from '@/api/admin'
import type { IQGroupPlan, IQGroupResult, IQGroupStatus } from '@/api/admin/iq'
import { useAppStore } from '@/stores/app'
import { formatDateTime, formatNumber } from '@/utils/format'

const props = withDefaults(defineProps<{ initialGroupId?: number }>(), { initialGroupId: 0 })

const { t } = useI18n()
const appStore = useAppStore()

const items = ref<IQGroupResult[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const loading = ref(false)
const plans = ref<IQGroupPlan[]>([])
const filters = reactive({
  groupId: props.initialGroupId as number,
  benchmark: '' as string,
  status: '' as string,
  quality: '' as string
})
const detail = ref<IQGroupResult | null>(null)
const detailLoading = ref(false)
let timer: ReturnType<typeof setInterval> | null = null
let controller: AbortController | null = null

const STATUSES: IQGroupStatus[] = ['pending', 'running', 'succeeded', 'failed', 'cancelled', 'expired', 'error']
const isTerminal = (s: string) => !['pending', 'running'].includes(s)
const hasActive = computed(() => items.value.some((r) => !isTerminal(r.status)))

const groupOptions = computed<SelectOption[]>(() => [
  { value: 0, label: t('admin.iqTest.results.allGroups') },
  ...plans.value.map((p) => ({ value: p.group_id, label: p.group_name || `#${p.group_id}` }))
])
const benchmarkOptions = computed<SelectOption[]>(() => [
  { value: '', label: t('admin.iqTest.results.allBenchmarks') },
  { value: 'pelican', label: t('iqGallery.benchmark.pelican') },
  { value: 'creative', label: t('iqGallery.benchmark.creative') }
])
const statusOptions = computed<SelectOption[]>(() => [
  { value: '', label: t('admin.iqTest.results.allStatus') },
  ...STATUSES.map((s) => ({ value: s, label: t(`admin.iqTest.status.${s}`) }))
])
const qualityOptions = computed<SelectOption[]>(() => [
  { value: '', label: t('admin.iqTest.results.allQuality') },
  ...['normal', 'degraded', 'suspicious', 'unknown'].map((q) => ({ value: q, label: t(`iqGallery.quality.${q}`) }))
])

const detailCard = computed<IQArtworkDetail | null>(() => (detail.value ? { ...detail.value } : null))

function statusClass(s: string) {
  if (s === 'succeeded') return 'text-emerald-600 dark:text-emerald-400'
  if (s === 'pending' || s === 'running') return 'text-primary-600 dark:text-primary-400'
  if (s === 'cancelled') return 'text-gray-500'
  return 'text-red-600 dark:text-red-400'
}

async function load(silent = false) {
  controller?.abort()
  controller = new AbortController()
  if (!silent) loading.value = true
  try {
    const res = await adminAPI.iq.listGroupResults(
      {
        page: page.value,
        page_size: pageSize.value,
        group_id: Number(filters.groupId) || undefined,
        benchmark: filters.benchmark,
        status: filters.status,
        quality: filters.quality
      },
      { signal: controller.signal }
    )
    items.value = res.items
    total.value = res.total
  } catch (e: any) {
    if (e?.code === 'ERR_CANCELED' || e?.name === 'CanceledError') return
    if (!silent) appStore.showError(e?.message || 'Failed')
  } finally {
    if (!silent) loading.value = false
  }
}

async function loadPlans() {
  try {
    plans.value = await adminAPI.iq.listGroupPlans()
  } catch {
    plans.value = []
  }
}

function onPage(p: number) {
  page.value = p
  void load()
}

function onPageSize(size: number) {
  pageSize.value = size
  page.value = 1
  void load()
}

watch(
  () => ({ ...filters }),
  () => {
    page.value = 1
    void load()
  }
)

async function openDetail(r: IQGroupResult) {
  detailLoading.value = true
  detail.value = null
  try {
    detail.value = await adminAPI.iq.getGroupResult(r.id)
  } catch (e: any) {
    appStore.showError(e?.message || 'Failed')
  } finally {
    detailLoading.value = false
  }
}

function closeDetail() {
  detail.value = null
  detailLoading.value = false
}

async function cancel(r: IQGroupResult) {
  if (!window.confirm(t('admin.iqTest.results.cancelConfirm'))) return
  try {
    await adminAPI.iq.cancelGroupResult(r.id)
    appStore.showSuccess(t('admin.iqTest.results.cancelled'))
    await load()
  } catch (e: any) {
    appStore.showError(e?.message || 'Failed')
  }
}

async function remove(r: IQGroupResult) {
  if (!window.confirm(t('admin.iqTest.results.deleteConfirm'))) return
  try {
    await adminAPI.iq.deleteGroupResult(r.id)
    appStore.showSuccess(t('admin.iqTest.results.deleted'))
    await load()
  } catch (e: any) {
    appStore.showError(e?.message || 'Failed')
  }
}

onMounted(() => {
  void loadPlans()
  void load()
  timer = setInterval(() => {
    if (hasActive.value && document.visibilityState === 'visible') void load(true)
  }, 5000)
})

onBeforeUnmount(() => {
  if (timer) clearInterval(timer)
  controller?.abort()
})
</script>
