<template>
  <AppLayout>
    <div class="grid grid-cols-1 gap-4">
      <UserDashboardStats
        v-if="stats"
        overview
        :stats="stats"
        :balance="authStore.user?.balance"
        :gift-balance="authStore.user?.gift_balance"
        :gift-wallet-enabled="giftWalletEnabled"
        :is-simple="authStore.isSimpleMode"
      />
      <div v-else-if="!statsFailed" class="metric-grid" :class="{ 'metric-grid-compact': authStore.isSimpleMode }" role="status" :aria-label="t('common.loading')">
        <div v-for="n in (authStore.isSimpleMode ? 3 : 4)" :key="n" class="metric h-28 motion-safe:animate-pulse" />
      </div>
      <div v-if="statsFailed" role="alert" class="card flex items-center justify-between gap-3 p-4 text-sm">
        {{ t('userConsole.loadError') }}
        <button type="button" class="btn btn-secondary" :disabled="loading" @click="loadStats">{{ t('common.refresh') }}</button>
      </div>

      <GiftActivationCard v-if="giftWalletEnabled" />

      <UserDashboardCharts
        v-model:startDate="startDate"
        v-model:endDate="endDate"
        v-model:granularity="granularity"
        :class="{ 'order-last': gettingStarted }"
        :getting-started="gettingStarted"
        :loading="loadingCharts"
        :trend="trendData"
        :models="modelStats"
        :trend-failed="trendFailed"
        :models-failed="modelsFailed"
        @dateRangeChange="loadRange"
        @granularityChange="loadCharts"
        @refresh="refreshAll"
      />

      <div class="grid grid-cols-1 gap-4 lg:grid-cols-[minmax(0,1.8fr)_minmax(300px,1fr)]">
        <section v-if="gettingStarted" class="card p-5 sm:p-6">
          <h2 class="font-semibold">{{ t('userConsole.firstCall') }}</h2>
          <ol class="my-5 space-y-5">
            <li v-for="(step, index) in ['firstKey', 'firstConfig', 'firstRequest']" :key="step" class="flex items-center gap-3 text-sm">
              <span
                class="flex h-7 w-7 shrink-0 items-center justify-center rounded-full text-xs font-semibold"
                :class="index === 0 && stats?.active_api_keys
                  ? 'bg-primary-100 text-primary-700 dark:bg-primary-900/40 dark:text-primary-300'
                  : 'bg-terra-surface dark:bg-dark-700'"
              >
                <Icon v-if="index === 0 && stats?.active_api_keys" name="check" size="sm" />
                <template v-else>{{ index + 1 }}</template>
              </span>
              {{ t('userConsole.' + step) }}
            </li>
          </ol>
          <router-link to="/keys" class="inline-flex items-center gap-2 text-sm font-medium hover:underline">
            {{ t('dashboard.manageKeys') }} <Icon name="arrowRight" size="sm" />
          </router-link>
        </section>
        <UserDashboardRecentUsage
          v-else
          :data="recentUsage"
          :loading="loadingUsage"
          :failed="recentFailed"
          :start-date="startDate"
          :end-date="endDate"
          :is-simple="authStore.isSimpleMode"
        />
        <UserDashboardQuickActions />
      </div>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import { usageAPI, type UserDashboardStats as UserStatsType } from '@/api/usage'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import UserDashboardQuickActions from '@/components/user/dashboard/UserDashboardQuickActions.vue'
import UserDashboardStats from '@/components/user/dashboard/UserDashboardStats.vue'
import UserDashboardCharts from '@/components/user/dashboard/UserDashboardCharts.vue'
import UserDashboardRecentUsage from '@/components/user/dashboard/UserDashboardRecentUsage.vue'
import GiftActivationCard from '@/components/user/gift/GiftActivationCard.vue'
import type { UsageLog, TrendDataPoint, ModelStat } from '@/types'
import { formatDateLocalInput } from '@/utils/format'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'

const { t } = useI18n()
const authStore = useAuthStore()
const giftWalletEnabled = computed(() => !authStore.isSimpleMode && isFeatureFlagEnabled(FeatureFlags.giftWallet))
const stats = ref<UserStatsType | null>(null)
const loading = ref(false)
const loadingUsage = ref(false)
const loadingCharts = ref(false)
const statsFailed = ref(false)
const trendFailed = ref(false)
const modelsFailed = ref(false)
const recentFailed = ref(false)
const trendData = ref<TrendDataPoint[]>([])
const modelStats = ref<ModelStat[]>([])
const recentUsage = ref<UsageLog[]>([])
const gettingStarted = computed(() => stats.value?.total_requests === 0 &&
  !recentFailed.value && !recentUsage.value.length && !modelStats.value.length &&
  !trendData.value.some(point => point.requests > 0 || point.total_tokens > 0))
const startDate = ref(formatDateLocalInput(new Date(Date.now() - 6 * 86400000)))
const endDate = ref(formatDateLocalInput(new Date()))
const granularity = ref('day')
const range = () => ({ start_date: startDate.value, end_date: endDate.value })
let chartRequest = 0
let recentRequest = 0

async function loadCharts() {
  const request = ++chartRequest
  loadingCharts.value = true
  const [trend, models] = await Promise.allSettled([
    usageAPI.getDashboardTrend({ ...range(), granularity: granularity.value === 'hour' ? 'hour' : 'day' }),
    usageAPI.getDashboardModels(range()),
  ])
  if (request !== chartRequest) return
  trendFailed.value = trend.status === 'rejected'
  modelsFailed.value = models.status === 'rejected'
  trendData.value = trend.status === 'fulfilled' ? trend.value.trend ?? [] : []
  modelStats.value = models.status === 'fulfilled' ? models.value.models ?? [] : []
  loadingCharts.value = false
}

async function loadRecent() {
  const request = ++recentRequest
  loadingUsage.value = true
  recentFailed.value = false
  try {
    const res = await usageAPI.query({ ...range(), page: 1, page_size: 5, sort_by: 'created_at', sort_order: 'desc' })
    if (request === recentRequest) recentUsage.value = res.items.slice(0, 5)
  } catch (error) {
    if (request !== recentRequest) return
    recentFailed.value = true
    recentUsage.value = []
    console.error('Failed to load recent usage:', error)
  } finally {
    if (request === recentRequest) loadingUsage.value = false
  }
}

function loadRange() {
  void loadCharts()
  void loadRecent()
}

function refreshAll() {
  void authStore.refreshUser().catch(error => console.warn('Failed to refresh user:', error))
  void loadStats()
  loadRange()
}

async function loadStats() {
  if (loading.value) return
  loading.value = true
  statsFailed.value = false
  try {
    stats.value = await usageAPI.getDashboardStats()
  } catch (error) {
    statsFailed.value = true
    console.error('Failed to load dashboard stats:', error)
  } finally {
    loading.value = false
  }
}

onMounted(refreshAll)
</script>
