<template>
  <span
    class="inline-flex flex-shrink-0 items-center gap-1 rounded-md px-1.5 py-0.5 text-xs font-semibold"
    :class="toneClass"
    :title="title || undefined"
    data-test="iq-quality-badge"
  >
    <span class="h-1.5 w-1.5 rounded-full" :class="dotClass"></span>
    {{ text }}
  </span>
</template>

<script setup lang="ts">
// 测智质量 / 判定徽章：normal、passed 为绿，degraded、suspicious、failed 为红，其余为灰。
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

const props = withDefaults(
  defineProps<{
    quality?: string
    verdict?: string
    title?: string
  }>(),
  { quality: '', verdict: '', title: '' }
)

const { t } = useI18n()

type Tone = 'good' | 'bad' | 'neutral'

const tone = computed<Tone>(() => {
  if (props.verdict) {
    if (props.verdict === 'passed') return 'good'
    if (props.verdict === 'failed') return 'bad'
    return 'neutral'
  }
  if (props.quality === 'normal') return 'good'
  if (props.quality === 'degraded' || props.quality === 'suspicious') return 'bad'
  return 'neutral'
})

const text = computed(() => {
  if (props.verdict) {
    const key = ['passed', 'failed'].includes(props.verdict) ? props.verdict : 'unknown'
    return t(`iqGallery.verdict.${key}`)
  }
  const key = ['normal', 'degraded', 'suspicious'].includes(props.quality) ? props.quality : 'unknown'
  return t(`iqGallery.quality.${key}`)
})

const toneClass = computed(() => {
  switch (tone.value) {
    case 'good':
      return 'bg-emerald-50 text-emerald-700 dark:bg-emerald-500/15 dark:text-emerald-300'
    case 'bad':
      return 'bg-red-50 text-red-700 dark:bg-red-500/15 dark:text-red-300'
    default:
      return 'bg-gray-100 text-gray-600 dark:bg-dark-700 dark:text-gray-300'
  }
})

const dotClass = computed(() => {
  switch (tone.value) {
    case 'good':
      return 'bg-emerald-500'
    case 'bad':
      return 'bg-red-500'
    default:
      return 'bg-gray-400'
  }
})
</script>
