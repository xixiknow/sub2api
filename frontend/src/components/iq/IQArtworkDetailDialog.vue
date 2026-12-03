<template>
  <BaseDialog :show="show" :title="dialogTitle" width="extra-wide" @close="emit('close')">
    <div v-if="loading && !item" class="flex justify-center py-16"><LoadingSpinner /></div>
    <div v-else-if="item" class="space-y-4" data-test="iq-artwork-detail">
      <div class="overflow-hidden rounded-xl border border-gray-200 dark:border-dark-700">
        <IQArtworkFrame :key="item.id" :src="item.preview_url" :title="dialogTitle" height="56vh" eager />
      </div>

      <div class="flex flex-wrap items-center gap-2 text-sm">
        <span class="rounded-md bg-violet-50 px-1.5 py-0.5 text-xs font-semibold text-violet-600 dark:bg-violet-500/15 dark:text-violet-300">
          {{ benchmarkLabel }}
        </span>
        <IQQualityBadge v-if="!item.status || item.status === 'succeeded'" :quality="item.quality" :title="item.label" />
        <span v-if="item.label" class="text-xs text-gray-500 dark:text-dark-400">{{ item.label }}</span>
        <span v-if="isReference" class="text-xs text-amber-600 dark:text-amber-400">{{ t('iqGallery.referenceNote') }}</span>
        <a
          v-if="item.preview_url"
          :href="item.preview_url"
          target="_blank"
          rel="noopener noreferrer"
          class="ml-auto inline-flex items-center gap-1 text-xs font-medium text-primary-600 hover:text-primary-700 dark:text-primary-400"
        >
          <Icon name="externalLink" size="xs" />
          {{ t('iqGallery.openInNewTab') }}
        </a>
      </div>
      <p class="text-xs text-gray-400 dark:text-dark-400">{{ t('iqGallery.sandboxNote') }}</p>

      <dl class="grid grid-cols-2 gap-x-6 gap-y-3 text-sm sm:grid-cols-4">
        <div>
          <dt class="text-xs text-gray-500 dark:text-dark-400">{{ t('iqGallery.group') }}</dt>
          <dd class="mt-0.5 truncate text-gray-900 dark:text-white" :title="item.group_name">{{ item.group_name }}</dd>
        </div>
        <div>
          <dt class="text-xs text-gray-500 dark:text-dark-400">{{ t('iqGallery.model') }}</dt>
          <dd class="mt-0.5 truncate text-gray-900 dark:text-white" :title="item.model">
            {{ item.model }}<span v-if="item.reasoning_effort" class="text-gray-400"> · {{ item.reasoning_effort }}</span>
          </dd>
        </div>
        <div>
          <dt class="text-xs text-gray-500 dark:text-dark-400">{{ t('iqGallery.duration') }}</dt>
          <dd class="mt-0.5 text-gray-900 dark:text-white">{{ durationText }}</dd>
        </div>
        <div>
          <dt class="text-xs text-gray-500 dark:text-dark-400">{{ t('iqGallery.tokens') }}</dt>
          <dd class="mt-0.5 text-gray-900 dark:text-white">{{ tokensText }}</dd>
        </div>
        <div class="col-span-2">
          <dt class="text-xs text-gray-500 dark:text-dark-400">{{ t('iqGallery.createdAt') }}</dt>
          <dd class="mt-0.5 text-gray-900 dark:text-white">{{ formatDateTime(item.created_at) }}</dd>
        </div>
      </dl>

      <div v-if="item.reason">
        <div class="text-xs text-gray-500 dark:text-dark-400">{{ t('iqGallery.reason') }}</div>
        <p class="mt-1 whitespace-pre-wrap text-sm text-gray-700 dark:text-gray-300">{{ item.reason }}</p>
      </div>
      <div v-if="item.prompt">
        <div class="text-xs text-gray-500 dark:text-dark-400">{{ t('iqGallery.prompt') }}</div>
        <p class="mt-1 whitespace-pre-wrap text-sm text-gray-700 dark:text-gray-300">{{ item.prompt }}</p>
      </div>

      <slot name="extra" />

      <div v-if="item.html" class="rounded-xl border border-gray-200 dark:border-dark-700">
        <div class="flex flex-wrap items-center gap-2 border-b border-gray-100 px-3 py-2 dark:border-dark-700">
          <button type="button" class="btn btn-secondary btn-sm" @click="showSource = !showSource">
            <Icon name="document" size="xs" />
            {{ showSource ? t('iqGallery.hideSource') : t('iqGallery.viewSource') }}
          </button>
          <button type="button" class="btn btn-secondary btn-sm" @click="copySource">
            <Icon name="copy" size="xs" />
            {{ t('iqGallery.copySource') }}
          </button>
          <button type="button" class="btn btn-secondary btn-sm" @click="downloadSource">
            <Icon name="download" size="xs" />
            {{ t('iqGallery.downloadSource') }}
          </button>
          <span class="ml-auto text-xs text-gray-400">{{ sourceSize }}</span>
        </div>
        <pre
          v-if="showSource"
          class="max-h-96 overflow-auto whitespace-pre-wrap break-all p-3 font-mono text-xs text-gray-700 dark:text-gray-300"
          data-test="iq-artwork-source"
          v-text="item.html"
        ></pre>
      </div>
    </div>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import { Icon } from '@/components/icons'
import { useClipboard } from '@/composables/useClipboard'
import { formatDateTime, formatNumber } from '@/utils/format'
import IQArtworkFrame from './IQArtworkFrame.vue'
import IQQualityBadge from './IQQualityBadge.vue'
import { isIQReferenceModel, type IQArtworkDetail } from './types'

const props = withDefaults(
  defineProps<{
    show: boolean
    item: IQArtworkDetail | null
    loading?: boolean
  }>(),
  { loading: false }
)

const emit = defineEmits<{ close: [] }>()
const { t } = useI18n()
const { copyToClipboard } = useClipboard()
const showSource = ref(false)

watch(
  () => props.item?.id,
  () => {
    showSource.value = false
  }
)

const benchmarkLabel = computed(() => {
  const b = props.item?.benchmark ?? ''
  return b === 'pelican' || b === 'creative' ? t(`iqGallery.benchmark.${b}`) : b
})

const dialogTitle = computed(() => (props.item ? `${props.item.group_name} · ${benchmarkLabel.value}` : t('iqGallery.title')))

const isReference = computed(() => isIQReferenceModel(props.item?.model))

const durationText = computed(() => {
  const ms = props.item?.duration_ms ?? 0
  return ms > 0 ? `${(ms / 1000).toFixed(1)} s` : '—'
})

const tokensText = computed(() => {
  const input = props.item?.input_tokens ?? 0
  const output = props.item?.output_tokens ?? 0
  if (!input && !output) return '—'
  return `${formatNumber(input)} / ${formatNumber(output)}`
})

const sourceSize = computed(() => {
  const len = props.item?.html?.length ?? 0
  return len >= 1024 ? `${(len / 1024).toFixed(1)} KB` : `${len} B`
})

function copySource() {
  if (props.item?.html) void copyToClipboard(props.item.html, t('iqGallery.sourceCopied'))
}

function downloadSource() {
  const item = props.item
  if (!item?.html) return
  const blob = new Blob([item.html], { type: 'text/html;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `iq-${item.benchmark}-${item.id}.html`
  document.body.appendChild(a)
  a.click()
  a.remove()
  setTimeout(() => URL.revokeObjectURL(url), 0)
}
</script>
