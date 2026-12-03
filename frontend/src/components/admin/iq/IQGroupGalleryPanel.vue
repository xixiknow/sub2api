<template>
  <div class="space-y-4" data-test="iq-group-gallery-panel">
    <p class="text-sm text-gray-500 dark:text-gray-400">{{ t('admin.iqTest.galleryTab.description') }}</p>
    <div class="flex flex-wrap items-end gap-3">
      <div class="w-48">
        <Select v-model="filters.groupId" :options="groupOptions" />
      </div>
      <div class="w-36">
        <Select v-model="filters.benchmark" :options="benchmarkOptions" />
      </div>
      <div class="w-36">
        <Select v-model="filters.quality" :options="qualityOptions" />
      </div>
      <button type="button" class="btn btn-secondary btn-sm" :disabled="loading" @click="load">
        <Icon name="refresh" size="sm" />
        {{ t('admin.iqTest.group.refresh') }}
      </button>
    </div>

    <IQGalleryGrid :items="items" :loading="loading" @open="openDetail" />

    <Pagination
      v-if="total > pageSize"
      :total="total"
      :page="page"
      :page-size="pageSize"
      :show-page-size-selector="false"
      @update:page="onPage"
    />

    <IQArtworkDetailDialog :show="!!detail || detailLoading" :item="detail" :loading="detailLoading" @close="closeDetail" />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import Pagination from '@/components/common/Pagination.vue'
import Select, { type SelectOption } from '@/components/common/Select.vue'
import { Icon } from '@/components/icons'
import IQArtworkDetailDialog from '@/components/iq/IQArtworkDetailDialog.vue'
import IQGalleryGrid from '@/components/iq/IQGalleryGrid.vue'
import type { IQArtworkCard, IQArtworkDetail } from '@/components/iq/types'
import { adminAPI } from '@/api/admin'
import type { IQGroupPlan, IQGroupResult } from '@/api/admin/iq'
import { useAppStore } from '@/stores/app'

const { t } = useI18n()
const appStore = useAppStore()

const pageSize = 24
const items = ref<IQGroupResult[]>([])
const total = ref(0)
const page = ref(1)
const loading = ref(false)
const plans = ref<IQGroupPlan[]>([])
const filters = reactive({ groupId: 0 as number, benchmark: '' as string, quality: '' as string })
const detail = ref<IQArtworkDetail | null>(null)
const detailLoading = ref(false)

const groupOptions = computed<SelectOption[]>(() => [
  { value: 0, label: t('admin.iqTest.results.allGroups') },
  ...plans.value.map((p) => ({ value: p.group_id, label: p.group_name || `#${p.group_id}` }))
])
const benchmarkOptions = computed<SelectOption[]>(() => [
  { value: '', label: t('admin.iqTest.results.allBenchmarks') },
  { value: 'pelican', label: t('iqGallery.benchmark.pelican') },
  { value: 'creative', label: t('iqGallery.benchmark.creative') }
])
const qualityOptions = computed<SelectOption[]>(() => [
  { value: '', label: t('admin.iqTest.results.allQuality') },
  ...['normal', 'degraded', 'suspicious', 'unknown'].map((q) => ({ value: q, label: t(`iqGallery.quality.${q}`) }))
])

async function load() {
  loading.value = true
  try {
    const res = await adminAPI.iq.listGroupResults({
      page: page.value,
      page_size: pageSize,
      group_id: Number(filters.groupId) || undefined,
      benchmark: filters.benchmark,
      quality: filters.quality,
      has_html: true,
      with_preview: true
    })
    items.value = res.items
    total.value = res.total
  } catch (e: any) {
    appStore.showError(e?.message || 'Failed')
  } finally {
    loading.value = false
  }
}

function onPage(p: number) {
  page.value = p
  void load()
}

watch(
  () => ({ ...filters }),
  () => {
    page.value = 1
    void load()
  }
)

async function openDetail(card: IQArtworkCard) {
  detailLoading.value = true
  detail.value = null
  try {
    detail.value = await adminAPI.iq.getGroupResult(card.id)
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

onMounted(async () => {
  try {
    plans.value = await adminAPI.iq.listGroupPlans()
  } catch {
    plans.value = []
  }
  await load()
})
</script>
