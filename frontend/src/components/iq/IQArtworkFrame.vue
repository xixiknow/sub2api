<template>
  <div ref="root" class="iq-artwork-frame relative overflow-hidden bg-white dark:bg-dark-900" :style="{ height: heightStyle }">
    <iframe
      v-if="src && visible"
      :src="src"
      :title="title || t('iqGallery.previewTitle')"
      sandbox="allow-scripts"
      referrerpolicy="no-referrer"
      loading="lazy"
      class="h-full w-full border-0"
      data-test="iq-artwork-iframe"
    />
    <div
      v-else
      class="flex h-full w-full items-center justify-center text-xs text-gray-400 dark:text-dark-400"
      data-test="iq-artwork-placeholder"
    >
      {{ src ? t('iqGallery.loadingPreview') : t('iqGallery.previewUnavailable') }}
    </div>
  </div>
</template>

<script setup lang="ts">
// 作品预览：iframe 指向后端的短时能力 URL（独立 CSP 沙箱，可运行作品自带的动画脚本，
// 但处于不透明来源，读不到本站数据）。进入视口才挂载，避免画廊里同时跑太多动画。
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'

const props = withDefaults(
  defineProps<{
    src?: string
    title?: string
    height?: number | string
    eager?: boolean
  }>(),
  { src: '', title: '', height: 220, eager: false }
)

const { t } = useI18n()
const root = ref<HTMLElement | null>(null)
const visible = ref(props.eager)
let observer: IntersectionObserver | null = null

const heightStyle = computed(() => (typeof props.height === 'number' ? `${props.height}px` : props.height))

onMounted(() => {
  if (visible.value) return
  if (typeof window === 'undefined' || typeof window.IntersectionObserver !== 'function' || !root.value) {
    visible.value = true
    return
  }
  observer = new window.IntersectionObserver(
    (entries) => {
      if (entries.some((entry) => entry.isIntersecting)) {
        visible.value = true
        observer?.disconnect()
        observer = null
      }
    },
    { rootMargin: '200px' }
  )
  observer.observe(root.value)
})

onBeforeUnmount(() => {
  observer?.disconnect()
  observer = null
})
</script>
