<template>
  <div class="space-y-5">
    <!-- Filter & CSV Export Bar -->
    <div class="card flex flex-wrap items-end gap-3 p-4">
      <div>
        <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">{{ t('giftWallet.campaigns.analytics.startDate') }}</label>
        <input v-model="startDate" type="date" class="input text-sm" />
      </div>
      <div>
        <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">{{ t('giftWallet.campaigns.analytics.endDate') }}</label>
        <input v-model="endDate" type="date" class="input text-sm" />
      </div>
      <button type="button" class="btn btn-primary btn-sm" :disabled="loading" @click="load">
        {{ t('common.refresh') }}
      </button>
      <button type="button" class="btn btn-secondary btn-sm ml-auto" :disabled="!report" @click="exportCsv">
        {{ t('giftWallet.reviewReport.exportCsv') }}
      </button>
    </div>

    <div v-if="loading" class="flex justify-center py-12"><LoadingSpinner /></div>
    <template v-else-if="report">
      <!-- Global Gift Wallet Lifecycle Identity -->
      <div class="card space-y-4 p-5">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <h3 class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('giftWallet.reviewReport.globalIdentity') }}</h3>
          <span
            class="rounded-full px-2.5 py-0.5 text-xs font-semibold"
            :class="
              report.global_identity_balanced
                ? 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/40 dark:text-emerald-300'
                : 'bg-red-100 text-red-700 dark:bg-red-900/40 dark:text-red-300'
            "
          >
            {{
              report.global_identity_balanced
                ? t('giftWallet.campaigns.analytics.balanced')
                : t('giftWallet.campaigns.analytics.unbalanced', { diff: fmt(report.global_identity_diff_usd) })
            }}
          </span>
        </div>
        <div class="grid gap-3 sm:grid-cols-3 lg:grid-cols-6">
          <div class="rounded-xl bg-gray-50 p-3 dark:bg-dark-900">
            <div class="text-xs text-gray-500">{{ t('giftWallet.campaigns.analytics.granted') }}</div>
            <div class="mt-1 font-mono text-lg font-bold">${{ fmt(report.global_granted_usd) }}</div>
          </div>
          <div class="rounded-xl bg-gray-50 p-3 dark:bg-dark-900">
            <div class="text-xs text-gray-500">{{ t('giftWallet.campaigns.analytics.consumed') }}</div>
            <div class="mt-1 font-mono text-lg font-bold text-primary-600 dark:text-primary-400">${{ fmt(report.global_consumed_usd) }}</div>
          </div>
          <div class="rounded-xl bg-gray-50 p-3 dark:bg-dark-900">
            <div class="text-xs text-gray-500">{{ t('giftWallet.campaigns.analytics.expired') }}</div>
            <div class="mt-1 font-mono text-lg font-bold">${{ fmt(report.global_expired_usd) }}</div>
          </div>
          <div class="rounded-xl bg-gray-50 p-3 dark:bg-dark-900">
            <div class="text-xs text-gray-500">{{ t('giftWallet.campaigns.analytics.reversed') }}</div>
            <div class="mt-1 font-mono text-lg font-bold text-red-600 dark:text-red-400">${{ fmt(report.global_reversed_usd) }}</div>
          </div>
          <div class="rounded-xl bg-gray-50 p-3 dark:bg-dark-900">
            <div class="text-xs text-gray-500">{{ t('giftWallet.campaigns.analytics.activeRemaining') }}</div>
            <div class="mt-1 font-mono text-lg font-bold text-emerald-600 dark:text-emerald-400">${{ fmt(report.global_active_remaining_usd) }}</div>
          </div>
          <div class="rounded-xl border border-amber-200 bg-amber-50/50 p-3 dark:border-amber-800/50 dark:bg-amber-950/20">
            <div class="text-xs text-amber-800 dark:text-amber-300">{{ t('giftWallet.campaigns.analytics.reserved') }}</div>
            <div class="mt-1 font-mono text-lg font-bold text-amber-700 dark:text-amber-300">${{ fmt(report.global_reserved_usd) }}</div>
          </div>
        </div>
      </div>

      <!-- Multi-Lot Cost Reconciliation & Marketing vs Manual Isolation -->
      <div class="grid gap-4 lg:grid-cols-2">
        <div class="card space-y-3 p-5">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <h4 class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('giftWallet.reviewReport.costReconciliation') }}</h4>
            <span
              class="rounded-full px-2.5 py-0.5 text-xs font-semibold"
              :class="
                report.cost_reconciled
                  ? 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/40 dark:text-emerald-300'
                  : 'bg-red-100 text-red-700 dark:bg-red-900/40 dark:text-red-300'
              "
            >
              {{
                report.cost_reconciled
                  ? t('giftWallet.reviewReport.costBalanced')
                  : t('giftWallet.reviewReport.costUnbalanced', { diff: fmt4(report.cost_reconciliation_diff_usd) })
              }}
            </span>
          </div>
          <div class="grid grid-cols-2 gap-3 text-sm">
            <div class="rounded-lg bg-gray-50 p-3 dark:bg-dark-900">
              <div class="text-xs text-gray-500">{{ t('giftWallet.reviewReport.usageLogTotalCost') }}</div>
              <div class="mt-1 font-mono text-base font-semibold text-red-600 dark:text-red-400">
                ${{ fmt4(report.total_usage_log_gift_subsidy_cost_usd) }}
              </div>
            </div>
            <div class="rounded-lg bg-gray-50 p-3 dark:bg-dark-900">
              <div class="text-xs text-gray-500">{{ t('giftWallet.reviewReport.sumSourceCost') }}</div>
              <div class="mt-1 font-mono text-base font-semibold text-red-600 dark:text-red-400">
                ${{ fmt4(report.sum_source_upstream_cost_usd) }}
              </div>
            </div>
          </div>
        </div>

        <div class="card space-y-3 p-5">
          <h4 class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('giftWallet.reviewReport.marketingVsManual') }}</h4>
          <div class="grid grid-cols-2 gap-3 text-xs">
            <div class="rounded-lg bg-primary-50/60 p-3 dark:bg-primary-950/20">
              <div class="font-semibold text-primary-900 dark:text-primary-200">{{ t('giftWallet.reviewReport.marketingTotal') }}</div>
              <div class="mt-1 font-mono">Grant: ${{ fmt(report.marketing_granted_window_usd) }}</div>
              <div class="font-mono">Consume: ${{ fmt(report.marketing_consumed_gift_window_usd) }}</div>
              <div class="font-mono text-red-600 dark:text-red-400">Cost: ${{ fmt4(report.marketing_upstream_cost_window_usd) }}</div>
            </div>
            <div class="rounded-lg border border-dashed border-gray-300 bg-gray-50 p-3 dark:border-dark-600 dark:bg-dark-900">
              <div class="font-semibold text-gray-700 dark:text-gray-300">{{ t('giftWallet.reviewReport.manualTotal') }}</div>
              <div class="mt-1 font-mono">Grant: ${{ fmt(report.manual_granted_window_usd) }}</div>
              <div class="font-mono">Consume: ${{ fmt(report.manual_consumed_gift_window_usd) }}</div>
              <div class="font-mono">Cost: ${{ fmt4(report.manual_upstream_cost_window_usd) }}</div>
            </div>
          </div>
        </div>
      </div>

      <!-- Source Reconciliation Table -->
      <div class="card space-y-3 p-5">
        <h4 class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('giftWallet.reviewReport.sourceTableTitle') }}</h4>
        <div class="overflow-x-auto">
          <table class="min-w-full text-xs">
            <thead>
              <tr class="border-b border-gray-200 text-left text-gray-500 dark:border-dark-700 dark:text-dark-400">
                <th class="px-2 py-2">{{ t('giftWallet.admin.columns.source') }}</th>
                <th class="px-2 py-2 text-right">{{ t('giftWallet.campaigns.analytics.granted') }}</th>
                <th class="px-2 py-2 text-right">{{ t('giftWallet.campaigns.analytics.consumed') }}</th>
                <th class="px-2 py-2 text-right">{{ t('giftWallet.campaigns.analytics.expired') }}</th>
                <th class="px-2 py-2 text-right">{{ t('giftWallet.campaigns.analytics.reversed') }}</th>
                <th class="px-2 py-2 text-right">{{ t('giftWallet.campaigns.analytics.activeRemaining') }}</th>
                <th class="px-2 py-2 text-right">{{ t('giftWallet.campaigns.analytics.grantWindowFace') }}</th>
                <th class="px-2 py-2 text-right">{{ t('giftWallet.campaigns.analytics.consumeGiftDeducted') }}</th>
                <th class="px-2 py-2 text-right">{{ t('giftWallet.campaigns.analytics.consumeUpstreamCost') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="s in report.sources" :key="s.source_type" class="border-b border-gray-100 dark:border-dark-700">
                <td class="px-2 py-2 font-medium">
                  {{ formatSource(s.source_type) }}
                  <span v-if="!s.is_marketing" class="ml-1 rounded bg-gray-100 px-1 text-[10px] text-gray-500 dark:bg-dark-700">non-CAC</span>
                </td>
                <td class="px-2 py-2 text-right font-mono">${{ fmt(s.granted_usd) }}</td>
                <td class="px-2 py-2 text-right font-mono">${{ fmt(s.consumed_usd) }}</td>
                <td class="px-2 py-2 text-right font-mono">${{ fmt(s.expired_usd) }}</td>
                <td class="px-2 py-2 text-right font-mono">${{ fmt(s.reversed_usd) }}</td>
                <td class="px-2 py-2 text-right font-mono text-emerald-600 dark:text-emerald-400">${{ fmt(s.active_remaining_usd) }}</td>
                <td class="px-2 py-2 text-right font-mono">${{ fmt(s.grant_window_face_usd) }}</td>
                <td class="px-2 py-2 text-right font-mono">${{ fmt(s.consume_window_gift_deducted_usd) }}</td>
                <td class="px-2 py-2 text-right font-mono text-red-600 dark:text-red-400">${{ fmt4(s.consume_window_upstream_cost_usd) }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <!-- Register/Invite Campaigns Breakdown -->
      <div class="card space-y-3 p-5">
        <h4 class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('giftWallet.reviewReport.campaignBreakdownTitle') }}</h4>
        <div class="overflow-x-auto">
          <table class="min-w-full text-xs">
            <thead>
              <tr class="border-b border-gray-200 text-left text-gray-500 dark:border-dark-700 dark:text-dark-400">
                <th class="px-2 py-2">Campaign</th>
                <th class="px-2 py-2">{{ t('giftWallet.admin.columns.status') }}</th>
                <th class="px-2 py-2 text-right">Qual / Appr / 1stCall / Paid</th>
                <th class="px-2 py-2 text-right">All-Time Granted / Rem</th>
                <th class="px-2 py-2 text-right">Window Grant</th>
                <th class="px-2 py-2 text-right">Window Consume</th>
                <th class="px-2 py-2 text-right">Window Cost</th>
              </tr>
            </thead>
            <tbody>
              <tr v-if="!report.register_invite_campaigns.length">
                <td colspan="7" class="py-5 text-center text-gray-500">{{ t('common.noData') }}</td>
              </tr>
              <tr v-for="c in report.register_invite_campaigns" v-else :key="c.campaign_id" class="border-b border-gray-100 dark:border-dark-700">
                <td class="px-2 py-2 font-medium">#{{ c.campaign_id }} {{ c.name }}</td>
                <td class="px-2 py-2">{{ c.status }}</td>
                <td class="px-2 py-2 text-right font-mono">
                  {{ c.qualified_newcomers }} / {{ c.approved_count }} / {{ c.first_call_users }} / {{ c.paid_converted_users }}
                </td>
                <td class="px-2 py-2 text-right font-mono">${{ fmt(c.granted_usd) }} / ${{ fmt(c.active_remaining_usd) }}</td>
                <td class="px-2 py-2 text-right font-mono">${{ fmt(c.window_granted_usd) }}</td>
                <td class="px-2 py-2 text-right font-mono">${{ fmt(c.window_consumed_gift_usd) }}</td>
                <td class="px-2 py-2 text-right font-mono text-red-600 dark:text-red-400">${{ fmt4(c.window_upstream_cost_usd) }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <!-- Lottery Campaigns Breakdown -->
      <div class="card space-y-3 p-5">
        <h4 class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('giftWallet.reviewReport.lotteryBreakdownTitle') }}</h4>
        <div class="overflow-x-auto">
          <table class="min-w-full text-xs">
            <thead>
              <tr class="border-b border-gray-200 text-left text-gray-500 dark:border-dark-700 dark:text-dark-400">
                <th class="px-2 py-2">Lottery</th>
                <th class="px-2 py-2">{{ t('giftWallet.lottery.fields.lotteryMode') }}</th>
                <th class="px-2 py-2 text-right">{{ t('giftWallet.reviewReport.drawsWinsUsers') }}</th>
                <th class="px-2 py-2 text-right">{{ t('giftWallet.reviewReport.stockRemInit') }}</th>
                <th class="px-2 py-2 text-right">Window Grant</th>
                <th class="px-2 py-2 text-right">Window Consume</th>
                <th class="px-2 py-2 text-right">Window Cost</th>
              </tr>
            </thead>
            <tbody>
              <tr v-if="!report.lottery_campaigns.length">
                <td colspan="7" class="py-5 text-center text-gray-500">{{ t('common.noData') }}</td>
              </tr>
              <tr v-for="l in report.lottery_campaigns" v-else :key="l.lottery_id" class="border-b border-gray-100 dark:border-dark-700">
                <td class="px-2 py-2 font-medium">#{{ l.lottery_id }} {{ l.name }}</td>
                <td class="px-2 py-2">{{ l.lottery_mode }} ({{ l.status }})</td>
                <td class="px-2 py-2 text-right font-mono">{{ l.total_draws }} / {{ l.winning_draws }} / {{ l.unique_users }}</td>
                <td class="px-2 py-2 text-right font-mono">{{ l.total_remaining_stock }} / {{ l.total_initial_stock }}</td>
                <td class="px-2 py-2 text-right font-mono">${{ fmt(l.window_granted_usd) }}</td>
                <td class="px-2 py-2 text-right font-mono">${{ fmt(l.window_consumed_gift_usd) }}</td>
                <td class="px-2 py-2 text-right font-mono text-red-600 dark:text-red-400">${{ fmt4(l.window_upstream_cost_usd) }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import type { GiftOperationsReviewReport } from '@/api/admin/giftWallet'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'

const { t } = useI18n()
const appStore = useAppStore()

const startDate = ref('')
const endDate = ref('')
const loading = ref(false)
const report = ref<GiftOperationsReviewReport | null>(null)

async function load() {
  loading.value = true
  try {
    report.value = await adminAPI.giftWallet.getOperationsReviewReport({
      start_date: startDate.value || undefined,
      end_date: endDate.value || undefined
    })
    if (!startDate.value) startDate.value = report.value.start_date
    if (!endDate.value) endDate.value = report.value.end_date
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    loading.value = false
  }
}

function exportCsv() {
  if (!report.value) return
  const r = report.value
  const lines = [
    ['Section', 'Key', 'Granted', 'Consumed', 'Expired', 'Reversed', 'ActiveRemaining', 'WindowGranted', 'WindowConsumedGift', 'WindowUpstreamCost'].join(',')
  ]
  for (const s of r.sources) {
    lines.push([
      'source',
      s.source_type,
      s.granted_usd.toFixed(4),
      s.consumed_usd.toFixed(4),
      s.expired_usd.toFixed(4),
      s.reversed_usd.toFixed(4),
      s.active_remaining_usd.toFixed(4),
      s.grant_window_face_usd.toFixed(4),
      s.consume_window_gift_deducted_usd.toFixed(4),
      s.consume_window_upstream_cost_usd.toFixed(6)
    ].join(','))
  }
  lines.push([
    'reconciliation',
    'usage_logs_vs_sources',
    r.global_granted_usd.toFixed(4),
    r.global_consumed_usd.toFixed(4),
    r.global_expired_usd.toFixed(4),
    r.global_reversed_usd.toFixed(4),
    r.global_active_remaining_usd.toFixed(4),
    r.total_grant_window_face_usd.toFixed(4),
    r.total_consume_window_gift_deducted_usd.toFixed(4),
    r.total_usage_log_gift_subsidy_cost_usd.toFixed(6)
  ].join(','))

  const blob = new Blob(['\uFEFF' + lines.join('\n')], { type: 'text/csv;charset=utf-8;' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `gift-operations-review-${r.start_date}-to-${r.end_date}.csv`
  a.click()
  URL.revokeObjectURL(url)
}

function fmt(v: number): string {
  return Number.isFinite(v) ? v.toFixed(2) : '0.00'
}
function fmt4(v: number): string {
  return Number.isFinite(v) ? v.toFixed(4) : '0.0000'
}
function formatSource(st: string): string {
  return ['register', 'invite', 'lottery', 'admin_manual'].includes(st) ? t(`giftWallet.sourceType.${st}`) : st
}

onMounted(() => {
  void load()
})
</script>
