<template>
  <BaseDialog :show="show" :title="plan ? t('admin.iqTest.group.dialogEdit') : t('admin.iqTest.group.dialogCreate')" width="wide" @close="emit('close')">
    <div class="space-y-4" data-test="iq-group-plan-dialog">
      <!-- Key 选择 -->
      <div v-if="!plan">
        <div class="flex items-center justify-between">
          <label class="input-label">{{ t('admin.iqTest.group.keys') }}</label>
          <span class="text-xs text-gray-500">{{ t('admin.iqTest.group.keySelected', { n: form.apiKeyIds.length }) }}</span>
        </div>
        <p class="mb-2 text-xs text-gray-500 dark:text-dark-400">{{ t('admin.iqTest.group.keysHint') }}</p>
        <Input v-model="keySearch" :placeholder="t('admin.iqTest.group.keySearch')" />
        <div class="mt-2 max-h-60 space-y-1 overflow-auto rounded-lg border border-gray-200 p-2 dark:border-dark-600" data-test="iq-group-key-list">
          <div v-if="loadingKeys" class="py-4 text-center text-sm text-gray-500">…</div>
          <div v-else-if="filteredKeys.length === 0" class="py-4 text-center text-sm text-gray-500">{{ t('admin.iqTest.group.keysEmpty') }}</div>
          <label
            v-for="k in filteredKeys"
            :key="k.id"
            :class="[
              'flex items-start gap-2 rounded-md px-2 py-1.5 text-sm',
              keyDisabled(k) ? 'cursor-not-allowed opacity-60' : 'cursor-pointer hover:bg-gray-50 dark:hover:bg-dark-700'
            ]"
          >
            <input
              type="checkbox"
              class="mt-0.5"
              :value="k.id"
              :checked="form.apiKeyIds.includes(k.id)"
              :disabled="keyDisabled(k)"
              @change="toggleKey(k.id)"
            />
            <span class="min-w-0 flex-1">
              <span class="flex flex-wrap items-center gap-x-2">
                <span class="font-medium text-gray-900 dark:text-white">{{ k.group_name || `#${k.group_id}` }}</span>
                <span class="text-xs text-gray-400">{{ k.group_platform }}</span>
                <span class="truncate text-xs text-gray-500">{{ k.name }} · {{ k.masked_key }}</span>
              </span>
              <span v-if="keyNote(k)" class="block text-xs" :class="k.usable && !k.plan_id ? 'text-amber-600' : 'text-gray-500'">{{ keyNote(k) }}</span>
            </span>
          </label>
        </div>
      </div>
      <div v-else class="grid grid-cols-1 gap-3 sm:grid-cols-2">
        <div>
          <label class="input-label">{{ t('admin.iqTest.group.colGroup') }}</label>
          <div class="text-sm font-medium text-gray-900 dark:text-white">{{ plan.group_name || `#${plan.group_id}` }}</div>
        </div>
        <div>
          <label class="input-label">{{ t('admin.iqTest.group.key') }}</label>
          <Select v-model="form.apiKeyId" :options="sameGroupKeyOptions" />
          <p class="mt-1 text-xs text-gray-500">{{ t('admin.iqTest.group.keyHint') }}</p>
        </div>
      </div>

      <!-- 检测类型 -->
      <div>
        <label class="input-label">{{ t('admin.iqTest.group.benchmarks') }}</label>
        <div class="flex flex-wrap gap-4">
          <label v-for="b in benchmarkOptions" :key="b" class="flex items-center gap-2 text-sm">
            <input type="checkbox" :checked="form.benchmarks.includes(b)" @change="toggleBenchmark(b)" />
            {{ t(`iqGallery.benchmark.${b}`) }}
          </label>
        </div>
      </div>

      <div class="grid grid-cols-1 gap-3 sm:grid-cols-3">
        <div>
          <label class="input-label">{{ t('admin.iqTest.group.model') }}</label>
          <Input v-model="form.model" placeholder="gpt-6-astra" />
        </div>
        <div>
          <label class="input-label">{{ t('admin.iqTest.group.reasoningEffort') }}</label>
          <Select v-model="form.reasoningEffort" :options="effortOptions" />
        </div>
        <div>
          <label class="input-label">{{ t('admin.iqTest.group.serviceTier') }}</label>
          <Select v-model="form.serviceTier" :options="tierOptions" />
        </div>
      </div>
      <p class="-mt-2 text-xs text-gray-500 dark:text-dark-400">{{ t('admin.iqTest.group.modelHint') }}</p>

      <div>
        <label class="input-label">{{ t('admin.iqTest.group.baseUrl') }}</label>
        <Input v-model="form.baseUrl" :placeholder="t('admin.iqTest.group.baseUrlPlaceholder')" />
        <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">{{ t('admin.iqTest.group.baseUrlHint') }}</p>
      </div>

      <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
        <div>
          <label class="input-label">{{ t('admin.iqTest.group.schedule') }}</label>
          <Select v-model="form.preset" :options="presetOptions" />
        </div>
        <div v-if="form.preset === 'custom'">
          <label class="input-label">{{ t('admin.iqTest.group.cron') }}</label>
          <Input v-model="form.customCron" placeholder="*/15 * * * *" />
          <p class="mt-1 text-xs text-gray-500">{{ t('admin.iqTest.group.cronHint') }}</p>
        </div>
        <div v-else>
          <label class="input-label">{{ t('admin.iqTest.group.maxRounds') }}</label>
          <Input v-model="form.maxRounds" type="number" />
        </div>
      </div>
      <div v-if="form.preset === 'custom'" class="sm:w-1/2">
        <label class="input-label">{{ t('admin.iqTest.group.maxRounds') }}</label>
        <Input v-model="form.maxRounds" type="number" />
      </div>

      <div class="flex flex-wrap items-center gap-6">
        <label class="flex items-center gap-2 text-sm">
          <Toggle v-model="form.enabled" />
          {{ t('admin.iqTest.group.enabled') }}
        </label>
        <label class="flex items-center gap-2 text-sm">
          <Toggle v-model="form.public" />
          {{ t('admin.iqTest.group.public') }}
        </label>
      </div>
      <p class="-mt-2 text-xs text-gray-500 dark:text-dark-400">{{ t('admin.iqTest.group.publicHint') }}</p>

      <div class="rounded-lg bg-amber-50 p-3 text-xs text-amber-800 dark:bg-amber-500/10 dark:text-amber-300" data-test="iq-group-cost">
        <div>{{ t('admin.iqTest.group.costHint') }}</div>
        <div v-if="costEstimate" class="mt-1 font-medium">{{ costEstimate }}</div>
      </div>
    </div>

    <template #footer>
      <div class="flex justify-end gap-2">
        <button type="button" class="btn btn-secondary" @click="emit('close')">{{ t('common.cancel') }}</button>
        <button type="button" class="btn btn-primary" :disabled="!canSubmit || saving" data-test="iq-group-plan-submit" @click="submit">
          {{ t('admin.iqTest.group.submit') }}
        </button>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Input from '@/components/common/Input.vue'
