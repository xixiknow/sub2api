<template>
  <AppLayout>
    <div class="space-y-4 p-4 sm:p-6">
      <nav class="flex flex-wrap gap-1 border-b border-gray-200 dark:border-dark-700" role="tablist" data-test="iq-center-tabs">
        <button
          v-for="tab in tabs"
          :key="tab"
          type="button"
          role="tab"
          :aria-selected="activeTab === tab"
          :class="[
            '-mb-px border-b-2 px-3 py-2 text-sm font-medium transition-colors',
            activeTab === tab
              ? 'border-primary-500 text-primary-600 dark:text-primary-400'
              : 'border-transparent text-gray-500 hover:text-gray-700 dark:text-dark-400 dark:hover:text-gray-200'
          ]"
          :data-test="`iq-tab-${tab}`"
          @click="selectTab(tab)"
        >
          {{ t(`admin.iqTest.center.tabs.${tab}`) }}
        </button>
      </nav>

      <IQQuestionBankPanel v-if="activeTab === 'bank'" />
      <IQGroupPlansPanel v-else-if="activeTab === 'group'" @show-results="showResults" />
      <IQGroupResultsPanel v-else-if="activeTab === 'results'" :initial-group-id="resultsGroupId" />
      <IQGroupGalleryPanel v-else-if="activeTab === 'gallery'" />
      <IQManxueConfigPanel v-else-if="activeTab === 'settings'" />
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
// 智力测试（fork）：账号测智题库 + 分组测智（经由 manxue.ai）的计划、记录、画廊与设置。
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import AppLayout from '@/components/layout/AppLayout.vue'
import IQQuestionBankPanel from '@/components/admin/iq/IQQuestionBankPanel.vue'
import IQGroupPlansPanel from '@/components/admin/iq/IQGroupPlansPanel.vue'
import IQGroupResultsPanel from '@/components/admin/iq/IQGroupResultsPanel.vue'
import IQGroupGalleryPanel from '@/components/admin/iq/IQGroupGalleryPanel.vue'
import IQManxueConfigPanel from '@/components/admin/iq/IQManxueConfigPanel.vue'

const tabs = ['bank', 'group', 'results', 'gallery', 'settings'] as const
type TabKey = (typeof tabs)[number]

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const resultsGroupId = ref(0)

const activeTab = computed<TabKey>(() => {
  const q = String(route.query.tab ?? '')
  return (tabs as readonly string[]).includes(q) ? (q as TabKey) : 'bank'
})

function selectTab(tab: TabKey) {
  if (tab === activeTab.value) return
  if (tab !== 'results') resultsGroupId.value = 0
  void router.replace({ query: { ...route.query, tab } })
}

function showResults(groupId: number) {
  resultsGroupId.value = groupId
  void router.replace({ query: { ...route.query, tab: 'results' } })
}
</script>
