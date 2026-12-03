<template>
  <AppLayout>
    <div class="space-y-5 pb-12" data-test="iq-gallery-view">
      <section class="rounded-3xl bg-white px-5 py-4 shadow-sm ring-1 ring-gray-900/5 dark:bg-dark-800 dark:ring-dark-700 sm:px-6">
        <div v-if="groupsLoaded && groups.length === 0" class="py-6 text-center text-sm text-gray-500 dark:text-dark-400" data-test="iq-gallery-no-groups">
          {{ t('iqGallery.noGroups') }}
        </div>
        <template v-else>
          <div class="flex flex-wrap gap-2" role="tablist">
            <button
              type="button"
              :class="chipClass(selectedGroupId === 0)"
              data-test="iq-gallery-group-all"
              @click="selectGroup(0)"
            >
              {{ t('iqGallery.allGroups') }}
            </button>
            <button
              v-for="g in groups"
              :key="g.group_id"
              type="button"
              :class="chipClass(selectedGroupId === g.group_id)"
              :data-test="`iq-gallery-group-${g.group_id}`"
              @click="selectGroup(g.group_id)"
            >
              <span>{{ g.group_name }}</span>
              <IQQualityBadge :verdict="g.verdict || 'unknown'" />
              <span class="text-xs font-normal text-gray-400">{{ g.artwork_count }}</span>
            </button>
          </div>

          <div class="mt-4 flex flex-wrap items-center justify-between gap-3">
            <div v-if="selectedGroup" class="text-xs text-gray-500 dark:text-dark-400">
              {{ t('iqGallery.model') }} {{ selectedGroup.model }}
              ·
              {{ selectedGroup.last_tested_at ? t('iqGallery.lastTested', { time: formatRelativeTime(selectedGroup.last_tested_at) }) : t('iqGallery.neverTested') }}
              <span v-if="isReference(selectedGroup.model)" class="text-amber-600 dark:text-amber-400"> · {{ t('iqGallery.referenceNote') }}</span>
            </div>
            <div v-else />
            <div class="flex gap-1">
              <button
                v-for="b in benchmarkTabs"
                :key="b.value"
                type="button"
                :class="[
                  'rounded-lg px-3 py-1 text-xs font-medium',
                  benchmark === b.value ? 'bg-gray-900 text-white dark:bg-white dark:text-gray-900' : 'text-gray-500 hover:bg-gray-100 dark:text-dark-400 dark:hover:bg-dark-700'
                ]"
                @click="setBenchmark(b.value)"
              >
                {{ b.label }}
              </button>
            </div>
          </div>
        </template>
      </section>

      <IQGalleryGrid v-if="groups.length > 0" :items="items" :loading="loading" @open="openDetail" />

      <Pagination
        v-if="total > pageSize"
        :total="total"
        :page="page"
        :page-size="pageSize"
        :show-page-size-selector="false"
        @update:page="onPage"
      />

      <p class="text-center text-xs text-gray-400 dark:text-dark-400">{{ t('iqGallery.sandboxNote') }}</p>
    </div>

    <IQArtworkDetailDialog :show="!!detail || detailLoading" :item="detail" :loading="detailLoading" @close="closeDetail" />
  </AppLayout>
</template>

<script setup lang="ts">
// 测智画廊（fork，用户侧）：按分组浏览开启了公开测智的作品。
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import AppLayout from '@/components/layout/AppLayout.vue'
import Pagination from '@/components/common/Pagination.vue'
import IQArtworkDetailDialog from '@/components/iq/IQArtworkDetailDialog.vue'
import IQGalleryGrid from '@/components/iq/IQGalleryGrid.vue'
import IQQualityBadge from '@/components/iq/IQQualityBadge.vue'
import { isIQReferenceModel, type IQArtworkCard, type IQArtworkDetail } from '@/components/iq/types'
import { iqGalleryAPI, type IQGalleryGroup, type IQGalleryItem } from '@/api/iqGallery'
import { useAppStore } from '@/stores/app'
import { formatRelativeTime } from '@/utils/format'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const appStore = useAppStore()

const pageSize = 24
const groups = ref<IQGalleryGroup[]>([])
const groupsLoaded = ref(false)
const items = ref<IQGalleryItem[]>([])
const total = ref(0)
const page = ref(1)
const loading = ref(false)
const detail = ref<IQArtworkDetail | null>(null)
const detailLoading = ref(false)
let controller: AbortController | null = null

const isReference = isIQReferenceModel

const selectedGroupId = computed(() => {
  const id = Number(route.query.group)
  return Number.isInteger(id) && id > 0 ? id : 0
})
const benchmark = computed(() => {
  const b = String(route.query.benchmark ?? '')
  return b === 'pelican' || b === 'creative' ? b : ''
})
const selectedGroup = computed(() => groups.value.find((g) => g.group_id === selectedGroupId.value) ?? null)

const benchmarkTabs = computed(() => [
  { value: '', label: t('iqGallery.allBenchmarks') },
  { value: 'pelican', label: t('iqGallery.benchmark.pelican') },
  { value: 'creative', label: t('iqGallery.benchmark.creative') }
])

function chipClass(active: boolean) {
  return [
    'inline-flex items-center gap-2 rounded-xl border px-3 py-1.5 text-sm font-medium transition-colors',
    active
      ? 'border-primary-300 bg-primary-50 text-primary-700 dark:border-primary-500/50 dark:bg-primary-500/10 dark:text-primary-300'
      : 'border-gray-200 text-gray-700 hover:bg-gray-50 dark:border-dark-600 dark:text-gray-200 dark:hover:bg-dark-700'
  ]
}

function updateQuery(patch: Record<string, string | undefined>) {
  void router.replace({ query: { ...route.query, ...patch } })
}

function selectGroup(id: number) {
  updateQuery({ group: id > 0 ? String(id) : undefined })
}

function setBenchmark(b: string) {
  updateQuery({ benchmark: b || undefined })
}

async function loadGroups() {
  try {
    groups.value = await iqGalleryAPI.listGroups()
  } catch (e: any) {
    appStore.showError(e?.message || t('iqGallery.loadFailed'))
  } finally {
    groupsLoaded.value = true
  }
}

async function loadItems() {
  controller?.abort()
  controller = new AbortController()
  loading.value = true
  try {
    const res = await iqGalleryAPI.listItems(
      { group_id: selectedGroupId.value || undefined, benchmark: benchmark.value, page: page.value, page_size: pageSize },
      { signal: controller.signal }
    )
    items.value = res.items
    total.value = res.total
  } catch (e: any) {
    if (e?.code === 'ERR_CANCELED' || e?.name === 'CanceledError') return
    appStore.showError(e?.message || t('iqGallery.loadFailed'))
  } finally {
    loading.value = false
  }
}

function onPage(p: number) {
  page.value = p
  void loadItems()
}

watch([selectedGroupId, benchmark], () => {
  page.value = 1
  void loadItems()
})

async function openDetail(card: IQArtworkCard) {
  detailLoading.value = true
  detail.value = null
  try {
    detail.value = await iqGalleryAPI.getItem(card.id)
  } catch (e: any) {
    appStore.showError(e?.message || t('iqGallery.loadFailed'))
  } finally {
    detailLoading.value = false
  }
}

function closeDetail() {
  detail.value = null
  detailLoading.value = false
}

onMounted(async () => {
  await loadGroups()
  if (groups.value.length > 0) await loadItems()
})

onBeforeUnmount(() => controller?.abort())
</script>