import Select, { type SelectOption } from '@/components/common/Select.vue'
import Toggle from '@/components/common/Toggle.vue'
import { adminAPI } from '@/api/admin'
import type { IQGroupBenchmark, IQGroupKeyOption, IQGroupPlan, IQGroupPlanPayload } from '@/api/admin/iq'
import { useAppStore } from '@/stores/app'
import { formatNumber } from '@/utils/format'
import {
  IQ_GROUP_SCHEDULE_PRESETS,
  IQ_GROUP_TOKENS_PER_TEST,
  cronForPreset,
  presetForCron,
  presetRunsPerDay,
  type IQGroupSchedulePresetKey
} from './groupSchedule'

const props = defineProps<{
  show: boolean
  plan: IQGroupPlan | null
}>()

const emit = defineEmits<{ close: []; saved: [] }>()
const { t } = useI18n()
const appStore = useAppStore()

const benchmarkOptions: IQGroupBenchmark[] = ['pelican', 'creative']
const keys = ref<IQGroupKeyOption[]>([])
const loadingKeys = ref(false)
const keySearch = ref('')
const saving = ref(false)

const form = reactive({
  apiKeyIds: [] as number[],
  apiKeyId: 0 as number,
  benchmarks: ['pelican', 'creative'] as IQGroupBenchmark[],
  model: 'gpt-6-astra',
  reasoningEffort: 'low',
  serviceTier: '',
  baseUrl: '',
  preset: 'h6' as IQGroupSchedulePresetKey,
  customCron: '',
  enabled: true,
  public: true,
  maxRounds: '50' as string | number
})

function resetForm() {
  const p = props.plan
  form.apiKeyIds = []
  form.apiKeyId = p?.api_key_id ?? 0
  form.benchmarks = p ? [...p.benchmarks] : ['pelican', 'creative']
  form.model = p?.model ?? 'gpt-6-astra'
  form.reasoningEffort = p?.reasoning_effort || 'low'
  form.serviceTier = p?.service_tier ?? ''
  form.baseUrl = p?.base_url ?? ''
  form.preset = p ? presetForCron(p.cron_expression) : 'h6'
  form.customCron = form.preset === 'custom' ? (p?.cron_expression ?? '') : ''
  form.enabled = p?.enabled ?? true
  form.public = p?.public ?? true
  form.maxRounds = String(p?.max_rounds ?? 50)
  keySearch.value = ''
}

