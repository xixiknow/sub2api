<template>
  <AppLayout>
    <div class="space-y-6">
      <!-- Tabs -->
      <div class="flex flex-wrap items-center gap-2 border-b border-gray-200 pb-3 dark:border-dark-700">
        <button
          v-for="tab in tabs"
          :key="tab.key"
          type="button"
          class="rounded-lg px-4 py-2 text-sm font-medium transition-colors"
          :class="
            activeTab === tab.key
              ? 'bg-primary-600 text-white'
              : 'bg-white text-gray-600 hover:bg-gray-100 dark:bg-dark-800 dark:text-gray-300 dark:hover:bg-dark-700'
          "
          @click="switchTab(tab.key)"
        >
          {{ tab.label }}
        </button>
      </div>

      <!-- Tab 1: Campaign Management -->
      <div v-if="activeTab === 'manage'" class="space-y-4">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <p class="text-xs text-gray-500 dark:text-dark-400">
            {{ t('giftWallet.campaigns.messages.singleActiveHint') }}
          </p>
          <div class="flex items-center gap-2">
            <select v-model="statusFilter" class="input w-36 text-sm" @change="loadCampaigns(1)">
              <option value="">{{ t('common.all') }}</option>
              <option value="active">{{ t('giftWallet.campaigns.status.active') }}</option>
              <option value="paused">{{ t('giftWallet.campaigns.status.paused') }}</option>
              <option value="draft">{{ t('giftWallet.campaigns.status.draft') }}</option>
              <option value="ended">{{ t('giftWallet.campaigns.status.ended') }}</option>
            </select>
            <button type="button" class="btn btn-primary btn-sm" @click="openCreateModal">
              {{ t('giftWallet.campaigns.createBtn') }}
            </button>
          </div>
        </div>

        <div class="card p-5">
          <div class="overflow-x-auto">
            <table class="min-w-full text-sm">
              <thead>
                <tr class="border-b border-gray-200 text-left text-xs text-gray-500 dark:border-dark-700 dark:text-dark-400">
                  <th class="px-3 py-2">ID / Key</th>
                  <th class="px-3 py-2">{{ t('giftWallet.campaigns.fields.name') }}</th>
                  <th class="px-3 py-2">{{ t('giftWallet.admin.columns.status') }}</th>
                  <th class="px-3 py-2">Bonus ($Base / +$Invitee / +$Inviter)</th>
                  <th class="px-3 py-2">Budget / Daily Cap</th>
                  <th class="px-3 py-2">Granted / Reserved</th>
                  <th class="px-3 py-2 text-right">{{ t('giftWallet.admin.columns.actions') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-if="campaignsLoading">
                  <td colspan="7" class="py-8 text-center"><LoadingSpinner /></td>
                </tr>
                <tr v-else-if="!campaigns.length">
                  <td colspan="7" class="py-8 text-center text-gray-500">{{ t('common.noData') }}</td>
                </tr>
                <tr
                  v-for="c in campaigns"
                  v-else
                  :key="c.id"
                  class="border-b border-gray-100 dark:border-dark-700"
                >
                  <td class="px-3 py-2 font-mono text-xs">
                    <div>#{{ c.id }}</div>
                    <div class="text-gray-400">{{ c.campaign_key }}</div>
                  </td>
                  <td class="px-3 py-2">
                    <div class="font-medium text-gray-900 dark:text-white">{{ c.name }}</div>
                    <div class="text-xs text-gray-400">
                      {{ formatTime(c.starts_at) }} ~ {{ c.ends_at ? formatTime(c.ends_at) : t('giftWallet.campaigns.unlimited') }}
                    </div>
                  </td>
                  <td class="px-3 py-2">
                    <span class="rounded-full px-2.5 py-0.5 text-xs font-medium" :class="campaignStatusClass(c.status)">
                      {{ formatCampaignStatus(c.status) }}
                    </span>
                  </td>
                  <td class="px-3 py-2 font-mono text-xs">
                    ${{ fmt(c.register_bonus_usd) }}
                    <span v-if="c.invite_reward_enabled" class="text-emerald-600 dark:text-emerald-400">
                      / +${{ fmt(c.invitee_bonus_usd) }} / +${{ fmt(c.inviter_bonus_usd) }}
                    </span>
                    <span v-else class="text-gray-400"> (invite off)</span>
                    <div class="text-[11px] text-gray-400">{{ c.validity_days }}d</div>
                  </td>
                  <td class="px-3 py-2 font-mono text-xs text-gray-600 dark:text-gray-300">
                    <div>Total: {{ c.total_budget_usd ? `$${fmt(c.total_budget_usd)}` : t('giftWallet.campaigns.unlimited') }}</div>
                    <div>Daily: {{ c.daily_grant_cap_usd ? `$${fmt(c.daily_grant_cap_usd)}` : t('giftWallet.campaigns.unlimited') }}</div>
                    <div>
                      Inviter: {{ c.inviter_daily_cap || t('giftWallet.campaigns.unlimited') }} /
                      {{ c.inviter_total_cap || t('giftWallet.campaigns.unlimited') }}
                    </div>
                  </td>
                  <td class="px-3 py-2 font-mono text-xs">
                    <div class="text-emerald-600 dark:text-emerald-400">${{ fmt(c.granted_total_usd) }}</div>
                    <div class="text-amber-600 dark:text-amber-400">${{ fmt(c.reserved_total_usd) }}</div>
                  </td>
                  <td class="px-3 py-2 text-right">
                    <div class="flex flex-wrap justify-end gap-1.5">
                      <button
                        v-if="c.status === 'draft' || c.status === 'paused'"
                        type="button"
                        class="btn btn-primary btn-sm text-xs"
                        @click="openStatusModal(c, 'active')"
                      >
                        {{ t('giftWallet.campaigns.actions.activate') }}
                      </button>
                      <button
                        v-if="c.status === 'active'"
                        type="button"
                        class="btn btn-secondary btn-sm text-xs"
                        @click="openStatusModal(c, 'paused')"
                      >
                        {{ t('giftWallet.campaigns.actions.pause') }}
                      </button>
                      <button
                        v-if="c.status === 'active' || c.status === 'paused'"
                        type="button"
                        class="btn btn-secondary btn-sm text-xs text-red-600 dark:text-red-400"
                        @click="openStatusModal(c, 'ended')"
                      >
                        {{ t('giftWallet.campaigns.actions.end') }}
                      </button>
                      <button type="button" class="btn btn-secondary btn-sm text-xs" @click="openEditModal(c)">
                        {{ t('common.edit') }}
                      </button>
                      <button type="button" class="btn btn-secondary btn-sm text-xs" @click="openAuditModal(c.id)">
                        {{ t('giftWallet.campaigns.actions.audit') }}
                      </button>
                      <button type="button" class="btn btn-secondary btn-sm text-xs" @click="jumpToAnalytics(c.id)">
                        {{ t('giftWallet.campaigns.actions.report') }}
                      </button>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
          <Pagination
            v-if="campaignsTotal > 0"
            :total="campaignsTotal"
            :page="campaignsPage"
            :page-size="campaignsPageSize"
            @update:page="loadCampaigns"
            @update:page-size="(s) => { campaignsPageSize = s; loadCampaigns(1) }"
          />
        </div>
      </div>

      <!-- Tab 2: Core Campaign Analytics & Cost Monitoring -->
      <div v-else-if="activeTab === 'analytics'" class="space-y-5">
        <div class="card flex flex-wrap items-end gap-3 p-4">
          <div class="min-w-[220px]">
            <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">
              {{ t('giftWallet.campaigns.analytics.selectCampaign') }}
            </label>
            <select v-model.number="selectedCampaignId" class="input w-full text-sm" @change="loadReport">
              <option v-for="c in campaigns" :key="c.id" :value="c.id">
                #{{ c.id }} {{ c.name }} ({{ formatCampaignStatus(c.status) }})
              </option>
            </select>
          </div>
          <div>
            <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">
              {{ t('giftWallet.campaigns.analytics.startDate') }}
            </label>
            <input v-model="reportStartDate" type="date" class="input text-sm" />
          </div>
          <div>
            <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">
              {{ t('giftWallet.campaigns.analytics.endDate') }}
            </label>
            <input v-model="reportEndDate" type="date" class="input text-sm" />
          </div>
          <button type="button" class="btn btn-primary btn-sm" :disabled="reportLoading || !selectedCampaignId" @click="loadReport">
            {{ t('common.refresh') }}
          </button>
        </div>

        <div v-if="reportLoading" class="flex justify-center py-12"><LoadingSpinner /></div>
        <template v-else-if="report">
          <!-- Non-blocking Daily Alert Banners -->
          <div
            v-if="report.daily_grant_alert_triggered"
            class="rounded-xl border border-amber-300 bg-amber-50 px-4 py-3 text-xs font-medium text-amber-900 dark:border-amber-700 dark:bg-amber-950/40 dark:text-amber-200"
          >
            {{
              t('giftWallet.campaigns.analytics.dailyGrantAlertBanner', {
                today: fmt(report.today_granted_usd),
                threshold: fmt(report.campaign.daily_grant_alert_usd ?? 0)
              })
            }}
          </div>
          <div
            v-if="report.daily_consume_alert_triggered"
            class="rounded-xl border border-red-300 bg-red-50 px-4 py-3 text-xs font-medium text-red-900 dark:border-red-700 dark:bg-red-950/40 dark:text-red-200"
          >
            {{
              t('giftWallet.campaigns.analytics.dailyConsumeAlertBanner', {
                today: fmt(report.today_consumed_gift_usd),
                threshold: fmt(report.campaign.daily_consume_alert_usd ?? 0)
              })
            }}
          </div>

          <!-- Lifecycle Identity Reconciliation -->
          <div class="card space-y-4 p-5">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <h3 class="text-sm font-semibold text-gray-900 dark:text-white">
                {{ t('giftWallet.campaigns.analytics.lifecycleTitle') }}
              </h3>
              <span
                class="rounded-full px-2.5 py-0.5 text-xs font-semibold"
                :class="
                  report.identity_balanced
                    ? 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/40 dark:text-emerald-300'
                    : 'bg-red-100 text-red-700 dark:bg-red-900/40 dark:text-red-300'
                "
              >
                {{
                  report.identity_balanced
                    ? t('giftWallet.campaigns.analytics.balanced')
                    : t('giftWallet.campaigns.analytics.unbalanced', { diff: fmt(report.identity_diff_usd) })
                }}
              </span>
            </div>
            <div class="grid gap-3 sm:grid-cols-3 lg:grid-cols-6">
              <div class="rounded-xl bg-gray-50 p-3 dark:bg-dark-900">
                <div class="text-xs text-gray-500">{{ t('giftWallet.campaigns.analytics.granted') }}</div>
                <div class="mt-1 font-mono text-lg font-bold text-gray-900 dark:text-white">${{ fmt(report.granted_usd) }}</div>
                <div class="mt-0.5 text-[11px] text-gray-400">
                  reg ${{ fmt(report.register_granted_usd) }} · inv ${{ fmt(report.invite_granted_usd) }}
                </div>
              </div>
              <div class="rounded-xl bg-gray-50 p-3 dark:bg-dark-900">
                <div class="text-xs text-gray-500">{{ t('giftWallet.campaigns.analytics.consumed') }}</div>
                <div class="mt-1 font-mono text-lg font-bold text-primary-600 dark:text-primary-400">${{ fmt(report.consumed_usd) }}</div>
              </div>
              <div class="rounded-xl bg-gray-50 p-3 dark:bg-dark-900">
                <div class="text-xs text-gray-500">{{ t('giftWallet.campaigns.analytics.expired') }}</div>
                <div class="mt-1 font-mono text-lg font-bold text-gray-600 dark:text-gray-300">${{ fmt(report.expired_usd) }}</div>
              </div>
              <div class="rounded-xl bg-gray-50 p-3 dark:bg-dark-900">
                <div class="text-xs text-gray-500">{{ t('giftWallet.campaigns.analytics.reversed') }}</div>
                <div class="mt-1 font-mono text-lg font-bold text-red-600 dark:text-red-400">${{ fmt(report.reversed_usd) }}</div>
              </div>
              <div class="rounded-xl bg-gray-50 p-3 dark:bg-dark-900">
                <div class="text-xs text-gray-500">{{ t('giftWallet.campaigns.analytics.activeRemaining') }}</div>
                <div class="mt-1 font-mono text-lg font-bold text-emerald-600 dark:text-emerald-400">${{ fmt(report.active_remaining_usd) }}</div>
              </div>
              <div class="rounded-xl border border-amber-200 bg-amber-50/50 p-3 dark:border-amber-800/50 dark:bg-amber-950/20">
                <div class="text-xs text-amber-800 dark:text-amber-300">{{ t('giftWallet.campaigns.analytics.reserved') }}</div>
                <div class="mt-1 font-mono text-lg font-bold text-amber-700 dark:text-amber-300">${{ fmt(report.reserved_usd) }}</div>
              </div>
            </div>
          </div>

          <!-- Dual Time Perspective & Source-Isolated Manual Comparison -->
          <div class="grid gap-4 lg:grid-cols-2">
            <div class="card space-y-3 p-5">
              <h4 class="text-sm font-semibold text-gray-900 dark:text-white">
                {{ t('giftWallet.campaigns.analytics.grantDateCard') }}
              </h4>
              <div class="grid grid-cols-2 gap-3 text-sm">
                <div class="rounded-lg bg-gray-50 p-3 dark:bg-dark-900">
                  <div class="text-xs text-gray-500">{{ t('giftWallet.campaigns.analytics.grantWindowFace') }}</div>
                  <div class="mt-1 font-mono text-base font-semibold">${{ fmt(report.grant_window_face_usd) }}</div>
                </div>
                <div class="rounded-lg bg-gray-50 p-3 dark:bg-dark-900">
                  <div class="text-xs text-gray-500">{{ t('giftWallet.campaigns.analytics.todayGranted') }}</div>
                  <div class="mt-1 font-mono text-base font-semibold">${{ fmt(report.today_granted_usd) }}</div>
                </div>
              </div>
            </div>

            <div class="card space-y-3 p-5">
              <h4 class="text-sm font-semibold text-gray-900 dark:text-white">
                {{ t('giftWallet.campaigns.analytics.consumeDateCard') }}
              </h4>
              <div class="grid grid-cols-2 gap-3 text-sm sm:grid-cols-4">
                <div class="rounded-lg bg-gray-50 p-3 dark:bg-dark-900">
                  <div class="text-xs text-gray-500">{{ t('giftWallet.campaigns.analytics.consumeGiftDeducted') }}</div>
                  <div class="mt-1 font-mono text-base font-semibold">${{ fmt(report.consume_window_gift_deducted_usd) }}</div>
                </div>
                <div class="rounded-lg bg-gray-50 p-3 dark:bg-dark-900">
                  <div class="text-xs text-gray-500">{{ t('giftWallet.campaigns.analytics.consumeGiftOffset') }}</div>
                  <div class="mt-1 font-mono text-base font-semibold">${{ fmt(report.consume_window_gift_offset_usd) }}</div>
                </div>
                <div class="rounded-lg bg-red-50/70 p-3 dark:bg-red-950/30">
                  <div class="text-xs text-red-700 dark:text-red-300">{{ t('giftWallet.campaigns.analytics.consumeUpstreamCost') }}</div>
                  <div class="mt-1 font-mono text-base font-semibold text-red-700 dark:text-red-300">
                    ${{ fmt4(report.consume_window_upstream_cost_usd) }}
                  </div>
                </div>
                <div class="rounded-lg bg-gray-50 p-3 dark:bg-dark-900">
                  <div class="text-xs text-gray-500">{{ t('giftWallet.campaigns.analytics.consumeRequests') }}</div>
                  <div class="mt-1 font-mono text-base font-semibold">{{ report.consume_window_requests }}</div>
                </div>
              </div>
            </div>
          </div>

          <!-- Source Isolation: admin_manual -->
          <div class="card space-y-3 border-dashed p-4">
            <h4 class="text-xs font-semibold text-gray-600 dark:text-gray-300">
              {{ t('giftWallet.campaigns.analytics.manualIsolationTitle') }}
            </h4>
            <div class="grid gap-3 sm:grid-cols-3 text-sm">
              <div>
                <span class="text-xs text-gray-500">{{ t('giftWallet.campaigns.analytics.manualGranted') }}:</span>
                <span class="ml-2 font-mono font-semibold">${{ fmt(report.manual_granted_usd) }}</span>
              </div>
              <div>
                <span class="text-xs text-gray-500">{{ t('giftWallet.campaigns.analytics.manualConsumed') }}:</span>
                <span class="ml-2 font-mono font-semibold">${{ fmt(report.manual_consumed_usd) }}</span>
              </div>
              <div>
                <span class="text-xs text-gray-500">{{ t('giftWallet.campaigns.analytics.manualRemaining') }}:</span>
                <span class="ml-2 font-mono font-semibold">${{ fmt(report.manual_active_remaining_usd) }}</span>
              </div>
            </div>
          </div>

          <!-- Funnel & Conversion -->
          <div class="card space-y-3 p-5">
            <h4 class="text-sm font-semibold text-gray-900 dark:text-white">
              {{ t('giftWallet.campaigns.analytics.funnelTitle') }}
            </h4>
            <div class="grid gap-3 sm:grid-cols-3 lg:grid-cols-6">
              <div class="rounded-xl bg-gray-50 p-3 dark:bg-dark-900">
                <div class="text-xs text-gray-500">{{ t('giftWallet.campaigns.analytics.qualified') }}</div>
                <div class="mt-1 font-mono text-lg font-bold">{{ report.qualified_newcomers }}</div>
              </div>
              <div class="rounded-xl bg-gray-50 p-3 dark:bg-dark-900">
                <div class="text-xs text-gray-500">{{ t('giftWallet.campaigns.analytics.activated') }}</div>
                <div class="mt-1 font-mono text-lg font-bold">{{ report.activated_count }}</div>
              </div>
              <div class="rounded-xl bg-gray-50 p-3 dark:bg-dark-900">
                <div class="text-xs text-gray-500">{{ t('giftWallet.campaigns.analytics.approved') }}</div>
                <div class="mt-1 font-mono text-lg font-bold text-emerald-600 dark:text-emerald-400">{{ report.approved_count }}</div>
              </div>
              <div class="rounded-xl bg-gray-50 p-3 dark:bg-dark-900">
                <div class="text-xs text-gray-500">{{ t('giftWallet.campaigns.analytics.invitedApproved') }}</div>
                <div class="mt-1 font-mono text-lg font-bold">{{ report.invited_approved_count }}</div>
              </div>
              <div class="rounded-xl bg-gray-50 p-3 dark:bg-dark-900">
                <div class="text-xs text-gray-500">{{ t('giftWallet.campaigns.analytics.firstCall') }}</div>
                <div class="mt-1 font-mono text-lg font-bold">
                  {{ report.first_call_users }}
                  <span class="text-xs font-normal text-gray-400">({{ (report.first_call_rate * 100).toFixed(1) }}%)</span>
                </div>
              </div>
              <div class="rounded-xl bg-gray-50 p-3 dark:bg-dark-900">
                <div class="text-xs text-gray-500">{{ t('giftWallet.campaigns.analytics.paidConverted') }}</div>
                <div class="mt-1 font-mono text-lg font-bold text-primary-600 dark:text-primary-400">
                  {{ report.paid_converted_users }}
                  <span class="text-xs font-normal text-gray-400">({{ (report.paid_conversion_rate * 100).toFixed(1) }}%)</span>
                </div>
              </div>
            </div>
          </div>

          <!-- Daily Trend Table -->
          <div class="card space-y-3 p-5">
            <h4 class="text-sm font-semibold text-gray-900 dark:text-white">
              {{ t('giftWallet.campaigns.analytics.dailyTrendTitle') }}
            </h4>
            <div class="overflow-x-auto">
              <table class="min-w-full text-sm">
                <thead>
                  <tr class="border-b border-gray-200 text-left text-xs text-gray-500 dark:border-dark-700 dark:text-dark-400">
                    <th class="px-3 py-2">Date (UTC)</th>
                    <th class="px-3 py-2 text-right">{{ t('giftWallet.campaigns.analytics.granted') }}</th>
                    <th class="px-3 py-2 text-right">{{ t('giftWallet.campaigns.analytics.consumeGiftDeducted') }}</th>
                    <th class="px-3 py-2 text-right">{{ t('giftWallet.campaigns.analytics.consumeGiftOffset') }}</th>
                    <th class="px-3 py-2 text-right">{{ t('giftWallet.campaigns.analytics.consumeUpstreamCost') }}</th>
                    <th class="px-3 py-2 text-right">{{ t('giftWallet.campaigns.analytics.consumeRequests') }}</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-if="!report.daily_series.length">
                    <td colspan="6" class="py-6 text-center text-gray-500">{{ t('common.noData') }}</td>
                  </tr>
                  <tr
                    v-for="pt in report.daily_series"
                    v-else
                    :key="pt.date"
                    class="border-b border-gray-100 dark:border-dark-700"
                  >
                    <td class="px-3 py-2 font-mono text-xs">{{ pt.date }}</td>
                    <td class="px-3 py-2 text-right font-mono text-xs">${{ fmt(pt.granted_usd) }}</td>
                    <td class="px-3 py-2 text-right font-mono text-xs">${{ fmt(pt.consumed_gift_usd) }}</td>
                    <td class="px-3 py-2 text-right font-mono text-xs">${{ fmt(pt.gift_offset_usd) }}</td>
                    <td class="px-3 py-2 text-right font-mono text-xs text-red-600 dark:text-red-400">${{ fmt4(pt.upstream_cost_usd) }}</td>
                    <td class="px-3 py-2 text-right font-mono text-xs">{{ pt.requests }}</td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </template>
      </div>

      <!-- Tab 3: Consumption-Side Abuse Alerts -->
      <div v-else-if="activeTab === 'abuse'" class="space-y-4">
        <div class="rounded-xl border border-amber-200 bg-amber-50/70 px-4 py-3 text-xs text-amber-900 dark:border-amber-800/60 dark:bg-amber-950/30 dark:text-amber-200">
          {{ t('giftWallet.campaigns.abuse.hint') }}
        </div>
        <div class="card p-5 space-y-4">
          <div class="flex flex-wrap items-end gap-3">
            <div>
              <label class="mb-1 block text-xs text-gray-500">{{ t('giftWallet.campaigns.abuse.lookbackHours') }}</label>
              <select v-model.number="abuseLookbackHours" class="input w-32 text-sm">
                <option :value="6">6h</option>
                <option :value="24">24h</option>
                <option :value="72">72h</option>
                <option :value="168">7d (168h)</option>
              </select>
            </div>
            <div>
              <label class="mb-1 block text-xs text-gray-500">{{ t('giftWallet.campaigns.abuse.minUsers') }}</label>
              <input v-model.number="abuseMinUsers" type="number" min="2" class="input w-28 text-sm" />
            </div>
            <button type="button" class="btn btn-primary btn-sm" :disabled="abuseLoading" @click="loadAbuseAlerts">
              {{ t('common.refresh') }}
            </button>
          </div>

          <div class="overflow-x-auto">
            <table class="min-w-full text-sm">
              <thead>
                <tr class="border-b border-gray-200 text-left text-xs text-gray-500 dark:border-dark-700 dark:text-dark-400">
                  <th class="px-3 py-2">{{ t('giftWallet.campaigns.abuse.cluster') }}</th>
                  <th class="px-3 py-2">{{ t('giftWallet.campaigns.abuse.users') }}</th>
                  <th class="px-3 py-2 text-right">{{ t('giftWallet.campaigns.abuse.consumed') }}</th>
                  <th class="px-3 py-2 text-right">{{ t('giftWallet.campaigns.abuse.unused') }}</th>
                  <th class="px-3 py-2">Users / Sample UA</th>
                  <th class="px-3 py-2 text-right">{{ t('giftWallet.admin.columns.actions') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-if="abuseLoading">
                  <td colspan="6" class="py-8 text-center"><LoadingSpinner /></td>
                </tr>
                <tr v-else-if="!abuseAlerts.length">
                  <td colspan="6" class="py-8 text-center text-gray-500">{{ t('giftWallet.campaigns.abuse.noAlerts') }}</td>
                </tr>
                <tr
                  v-for="a in abuseAlerts"
                  :key="a.alert_type + ':' + a.cluster_key"
                  class="border-b border-gray-100 dark:border-dark-700"
                >
                  <td class="px-3 py-2">
                    <span
                      class="rounded-full px-2 py-0.5 text-[11px] font-medium"
                      :class="
                        a.alert_type === 'shared_ip_cluster'
                          ? 'bg-red-100 text-red-700 dark:bg-red-900/40 dark:text-red-300'
                          : 'bg-amber-100 text-amber-800 dark:bg-amber-900/40 dark:text-amber-200'
                      "
                    >
                      {{
                        a.alert_type === 'shared_ip_cluster'
                          ? t('giftWallet.campaigns.abuse.sharedIP')
                          : t('giftWallet.campaigns.abuse.inviterTree')
                      }}
                    </span>
                    <div class="mt-1 font-mono text-xs font-semibold text-gray-900 dark:text-white">{{ a.cluster_key }}</div>
                    <div v-if="a.inviter_email" class="text-[11px] text-gray-400">{{ a.inviter_email }}</div>
                  </td>
                  <td class="px-3 py-2 font-mono text-xs">
                    <div>{{ a.user_count }} users</div>
                    <div class="text-gray-400">{{ a.distinct_ip_count }} IP(s) · {{ a.request_count }} reqs</div>
                  </td>
                  <td class="px-3 py-2 text-right font-mono text-xs">
                    <div>${{ fmt(a.total_gift_consumed_usd) }}</div>
                    <div class="text-gray-400">offset ${{ fmt(a.total_gift_offset_usd) }}</div>
                  </td>
                  <td class="px-3 py-2 text-right font-mono text-xs font-semibold text-amber-700 dark:text-amber-300">
                    ${{ fmt(a.total_unused_gift_usd) }}
                  </td>
                  <td class="px-3 py-2 text-xs text-gray-500 max-w-xs">
                    <div class="truncate font-mono">{{ a.user_ids.map((id) => `#${id}`).join(', ') }}</div>
                    <div v-if="a.sample_user_agents?.length" class="truncate text-[11px] text-gray-400">
                      {{ a.sample_user_agents[0] }}
                    </div>
                  </td>
                  <td class="px-3 py-2 text-right">
                    <button
                      type="button"
                      class="btn btn-secondary btn-sm text-xs text-red-600 dark:text-red-400"
                      :disabled="a.total_unused_gift_usd <= 0"
                      @click="openReverseModal(a)"
                    >
                      {{ t('giftWallet.campaigns.abuse.reverseBtn') }}
                    </button>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>

      <!-- Tab 4: Occasional Lotteries -->
      <GiftLotteryAdminTab v-else-if="activeTab === 'lotteries'" />

      <!-- Tab 5: Complete Operations Review Report -->
      <GiftOperationsReviewTab v-else-if="activeTab === 'review'" />

      <!-- Create / Edit Campaign Dialog -->
      <BaseDialog
        :show="campaignModalOpen"
        :title="editingCampaignId ? t('giftWallet.campaigns.editTitle') : t('giftWallet.campaigns.createTitle')"
        width="wide"
        @close="campaignModalOpen = false"
      >
        <div class="space-y-4 text-sm">
          <div class="grid gap-3 sm:grid-cols-2">
            <div>
              <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">
                {{ t('giftWallet.campaigns.fields.campaignKey') }}
              </label>
              <input v-model.trim="form.campaign_key" :disabled="Boolean(editingCampaignId)" type="text" class="input w-full font-mono text-sm" />
            </div>
            <div>
              <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">
                {{ t('giftWallet.campaigns.fields.name') }}
              </label>
              <input v-model.trim="form.name" type="text" class="input w-full text-sm" />
            </div>
          </div>

          <div class="grid gap-3 sm:grid-cols-2">
            <div>
              <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">
                {{ t('giftWallet.campaigns.fields.startsAt') }}
              </label>
              <input v-model="form.startsAtLocal" type="datetime-local" class="input w-full text-sm" />
            </div>
            <div>
              <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">
                {{ t('giftWallet.campaigns.fields.endsAt') }}
              </label>
              <input v-model="form.endsAtLocal" type="datetime-local" class="input w-full text-sm" />
            </div>
          </div>

          <div class="grid gap-3 sm:grid-cols-4">
            <div>
              <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">
                {{ t('giftWallet.campaigns.fields.registerBonus') }}
              </label>
              <input v-model.number="form.register_bonus_usd" type="number" step="0.01" min="0" class="input w-full text-sm" />
            </div>
            <div>
              <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">
                {{ t('giftWallet.campaigns.fields.inviteeBonus') }}
              </label>
              <input v-model.number="form.invitee_bonus_usd" type="number" step="0.01" min="0" class="input w-full text-sm" />
            </div>
            <div>
              <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">
                {{ t('giftWallet.campaigns.fields.inviterBonus') }}
              </label>
              <input v-model.number="form.inviter_bonus_usd" type="number" step="0.01" min="0" class="input w-full text-sm" />
            </div>
            <div>
              <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">
                {{ t('giftWallet.campaigns.fields.validityDays') }}
              </label>
              <input v-model.number="form.validity_days" type="number" min="0" class="input w-full text-sm" />
            </div>
          </div>

          <label class="flex cursor-pointer items-center gap-2 text-xs text-gray-700 dark:text-gray-300">
            <input v-model="form.invite_reward_enabled" type="checkbox" class="h-4 w-4 rounded" />
            {{ t('giftWallet.campaigns.fields.inviteEnabled') }}
          </label>

          <!-- Optional Caps & Non-blocking Alerts -->
          <div class="grid gap-3 border-t border-gray-100 pt-3 sm:grid-cols-3 dark:border-dark-700">
            <div>
              <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">
                {{ t('giftWallet.campaigns.fields.totalBudget') }}
              </label>
              <input v-model="form.totalBudgetStr" type="number" step="0.01" min="0" class="input w-full text-sm" :placeholder="t('giftWallet.campaigns.unlimited')" />
            </div>
            <div>
              <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">
                {{ t('giftWallet.campaigns.fields.dailyGrantCap') }}
              </label>
              <input v-model="form.dailyGrantCapStr" type="number" step="0.01" min="0" class="input w-full text-sm" :placeholder="t('giftWallet.campaigns.unlimited')" />
            </div>
            <div>
              <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">
                {{ t('giftWallet.campaigns.fields.inviterDailyCap') }}
              </label>
              <input v-model="form.inviterDailyCapStr" type="number" min="0" class="input w-full text-sm" :placeholder="t('giftWallet.campaigns.unlimited')" />
            </div>
            <div>
              <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">
                {{ t('giftWallet.campaigns.fields.inviterTotalCap') }}
              </label>
              <input v-model="form.inviterTotalCapStr" type="number" min="0" class="input w-full text-sm" :placeholder="t('giftWallet.campaigns.unlimited')" />
            </div>
            <div>
              <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">
                {{ t('giftWallet.campaigns.fields.dailyGrantAlert') }}
              </label>
              <input v-model="form.dailyGrantAlertStr" type="number" step="0.01" min="0" class="input w-full text-sm" />
            </div>
            <div>
              <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">
                {{ t('giftWallet.campaigns.fields.dailyConsumeAlert') }}
              </label>
              <input v-model="form.dailyConsumeAlertStr" type="number" step="0.01" min="0" class="input w-full text-sm" />
            </div>
          </div>

          <!-- Per-promoter overrides -->
          <div class="space-y-2 border-t border-gray-100 pt-3 dark:border-dark-700">
            <div class="flex items-center justify-between">
              <span class="text-xs font-medium text-gray-700 dark:text-gray-300">
                {{ t('giftWallet.campaigns.fields.inviterOverrides') }}
              </span>
              <button type="button" class="btn btn-secondary btn-sm text-xs" @click="overrideRows.push({ userId: '', dailyCap: '', totalCap: '' })">
                {{ t('giftWallet.campaigns.fields.addOverride') }}
              </button>
            </div>
            <div v-for="(ov, idx) in overrideRows" :key="idx" class="grid grid-cols-12 gap-2">
              <input v-model.trim="ov.userId" type="number" min="1" class="input col-span-4 text-xs" :placeholder="t('giftWallet.campaigns.fields.overrideUserId')" />
              <input v-model.trim="ov.dailyCap" type="number" min="0" class="input col-span-3 text-xs" placeholder="Daily (0=∞)" />
              <input v-model.trim="ov.totalCap" type="number" min="0" class="input col-span-3 text-xs" placeholder="Total (0=∞)" />
              <button type="button" class="col-span-2 text-xs text-red-600 hover:underline dark:text-red-400" @click="overrideRows.splice(idx, 1)">
                {{ t('common.delete') }}
              </button>
            </div>
          </div>

          <div class="border-t border-gray-100 pt-3 dark:border-dark-700">
            <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">
              {{ t('giftWallet.campaigns.fields.reason') }}
            </label>
            <input v-model.trim="form.reason" type="text" class="input w-full text-sm" />
          </div>

          <div class="flex justify-end gap-2 pt-2">
            <button type="button" class="btn btn-secondary btn-sm" @click="campaignModalOpen = false">{{ t('common.cancel') }}</button>
            <button
              type="button"
              class="btn btn-primary btn-sm"
              :disabled="savingCampaign || (Boolean(editingCampaignId) && !form.reason)"
              @click="submitCampaign"
            >
              {{ savingCampaign ? t('common.saving') : t('common.save') }}
            </button>
          </div>
        </div>
      </BaseDialog>

      <!-- Status Change Dialog -->
      <BaseDialog
        :show="Boolean(statusModalTarget)"
        :title="t('giftWallet.campaigns.actions.statusReasonPrompt')"
        @close="statusModalTarget = null"
      >
        <div v-if="statusModalTarget" class="space-y-4">
          <p class="text-xs text-gray-600 dark:text-gray-300">
            #{{ statusModalTarget.campaign.id }} {{ statusModalTarget.campaign.name }} →
            <strong>{{ formatCampaignStatus(statusModalTarget.nextStatus) }}</strong>
          </p>
          <input v-model.trim="statusModalReason" type="text" class="input w-full text-sm" :placeholder="t('giftWallet.campaigns.fields.reason')" />
          <div class="flex justify-end gap-2">
            <button type="button" class="btn btn-secondary btn-sm" @click="statusModalTarget = null">{{ t('common.cancel') }}</button>
            <button type="button" class="btn btn-primary btn-sm" :disabled="savingStatus || !statusModalReason" @click="confirmStatusChange">
              {{ t('common.confirm') }}
            </button>
          </div>
        </div>
      </BaseDialog>

      <!-- Audit Log Dialog -->
      <BaseDialog :show="auditModalOpen" :title="t('giftWallet.campaigns.auditTitle')" width="wide" @close="auditModalOpen = false">
        <div v-if="auditLoading" class="flex justify-center py-8"><LoadingSpinner /></div>
        <div v-else-if="!auditItems.length" class="py-8 text-center text-xs text-gray-500">{{ t('common.noData') }}</div>
        <div v-else class="max-h-96 space-y-3 overflow-y-auto text-xs">
          <div v-for="a in auditItems" :key="a.id" class="rounded-xl border border-gray-200 p-3 dark:border-dark-700">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <span class="font-mono font-semibold text-gray-900 dark:text-white">{{ a.action }}</span>
              <span class="text-gray-400">{{ a.operator_email || 'system' }} · {{ formatTime(a.effective_at) }}</span>
            </div>
            <p class="mt-1 text-gray-700 dark:text-gray-300">{{ a.reason }}</p>
          </div>
        </div>
      </BaseDialog>

      <!-- Reverse Unused Gift Abuse Dialog -->
      <BaseDialog
        :show="Boolean(reverseTarget)"
        :title="t('giftWallet.campaigns.abuse.reverseModalTitle')"
        @close="reverseTarget = null"
      >
        <div v-if="reverseTarget" class="space-y-4">
          <div class="rounded-xl border border-red-200 bg-red-50/70 p-3 text-xs text-red-900 dark:border-red-800/60 dark:bg-red-950/30 dark:text-red-200">
            {{
              t('giftWallet.campaigns.abuse.reverseWarning', {
                count: reverseTarget.user_ids.length,
                unused: fmt(reverseTarget.total_unused_gift_usd)
              })
            }}
          </div>
          <div>
            <label class="mb-1 block text-xs font-medium text-gray-700 dark:text-gray-300">
              {{ t('giftWallet.campaigns.abuse.reverseReason') }}
            </label>
            <input v-model.trim="reverseReason" type="text" class="input w-full text-sm" />
          </div>
          <div class="flex justify-end gap-2">
            <button type="button" class="btn btn-secondary btn-sm" @click="reverseTarget = null">{{ t('common.cancel') }}</button>
            <button
              type="button"
              class="btn btn-primary btn-sm bg-red-600 hover:bg-red-700"
              :disabled="reversing || !reverseReason"
              @click="confirmReverseUnused"
            >
              {{ t('giftWallet.campaigns.abuse.reverseBtn') }}
            </button>
          </div>
        </div>
      </BaseDialog>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import type {
  ConsumptionAbuseAlert,
  GiftCampaign,
  GiftCampaignConfigAudit,
  GiftCampaignReport,
  GiftCampaignUpsertInput,
  InviterQuotaOverride
} from '@/api/admin/giftWallet'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'
import AppLayout from '@/components/layout/AppLayout.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import Pagination from '@/components/common/Pagination.vue'
import GiftLotteryAdminTab from '@/components/admin/gift/GiftLotteryAdminTab.vue'
import GiftOperationsReviewTab from '@/components/admin/gift/GiftOperationsReviewTab.vue'

type TabKey = 'manage' | 'analytics' | 'abuse' | 'lotteries' | 'review'

const { t } = useI18n()
const appStore = useAppStore()

const activeTab = ref<TabKey>('manage')
const tabs = computed<{ key: TabKey; label: string }[]>(() => [
  { key: 'manage', label: t('giftWallet.campaigns.tabManage') },
  { key: 'analytics', label: t('giftWallet.campaigns.tabAnalytics') },
  { key: 'abuse', label: t('giftWallet.campaigns.tabAbuse') },
  { key: 'lotteries', label: t('giftWallet.campaigns.tabLotteries') },
  { key: 'review', label: t('giftWallet.campaigns.tabReview') }
])

// Campaigns list
const campaigns = ref<GiftCampaign[]>([])
const campaignsTotal = ref(0)
const campaignsPage = ref(1)
const campaignsPageSize = ref(20)
const campaignsLoading = ref(false)
const statusFilter = ref('')

async function loadCampaigns(page = campaignsPage.value) {
  campaignsPage.value = page
  campaignsLoading.value = true
  try {
    const res = await adminAPI.giftWallet.listCampaigns({
      page: campaignsPage.value,
      page_size: campaignsPageSize.value,
      status: statusFilter.value || undefined
    })
    campaigns.value = res.items ?? []
    campaignsTotal.value = res.total ?? 0
    if (!selectedCampaignId.value && campaigns.value.length > 0) {
      selectedCampaignId.value = campaigns.value[0].id
    }
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    campaignsLoading.value = false
  }
}

// Create / Edit modal
const campaignModalOpen = ref(false)
const editingCampaignId = ref<number | null>(null)
const savingCampaign = ref(false)
const overrideRows = ref<{ userId: string; dailyCap: string; totalCap: string }[]>([])

const form = reactive({
  campaign_key: '',
  name: '',
  startsAtLocal: '',
  endsAtLocal: '',
  register_bonus_usd: 50,
  invitee_bonus_usd: 50,
  inviter_bonus_usd: 100,
  invite_reward_enabled: true,
  validity_days: 30,
  totalBudgetStr: '',
  dailyGrantCapStr: '',
  inviterDailyCapStr: '',
  inviterTotalCapStr: '',
  dailyGrantAlertStr: '',
  dailyConsumeAlertStr: '',
  reason: ''
})

function toDateTimeLocal(iso?: string | null): string {
  if (!iso) return ''
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return ''
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`
}

function openCreateModal() {
  editingCampaignId.value = null
  form.campaign_key = `launch-${new Date().toISOString().slice(0, 10)}`
  form.name = ''
  form.startsAtLocal = toDateTimeLocal(new Date().toISOString())
  form.endsAtLocal = ''
  form.register_bonus_usd = 50
  form.invitee_bonus_usd = 50
  form.inviter_bonus_usd = 100
  form.invite_reward_enabled = true
  form.validity_days = 30
  form.totalBudgetStr = ''
  form.dailyGrantCapStr = ''
  form.inviterDailyCapStr = ''
  form.inviterTotalCapStr = ''
  form.dailyGrantAlertStr = ''
  form.dailyConsumeAlertStr = ''
  form.reason = ''
  overrideRows.value = []
  campaignModalOpen.value = true
}

function openEditModal(c: GiftCampaign) {
  editingCampaignId.value = c.id
  form.campaign_key = c.campaign_key
  form.name = c.name
  form.startsAtLocal = toDateTimeLocal(c.starts_at)
  form.endsAtLocal = toDateTimeLocal(c.ends_at)
  form.register_bonus_usd = c.register_bonus_usd
  form.invitee_bonus_usd = c.invitee_bonus_usd
  form.inviter_bonus_usd = c.inviter_bonus_usd
  form.invite_reward_enabled = c.invite_reward_enabled
  form.validity_days = c.validity_days
  form.totalBudgetStr = c.total_budget_usd != null ? String(c.total_budget_usd) : ''
  form.dailyGrantCapStr = c.daily_grant_cap_usd != null ? String(c.daily_grant_cap_usd) : ''
  form.inviterDailyCapStr = c.inviter_daily_cap != null ? String(c.inviter_daily_cap) : ''
  form.inviterTotalCapStr = c.inviter_total_cap != null ? String(c.inviter_total_cap) : ''
  form.dailyGrantAlertStr = c.daily_grant_alert_usd != null ? String(c.daily_grant_alert_usd) : ''
  form.dailyConsumeAlertStr = c.daily_consume_alert_usd != null ? String(c.daily_consume_alert_usd) : ''
  form.reason = ''
  overrideRows.value = Object.entries(c.inviter_overrides ?? {}).map(([uid, ov]) => ({
    userId: uid,
    dailyCap: ov.daily_cap != null ? String(ov.daily_cap) : '',
    totalCap: ov.total_cap != null ? String(ov.total_cap) : ''
  }))
  campaignModalOpen.value = true
}

function optFloat(s: string): number | null {
  const n = Number(s)
  return s.trim() !== '' && Number.isFinite(n) && n > 0 ? n : null
}

function optInt(s: string): number | null {
  const n = Number(s)
  return s.trim() !== '' && Number.isInteger(n) && n > 0 ? n : null
}

async function submitCampaign() {
  savingCampaign.value = true
  try {
    const overrides: Record<string, InviterQuotaOverride> = {}
    for (const row of overrideRows.value) {
      const uid = row.userId.trim()
      if (!uid) continue
      const ov: InviterQuotaOverride = {}
      if (row.dailyCap.trim() !== '') ov.daily_cap = Number(row.dailyCap)
      if (row.totalCap.trim() !== '') ov.total_cap = Number(row.totalCap)
      overrides[uid] = ov
    }
    const payload: GiftCampaignUpsertInput = {
      campaign_key: form.campaign_key,
      name: form.name,
      starts_at: form.startsAtLocal ? new Date(form.startsAtLocal).toISOString() : new Date().toISOString(),
      ends_at: form.endsAtLocal ? new Date(form.endsAtLocal).toISOString() : null,
      register_bonus_usd: Number(form.register_bonus_usd) || 0,
      invitee_bonus_usd: Number(form.invitee_bonus_usd) || 0,
      inviter_bonus_usd: Number(form.inviter_bonus_usd) || 0,
      invite_reward_enabled: form.invite_reward_enabled,
      validity_days: Number(form.validity_days) || 0,
      total_budget_usd: optFloat(form.totalBudgetStr),
      daily_grant_cap_usd: optFloat(form.dailyGrantCapStr),
      inviter_daily_cap: optInt(form.inviterDailyCapStr),
      inviter_total_cap: optInt(form.inviterTotalCapStr),
      inviter_overrides: overrides,
      daily_grant_alert_usd: optFloat(form.dailyGrantAlertStr),
      daily_consume_alert_usd: optFloat(form.dailyConsumeAlertStr),
      reason: form.reason || 'create campaign'
    }
    if (editingCampaignId.value) {
      await adminAPI.giftWallet.updateCampaign(editingCampaignId.value, payload)
    } else {
      await adminAPI.giftWallet.createCampaign(payload)
    }
    appStore.showSuccess(t('giftWallet.campaigns.messages.saved'))
    campaignModalOpen.value = false
    await loadCampaigns(campaignsPage.value)
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    savingCampaign.value = false
  }
}

// Status change modal
const statusModalTarget = ref<{ campaign: GiftCampaign; nextStatus: string } | null>(null)
const statusModalReason = ref('')
const savingStatus = ref(false)

function openStatusModal(campaign: GiftCampaign, nextStatus: string) {
  statusModalTarget.value = { campaign, nextStatus }
  statusModalReason.value = ''
}

async function confirmStatusChange() {
  if (!statusModalTarget.value || !statusModalReason.value) return
  savingStatus.value = true
  try {
    await adminAPI.giftWallet.setCampaignStatus(
      statusModalTarget.value.campaign.id,
      statusModalTarget.value.nextStatus,
      statusModalReason.value
    )
    appStore.showSuccess(t('giftWallet.campaigns.messages.statusUpdated'))
    statusModalTarget.value = null
    await loadCampaigns(campaignsPage.value)
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    savingStatus.value = false
  }
}

// Audit modal
const auditModalOpen = ref(false)
const auditLoading = ref(false)
const auditItems = ref<GiftCampaignConfigAudit[]>([])

async function openAuditModal(campaignId: number) {
  auditModalOpen.value = true
  auditLoading.value = true
  try {
    const res = await adminAPI.giftWallet.listCampaignAudit(campaignId, { page: 1, page_size: 50 })
    auditItems.value = res.items ?? []
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    auditLoading.value = false
  }
}

// Analytics
const selectedCampaignId = ref<number>(0)
const reportStartDate = ref('')
const reportEndDate = ref('')
const reportLoading = ref(false)
const report = ref<GiftCampaignReport | null>(null)

async function loadReport() {
  if (!selectedCampaignId.value) return
  reportLoading.value = true
  try {
    report.value = await adminAPI.giftWallet.getCampaignReport(selectedCampaignId.value, {
      start_date: reportStartDate.value || undefined,
      end_date: reportEndDate.value || undefined
    })
    if (!reportStartDate.value) reportStartDate.value = report.value.start_date
    if (!reportEndDate.value) reportEndDate.value = report.value.end_date
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    reportLoading.value = false
  }
}

function jumpToAnalytics(campaignId: number) {
  selectedCampaignId.value = campaignId
  reportStartDate.value = ''
  reportEndDate.value = ''
  activeTab.value = 'analytics'
  void loadReport()
}

// Consumption abuse
const abuseLookbackHours = ref(24)
const abuseMinUsers = ref(3)
const abuseLoading = ref(false)
const abuseAlerts = ref<ConsumptionAbuseAlert[]>([])
const reverseTarget = ref<ConsumptionAbuseAlert | null>(null)
const reverseReason = ref('')
const reversing = ref(false)

async function loadAbuseAlerts() {
  abuseLoading.value = true
  try {
    abuseAlerts.value = await adminAPI.giftWallet.listConsumptionAbuseAlerts({
      lookback_hours: abuseLookbackHours.value,
      min_users: abuseMinUsers.value
    })
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    abuseLoading.value = false
  }
}

function openReverseModal(alert: ConsumptionAbuseAlert) {
  reverseTarget.value = alert
  reverseReason.value = `${alert.alert_type}: ${alert.cluster_key}`
}

async function confirmReverseUnused() {
  if (!reverseTarget.value || !reverseReason.value) return
  reversing.value = true
  try {
    const res = await adminAPI.giftWallet.reverseAbuseUnusedGift(reverseTarget.value.user_ids, reverseReason.value)
    appStore.showSuccess(
      t('giftWallet.campaigns.abuse.reverseSuccess', {
        lots: res.reversed_lots,
        amount: fmt(res.reversed_amount_usd)
      })
    )
    reverseTarget.value = null
    await loadAbuseAlerts()
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    reversing.value = false
  }
}

function switchTab(tab: TabKey) {
  activeTab.value = tab
  if (tab === 'analytics' && selectedCampaignId.value && !report.value) void loadReport()
  if (tab === 'abuse' && !abuseAlerts.value.length) void loadAbuseAlerts()
}

function fmt(v: number): string {
  return Number.isFinite(v) ? v.toFixed(2) : '0.00'
}

function fmt4(v: number): string {
  return Number.isFinite(v) ? v.toFixed(4) : '0.0000'
}

function formatTime(iso: string): string {
  const d = new Date(iso)
  return Number.isNaN(d.getTime()) ? iso : d.toLocaleString()
}

function formatCampaignStatus(s: string): string {
  return ['draft', 'active', 'paused', 'ended'].includes(s) ? t(`giftWallet.campaigns.status.${s}`) : s
}

function campaignStatusClass(s: string): string {
  switch (s) {
    case 'active':
      return 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/40 dark:text-emerald-300'
    case 'paused':
      return 'bg-amber-100 text-amber-800 dark:bg-amber-900/40 dark:text-amber-200'
    case 'ended':
      return 'bg-gray-200 text-gray-600 dark:bg-dark-700 dark:text-gray-400'
    default:
      return 'bg-blue-100 text-blue-700 dark:bg-blue-900/40 dark:text-blue-300'
  }
}

onMounted(() => {
  void loadCampaigns(1)
})
</script>
