<template>
  <div class="space-y-4" data-test="iq-group-plans-panel">
    <div class="flex flex-wrap items-start justify-between gap-3">
      <div>
        <h2 class="text-base font-semibold text-gray-900 dark:text-white">{{ t('admin.iqTest.group.title') }}</h2>
        <p class="text-sm text-gray-500 dark:text-gray-400">{{ t('admin.iqTest.group.description') }}</p>
      </div>
      <div class="flex gap-2">
        <button type="button" class="btn btn-secondary btn-sm" :disabled="loading" @click="load">
          <Icon name="refresh" size="sm" />
          {{ t('admin.iqTest.group.refresh') }}
        </button>
        <button type="button" class="btn btn-primary btn-sm" data-test="iq-group-add" @click="openCreate">
          <Icon name="plus" size="sm" />
          {{ t('admin.iqTest.group.add') }}
        </button>
      </div>
    </div>

    <div class="card overflow-x-auto">
      <table class="w-full min-w-[960px] text-sm">
        <thead>
          <tr class="border-b border-gray-100 text-left text-xs text-gray-500 dark:border-dark-700 dark:text-dark-400">
            <th class="px-3 py-2 font-medium">{{ t('admin.iqTest.group.colGroup') }}</th>
            <th class="px-3 py-2 font-medium">{{ t('admin.iqTest.group.colKey') }}</th>
            <th class="px-3 py-2 font-medium">{{ t('admin.iqTest.group.colBenchmarks') }}</th>
            <th class="px-3 py-2 font-medium">{{ t('admin.iqTest.group.colModel') }}</th>
            <th class="px-3 py-2 font-medium">{{ t('admin.iqTest.group.colSchedule') }}</th>
            <th class="px-3 py-2 font-medium">{{ t('admin.iqTest.group.colLastRun') }}</th>
            <th class="px-3 py-2 font-medium">{{ t('admin.iqTest.group.colVerdict') }}</th>
            <th class="px-3 py-2 font-medium">{{ t('admin.iqTest.group.colEnabled') }}</th>
            <th class="px-3 py-2 font-medium">{{ t('admin.iqTest.group.colPublic') }}</th>
            <th class="px-3 py-2 text-right font-medium">{{ t('admin.iqTest.group.colActions') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-if="!loading && plans.length === 0">
            <td colspan="10" class="px-3 py-10 text-center text-gray-500">{{ t('admin.iqTest.group.empty') }}</td>
          </tr>
          <tr
            v-for="p in plans"
            :key="p.id"
            class="border-b border-gray-50 align-top last:border-0 dark:border-dark-700/60"
            data-test="iq-group-plan-row"
          >
            <td class="px-3 py-2">
              <div class="font-medium text-gray-900 dark:text-white">{{ p.group_name || `#${p.group_id}` }}</div>
              <div class="text-xs text-gray-400">{{ p.group_platform }}</div>
            </td>
            <td class="px-3 py-2 text-gray-600 dark:text-gray-300">{{ p.api_key_name || `#${p.api_key_id}` }}</td>
            <td class="px-3 py-2">
              <div class="flex flex-wrap gap-1">
                <span
                  v-for="b in p.benchmarks"
                  :key="b"
                  class="rounded-md bg-violet-50 px-1.5 py-0.5 text-xs text-violet-600 dark:bg-violet-500/15 dark:text-violet-300"
                >{{ t(`iqGallery.benchmark.${b}`) }}</span>
              </div>
            </td>
            <td class="px-3 py-2 text-gray-600 dark:text-gray-300">
              {{ p.model }}<span v-if="p.reasoning_effort" class="text-gray-400"> · {{ p.reasoning_effort }}</span>
            </td>
            <td class="px-3 py-2">
              <div class="text-gray-700 dark:text-gray-200">{{ scheduleLabel(p) }}</div>
              <div v-if="p.runs_per_day" class="text-xs text-gray-400">{{ t('admin.iqTest.group.runsPerDay', { n: p.runs_per_day }) }}</div>
              <div v-if="p.enabled && p.next_run_at" class="text-xs text-gray-400">{{ t('admin.iqTest.group.colNextRun') }} {{ formatDateTime(p.next_run_at) }}</div>
            </td>
            <td class="px-3 py-2 text-xs text-gray-500">{{ p.last_run_at ? formatRelativeTime(p.last_run_at) : t('admin.iqTest.group.never') }}</td>
            <td class="px-3 py-2">
              <IQQualityBadge v-if="p.last_verdict" :verdict="p.last_verdict" />
              <span v-else class="text-xs text-gray-400">—</span>
              <div v-if="p.last_tested_at" class="mt-0.5 text-xs text-gray-400">{{ formatRelativeTime(p.last_tested_at) }}</div>
            </td>
            <td class="px-3 py-2"><Toggle :model-value="p.enabled" @update:model-value="(v) => setFlag(p, 'enabled', v)" /></td>
            <td class="px-3 py-2"><Toggle :model-value="p.public" @update:model-value="(v) => setFlag(p, 'public', v)" /></td>
            <td class="px-3 py-2">
              <div class="flex justify-end gap-1">
                <button type="button" class="btn btn-secondary btn-sm" :disabled="runningId === p.id" :data-test="`iq-group-run-${p.id}`" @click="runNow(p)">
                  <Icon name="play" size="xs" />
                  {{ t('admin.iqTest.group.runNow') }}
                </button>
                <button type="button" class="btn btn-secondary btn-sm" :title="t('admin.iqTest.center.tabs.results')" @click="emit('show-results', p.group_id)">
                  <Icon name="document" size="xs" />
                </button>
                <button type="button" class="btn btn-secondary btn-sm" :title="t('admin.iqTest.group.edit')" @click="openEdit(p)">
                  <Icon name="edit" size="xs" />
                </button>
                <button type="button" class="btn btn-danger btn-sm" :title="t('admin.iqTest.group.delete')" @click="remove(p)">
                  <Icon name="trash" size="xs" />
                </button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <IQGroupPlanDialog :show="dialogOpen" :plan="editing" @close="dialogOpen = false" @saved="onSaved" />
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Toggle from '@/components/common/Toggle.vue'
import { Icon } from '@/components/icons'
import IQQualityBadge from '@/components/iq/IQQualityBadge.vue'
import { adminAPI } from '@/api/admin'
import type { IQGroupPlan } from '@/api/admin/iq'
import { useAppStore } from '@/stores/app'
import { formatDateTime, formatRelativeTime } from '@/utils/format'
import IQGroupPlanDialog from './IQGroupPlanDialog.vue'
import { presetForCron } from './groupSchedule'

const emit = defineEmits<{ 'show-results': [groupId: number] }>()
const { t } = useI18n()
const appStore = useAppStore()

const plans = ref<IQGroupPlan[]>([])
const loading = ref(false)
const runningId = ref(0)
const dialogOpen = ref(false)
const editing = ref<IQGroupPlan | null>(null)

async function load() {
  loading.value = true
  try {
    plans.value = await adminAPI.iq.listGroupPlans()
  } catch (e: any) {
    appStore.showError(e?.message || 'Failed')
  } finally {
    loading.value = false
  }
}

function scheduleLabel(p: IQGroupPlan) {
  const key = presetForCron(p.cron_expression)
  return key === 'custom' ? p.cron_expression : t(`admin.iqTest.group.presets.${key}`)
}

function openCreate() {
  editing.value = null
  dialogOpen.value = true
}

function openEdit(p: IQGroupPlan) {
  editing.value = p
  dialogOpen.value = true
}

async function onSaved() {
  dialogOpen.value = false
  await load()
}

async function setFlag(p: IQGroupPlan, field: 'enabled' | 'public', value: boolean) {
  try {
    const updated = await adminAPI.iq.updateGroupPlan(p.id, {
      api_key_id: p.api_key_id,
      benchmarks: [...p.benchmarks],
      model: p.model,
      reasoning_effort: p.reasoning_effort,
      service_tier: p.service_tier,
      base_url: p.base_url,
      cron_expression: p.cron_expression,
      enabled: field === 'enabled' ? value : p.enabled,
      public: field === 'public' ? value : p.public,
      max_rounds: p.max_rounds
    })
    plans.value = plans.value.map((x) => (x.id === updated.id ? updated : x))
  } catch (e: any) {
    appStore.showError(e?.message || 'Failed')
  }
}

async function runNow(p: IQGroupPlan) {
  runningId.value = p.id
  try {
    await adminAPI.iq.runGroupPlan(p.id)
    appStore.showSuccess(t('admin.iqTest.group.runStarted'))
    await load()
  } catch (e: any) {
    appStore.showError(e?.message || 'Failed')
  } finally {
    runningId.value = 0
  }
}

async function remove(p: IQGroupPlan) {
  if (!window.confirm(t('admin.iqTest.group.deleteConfirm'))) return
  try {
    await adminAPI.iq.deleteGroupPlan(p.id)
    await load()
  } catch (e: any) {
    appStore.showError(e?.message || 'Failed')
  }
}

onMounted(load)
</script>
