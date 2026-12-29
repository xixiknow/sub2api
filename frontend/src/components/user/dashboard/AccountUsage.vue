<template>
  <details class="card group" @toggle="load">
    <summary class="flex cursor-pointer list-none flex-wrap items-center gap-2 px-4 py-3 text-sm font-medium">
      <Icon name="chart" size="sm" />
      {{ t('userConsole.accountStats') }}
      <span class="hidden text-xs font-normal text-terra-muted dark:text-dark-300 sm:inline">{{ t('userConsole.unfiltered') }}</span>
      <Icon name="chevronDown" size="sm" class="ml-auto group-open:rotate-180" />
    </summary>
    <div class="space-y-4 px-4 pb-4">
      <p class="text-xs text-terra-muted dark:text-dark-300 sm:hidden">{{ t('userConsole.unfiltered') }}</p>
      <UserDashboardStats v-if="stats" :stats="stats" :platform-quotas="quotas" />
      <p v-else role="status" class="text-sm">{{ t(loading ? 'common.loading' : 'usage.statsUnavailable') }}</p>
    </div>
  </details>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { usageAPI, type UserDashboardStats as Stats } from '@/api/usage'
import { getMyPlatformQuotas } from '@/api/user'
import type { PlatformQuotaItem } from '@/types'
import UserDashboardStats from './UserDashboardStats.vue'

const { t } = useI18n()
const stats = ref<Stats | null>(null)
const quotas = ref<PlatformQuotaItem[] | null>(null)
const loading = ref(false)

// Account totals are not scoped to the date or API key selected for the logs.
async function load(event: Event) {
  if (!(event.target as HTMLDetailsElement).open || loading.value) return
  loading.value = true
  const [summary, limits] = await Promise.allSettled([usageAPI.getDashboardStats(), getMyPlatformQuotas()])
  stats.value = summary.status === 'fulfilled' ? summary.value : null
  quotas.value = limits.status === 'fulfilled' ? limits.value.platform_quotas ?? [] : null
  loading.value = false
}
</script>
