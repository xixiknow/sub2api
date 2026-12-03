<template>
  <div v-if="ctx?.hasAny.value" :class="inline ? 'inline-flex' : 'flex justify-end'" data-test="iq-gallery-entry">
    <a
      :href="href"
      class="inline-flex items-center gap-1.5 rounded-lg bg-violet-50 px-3 py-1.5 text-xs font-semibold text-violet-600 transition-colors hover:bg-violet-100 dark:bg-violet-500/15 dark:text-violet-300 dark:hover:bg-violet-500/25"
      @click.prevent="go"
    >
      <Icon name="sparkles" size="xs" />
      {{ t('iqGallery.entry') }}
    </a>
  </div>
</template>

<script setup lang="ts">
// 渠道状态页的「测智画廊」入口：只有存在公开测智的分组时才显示。
import { computed, inject } from 'vue'
import { useI18n } from 'vue-i18n'
import { routerKey } from 'vue-router'
import { Icon } from '@/components/icons'
import { useIQGroupStatus } from './useIQGroupStatus'

withDefaults(defineProps<{ inline?: boolean }>(), { inline: false })

const { t } = useI18n()
const ctx = useIQGroupStatus()
const router = inject(routerKey, null)
const href = computed(() => router?.resolve({ name: 'IQGallery' }).href ?? '/iq-gallery')

function go() {
  if (router) void router.push({ name: 'IQGallery' })
  else window.location.assign(href.value)
}
</script>
