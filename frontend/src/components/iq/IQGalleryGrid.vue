<template>
  <div>
    <div v-if="loading && items.length === 0" class="flex justify-center py-12" data-test="iq-gallery-loading">
      <LoadingSpinner />
    </div>
    <div
      v-else-if="items.length === 0"
      class="rounded-2xl border border-dashed border-gray-200 py-12 text-center text-sm text-gray-500 dark:border-dark-600 dark:text-dark-400"
      data-test="iq-gallery-empty"
    >
      {{ emptyText || t('iqGallery.empty') }}
    </div>
    <div v-else class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3 2xl:grid-cols-4" data-test="iq-gallery-grid">
      <div
        v-for="item in items"
        :key="item.id"
        class="group overflow-hidden rounded-2xl border border-gray-200/70 bg-white shadow-sm transition-shadow hover:shadow-md dark:border-dark-700/70 dark:bg-dark-800"
        data-test="iq-gallery-card"
      >
        <div class="relative">
          <IQArtworkFrame :src="item.preview_url" :title="`${item.group_name} · ${benchmarkLabel(item.benchmark)}`" :height="frameHeight" />
          <button
            type="button"
            class="absolute inset-0 flex items-end justify-end bg-transparent p-2 opacity-0 transition-opacity group-hover:opacity-100 focus:opacity-100"
            :aria-label="t('iqGallery.openDetail')"
            @click="emit('open', item)"
          >
            <span class="rounded-lg bg-gray-900/70 px-2 py-1 text-xs font-medium text-white">{{ t('iqGallery.openDetail') }}</span>
          </button>
        </div>
        <button type="button" class="block w-full border-t border-gray-100 p-3 text-left dark:border-dark-700/70" @click="emit('open', item)">
          <div class="flex items-center gap-2">
            <span class="rounded-md bg-violet-50 px-1.5 py-0.5 text-xs font-semibold text-violet-600 dark:bg-violet-500/15 dark:text-violet-300">
              {{ benchmarkLabel(item.benchmark) }}
            </span>
            <IQQualityBadge v-if="item.status === undefined || item.status === 'succeeded'" :quality="item.quality" :title="item.label" />
            <span v-else class="text-xs text-gray-500">{{ item.status }}</span>
            <span
              v-if="isReference(item.model)"
              class="text-[11px] text-gray-400 dark:text-dark-400"
              :title="t('iqGallery.referenceNote')"
            >{{ t('iqGallery.reference') }}</span>
          </div>
          <div class="mt-2 truncate text-sm font-semibold text-gray-900 dark:text-white" :title="item.group_name">{{ item.group_name }}</div>
          <div class="mt-0.5 flex items-center justify-between gap-2 text-xs text-gray-500 dark:text-dark-400">
            <span class="truncate" :title="item.model">{{ item.model }}</span>
            <span class="flex-shrink-0">{{ formatRelativeTime(item.created_at) }}</span>
          </div>
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import { formatRelativeTime } from '@/utils/format'
import IQArtworkFrame from './IQArtworkFrame.vue'
import IQQualityBadge from './IQQualityBadge.vue'
import { isIQReferenceModel, type IQArtworkCard } from './types'

withDefaults(
  defineProps<{
    items: IQArtworkCard[]
    loading?: boolean
    emptyText?: string
    frameHeight?: number
  }>(),
  { loading: false, emptyText: '', frameHeight: 200 }
)

const emit = defineEmits<{ open: [item: IQArtworkCard] }>()
const { t } = useI18n()

function benchmarkLabel(b: string) {
  return b === 'pelican' || b === 'creative' ? t(`iqGallery.benchmark.${b}`) : b
}

const isReference = isIQReferenceModel
</script>