async function loadKeys() {
  loadingKeys.value = true
  try {
    keys.value = await adminAPI.iq.listGroupKeys()
  } catch (e: any) {
    appStore.showError(e?.message || 'Failed')
  } finally {
    loadingKeys.value = false
  }
}

watch(
  () => props.show,
  (open) => {
    if (!open) return
    resetForm()
    void loadKeys()
  },
  { immediate: true }
)

const filteredKeys = computed(() => {
  const q = keySearch.value.trim().toLowerCase()
  const list = keys.value.filter((k) => k.group_id > 0)
  if (!q) return list
  return list.filter((k) => [k.name, k.group_name, k.group_platform, k.masked_key].join(' ').toLowerCase().includes(q))
})

const sameGroupKeyOptions = computed<SelectOption[]>(() => {
  const p = props.plan
  if (!p) return []
  const options = keys.value
    .filter((k) => k.group_id === p.group_id && (k.usable || k.id === p.api_key_id))
    .map((k) => ({ value: k.id, label: `${k.name} · ${k.masked_key}` }))
  if (!options.some((o) => o.value === p.api_key_id)) {
    options.unshift({ value: p.api_key_id, label: p.api_key_name || `#${p.api_key_id}` })
  }
  return options
})

function keyDisabled(k: IQGroupKeyOption) {
  return !k.usable || !!k.plan_id
}

function keyNote(k: IQGroupKeyOption) {
  if (!k.usable) return t('admin.iqTest.group.keyUnusable', { reason: k.problem || k.status })
  if (k.plan_id) return t('admin.iqTest.group.keyHasPlan')
  if (k.has_ip_whitelist) return t('admin.iqTest.group.keyIPWhitelist')
  return ''
}

function toggleKey(id: number) {
  const idx = form.apiKeyIds.indexOf(id)
  if (idx >= 0) {
    form.apiKeyIds.splice(idx, 1)
    return
  }
  // 同一分组只能选一个 Key。
  const groupId = keys.value.find((k) => k.id === id)?.group_id
  form.apiKeyIds = form.apiKeyIds.filter((other) => keys.value.find((k) => k.id === other)?.group_id !== groupId)
  form.apiKeyIds.push(id)
}

function toggleBenchmark(b: IQGroupBenchmark) {
  form.benchmarks = form.benchmarks.includes(b) ? form.benchmarks.filter((x) => x !== b) : [...form.benchmarks, b]
}

const effortOptions = computed<SelectOption[]>(() => ['low', 'medium', 'high'].map((v) => ({ value: v, label: v })))
const tierOptions = computed<SelectOption[]>(() => [
  { value: '', label: t('admin.iqTest.group.tierDefault') },
  { value: 'priority', label: 'priority' },
  { value: 'ultrafast', label: 'ultrafast' }
])
const presetOptions = computed<SelectOption[]>(() => [
  ...IQ_GROUP_SCHEDULE_PRESETS.map((p) => ({ value: p.key, label: t(`admin.iqTest.group.presets.${p.key}`) })),
  { value: 'custom', label: t('admin.iqTest.group.presets.custom') }
])

const costEstimate = computed(() => {
  const runs = presetRunsPerDay(form.preset)
  if (!runs) return ''
  const tests = runs * Math.max(1, form.benchmarks.length) * (props.plan ? 1 : Math.max(1, form.apiKeyIds.length))
  return t('admin.iqTest.group.costEstimate', { runs, tests, tokens: formatNumber(tests * IQ_GROUP_TOKENS_PER_TEST) })
})

const canSubmit = computed(() => {
  if (form.benchmarks.length === 0) return false
  if (form.preset === 'custom' && !form.customCron.trim()) return false
  return props.plan ? form.apiKeyId > 0 : form.apiKeyIds.length > 0
})

async function submit() {
  if (!canSubmit.value) return
  const maxRounds = Number(form.maxRounds) || 50
  const payload: IQGroupPlanPayload = {
    benchmarks: [...form.benchmarks],
    model: form.model.trim(),
    reasoning_effort: form.reasoningEffort,
    service_tier: form.serviceTier,
    base_url: form.baseUrl.trim(),
    cron_expression: cronForPreset(form.preset, form.customCron),
    enabled: form.enabled,
    public: form.public,
    max_rounds: maxRounds
  }
  saving.value = true
  try {
    if (props.plan) {
      await adminAPI.iq.updateGroupPlan(props.plan.id, { ...payload, api_key_id: form.apiKeyId })
      appStore.showSuccess(t('admin.iqTest.group.saved'))
    } else {
      const created = await adminAPI.iq.createGroupPlans({ ...payload, api_key_ids: [...form.apiKeyIds] })
      appStore.showSuccess(t('admin.iqTest.group.created', { n: created.length }))
    }
    emit('saved')
  } catch (e: any) {
    appStore.showError(e?.message || 'Failed')
  } finally {
    saving.value = false
  }
}
</script>
