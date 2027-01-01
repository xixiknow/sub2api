<template>
  <div class="space-y-6">
    <!-- Toolbar -->
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div class="flex flex-wrap items-center gap-2">
        <select v-model="statusFilter" class="input w-40 text-sm" @change="loadLotteries(1)">
          <option value="">{{ t('common.all') }}</option>
          <option value="active">{{ t('giftWallet.campaigns.status.active') }}</option>
          <option value="paused">{{ t('giftWallet.campaigns.status.paused') }}</option>
          <option value="draft">{{ t('giftWallet.campaigns.status.draft') }}</option>
          <option value="ended">{{ t('giftWallet.campaigns.status.ended') }}</option>
        </select>
        <button
          v-if="totalPendingFulfillments > 0"
          type="button"
          class="btn btn-secondary btn-sm text-xs text-amber-700 dark:text-amber-300"
          @click="filterPendingFulfillments"
        >
          {{ t('giftWallet.lottery.pendingFulfillmentsBadge', { count: totalPendingFulfillments }) }}
        </button>
      </div>
      <button type="button" class="btn btn-primary btn-sm" @click="openCreate">
        {{ t('giftWallet.lottery.adminCreateBtn') }}
      </button>
    </div>

    <!-- Lotteries Table -->
    <div class="card p-5">
      <div class="overflow-x-auto">
        <table class="min-w-full text-sm">
          <thead>
            <tr class="border-b border-gray-200 text-left text-xs text-gray-500 dark:border-dark-700 dark:text-dark-400">
              <th class="px-3 py-2">ID / Key</th>
              <th class="px-3 py-2">{{ t('giftWallet.campaigns.fields.name') }}</th>
              <th class="px-3 py-2">{{ t('giftWallet.lottery.fields.lotteryMode') }}</th>
              <th class="px-3 py-2">{{ t('giftWallet.admin.columns.status') }}</th>
              <th class="px-3 py-2">{{ t('giftWallet.lottery.poolStockCol') }}</th>
              <th class="px-3 py-2">{{ t('giftWallet.lottery.budgetCol') }}</th>
              <th class="px-3 py-2 text-right">{{ t('giftWallet.admin.columns.actions') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-if="loading">
              <td colspan="7" class="py-8 text-center"><LoadingSpinner /></td>
            </tr>
            <tr v-else-if="!items.length">
              <td colspan="7" class="py-8 text-center text-gray-500">{{ t('common.noData') }}</td>
            </tr>
            <tr v-for="l in items" v-else :key="l.id" class="border-b border-gray-100 dark:border-dark-700">
              <td class="px-3 py-2 font-mono text-xs">
                <div>#{{ l.id }}</div>
                <div class="text-gray-400">{{ l.campaign_key }}</div>
              </td>
              <td class="px-3 py-2">
                <div class="flex flex-wrap items-center gap-1.5">
                  <span class="font-medium text-gray-900 dark:text-white">{{ l.name }}</span>
                  <span
                    class="rounded px-1.5 py-0.5 text-[10px] font-medium"
                    :class="
                      l.draw_mode === 'scheduled'
                        ? 'bg-violet-100 text-violet-700 dark:bg-violet-900/40 dark:text-violet-300'
                        : 'bg-gray-100 text-gray-600 dark:bg-dark-700 dark:text-gray-300'
                    "
                  >
                    {{ formatDrawModeShort(l.draw_mode) }}
                  </span>
                  <span v-if="l.draw_mode !== 'scheduled'" class="rounded bg-gray-100 px-1.5 py-0.5 text-[10px] text-gray-600 dark:bg-dark-700 dark:text-gray-300">
                    {{ formatVisualStyle(l.visual_style) }}
                  </span>
                  <span v-if="l.audience_filter && l.audience_filter !== 'all'" class="rounded bg-indigo-50 px-1.5 py-0.5 text-[10px] text-indigo-700 dark:bg-indigo-900/40 dark:text-indigo-300">
                    {{ formatAudience(l.audience_filter) }}
                  </span>
                </div>
                <div class="text-xs text-gray-400">{{ formatTime(l.starts_at) }} ~ {{ formatTime(l.ends_at) }}</div>
                <div class="mt-1 flex flex-wrap gap-1">
                  <span
                    v-for="pt in uniquePrizeTypes(l)"
                    :key="pt"
                    class="rounded-full bg-primary-50 px-2 py-0.5 text-[10px] font-medium text-primary-700 dark:bg-primary-900/30 dark:text-primary-300"
                  >
                    {{ formatPrizeType(pt) }}
                  </span>
                </div>
              </td>
              <td class="px-3 py-2 text-xs">
                <div class="font-medium">{{ formatMode(l.lottery_mode) }}</div>
                <div v-if="l.draw_mode === 'scheduled'" class="text-violet-600 dark:text-violet-400">
                  {{
                    l.settled_at
                      ? t('giftWallet.lottery.settledSummary', { entries: l.entry_count || 0, winners: l.winner_count || 0 })
                      : t('giftWallet.lottery.enrolledCountBadge', { count: l.entry_count || 0 })
                  }}
                </div>
                <div v-else class="text-gray-400">
                  {{ formatDrawLimit(l.draw_limit_mode, l.max_draws_per_period) }} · {{ formatPoolMode(l.pool_mode) }}
                </div>
                <div v-if="l.lottery_mode === 'task_threshold'" class="text-[11px] text-primary-600 dark:text-primary-400">
                  {{ formatTaskType(l.task_type) }} ≥ {{ l.task_threshold }}
                  <template v-if="l.draw_mode !== 'scheduled'"> · {{ formatTaskGrantMode(l.task_grant_mode) }}</template>
                </div>
              </td>
              <td class="px-3 py-2">
                <div class="flex flex-col items-start gap-1">
                  <span class="rounded-full px-2.5 py-0.5 text-xs font-medium" :class="statusClass(effectiveStatus(l))">
                    {{ formatStatus(effectiveStatus(l)) }}
                  </span>
                  <span v-if="l.draw_mode === 'scheduled' && l.settled_at" class="text-[10px] text-gray-400">
                    {{ t('giftWallet.lottery.settledBadge') }}
                  </span>
                  <button
                    v-if="l.pending_fulfillments > 0"
                    type="button"
                    class="rounded-full bg-amber-100 px-2 py-0.5 text-[10px] font-semibold text-amber-800 hover:underline dark:bg-amber-900/40 dark:text-amber-300"
                    @click="filterPendingForLottery(l.id)"
                  >
                    {{ t('giftWallet.lottery.pendingFulfillmentsBadge', { count: l.pending_fulfillments }) }}
                  </button>
                </div>
              </td>
              <td class="px-3 py-2 font-mono text-xs">
                <div>{{ t('giftWallet.lottery.stockSummary', { rem: l.total_remaining_stock, init: l.total_initial_stock }) }}</div>
                <div v-if="l.reserved_chances > 0" class="text-amber-600 dark:text-amber-400">
                  {{ t('giftWallet.lottery.reservedChances', { count: l.reserved_chances }) }}
                </div>
              </td>
              <td class="px-3 py-2 font-mono text-xs">
                <div class="text-emerald-600 dark:text-emerald-400">${{ fmt(l.granted_total_usd) }}</div>
                <div class="text-gray-400">
                  Cap: {{ l.total_budget_usd ? `$${fmt(l.total_budget_usd)}` : t('giftWallet.campaigns.unlimited') }}
                </div>
              </td>
              <td class="px-3 py-2 text-right">
                <div class="flex flex-wrap justify-end gap-1.5">
                  <button v-if="l.status === 'draft' || l.status === 'paused'" type="button" class="btn btn-primary btn-sm text-xs" @click="changeStatus(l.id, 'active')">
                    {{ t('giftWallet.campaigns.actions.activate') }}
                  </button>
                  <button v-if="l.status === 'active'" type="button" class="btn btn-secondary btn-sm text-xs" @click="changeStatus(l.id, 'paused')">
                    {{ t('giftWallet.campaigns.actions.pause') }}
                  </button>
                  <button v-if="l.status === 'active' || l.status === 'paused'" type="button" class="btn btn-secondary btn-sm text-xs text-red-600 dark:text-red-400" @click="changeStatus(l.id, 'ended')">
                    {{ t('giftWallet.campaigns.actions.end') }}
                  </button>
                  <button
                    v-if="l.draw_mode === 'scheduled' && !l.settled_at && (l.status === 'active' || l.status === 'paused')"
                    type="button"
                    class="btn btn-primary btn-sm text-xs"
                    @click="settleTarget = l"
                  >
                    {{ t('giftWallet.lottery.settleNowBtn') }}
                  </button>
                  <button
                    v-if="l.draw_mode === 'scheduled'"
                    type="button"
                    class="btn btn-secondary btn-sm text-xs"
                    @click="openEntriesModal(l)"
                  >
                    {{ t('giftWallet.lottery.entriesBtn') }} ({{ l.entry_count || 0 }})
                  </button>
                  <button type="button" class="btn btn-secondary btn-sm text-xs" @click="openPrizeManager(l)">
                    {{ t('giftWallet.lottery.managePrizesBtn') }}
                  </button>
                  <button type="button" class="btn btn-secondary btn-sm text-xs" @click="openEdit(l)">
                    {{ t('common.edit') }}
                  </button>
                  <button type="button" class="btn btn-secondary btn-sm text-xs" @click="filterDrawsByLottery(l.id)">
                    {{ t('giftWallet.lottery.adminDrawsTitle') }}
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <Pagination
        v-if="total > 0"
        :total="total"
        :page="page"
        :page-size="pageSize"
        @update:page="loadLotteries"
        @update:page-size="(s) => { pageSize = s; loadLotteries(1) }"
      />
    </div>

    <!-- Recent Draws Table -->
    <div class="card p-5 space-y-4">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <h3 class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('giftWallet.lottery.adminDrawsTitle') }}</h3>
        <div class="flex flex-wrap items-center gap-2">
          <input v-model="drawsFilter.lottery_id" type="number" min="1" class="input w-28 text-xs" placeholder="Lottery ID" />
          <input v-model="drawsFilter.user_id" type="number" min="1" class="input w-28 text-xs" :placeholder="t('giftWallet.admin.userId')" />
          <select v-model="drawsFilter.fulfillment_status" class="input w-36 text-xs" @change="loadDraws(1)">
            <option value="">{{ t('giftWallet.lottery.fulfillmentFilterAll') }}</option>
            <option value="pending">{{ t('giftWallet.lottery.fulfillmentStatus.pending') }}</option>
            <option value="delivered">{{ t('giftWallet.lottery.fulfillmentStatus.delivered') }}</option>
            <option value="cancelled">{{ t('giftWallet.lottery.fulfillmentStatus.cancelled') }}</option>
          </select>
          <button type="button" class="btn btn-primary btn-sm text-xs" @click="loadDraws(1)">{{ t('common.search') }}</button>
          <button type="button" class="btn btn-secondary btn-sm text-xs" @click="resetDrawsFilter">{{ t('common.reset') }}</button>
        </div>
      </div>

      <div class="overflow-x-auto">
        <table class="min-w-full text-sm">
          <thead>
            <tr class="border-b border-gray-200 text-left text-xs text-gray-500 dark:border-dark-700 dark:text-dark-400">
              <th class="px-3 py-2">ID</th>
              <th class="px-3 py-2">Lottery</th>
              <th class="px-3 py-2">{{ t('giftWallet.admin.columns.user') }}</th>
              <th class="px-3 py-2">{{ t('giftWallet.lottery.prizeName') }}</th>
              <th class="px-3 py-2">{{ t('giftWallet.lottery.deliveryCol') }}</th>
              <th class="px-3 py-2">{{ t('giftWallet.admin.columns.createdAt') }}</th>
              <th class="px-3 py-2 text-right">{{ t('giftWallet.admin.columns.actions') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-if="drawsLoading">
              <td colspan="7" class="py-6 text-center"><LoadingSpinner /></td>
            </tr>
            <tr v-else-if="!draws.length">
              <td colspan="7" class="py-6 text-center text-gray-500">{{ t('common.noData') }}</td>
            </tr>
            <tr v-for="d in draws" v-else :key="d.id" class="border-b border-gray-100 dark:border-dark-700">
              <td class="px-3 py-2 font-mono text-xs">#{{ d.id }}</td>
              <td class="px-3 py-2 text-xs">#{{ d.lottery_id }} {{ d.lottery_name }}</td>
              <td class="px-3 py-2 text-xs">#{{ d.user_id }} {{ d.user_email }}</td>
              <td class="px-3 py-2 text-xs">
                <div class="font-medium text-gray-900 dark:text-white">{{ d.prize_name }}</div>
                <span class="text-[11px] text-gray-400">{{ formatPrizeType(d.prize_type) }}</span>
              </td>
              <td class="px-3 py-2 text-xs">
                <div class="flex flex-wrap items-center gap-1.5">
                  <span v-if="d.won" class="rounded-full px-2 py-0.5 text-[10px] font-medium" :class="fulfillmentStatusClass(d.fulfillment_status)">
                    {{ formatFulfillmentStatus(d.fulfillment_status) }}
                  </span>
                  <span class="font-mono text-gray-700 dark:text-gray-300">{{ summarizeDrawDelivery(d) }}</span>
                </div>
                <div v-if="d.fulfillment_note" class="mt-0.5 text-[11px] text-gray-400">
                  {{ d.fulfillment_note }}
                </div>
              </td>
              <td class="px-3 py-2 text-xs text-gray-500 whitespace-nowrap">{{ formatTime(d.created_at) }}</td>
              <td class="px-3 py-2 text-right">
                <button
                  v-if="d.won && (d.prize_type === 'manual_fulfill' || d.fulfillment_status === 'pending')"
                  type="button"
                  class="btn btn-primary btn-sm text-xs"
                  @click="openFulfillModal(d)"
                >
                  {{ d.fulfillment_status === 'pending' ? t('giftWallet.lottery.fulfillBtn') : t('giftWallet.lottery.editFulfillBtn') }}
                </button>
                <span v-else class="text-xs text-gray-400">-</span>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <Pagination
        v-if="drawsTotal > 0"
        :total="drawsTotal"
        :page="drawsPage"
        :page-size="drawsPageSize"
        @update:page="loadDraws"
        @update:page-size="(s) => { drawsPageSize = s; loadDraws(1) }"
      />
    </div>

    <!-- Create / Edit Lottery Dialog -->
    <BaseDialog
      :show="modalOpen"
      :title="editingId ? t('giftWallet.lottery.adminEditTitle') : t('giftWallet.lottery.adminCreateTitle')"
      width="extra-wide"
      @close="modalOpen = false"
    >
      <div class="space-y-4 text-sm">
        <div class="grid gap-3 sm:grid-cols-2">
          <div>
            <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">{{ t('giftWallet.campaigns.fields.campaignKey') }}</label>
            <input v-model.trim="form.campaign_key" :disabled="Boolean(editingId)" type="text" class="input w-full font-mono text-sm" />
          </div>
          <div>
            <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">{{ t('giftWallet.campaigns.fields.name') }}</label>
            <input v-model.trim="form.name" type="text" class="input w-full text-sm" />
          </div>
        </div>
        <div>
          <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">{{ t('giftWallet.lottery.fields.description') }}</label>
          <input v-model.trim="form.description" type="text" class="input w-full text-sm" />
        </div>
        <div class="grid gap-3 sm:grid-cols-2">
          <div>
            <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">{{ t('giftWallet.campaigns.fields.startsAt') }}</label>
            <input v-model="form.startsAtLocal" type="datetime-local" class="input w-full text-sm" />
          </div>
          <div>
            <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">
              {{ form.draw_mode === 'scheduled' ? t('giftWallet.lottery.scheduledEndsAtLabel') : t('giftWallet.campaigns.fields.endsAt') }}
            </label>
            <input v-model="form.endsAtLocal" type="datetime-local" class="input w-full text-sm" />
          </div>
        </div>
        <div
          v-if="form.draw_mode === 'scheduled'"
          class="rounded-xl border border-violet-200 bg-violet-50/70 px-3.5 py-2.5 text-xs text-violet-900 dark:border-violet-800/60 dark:bg-violet-950/30 dark:text-violet-200"
        >
          {{ t('giftWallet.lottery.scheduledHint') }}
        </div>
        <div class="grid gap-3 sm:grid-cols-3 lg:grid-cols-6">
          <div>
            <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">{{ t('giftWallet.lottery.fields.drawMode') }}</label>
            <select v-model="form.draw_mode" :disabled="Boolean(editingId && editingStatus !== 'draft')" class="input w-full text-sm" @change="onDrawModeChanged">
              <option value="instant">{{ t('giftWallet.lottery.drawMode.instant') }}</option>
              <option value="scheduled">{{ t('giftWallet.lottery.drawMode.scheduled') }}</option>
            </select>
          </div>
          <div>
            <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">{{ t('giftWallet.lottery.fields.lotteryMode') }}</label>
            <select v-model="form.lottery_mode" class="input w-full text-sm">
              <option value="no_threshold">{{ t('giftWallet.lottery.mode.no_threshold') }}</option>
              <option value="task_threshold">{{ t('giftWallet.lottery.mode.task_threshold') }}</option>
            </select>
          </div>
          <div v-if="form.draw_mode !== 'scheduled' && form.lottery_mode === 'no_threshold'">
            <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">{{ t('giftWallet.lottery.fields.drawLimitMode') }}</label>
            <select v-model="form.draw_limit_mode" class="input w-full text-sm">
              <option value="campaign_total">{{ t('giftWallet.lottery.poolMode.campaign_total') }}</option>
              <option value="daily">{{ t('giftWallet.lottery.dailyLabel') }}</option>
            </select>
          </div>
          <div v-if="form.draw_mode !== 'scheduled' && form.lottery_mode === 'no_threshold'">
            <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">{{ t('giftWallet.lottery.fields.poolMode') }}</label>
            <select v-model="form.pool_mode" class="input w-full text-sm">
              <option value="campaign_total">{{ t('giftWallet.lottery.poolMode.campaign_total') }}</option>
              <option value="daily_reset">{{ t('giftWallet.lottery.poolMode.daily_reset') }}</option>
            </select>
          </div>
          <div v-if="form.draw_mode !== 'scheduled'">
            <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">{{ t('giftWallet.lottery.fields.maxDraws') }}</label>
            <input v-model.number="form.max_draws_per_period" type="number" min="1" class="input w-full text-sm" />
          </div>
          <div>
            <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">{{ t('giftWallet.lottery.fields.visualStyle') }}</label>
            <select v-model="form.visual_style" class="input w-full text-sm">
              <option v-if="form.draw_mode !== 'scheduled'" value="wheel">{{ t('giftWallet.lottery.visualStyle.wheel') }}</option>
              <option value="cards">{{ t('giftWallet.lottery.visualStyle.cards') }}</option>
              <option value="table">{{ t('giftWallet.lottery.visualStyle.table') }}</option>
            </select>
          </div>
          <div>
            <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">{{ t('giftWallet.lottery.fields.audienceFilter') }}</label>
            <select v-model="form.audience_filter" class="input w-full text-sm">
              <option value="all">{{ t('giftWallet.lottery.audience.all') }}</option>
              <option value="paid_users">{{ t('giftWallet.lottery.audience.paid_users') }}</option>
              <option value="new_users">{{ t('giftWallet.lottery.audience.new_users') }}</option>
            </select>
          </div>
        </div>

        <div v-if="form.lottery_mode === 'task_threshold'" class="grid gap-3 rounded-xl bg-gray-50 p-3 sm:grid-cols-2 lg:grid-cols-4 dark:bg-dark-900">
          <div>
            <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">{{ t('giftWallet.lottery.fields.taskType') }}</label>
            <select v-model="form.task_type" class="input w-full text-sm">
              <option value="invite_activated">{{ t('giftWallet.lottery.taskType.invite_activated') }}</option>
              <option value="first_api_call">{{ t('giftWallet.lottery.taskType.first_api_call') }}</option>
              <option value="active_days">{{ t('giftWallet.lottery.taskType.active_days') }}</option>
              <option value="recharge_spend">{{ t('giftWallet.lottery.taskType.recharge_spend') }}</option>
            </select>
          </div>
          <div>
            <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">{{ t('giftWallet.lottery.fields.taskThreshold') }}</label>
            <input v-model.number="form.task_threshold" type="number" step="0.01" min="0.01" class="input w-full text-sm" />
          </div>
          <div v-if="form.draw_mode !== 'scheduled'">
            <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">{{ t('giftWallet.lottery.fields.taskGrantMode') }}</label>
            <select v-model="form.task_grant_mode" class="input w-full text-sm">
              <option value="step">{{ t('giftWallet.lottery.taskGrantMode.step') }}</option>
              <option value="once">{{ t('giftWallet.lottery.taskGrantMode.once') }}</option>
            </select>
          </div>
          <div v-if="form.draw_mode !== 'scheduled'">
            <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">{{ t('giftWallet.lottery.fields.bufferHours') }}</label>
            <input v-model.number="form.chance_buffer_hours" type="number" min="0" class="input w-full text-sm" />
          </div>
        </div>

        <div class="grid gap-3 sm:grid-cols-2">
          <div>
            <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">{{ t('giftWallet.lottery.fields.giftValidityDays') }}</label>
            <input v-model.number="form.validity_days" type="number" min="0" class="input w-full text-sm" />
          </div>
          <div>
            <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">{{ t('giftWallet.campaigns.fields.totalBudget') }}</label>
            <input v-model="form.totalBudgetStr" type="number" step="0.01" min="0" class="input w-full text-sm" :placeholder="t('giftWallet.campaigns.unlimited')" />
          </div>
        </div>

        <!-- Multi-Type Finite Prize Pool Editor (editable on create or draft status) -->
        <div v-if="!editingId || editingStatus === 'draft'" class="space-y-3 border-t border-gray-100 pt-3 dark:border-dark-700">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div>
              <span class="text-xs font-semibold text-gray-700 dark:text-gray-300">
                {{ t('giftWallet.lottery.adminPrizesTitle') }}
              </span>
              <p v-if="!giftWalletEnabled" class="mt-0.5 text-[11px] text-amber-600 dark:text-amber-400">
                {{ t('giftWallet.lottery.giftWalletDisabledPrizeHint') }}
              </p>
            </div>
            <button type="button" class="btn btn-secondary btn-sm text-xs" @click="addEmptyPrize">
              + {{ t('giftWallet.lottery.addPrize') }}
            </button>
          </div>

          <div
            v-for="(p, idx) in form.prizes"
            :key="p._uid"
            class="space-y-2.5 rounded-xl border border-gray-200 bg-gray-50/50 p-3 dark:border-dark-700 dark:bg-dark-900/50"
          >
            <div class="grid grid-cols-12 items-end gap-2">
              <div class="col-span-12 sm:col-span-4">
                <label class="mb-1 block text-[11px] text-gray-500">{{ t('giftWallet.lottery.prizeName') }}</label>
                <input v-model.trim="p.name" type="text" class="input w-full text-xs" :placeholder="t('giftWallet.lottery.prizeName')" />
              </div>
              <div class="col-span-12 sm:col-span-4">
                <label class="mb-1 block text-[11px] text-gray-500">{{ t('giftWallet.lottery.fields.prizeType') }}</label>
                <select v-model="p.prize_type" class="input w-full text-xs" @change="onPrizeTypeChanged(p)">
                  <option value="main_balance">{{ t('giftWallet.lottery.prizeTypes.main_balance') }}</option>
                  <option value="redeem_code">{{ t('giftWallet.lottery.prizeTypes.redeem_code') }}</option>
                  <option value="external_item_pool">{{ t('giftWallet.lottery.prizeTypes.external_item_pool') }}</option>
                  <option value="subscription">{{ t('giftWallet.lottery.prizeTypes.subscription') }}</option>
                  <option value="gift_wallet" :disabled="!giftWalletEnabled">
                    {{ t('giftWallet.lottery.prizeTypes.gift_wallet') }}{{ !giftWalletEnabled ? ` (${t('giftWallet.lottery.needGiftWallet')})` : '' }}
                  </option>
                  <option value="manual_fulfill">{{ t('giftWallet.lottery.prizeTypes.manual_fulfill') }}</option>
                  <option v-if="form.draw_mode !== 'scheduled'" value="none">{{ t('giftWallet.lottery.prizeTypes.none') }}</option>
                </select>
              </div>
              <div class="col-span-6 sm:col-span-2">
                <label class="mb-1 block text-[11px] text-gray-500">{{ t('giftWallet.lottery.fields.initialStock') }}</label>
                <input v-model.number="p.initial_stock" type="number" min="1" class="input w-full text-xs" />
              </div>
              <div class="col-span-4 sm:col-span-1 text-right font-mono text-xs text-gray-500 pb-2">
                {{ form.draw_mode === 'scheduled' ? t('giftWallet.lottery.prizeQuantityUnit', { count: p.initial_stock || 0 }) : prizeProbPreview(p.initial_stock) }}
              </div>
              <div class="col-span-2 sm:col-span-1 text-right pb-1.5">
                <button type="button" class="text-xs text-red-600 hover:underline dark:text-red-400" @click="form.prizes.splice(idx, 1)">
                  {{ t('common.delete') }}
                </button>
              </div>
            </div>

            <!-- Type-specific config fields -->
            <div v-if="p.prize_type === 'gift_wallet' || p.prize_type === 'main_balance'" class="grid gap-2 sm:grid-cols-3">
              <div>
                <label class="mb-1 block text-[11px] text-gray-500">{{ t('giftWallet.lottery.fields.amountUSD') }}</label>
                <input v-model.number="p.amount_usd" type="number" step="0.01" min="0.01" class="input w-full text-xs" />
              </div>
            </div>

            <div v-else-if="p.prize_type === 'redeem_code'" class="space-y-2">
              <div class="grid gap-2 sm:grid-cols-4">
                <div>
                  <label class="mb-1 block text-[11px] text-gray-500">{{ t('giftWallet.lottery.fields.redeemMode') }}</label>
                  <select v-model="p.prize_config.redeem_mode" class="input w-full text-xs">
                    <option value="auto_generate">{{ t('giftWallet.lottery.redeemMode.auto_generate') }}</option>
                    <option value="pool">{{ t('giftWallet.lottery.redeemMode.pool') }}</option>
                  </select>
                </div>
                <template v-if="p.prize_config.redeem_mode === 'auto_generate'">
                  <div>
                    <label class="mb-1 block text-[11px] text-gray-500">{{ t('giftWallet.lottery.fields.redeemType') }}</label>
                    <select v-model="p.prize_config.redeem_type" class="input w-full text-xs">
                      <option value="balance">{{ t('giftWallet.lottery.redeemType.balance') }}</option>
                      <option value="subscription">{{ t('giftWallet.lottery.redeemType.subscription') }}</option>
                      <option value="concurrency">{{ t('giftWallet.lottery.redeemType.concurrency') }}</option>
                      <option value="invitation">{{ t('giftWallet.lottery.redeemType.invitation') }}</option>
                    </select>
                  </div>
                  <div v-if="p.prize_config.redeem_type === 'balance' || p.prize_config.redeem_type === 'concurrency'">
                    <label class="mb-1 block text-[11px] text-gray-500">
                      {{ p.prize_config.redeem_type === 'balance' ? t('giftWallet.lottery.fields.singleCodeAmount') : t('giftWallet.lottery.fields.concurrencyDelta') }}
                    </label>
                    <input v-model.number="p.prize_config.redeem_value" type="number" step="0.01" min="0.01" class="input w-full text-xs" />
                  </div>
                  <div v-if="p.prize_config.redeem_type === 'subscription'">
                    <label class="mb-1 block text-[11px] text-gray-500">{{ t('giftWallet.lottery.fields.subscriptionGroup') }}</label>
                    <select v-model.number="p.prize_config.group_id" class="input w-full text-xs">
                      <option :value="undefined" disabled>{{ t('giftWallet.lottery.fields.selectSubscriptionGroup') }}</option>
                      <option v-for="g in subscriptionGroups" :key="g.id" :value="g.id">{{ g.name }} (#{{ g.id }})</option>
                    </select>
                  </div>
                  <div v-if="p.prize_config.redeem_type === 'subscription'">
                    <label class="mb-1 block text-[11px] text-gray-500">{{ t('giftWallet.lottery.fields.subscriptionDays') }}</label>
                    <input v-model.number="p.prize_config.validity_days" type="number" min="1" class="input w-full text-xs" />
                  </div>
                  <div>
                    <label class="mb-1 block text-[11px] text-gray-500">{{ t('giftWallet.lottery.fields.codeCountPerWin') }}</label>
                    <input v-model.number="p.prize_config.code_count" type="number" min="1" max="50" class="input w-full text-xs" />
                  </div>
                  <div>
                    <label class="mb-1 block text-[11px] text-gray-500">{{ t('giftWallet.lottery.fields.codeExpiresDays') }}</label>
                    <input v-model.number="p.prize_config.code_expires_days" type="number" min="0" class="input w-full text-xs" />
                  </div>
                </template>
                <template v-else>
                  <div>
                    <label class="mb-1 block text-[11px] text-gray-500">{{ t('giftWallet.lottery.fields.itemsPerWin') }}</label>
                    <input v-model.number="p.prize_config.items_per_win" type="number" min="1" max="50" class="input w-full text-xs" />
                  </div>
                </template>
              </div>
              <div v-if="p.prize_config.redeem_mode === 'pool'">
                <label class="mb-1 block text-[11px] text-gray-500">{{ t('giftWallet.lottery.fields.initialPoolLines') }}</label>
                <textarea
                  v-model="p.raw_pool_lines"
                  rows="3"
                  class="input w-full font-mono text-xs"
                  :placeholder="t('giftWallet.lottery.fields.poolLinesPlaceholder')"
                />
              </div>
            </div>

            <div v-else-if="p.prize_type === 'external_item_pool'" class="space-y-2">
              <div class="grid gap-2 sm:grid-cols-3">
                <div>
                  <label class="mb-1 block text-[11px] text-gray-500">{{ t('giftWallet.lottery.fields.itemsPerWin') }}</label>
                  <input v-model.number="p.prize_config.items_per_win" type="number" min="1" max="50" class="input w-full text-xs" />
                </div>
              </div>
              <div>
                <label class="mb-1 block text-[11px] text-gray-500">{{ t('giftWallet.lottery.fields.initialPoolLines') }}</label>
                <textarea
                  v-model="p.raw_pool_lines"
                  rows="3"
                  class="input w-full font-mono text-xs"
                  :placeholder="t('giftWallet.lottery.fields.accountLinesPlaceholder')"
                />
              </div>
            </div>

            <div v-else-if="p.prize_type === 'subscription'" class="grid gap-2 sm:grid-cols-3">
              <div>
                <label class="mb-1 block text-[11px] text-gray-500">{{ t('giftWallet.lottery.fields.subscriptionGroup') }}</label>
                <select v-model.number="p.prize_config.group_id" class="input w-full text-xs">
                  <option :value="undefined" disabled>{{ t('giftWallet.lottery.fields.selectSubscriptionGroup') }}</option>
                  <option v-for="g in subscriptionGroups" :key="g.id" :value="g.id">{{ g.name }} (#{{ g.id }})</option>
                </select>
              </div>
              <div>
                <label class="mb-1 block text-[11px] text-gray-500">{{ t('giftWallet.lottery.fields.subscriptionDays') }}</label>
                <input v-model.number="p.prize_config.validity_days" type="number" min="1" class="input w-full text-xs" />
              </div>
            </div>

            <div v-else-if="p.prize_type === 'manual_fulfill'">
              <label class="mb-1 block text-[11px] text-gray-500">{{ t('giftWallet.lottery.fields.manualInstructions') }}</label>
              <input
                v-model.trim="p.prize_config.instructions"
                type="text"
                class="input w-full text-xs"
                :placeholder="t('giftWallet.lottery.fields.manualInstructionsPlaceholder')"
              />
            </div>
          </div>
        </div>
        <p v-else class="text-xs text-gray-500 dark:text-dark-400">
          {{ t('giftWallet.lottery.nonDraftPrizeEditHint') }}
        </p>

        <div class="flex justify-end gap-2 pt-2">
          <button type="button" class="btn btn-secondary btn-sm" @click="modalOpen = false">{{ t('common.cancel') }}</button>
          <button type="button" class="btn btn-primary btn-sm" :disabled="saving" @click="saveLottery">
            {{ saving ? t('common.saving') : t('common.save') }}
          </button>
        </div>
      </div>
    </BaseDialog>

    <!-- Prize Pool, Restock & Code/Account Inventory Modal -->
    <BaseDialog
      :show="Boolean(prizeManagerLottery)"
      :title="prizeManagerLottery ? `${t('giftWallet.lottery.managePrizesTitle')} · ${prizeManagerLottery.name}` : ''"
      width="extra-wide"
      @close="prizeManagerLottery = null"
    >
      <div v-if="prizeManagerLottery" class="space-y-4">
        <p class="text-xs text-gray-500 dark:text-dark-400">
          {{ t('giftWallet.lottery.restockHint') }}
        </p>
        <div class="overflow-x-auto rounded-xl border border-gray-200 dark:border-dark-700">
          <table class="min-w-full text-xs">
            <thead>
              <tr class="border-b border-gray-200 bg-gray-50 text-left text-gray-500 dark:border-dark-700 dark:bg-dark-900">
                <th class="px-3 py-2">{{ t('giftWallet.lottery.prizeName') }}</th>
                <th class="px-3 py-2">{{ t('giftWallet.lottery.fields.prizeType') }}</th>
                <th class="px-3 py-2 text-right">{{ t('giftWallet.lottery.initialProb') }}</th>
                <th class="px-3 py-2 text-right">{{ t('giftWallet.lottery.poolStockCol') }}</th>
                <th class="px-3 py-2 text-right">{{ t('giftWallet.lottery.itemPoolCol') }}</th>
                <th class="px-3 py-2 text-right">{{ t('giftWallet.admin.columns.actions') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="p in prizeManagerLottery.prizes" :key="p.id" class="border-b border-gray-100 last:border-b-0 dark:border-dark-700">
                <td class="px-3 py-2.5 font-medium text-gray-900 dark:text-white">{{ p.name }}</td>
                <td class="px-3 py-2.5 text-gray-600 dark:text-gray-300">{{ formatPrizeType(p.prize_type) }}</td>
                <td class="px-3 py-2.5 text-right font-mono">{{ (p.initial_probability * 100).toFixed(1) }}%</td>
                <td class="px-3 py-2.5 text-right font-mono">{{ p.remaining_stock }} / {{ p.initial_stock }}</td>
                <td class="px-3 py-2.5 text-right font-mono">
                  <span v-if="isPoolPrize(p)" :class="p.available_pool_items < (p.prize_config?.items_per_win || 1) ? 'text-red-600 font-semibold' : 'text-emerald-600'">
                    {{ p.available_pool_items }}
                  </span>
                  <span v-else class="text-gray-400">-</span>
                </td>
                <td class="px-3 py-2.5 text-right">
                  <div class="flex flex-wrap items-center justify-end gap-1.5">
                    <template v-if="prizeManagerLottery.status !== 'ended'">
                      <input
                        v-model.number="restockDeltas[p.id]"
                        type="number"
                        min="1"
                        class="input w-20 py-1 text-xs font-mono"
                        placeholder="+10"
                      />
                      <button
                        type="button"
                        class="btn btn-secondary btn-sm text-xs"
                        :disabled="restockingPrizeId === p.id"
                        @click="submitRestock(prizeManagerLottery.id, p.id)"
                      >
                        {{ t('giftWallet.lottery.restockBtn') }}
                      </button>
                    </template>
                    <button
                      v-if="isPoolPrize(p)"
                      type="button"
                      class="btn btn-primary btn-sm text-xs"
                      @click="openPoolItemsModal(prizeManagerLottery, p)"
                    >
                      {{ t('giftWallet.lottery.managePoolBtn') }}
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </BaseDialog>

    <!-- Prize Item Pool (Multiple Redeem Codes / External Accounts / CDKeys) Modal -->
    <BaseDialog
      :show="Boolean(poolModalTarget)"
      :title="poolModalTarget ? `${t('giftWallet.lottery.poolModalTitle')} · ${poolModalTarget.prize.name}` : ''"
      width="extra-wide"
      @close="poolModalTarget = null"
    >
      <div v-if="poolModalTarget" class="space-y-4 text-xs">
        <div class="space-y-2 rounded-xl border border-gray-200 bg-gray-50/70 p-3.5 dark:border-dark-700 dark:bg-dark-900/50">
          <label class="block font-semibold text-gray-800 dark:text-gray-200">
            {{ t('giftWallet.lottery.importPoolTitle') }}
          </label>
          <textarea
            v-model="poolImportText"
            rows="4"
            class="input w-full font-mono text-xs"
            :placeholder="t('giftWallet.lottery.fields.accountLinesPlaceholder')"
          />
          <div class="flex flex-wrap items-center justify-between gap-2">
            <label class="flex cursor-pointer items-center gap-2 text-gray-700 dark:text-gray-300">
              <input v-model="poolImportSyncStock" type="checkbox" class="h-4 w-4 rounded" />
              {{ t('giftWallet.lottery.syncStockOnImport') }}
            </label>
            <button type="button" class="btn btn-primary btn-sm text-xs" :disabled="poolImporting || !poolImportText.trim()" @click="submitPoolImport">
              {{ poolImporting ? t('common.saving') : t('giftWallet.lottery.importBtn') }}
            </button>
          </div>
        </div>

        <div class="flex flex-wrap items-center justify-between gap-2">
          <select v-model="poolStatusFilter" class="input w-36 text-xs" @change="loadPoolItems(1)">
            <option value="">{{ t('common.all') }}</option>
            <option value="available">{{ t('giftWallet.lottery.itemStatus.available') }}</option>
            <option value="assigned">{{ t('giftWallet.lottery.itemStatus.assigned') }}</option>
          </select>
          <span class="text-gray-500">{{ t('giftWallet.lottery.poolTotalCount', { count: poolTotal }) }}</span>
        </div>

        <div class="max-h-72 overflow-auto rounded-xl border border-gray-200 dark:border-dark-700">
          <table class="min-w-full text-xs">
            <thead>
              <tr class="border-b border-gray-200 bg-gray-50 text-left text-gray-500 dark:border-dark-700 dark:bg-dark-900">
                <th class="px-3 py-2">ID</th>
                <th class="px-3 py-2">{{ t('giftWallet.lottery.itemLabelCol') }}</th>
                <th class="px-3 py-2">{{ t('giftWallet.lottery.itemPayloadCol') }}</th>
                <th class="px-3 py-2">{{ t('giftWallet.admin.columns.status') }}</th>
                <th class="px-3 py-2">{{ t('giftWallet.lottery.assignedToCol') }}</th>
                <th class="px-3 py-2 text-right">{{ t('giftWallet.admin.columns.actions') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-if="poolLoading">
                <td colspan="6" class="py-6 text-center"><LoadingSpinner /></td>
              </tr>
              <tr v-else-if="!poolItems.length">
                <td colspan="6" class="py-6 text-center text-gray-500">{{ t('common.noData') }}</td>
              </tr>
              <tr v-for="it in poolItems" v-else :key="it.id" class="border-b border-gray-100 last:border-b-0 dark:border-dark-700">
                <td class="px-3 py-2 font-mono">#{{ it.id }}</td>
                <td class="px-3 py-2 text-gray-700 dark:text-gray-300">{{ it.item_label || '-' }}</td>
                <td class="px-3 py-2 font-mono text-gray-900 dark:text-white break-all max-w-xs">{{ it.item_payload }}</td>
                <td class="px-3 py-2">
                  <span
                    class="rounded-full px-2 py-0.5 text-[10px] font-medium"
                    :class="it.status === 'available' ? 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/40 dark:text-emerald-300' : 'bg-gray-200 text-gray-600 dark:bg-dark-700 dark:text-gray-300'"
                  >
                    {{ formatItemStatus(it.status) }}
                  </span>
                </td>
                <td class="px-3 py-2 text-gray-500">
                  <span v-if="it.assigned_user_id">#{{ it.assigned_user_id }} {{ it.assigned_user_email }}</span>
                  <span v-else>-</span>
                </td>
                <td class="px-3 py-2 text-right">
                  <button
                    v-if="it.status === 'available'"
                    type="button"
                    class="text-red-600 hover:underline dark:text-red-400"
                    @click="removePoolItem(it.id)"
                  >
                    {{ t('common.delete') }}
                  </button>
                  <span v-else class="text-gray-400">-</span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <Pagination
          v-if="poolTotal > 0"
          :total="poolTotal"
          :page="poolPage"
          :page-size="poolPageSize"
          @update:page="loadPoolItems"
          @update:page-size="(s) => { poolPageSize = s; loadPoolItems(1) }"
        />
      </div>
    </BaseDialog>

    <!-- Manual Fulfillment Modal -->
    <BaseDialog
      :show="Boolean(fulfillTarget)"
      :title="fulfillTarget ? `${t('giftWallet.lottery.fulfillModalTitle')} · #${fulfillTarget.id}` : ''"
      @close="fulfillTarget = null"
    >
      <div v-if="fulfillTarget" class="space-y-4 text-sm">
        <div class="rounded-lg bg-gray-50 p-3 text-xs dark:bg-dark-900">
          <div><strong>{{ fulfillTarget.prize_name }}</strong> · #{{ fulfillTarget.user_id }} {{ fulfillTarget.user_email }}</div>
          <div v-if="fulfillTarget.fulfillment_payload?.instructions" class="mt-1 text-gray-500">
            {{ fulfillTarget.fulfillment_payload.instructions }}
          </div>
        </div>
        <div>
          <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">{{ t('giftWallet.admin.columns.status') }}</label>
          <select v-model="fulfillForm.status" class="input w-full text-sm">
            <option value="delivered">{{ t('giftWallet.lottery.fulfillmentStatus.delivered') }}</option>
            <option value="cancelled">{{ t('giftWallet.lottery.fulfillmentStatus.cancelled') }}</option>
          </select>
        </div>
        <div>
          <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">{{ t('giftWallet.lottery.fields.deliveredPayload') }}</label>
          <textarea
            v-model="fulfillForm.delivered_payload"
            rows="3"
            class="input w-full font-mono text-xs"
            :placeholder="t('giftWallet.lottery.fields.deliveredPayloadPlaceholder')"
          />
        </div>
        <div>
          <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">{{ t('giftWallet.lottery.fields.fulfillmentNote') }}</label>
          <input v-model.trim="fulfillForm.note" type="text" class="input w-full text-sm" />
        </div>
        <div class="flex justify-end gap-2">
          <button type="button" class="btn btn-secondary btn-sm" @click="fulfillTarget = null">{{ t('common.cancel') }}</button>
          <button type="button" class="btn btn-primary btn-sm" :disabled="fulfilling" @click="submitFulfill">
            {{ fulfilling ? t('common.saving') : t('common.confirm') }}
          </button>
        </div>
      </div>
    </BaseDialog>

    <!-- Scheduled Raffle Entries Modal -->
    <BaseDialog
      :show="Boolean(entriesTarget)"
      :title="entriesTarget ? `${t('giftWallet.lottery.entriesModalTitle')} · ${entriesTarget.name}` : ''"
      width="wide"
      @close="entriesTarget = null"
    >
      <div v-if="entriesTarget" class="space-y-4 text-sm">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <select v-model="entriesStatusFilter" class="input w-40 text-xs" @change="loadEntries(1)">
            <option value="">{{ t('giftWallet.lottery.entriesFilterAll') }}</option>
            <option value="enrolled">{{ t('giftWallet.lottery.entryStatus.enrolled') }}</option>
            <option value="won">{{ t('giftWallet.lottery.entryStatus.won') }}</option>
            <option value="lost">{{ t('giftWallet.lottery.entryStatus.lost') }}</option>
          </select>
          <span class="text-xs text-gray-500">
            {{ t('giftWallet.lottery.poolTotalCount', { count: entriesTotal }) }}
          </span>
        </div>
        <div class="overflow-x-auto">
          <table class="min-w-full text-xs">
            <thead>
              <tr class="border-b border-gray-200 text-left text-gray-500 dark:border-dark-700 dark:text-dark-400">
                <th class="px-2 py-2">#</th>
                <th class="px-2 py-2">{{ t('giftWallet.admin.columns.user') }}</th>
                <th class="px-2 py-2">{{ t('giftWallet.admin.columns.status') }}</th>
                <th class="px-2 py-2">{{ t('giftWallet.lottery.prizeName') }}</th>
                <th class="px-2 py-2">{{ t('giftWallet.admin.columns.createdAt') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-if="entriesLoading">
                <td colspan="5" class="py-6 text-center"><LoadingSpinner /></td>
              </tr>
              <tr v-else-if="!entriesList.length">
                <td colspan="5" class="py-6 text-center text-gray-500">{{ t('common.noData') }}</td>
              </tr>
              <tr v-for="e in entriesList" v-else :key="e.id" class="border-b border-gray-100 dark:border-dark-700">
                <td class="px-2 py-2 font-mono">#{{ e.id }}</td>
                <td class="px-2 py-2">#{{ e.user_id }} {{ e.user_email }}</td>
                <td class="px-2 py-2">
                  <span class="rounded-full px-2 py-0.5 text-[10px] font-medium" :class="entryStatusClass(e.status)">
                    {{ formatEntryStatus(e.status) }}
                  </span>
                </td>
                <td class="px-2 py-2 font-medium text-gray-900 dark:text-white">{{ e.prize_name || '-' }}</td>
                <td class="px-2 py-2 text-gray-500 whitespace-nowrap">{{ formatTime(e.created_at) }}</td>
              </tr>
            </tbody>
          </table>
        </div>
        <Pagination
          v-if="entriesTotal > 0"
          :total="entriesTotal"
          :page="entriesPage"
          :page-size="entriesPageSize"
          @update:page="loadEntries"
          @update:page-size="(s) => { entriesPageSize = s; loadEntries(1) }"
        />
      </div>
    </BaseDialog>

    <!-- Early / Manual Settle Confirmation Dialog -->
    <BaseDialog
      :show="Boolean(settleTarget)"
      :title="t('giftWallet.lottery.settleNowBtn')"
      width="narrow"
      @close="settleTarget = null"
    >
      <div v-if="settleTarget" class="space-y-4 text-sm">
        <p class="text-gray-700 dark:text-gray-300">
          {{
            t('giftWallet.lottery.settleConfirmMsg', {
              name: settleTarget.name,
              count: settleTarget.entry_count || 0
            })
          }}
        </p>
        <div class="flex justify-end gap-2">
          <button type="button" class="btn btn-secondary btn-sm" @click="settleTarget = null">{{ t('common.cancel') }}</button>
          <button type="button" class="btn btn-primary btn-sm" :disabled="settling" @click="confirmSettleNow">
            {{ settling ? t('giftWallet.lottery.drawing') : t('common.confirm') }}
          </button>
        </div>
      </div>
    </BaseDialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import type {
  GiftLotteryCampaign,
  GiftLotteryPrize,
  GiftLotteryPrizeItem,
  GiftLotteryUpsertInput
} from '@/api/admin/giftWallet'
import type { GiftLotteryDrawRecord, GiftLotteryEntry, GiftLotteryPrizeConfig, LotteryPrizeType } from '@/api/giftWallet'
import type { AdminGroup } from '@/types'
import { useAppStore } from '@/stores/app'
import { FeatureFlags, resolveFeatureFlag } from '@/utils/featureFlags'
import { extractApiErrorMessage } from '@/utils/apiError'
import BaseDialog from '@/components/common/BaseDialog.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import Pagination from '@/components/common/Pagination.vue'

interface EditablePrizeRow {
  _uid: number
  id?: number
  name: string
  prize_type: LotteryPrizeType | string
  amount_usd: number
  initial_stock: number
  prize_config: GiftLotteryPrizeConfig
  raw_pool_lines: string
}

const { t } = useI18n()
const appStore = useAppStore()
const giftWalletEnabled = computed(() =>
  resolveFeatureFlag(appStore.cachedPublicSettings, FeatureFlags.giftWallet)
)

const items = ref<GiftLotteryCampaign[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const loading = ref(false)
const statusFilter = ref('')

const allGroups = ref<AdminGroup[]>([])
const subscriptionGroups = computed(() =>
  allGroups.value.filter((g) => g.status === 'active' && g.subscription_type === 'subscription')
)

const totalPendingFulfillments = computed(() =>
  items.value.reduce((acc, l) => acc + (l.pending_fulfillments || 0), 0)
)

async function loadLotteries(p = page.value) {
  page.value = p
  loading.value = true
  try {
    const res = await adminAPI.giftWallet.listLotteries({
      page: page.value,
      page_size: pageSize.value,
      status: statusFilter.value || undefined
    })
    items.value = res.items ?? []
    total.value = res.total ?? 0
    if (prizeManagerLottery.value) {
      const refreshed = items.value.find((x) => x.id === prizeManagerLottery.value?.id)
      if (refreshed) prizeManagerLottery.value = refreshed
    }
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    loading.value = false
  }
}

async function loadGroups() {
  try {
    allGroups.value = (await adminAPI.groups.getAll()) ?? []
  } catch {
    // non-fatal
  }
}

// Draws list
const draws = ref<GiftLotteryDrawRecord[]>([])
const drawsTotal = ref(0)
const drawsPage = ref(1)
const drawsPageSize = ref(20)
const drawsLoading = ref(false)
const drawsFilter = reactive({ lottery_id: '', user_id: '', fulfillment_status: '' })

async function loadDraws(p = drawsPage.value) {
  drawsPage.value = p
  drawsLoading.value = true
  try {
    const res = await adminAPI.giftWallet.listLotteryDraws({
      page: drawsPage.value,
      page_size: drawsPageSize.value,
      lottery_id: drawsFilter.lottery_id ? Number(drawsFilter.lottery_id) : undefined,
      user_id: drawsFilter.user_id ? Number(drawsFilter.user_id) : undefined,
      fulfillment_status: drawsFilter.fulfillment_status || undefined
    })
    draws.value = res.items ?? []
    drawsTotal.value = res.total ?? 0
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    drawsLoading.value = false
  }
}

function filterDrawsByLottery(id: number) {
  drawsFilter.lottery_id = String(id)
  drawsFilter.fulfillment_status = ''
  void loadDraws(1)
}

function filterPendingFulfillments() {
  drawsFilter.lottery_id = ''
  drawsFilter.user_id = ''
  drawsFilter.fulfillment_status = 'pending'
  void loadDraws(1)
}

function filterPendingForLottery(id: number) {
  drawsFilter.lottery_id = String(id)
  drawsFilter.fulfillment_status = 'pending'
  void loadDraws(1)
}

function resetDrawsFilter() {
  drawsFilter.lottery_id = ''
  drawsFilter.user_id = ''
  drawsFilter.fulfillment_status = ''
  void loadDraws(1)
}

// Create / Edit Modal
const modalOpen = ref(false)
const editingId = ref<number | null>(null)
const editingStatus = ref('draft')
const saving = ref(false)
let nextPrizeUid = 1

const form = reactive({
  campaign_key: '',
  name: '',
  description: '',
  lottery_mode: 'no_threshold',
  draw_mode: 'instant',
  startsAtLocal: '',
  endsAtLocal: '',
  draw_limit_mode: 'campaign_total',
  max_draws_per_period: 1,
  pool_mode: 'campaign_total',
  task_type: 'invite_activated',
  task_threshold: 1,
  task_grant_mode: 'step',
  visual_style: 'wheel',
  audience_filter: 'all',
  chance_buffer_hours: 24,
  validity_days: 30,
  totalBudgetStr: '',
  prizes: [] as EditablePrizeRow[]
})

const totalPreviewStock = computed(() =>
  form.prizes.reduce((acc, p) => acc + (Number(p.initial_stock) > 0 ? Number(p.initial_stock) : 0), 0)
)

function prizeProbPreview(stock: number): string {
  if (!totalPreviewStock.value || !stock || stock <= 0) return '0%'
  return `${((stock / totalPreviewStock.value) * 100).toFixed(1)}%`
}

function makePrizeRow(partial: Partial<EditablePrizeRow>): EditablePrizeRow {
  return {
    _uid: nextPrizeUid++,
    id: partial.id,
    name: partial.name ?? '',
    prize_type: partial.prize_type ?? 'main_balance',
    amount_usd: partial.amount_usd ?? 0,
    initial_stock: partial.initial_stock ?? 10,
    prize_config: { ...(partial.prize_config ?? {}) },
    raw_pool_lines: partial.raw_pool_lines ?? ''
  }
}

function addEmptyPrize() {
  form.prizes.push(
    makePrizeRow({
      prize_type: 'redeem_code',
      initial_stock: 10,
      prize_config: { redeem_mode: 'auto_generate', redeem_type: 'balance', redeem_value: 5, code_count: 1, code_expires_days: 30 }
    })
  )
}

function onPrizeTypeChanged(p: EditablePrizeRow) {
  if (p.prize_type === 'none') {
    p.amount_usd = 0
    p.prize_config = {}
  } else if (p.prize_type === 'gift_wallet' || p.prize_type === 'main_balance') {
    if (!p.amount_usd || p.amount_usd <= 0) p.amount_usd = 5
    p.prize_config = {}
  } else if (p.prize_type === 'redeem_code') {
    p.amount_usd = 0
    p.prize_config = {
      redeem_mode: p.prize_config.redeem_mode || 'auto_generate',
      redeem_type: p.prize_config.redeem_type || 'balance',
      redeem_value: p.prize_config.redeem_value || 5,
      code_count: p.prize_config.code_count || 1,
      code_expires_days: p.prize_config.code_expires_days ?? 30,
      items_per_win: p.prize_config.items_per_win || 1,
      validity_days: p.prize_config.validity_days || 30,
      group_id: p.prize_config.group_id
    }
  } else if (p.prize_type === 'external_item_pool') {
    p.amount_usd = 0
    p.prize_config = { items_per_win: p.prize_config.items_per_win || 1 }
  } else if (p.prize_type === 'subscription') {
    p.amount_usd = 0
    p.prize_config = {
      group_id: p.prize_config.group_id ?? subscriptionGroups.value[0]?.id,
      validity_days: p.prize_config.validity_days || 7
    }
  } else if (p.prize_type === 'manual_fulfill') {
    p.amount_usd = 0
    p.prize_config = { instructions: p.prize_config.instructions || '' }
  }
}

function toLocal(iso: string): string {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return ''
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`
}

function onDrawModeChanged() {
  if (form.draw_mode === 'scheduled') {
    if (form.visual_style === 'wheel') form.visual_style = 'cards'
    form.max_draws_per_period = 1
    form.draw_limit_mode = 'campaign_total'
    form.pool_mode = 'campaign_total'
    form.chance_buffer_hours = 0
    form.prizes = form.prizes.filter((p) => p.prize_type !== 'none')
    if (!form.prizes.length) addEmptyPrize()
  }
}

function openCreate() {
  editingId.value = null
  editingStatus.value = 'draft'
  const now = new Date()
  const end = new Date(now.getTime() + 7 * 24 * 3600 * 1000)
  form.campaign_key = `lottery-${now.toISOString().slice(0, 10)}`
  form.name = ''
  form.description = ''
  form.lottery_mode = 'no_threshold'
  form.draw_mode = 'instant'
  form.startsAtLocal = toLocal(now.toISOString())
  form.endsAtLocal = toLocal(end.toISOString())
  form.draw_limit_mode = 'campaign_total'
  form.max_draws_per_period = 1
  form.pool_mode = 'campaign_total'
  form.task_type = 'invite_activated'
  form.task_threshold = 1
  form.task_grant_mode = 'step'
  form.visual_style = 'wheel'
  form.audience_filter = 'all'
  form.chance_buffer_hours = 24
  form.validity_days = 30
  form.totalBudgetStr = ''
  form.prizes = giftWalletEnabled.value
    ? [
        makePrizeRow({ name: '$20 幸运赠金', prize_type: 'gift_wallet', amount_usd: 20, initial_stock: 5 }),
        makePrizeRow({
          name: '余额兑换码礼包 (2张×$5)',
          prize_type: 'redeem_code',
          initial_stock: 15,
          prize_config: { redeem_mode: 'auto_generate', redeem_type: 'balance', redeem_value: 5, code_count: 2, code_expires_days: 30 }
        }),
        makePrizeRow({ name: '$2 现金余额', prize_type: 'main_balance', amount_usd: 2, initial_stock: 30 }),
        makePrizeRow({ name: '谢谢参与', prize_type: 'none', amount_usd: 0, initial_stock: 50 })
      ]
    : [
        makePrizeRow({
          name: '余额兑换码礼包 (2张×$5)',
          prize_type: 'redeem_code',
          initial_stock: 10,
          prize_config: { redeem_mode: 'auto_generate', redeem_type: 'balance', redeem_value: 5, code_count: 2, code_expires_days: 30 }
        }),
        makePrizeRow({ name: '$5 现金余额', prize_type: 'main_balance', amount_usd: 5, initial_stock: 20 }),
        makePrizeRow({ name: '成品账号/卡密池', prize_type: 'external_item_pool', initial_stock: 5, prize_config: { items_per_win: 1 } }),
        makePrizeRow({ name: '谢谢参与', prize_type: 'none', amount_usd: 0, initial_stock: 65 })
      ]
  modalOpen.value = true
}

function openEdit(l: GiftLotteryCampaign) {
  editingId.value = l.id
  editingStatus.value = l.status
  form.campaign_key = l.campaign_key
  form.name = l.name
  form.description = l.description
  form.lottery_mode = l.lottery_mode
  form.draw_mode = l.draw_mode || 'instant'
  form.startsAtLocal = toLocal(l.starts_at)
  form.endsAtLocal = toLocal(l.ends_at)
  form.draw_limit_mode = l.draw_limit_mode
  form.max_draws_per_period = l.max_draws_per_period
  form.pool_mode = l.pool_mode
  form.task_type = l.task_type || 'invite_activated'
  form.task_threshold = l.task_threshold || 1
  form.task_grant_mode = l.task_grant_mode || 'step'
  form.visual_style = l.visual_style || 'wheel'
  form.audience_filter = l.audience_filter || 'all'
  form.chance_buffer_hours = l.chance_buffer_hours
  form.validity_days = l.validity_days
  form.totalBudgetStr = l.total_budget_usd != null ? String(l.total_budget_usd) : ''
  form.prizes = (l.prizes ?? []).map((p) =>
    makePrizeRow({
      id: p.id,
      name: p.name,
      prize_type: p.prize_type || (p.amount_usd > 0 ? 'gift_wallet' : 'none'),
      amount_usd: p.amount_usd,
      initial_stock: p.initial_stock,
      prize_config: { ...(p.prize_config ?? {}) },
      raw_pool_lines: ''
    })
  )
  modalOpen.value = true
}

async function saveLottery() {
  saving.value = true
  try {
    const budgetNum = Number(form.totalBudgetStr)
    const payload: GiftLotteryUpsertInput = {
      campaign_key: form.campaign_key,
      name: form.name,
      description: form.description,
      lottery_mode: form.lottery_mode,
      draw_mode: form.draw_mode,
      starts_at: new Date(form.startsAtLocal).toISOString(),
      ends_at: new Date(form.endsAtLocal).toISOString(),
      draw_limit_mode: form.draw_limit_mode,
      max_draws_per_period: Number(form.max_draws_per_period) || 1,
      pool_mode: form.pool_mode,
      task_type: form.lottery_mode === 'task_threshold' ? form.task_type : '',
      task_threshold: form.lottery_mode === 'task_threshold' ? Number(form.task_threshold) || 1 : 0,
      task_grant_mode: form.lottery_mode === 'task_threshold' ? form.task_grant_mode : 'step',
      visual_style: form.visual_style,
      audience_filter: form.audience_filter,
      chance_buffer_hours: Number(form.chance_buffer_hours) || 0,
      validity_days: Number(form.validity_days) || 0,
      total_budget_usd: form.totalBudgetStr.trim() !== '' && budgetNum > 0 ? budgetNum : null,
      prizes: form.prizes.map((p, idx) => {
        const cfg: GiftLotteryPrizeConfig = { ...p.prize_config }
        if (cfg.group_id) {
          const foundGroup = subscriptionGroups.value.find((g) => g.id === Number(cfg.group_id))
          if (foundGroup) cfg.group_name = foundGroup.name
        }
        return {
          id: p.id,
          name: p.name,
          prize_type: p.prize_type,
          amount_usd: Number(p.amount_usd) || 0,
          initial_stock: Number(p.initial_stock) || 0,
          sort_order: idx + 1,
          prize_config: cfg,
          raw_pool_lines: p.raw_pool_lines || undefined
        }
      })
    }
    if (editingId.value) {
      await adminAPI.giftWallet.updateLottery(editingId.value, payload)
    } else {
      await adminAPI.giftWallet.createLottery(payload)
    }
    appStore.showSuccess(t('giftWallet.lottery.saved'))
    modalOpen.value = false
    await loadLotteries(page.value)
    void appStore.fetchPublicSettings(true)
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    saving.value = false
  }
}

async function changeStatus(id: number, status: string) {
  try {
    await adminAPI.giftWallet.setLotteryStatus(id, status)
    appStore.showSuccess(t('giftWallet.lottery.statusUpdated'))
    await loadLotteries(page.value)
    void appStore.fetchPublicSettings(true)
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  }
}

// Prize Manager & Restock
const prizeManagerLottery = ref<GiftLotteryCampaign | null>(null)
const restockDeltas = reactive<Record<number, number>>({})
const restockingPrizeId = ref<number | null>(null)

function isPoolPrize(p: GiftLotteryPrize): boolean {
  return p.prize_type === 'external_item_pool' || (p.prize_type === 'redeem_code' && p.prize_config?.redeem_mode === 'pool')
}

function openPrizeManager(l: GiftLotteryCampaign) {
  prizeManagerLottery.value = l
  for (const p of l.prizes ?? []) {
    if (!restockDeltas[p.id]) restockDeltas[p.id] = 10
  }
}

async function submitRestock(lotteryId: number, prizeId: number) {
  const delta = Number(restockDeltas[prizeId])
  if (!Number.isInteger(delta) || delta <= 0) return
  restockingPrizeId.value = prizeId
  try {
    const updated = await adminAPI.giftWallet.restockLotteryPrize(lotteryId, prizeId, delta)
    prizeManagerLottery.value = updated
    appStore.showSuccess(t('giftWallet.lottery.restockSuccess', { delta }))
    await loadLotteries(page.value)
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    restockingPrizeId.value = null
  }
}

// Pool Items Manager
const poolModalTarget = ref<{ lottery: GiftLotteryCampaign; prize: GiftLotteryPrize } | null>(null)
const poolItems = ref<GiftLotteryPrizeItem[]>([])
const poolTotal = ref(0)
const poolPage = ref(1)
const poolPageSize = ref(50)
const poolStatusFilter = ref('')
const poolLoading = ref(false)
const poolImportText = ref('')
const poolImportSyncStock = ref(true)
const poolImporting = ref(false)

function openPoolItemsModal(lottery: GiftLotteryCampaign, prize: GiftLotteryPrize) {
  poolModalTarget.value = { lottery, prize }
  poolImportText.value = ''
  poolImportSyncStock.value = lottery.status !== 'ended'
  poolStatusFilter.value = ''
  void loadPoolItems(1)
}

async function loadPoolItems(p = poolPage.value) {
  if (!poolModalTarget.value) return
  poolPage.value = p
  poolLoading.value = true
  try {
    const res = await adminAPI.giftWallet.listLotteryPrizeItems(
      poolModalTarget.value.lottery.id,
      poolModalTarget.value.prize.id,
      { page: poolPage.value, page_size: poolPageSize.value, status: poolStatusFilter.value || undefined }
    )
    poolItems.value = res.items ?? []
    poolTotal.value = res.total ?? 0
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    poolLoading.value = false
  }
}

async function submitPoolImport() {
  if (!poolModalTarget.value || !poolImportText.value.trim()) return
  poolImporting.value = true
  try {
    const res = await adminAPI.giftWallet.importLotteryPrizeItems(
      poolModalTarget.value.lottery.id,
      poolModalTarget.value.prize.id,
      { raw_lines: poolImportText.value, sync_stock: poolImportSyncStock.value }
    )
    appStore.showSuccess(t('giftWallet.lottery.importSuccess', { count: res.imported_count, stock: res.stock_added }))
    poolImportText.value = ''
    await Promise.all([loadPoolItems(1), loadLotteries(page.value)])
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    poolImporting.value = false
  }
}

async function removePoolItem(itemId: number) {
  if (!poolModalTarget.value) return
  try {
    await adminAPI.giftWallet.deleteLotteryPrizeItem(
      poolModalTarget.value.lottery.id,
      poolModalTarget.value.prize.id,
      itemId
    )
    await Promise.all([loadPoolItems(poolPage.value), loadLotteries(page.value)])
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  }
}

// Manual Fulfillment Modal
const fulfillTarget = ref<GiftLotteryDrawRecord | null>(null)
const fulfilling = ref(false)
const fulfillForm = reactive({
  status: 'delivered' as 'delivered' | 'cancelled',
  delivered_payload: '',
  note: ''
})

function openFulfillModal(d: GiftLotteryDrawRecord) {
  fulfillTarget.value = d
  fulfillForm.status = d.fulfillment_status === 'cancelled' ? 'cancelled' : 'delivered'
  fulfillForm.delivered_payload = d.fulfillment_payload?.delivered_payload || ''
  fulfillForm.note = d.fulfillment_note || ''
}

async function submitFulfill() {
  if (!fulfillTarget.value) return
  fulfilling.value = true
  try {
    await adminAPI.giftWallet.fulfillLotteryDraw(fulfillTarget.value.id, {
      status: fulfillForm.status,
      delivered_payload: fulfillForm.delivered_payload,
      note: fulfillForm.note
    })
    appStore.showSuccess(t('giftWallet.lottery.fulfillSuccess'))
    fulfillTarget.value = null
    await Promise.all([loadDraws(drawsPage.value), loadLotteries(page.value)])
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    fulfilling.value = false
  }
}

// Scheduled Raffle Entries Modal & Early Settle
const entriesTarget = ref<GiftLotteryCampaign | null>(null)
const entriesList = ref<GiftLotteryEntry[]>([])
const entriesTotal = ref(0)
const entriesPage = ref(1)
const entriesPageSize = ref(50)
const entriesStatusFilter = ref('')
const entriesLoading = ref(false)
const settleTarget = ref<GiftLotteryCampaign | null>(null)
const settling = ref(false)

function openEntriesModal(l: GiftLotteryCampaign) {
  entriesTarget.value = l
  entriesStatusFilter.value = ''
  void loadEntries(1)
}

async function loadEntries(p = entriesPage.value) {
  if (!entriesTarget.value) return
  entriesPage.value = p
  entriesLoading.value = true
  try {
    const res = await adminAPI.giftWallet.listLotteryEntries(entriesTarget.value.id, {
      page: entriesPage.value,
      page_size: entriesPageSize.value,
      status: entriesStatusFilter.value || undefined
    })
    entriesList.value = res.items ?? []
    entriesTotal.value = res.total ?? 0
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    entriesLoading.value = false
  }
}

async function confirmSettleNow() {
  if (!settleTarget.value) return
  settling.value = true
  try {
    const res = await adminAPI.giftWallet.settleLottery(settleTarget.value.id)
    appStore.showSuccess(
      t('giftWallet.lottery.settleSuccess', {
        entries: res.total_entries,
        winners: res.winner_count
      })
    )
    settleTarget.value = null
    await Promise.all([loadLotteries(page.value), loadDraws(1)])
    void appStore.fetchPublicSettings(true)
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    settling.value = false
  }
}

function effectiveStatus(l: GiftLotteryCampaign): string {
  if (l.status === 'active') {
    const starts = new Date(l.starts_at).getTime()
    if (Number.isFinite(starts) && starts > Date.now()) return 'upcoming'
  }
  return l.status
}

function formatDrawModeShort(dm?: string): string {
  return dm === 'scheduled' ? t('giftWallet.lottery.drawModeShort.scheduled') : t('giftWallet.lottery.drawModeShort.instant')
}

function formatEntryStatus(s: string): string {
  return ['enrolled', 'won', 'lost'].includes(s) ? t(`giftWallet.lottery.entryStatus.${s}`) : s
}

function entryStatusClass(s: string): string {
  switch (s) {
    case 'won':
      return 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/40 dark:text-emerald-300'
    case 'lost':
      return 'bg-gray-200 text-gray-600 dark:bg-dark-700 dark:text-gray-400'
    default:
      return 'bg-violet-100 text-violet-700 dark:bg-violet-900/40 dark:text-violet-300'
  }
}

// Formatters
function fmt(v: number): string {
  return Number.isFinite(v) ? v.toFixed(2) : '0.00'
}
function formatTime(iso: string): string {
  const d = new Date(iso)
  return Number.isNaN(d.getTime()) ? iso : d.toLocaleString()
}
function formatMode(m: string): string {
  return ['no_threshold', 'task_threshold'].includes(m) ? t(`giftWallet.lottery.mode.${m}`) : m
}
function formatDrawLimit(m: string, c: number): string {
  return ['campaign_total', 'daily'].includes(m) ? t(`giftWallet.lottery.drawLimitMode.${m}`, { count: c }) : `${m} ${c}`
}
function formatPoolMode(m: string): string {
  return ['campaign_total', 'daily_reset'].includes(m) ? t(`giftWallet.lottery.poolMode.${m}`) : m
}
function formatTaskType(tt: string): string {
  return ['invite_activated', 'first_api_call', 'active_days', 'recharge_spend'].includes(tt)
    ? t(`giftWallet.lottery.taskType.${tt}`)
    : tt
}
function formatTaskGrantMode(gm: string): string {
  return ['step', 'once'].includes(gm) ? t(`giftWallet.lottery.taskGrantMode.${gm}`) : gm
}
function formatVisualStyle(vs: string): string {
  return ['wheel', 'cards', 'table'].includes(vs) ? t(`giftWallet.lottery.visualStyle.${vs}`) : vs
}
function formatAudience(af: string): string {
  return ['all', 'paid_users', 'new_users'].includes(af) ? t(`giftWallet.lottery.audience.${af}`) : af
}
function formatPrizeType(pt: string): string {
  const valid = ['gift_wallet', 'main_balance', 'redeem_code', 'external_item_pool', 'subscription', 'manual_fulfill', 'none']
  return valid.includes(pt) ? t(`giftWallet.lottery.prizeTypes.${pt}`) : pt
}
function formatStatus(s: string): string {
  return ['draft', 'upcoming', 'active', 'paused', 'ended'].includes(s) ? t(`giftWallet.campaigns.status.${s}`) : s
}
function formatItemStatus(s: string): string {
  return ['available', 'assigned', 'voided'].includes(s) ? t(`giftWallet.lottery.itemStatus.${s}`) : s
}
function formatFulfillmentStatus(s: string): string {
  return ['delivered', 'pending', 'cancelled'].includes(s) ? t(`giftWallet.lottery.fulfillmentStatus.${s}`) : s
}
function uniquePrizeTypes(l: GiftLotteryCampaign): string[] {
  const set = new Set<string>()
  for (const p of l.prizes ?? []) {
    const pt = p.prize_type || (p.amount_usd > 0 ? 'gift_wallet' : 'none')
    if (pt !== 'none') set.add(pt)
  }
  return Array.from(set)
}
function summarizeDrawDelivery(d: GiftLotteryDrawRecord): string {
  if (!d.won) return '-'
  const p = d.fulfillment_payload || {}
  switch (d.prize_type) {
    case 'gift_wallet':
    case 'main_balance':
      return `$${fmt(d.amount_usd)}`
    case 'redeem_code':
      return p.codes?.length ? `${p.codes.length} code(s): ${p.codes[0]}${p.codes.length > 1 ? '…' : ''}` : '-'
    case 'external_item_pool':
      return p.items?.length ? `${p.items.length} item(s)` : '-'
    case 'subscription':
      return `${p.group_name || `#${p.group_id ?? ''}`} (${p.validity_days || 0}d)`
    case 'manual_fulfill':
      return p.delivered_payload ? p.delivered_payload.slice(0, 40) : t('giftWallet.lottery.awaitingManual')
    default:
      return d.amount_usd > 0 ? `$${fmt(d.amount_usd)}` : '-'
  }
}
function statusClass(s: string): string {
  switch (s) {
    case 'active':
      return 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/40 dark:text-emerald-300'
    case 'upcoming':
      return 'bg-indigo-100 text-indigo-700 dark:bg-indigo-900/40 dark:text-indigo-300'
    case 'paused':
      return 'bg-amber-100 text-amber-800 dark:bg-amber-900/40 dark:text-amber-200'
    case 'ended':
      return 'bg-gray-200 text-gray-600 dark:bg-dark-700 dark:text-gray-400'
    default:
      return 'bg-blue-100 text-blue-700 dark:bg-blue-900/40 dark:text-blue-300'
  }
}
function fulfillmentStatusClass(s: string): string {
  switch (s) {
    case 'pending':
      return 'bg-amber-100 text-amber-800 dark:bg-amber-900/40 dark:text-amber-200'
    case 'cancelled':
      return 'bg-red-100 text-red-700 dark:bg-red-900/40 dark:text-red-300'
    default:
      return 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/40 dark:text-emerald-300'
  }
}

onMounted(() => {
  void Promise.all([loadLotteries(1), loadDraws(1), loadGroups()])
})
</script>
