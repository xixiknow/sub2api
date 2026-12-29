<template>
  <div class="card">
    <div class="flex flex-wrap items-center justify-between gap-2 border-b border-gray-100 px-5 py-4 dark:border-dark-700">
      <h2 class="font-semibold text-gray-900 dark:text-white">{{ t('dashboard.recentUsage') }}</h2>
      <router-link v-if="!isSimple" :to="{ path: '/usage', query: { start: startDate, end: endDate, metric: 'requests' } }" class="flex items-center gap-1 text-xs font-medium text-terra-muted hover:underline dark:text-dark-300">
        {{ t('dashboard.viewAllUsage') }} <Icon name="arrowRight" size="sm" />
      </router-link>
    </div>
    <div class="px-5">
      <div v-if="loading" class="flex items-center justify-center py-12">
        <LoadingSpinner size="lg" />
      </div>
      <div v-else-if="failed || data.length === 0" class="py-8">
        <EmptyState :title="t(failed ? 'userConsole.loadError' : 'userConsole.recentHint')" />
      </div>
      <div v-else class="divide-y divide-terra-line dark:divide-dark-700">
        <div v-for="log in data" :key="log.id" class="flex items-center justify-between gap-2 py-2.5">
          <div class="flex min-w-0 items-center gap-3">
            <Icon name="terminal" size="sm" class="hidden shrink-0 text-terra-muted dark:text-dark-300 sm:block" />
            <div class="min-w-0">
              <p class="truncate text-sm font-medium text-gray-900 dark:text-white">{{ log.model }}</p>
              <p class="text-xs text-gray-500 dark:text-dark-400">{{ formatDateTime(log.created_at) }}</p>
            </div>
          </div>
          <div class="shrink-0 text-right tabular-nums">
            <p class="text-sm font-semibold">
              <span class="text-green-600 dark:text-green-400" :title="t('dashboard.actual')">${{ formatCost(log.actual_cost) }}</span>
              <span class="font-normal text-gray-400 dark:text-gray-500" :title="t('dashboard.standard')"> / ${{ formatCost(log.total_cost) }}</span>
            </p>
            <p class="text-xs text-gray-500 dark:text-dark-400">{{ (log.input_tokens + log.output_tokens).toLocaleString() }} tokens</p>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import Icon from '@/components/icons/Icon.vue'
import { formatDateTime } from '@/utils/format'
import type { UsageLog } from '@/types'

defineProps<{
  data: UsageLog[]
  loading: boolean
  failed: boolean
  startDate: string
  endDate: string
  isSimple: boolean
}>()
const { t } = useI18n()
const formatCost = (c: number) => c.toFixed(4)
</script>
