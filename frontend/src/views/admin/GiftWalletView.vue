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

      <!-- Tab 1: Config & Multipliers -->
      <div v-if="activeTab === 'config'" class="space-y-6">
        <div
          v-if="holders"
          class="rounded-xl border border-amber-200 bg-amber-50/70 px-4 py-3 text-sm text-amber-900 dark:border-amber-800/60 dark:bg-amber-950/30 dark:text-amber-200"
        >
          {{
            t('giftWallet.admin.holdersSummary', {
              users: holders.active_user_count,
              lots: holders.active_lot_count,
              amount: formatMoney(holders.total_available)
            })
          }}
        </div>

        <div class="card p-6">
          <div v-if="configLoading" class="flex justify-center py-12">
            <LoadingSpinner />
          </div>
          <div v-else class="space-y-6">
            <!-- Switches -->
            <div class="grid gap-4 md:grid-cols-3">
              <label
                class="flex cursor-pointer items-center justify-between rounded-xl border border-gray-200 p-4 dark:border-dark-700"
              >
                <span class="text-sm font-medium text-gray-900 dark:text-white">
                  {{ t('giftWallet.admin.enableWallet') }}
                </span>
                <input v-model="configForm.enabled" type="checkbox" class="h-4 w-4 rounded" />
              </label>

              <label
                class="flex cursor-pointer items-center justify-between rounded-xl border border-gray-200 p-4 dark:border-dark-700"
              >
                <span class="text-sm font-medium text-gray-900 dark:text-white">
                  {{ t('giftWallet.admin.enableGrant') }}
                </span>
                <input v-model="configForm.grant_enabled" type="checkbox" class="h-4 w-4 rounded" />
              </label>

              <label
                class="flex cursor-pointer items-center justify-between rounded-xl border border-gray-200 p-4 dark:border-dark-700"
              >
                <span class="text-sm font-medium text-gray-900 dark:text-white">
                  {{ t('giftWallet.admin.enableConsume') }}
                </span>
                <input v-model="configForm.consume_enabled" type="checkbox" class="h-4 w-4 rounded" />
              </label>
            </div>

            <!-- Core numeric policy -->
            <div class="grid gap-4 md:grid-cols-3">
              <div>
                <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">
                  {{ t('giftWallet.admin.defaultMultiplier') }}
                </label>
                <input
                  v-model.number="configForm.default_multiplier"
                  type="number"
                  step="0.1"
                  min="0.01"
                  class="input w-full"
                />
              </div>

              <div>
                <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">
                  {{ t('giftWallet.admin.defaultValidityDays') }}
                </label>
                <input
                  v-model.number="configForm.default_validity_days"
                  type="number"
                  step="1"
                  min="0"
                  class="input w-full"
                />
              </div>

              <div>
                <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">
                  {{ t('giftWallet.admin.maxOverdraftUSD') }}
                </label>
                <input
                  v-model.number="configForm.max_overdraft_usd"
                  type="number"
                  step="0.5"
                  min="0"
                  class="input w-full"
                />
                <p class="mt-1 text-xs text-gray-400 dark:text-dark-400">
                  {{ t('giftWallet.admin.maxOverdraftHint') }}
                </p>
              </div>
            </div>

            <!-- Platform multipliers -->
            <div class="space-y-3 border-t border-gray-100 pt-5 dark:border-dark-700">
              <h3 class="text-sm font-semibold text-gray-900 dark:text-white">
                {{ t('giftWallet.admin.platformMultipliers') }}
              </h3>
              <div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
                <div
                  v-for="opt in CONCRETE_PLATFORM_OPTIONS"
                  :key="opt.value"
                  class="rounded-lg border border-gray-200 p-3 dark:border-dark-700"
                >
                  <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">
                    {{ opt.label }} ({{ opt.value }})
                  </label>
                  <input
                    v-model="platformMultiplierInputs[opt.value]"
                    type="number"
                    step="0.1"
                    min="0.01"
                    class="input w-full text-sm"
                    :placeholder="String(configForm.default_multiplier || 2)"
                  />
                </div>
              </div>
            </div>

            <!-- Allowed single-platform standard groups -->
            <div class="space-y-3 border-t border-gray-100 pt-5 dark:border-dark-700">
              <div>
                <h3 class="text-sm font-semibold text-gray-900 dark:text-white">
                  {{ t('giftWallet.admin.allowedGroups') }}
                </h3>
                <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
                  {{ t('giftWallet.admin.allowedGroupsHint') }}
                </p>
              </div>

              <div v-if="!eligibleCandidateGroups.length" class="rounded-lg border border-dashed border-gray-200 p-6 text-center text-sm text-gray-500 dark:border-dark-700">
                {{ t('giftWallet.noEligibleGroups') }}
              </div>
              <div v-else class="overflow-x-auto rounded-lg border border-gray-200 dark:border-dark-700">
                <table class="min-w-full text-sm">
                  <thead>
                    <tr class="border-b border-gray-200 bg-gray-50 text-left text-xs text-gray-500 dark:border-dark-700 dark:bg-dark-900/50 dark:text-dark-400">
                      <th class="px-3 py-2 w-12"></th>
                      <th class="px-3 py-2">{{ t('common.name') }}</th>
                      <th class="px-3 py-2">Platform</th>
                      <th class="px-3 py-2 text-right">Group Rate</th>
                      <th class="px-3 py-2 w-48">{{ t('giftWallet.usageDetail.giftMultiplier') }}</th>
                      <th class="px-3 py-2 text-right">Effective</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr
                      v-for="group in eligibleCandidateGroups"
                      :key="group.id"
                      class="border-b border-gray-100 last:border-b-0 dark:border-dark-700"
                    >
                      <td class="px-3 py-2">
                        <input
                          type="checkbox"
                          class="h-4 w-4 rounded"
                          :checked="configForm.allowed_group_ids.includes(group.id)"
                          @change="toggleAllowedGroup(group.id)"
                        />
                      </td>
                      <td class="px-3 py-2 font-medium text-gray-900 dark:text-white">
                        {{ group.name }}
                        <span class="ml-1 text-xs text-gray-400">#{{ group.id }}</span>
                      </td>
                      <td class="px-3 py-2 text-xs text-gray-600 dark:text-gray-300">
                        {{ group.platform }}
                      </td>
                      <td class="px-3 py-2 text-right text-gray-600 dark:text-gray-300">
                        {{ trimRate(group.rate_multiplier) }}x
                      </td>
                      <td class="px-3 py-2">
                        <input
                          v-model="groupMultiplierInputs[String(group.id)]"
                          type="number"
                          step="0.1"
                          min="0.01"
                          class="input w-full py-1 text-xs"
                          :placeholder="t('giftWallet.admin.groupMultiplierPlaceholder')"
                        />
                      </td>
                      <td class="px-3 py-2 text-right font-medium text-amber-600 dark:text-amber-400">
                        {{ trimRate(effectiveMultiplierForGroup(group)) }}x
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </div>

            <div class="flex justify-end gap-3 border-t border-gray-100 pt-4 dark:border-dark-700">
              <button type="button" class="btn btn-secondary" :disabled="configLoading" @click="loadConfig">
                {{ t('common.refresh') }}
              </button>
              <button type="button" class="btn btn-primary" :disabled="savingConfig" @click="handleSaveClick">
                {{ savingConfig ? t('common.saving') : t('giftWallet.admin.saveConfig') }}
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- Tab 2: Lots & Manual Ops -->
      <div v-else-if="activeTab === 'lots'" class="space-y-6">
        <div class="grid gap-6 lg:grid-cols-2">
          <!-- Manual Grant -->
          <div class="card p-5 space-y-4">
            <h3 class="text-sm font-semibold text-gray-900 dark:text-white">
              {{ t('giftWallet.admin.manualGrantTitle') }}
            </h3>
            <div class="grid gap-3 sm:grid-cols-3">
              <div>
                <label class="mb-1 block text-xs text-gray-600 dark:text-gray-300">
                  {{ t('giftWallet.admin.userId') }}
                </label>
                <input v-model.number="grantForm.user_id" type="number" min="1" class="input w-full" />
              </div>
              <div>
                <label class="mb-1 block text-xs text-gray-600 dark:text-gray-300">
                  {{ t('giftWallet.admin.amount') }}
                </label>
                <input v-model.number="grantForm.amount" type="number" step="0.01" min="0.0001" class="input w-full" />
              </div>
              <div>
                <label class="mb-1 block text-xs text-gray-600 dark:text-gray-300">
                  {{ t('giftWallet.admin.validityDays') }}
                </label>
                <input v-model="grantForm.validity_days" type="number" min="0" class="input w-full" />
              </div>
            </div>
            <div>
              <label class="mb-1 block text-xs text-gray-600 dark:text-gray-300">
                {{ t('giftWallet.admin.reason') }}
              </label>
              <input v-model.trim="grantForm.reason" type="text" class="input w-full" />
            </div>
            <div class="flex justify-end">
              <button
                type="button"
                class="btn btn-primary"
                :disabled="grantSubmitting || !canSubmitGrant"
                @click="submitManualGrant"
              >
                {{ grantSubmitting ? t('common.submitting') : t('giftWallet.admin.submitGrant') }}
              </button>
            </div>
          </div>

          <!-- Batch Extend Expiry -->
          <div class="card p-5 space-y-4">
            <h3 class="text-sm font-semibold text-gray-900 dark:text-white">
              {{ t('giftWallet.admin.batchExtendTitle') }}
            </h3>
            <div class="grid gap-3 sm:grid-cols-2">
              <div>
                <label class="mb-1 block text-xs text-gray-600 dark:text-gray-300">
                  {{ t('giftWallet.admin.extendDays') }}
                </label>
                <input v-model.number="extendForm.extend_days" type="number" min="1" class="input w-full" />
              </div>
              <div>
                <label class="mb-1 block text-xs text-gray-600 dark:text-gray-300">
                  {{ t('giftWallet.admin.campaignIdOptional') }}
                </label>
                <input v-model="extendForm.campaign_id" type="number" min="1" class="input w-full" />
              </div>
            </div>
            <div>
              <label class="mb-1 block text-xs text-gray-600 dark:text-gray-300">
                {{ t('giftWallet.admin.reason') }}
              </label>
              <input v-model.trim="extendForm.reason" type="text" class="input w-full" />
            </div>
            <div class="flex justify-end">
              <button
                type="button"
                class="btn btn-secondary"
                :disabled="extendSubmitting || !canSubmitExtend"
                @click="submitBatchExtend"
              >
                {{ extendSubmitting ? t('common.submitting') : t('giftWallet.admin.submitExtend') }}
              </button>
            </div>
          </div>
        </div>

        <!-- Lots Table -->
        <div class="card p-5 space-y-4">
          <div class="flex flex-wrap items-center gap-3">
            <input
              v-model="lotsFilter.user_id"
              type="number"
              min="1"
              class="input w-36 text-sm"
              :placeholder="t('giftWallet.admin.userId')"
            />
            <select v-model="lotsFilter.source_type" class="input w-40 text-sm">
              <option value="">{{ t('common.all') }} ({{ t('giftWallet.admin.columns.source') }})</option>
              <option value="register">{{ t('giftWallet.sourceType.register') }}</option>
              <option value="invite">{{ t('giftWallet.sourceType.invite') }}</option>
              <option value="lottery">{{ t('giftWallet.sourceType.lottery') }}</option>
              <option value="admin_manual">{{ t('giftWallet.sourceType.admin_manual') }}</option>
            </select>
            <select v-model="lotsFilter.status" class="input w-36 text-sm">
              <option value="">{{ t('common.all') }} ({{ t('giftWallet.admin.columns.status') }})</option>
              <option value="active">{{ t('giftWallet.lotStatus.active') }}</option>
              <option value="exhausted">{{ t('giftWallet.lotStatus.exhausted') }}</option>
              <option value="expired">{{ t('giftWallet.lotStatus.expired') }}</option>
              <option value="reversed">{{ t('giftWallet.lotStatus.reversed') }}</option>
            </select>
            <button type="button" class="btn btn-primary btn-sm" @click="reloadLots(1)">
              {{ t('common.search') }}
            </button>
            <button type="button" class="btn btn-secondary btn-sm" @click="resetLotsFilter">
              {{ t('common.reset') }}
            </button>
          </div>

          <div class="overflow-x-auto">
            <table class="min-w-full text-sm">
              <thead>
                <tr class="border-b border-gray-200 text-left text-xs text-gray-500 dark:border-dark-700 dark:text-dark-400">
                  <th class="px-3 py-2">{{ t('giftWallet.admin.columns.lotId') }}</th>
                  <th class="px-3 py-2">{{ t('giftWallet.admin.columns.user') }}</th>
                  <th class="px-3 py-2">{{ t('giftWallet.admin.columns.source') }}</th>
                  <th class="px-3 py-2 text-right">{{ t('giftWallet.admin.columns.initial') }}</th>
                  <th class="px-3 py-2 text-right">{{ t('giftWallet.admin.columns.remaining') }}</th>
                  <th class="px-3 py-2">{{ t('giftWallet.admin.columns.expiresAt') }}</th>
                  <th class="px-3 py-2">{{ t('giftWallet.admin.columns.status') }}</th>
                  <th class="px-3 py-2">{{ t('giftWallet.admin.columns.reason') }}</th>
                  <th class="px-3 py-2 text-right">{{ t('giftWallet.admin.columns.actions') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-if="lotsLoading">
                  <td colspan="9" class="py-8 text-center"><LoadingSpinner /></td>
                </tr>
                <tr v-else-if="!lots.length">
                  <td colspan="9" class="py-8 text-center text-gray-500">{{ t('giftWallet.noLots') }}</td>
                </tr>
                <tr
                  v-for="lot in lots"
                  v-else
                  :key="lot.id"
                  class="border-b border-gray-100 dark:border-dark-700"
                >
                  <td class="px-3 py-2 font-mono text-xs">#{{ lot.id }}</td>
                  <td class="px-3 py-2">
                    <div class="text-xs font-medium text-gray-900 dark:text-white">#{{ lot.user_id }}</div>
                    <div v-if="lot.user_email" class="text-xs text-gray-400">{{ lot.user_email }}</div>
                  </td>
                  <td class="px-3 py-2 text-xs">{{ formatSourceType(lot.source_type) }}</td>
                  <td class="px-3 py-2 text-right font-mono">${{ formatMoney(lot.initial_amount) }}</td>
                  <td class="px-3 py-2 text-right font-mono font-medium text-amber-600 dark:text-amber-400">
                    ${{ formatMoney(lot.remaining_amount) }}
                  </td>
                  <td class="px-3 py-2 text-xs text-gray-600 dark:text-gray-300">
                    {{ lot.expires_at ? formatDateTime(lot.expires_at) : t('giftWallet.neverExpires') }}
                  </td>
                  <td class="px-3 py-2">
                    <span class="rounded-full px-2 py-0.5 text-xs font-medium" :class="lotStatusBadgeClass(lot.status)">
                      {{ formatLotStatus(lot.status) }}
                    </span>
                  </td>
                  <td class="px-3 py-2 max-w-[200px] truncate text-xs text-gray-500" :title="lot.reason || ''">
                    {{ lot.reason || '-' }}
                  </td>
                  <td class="px-3 py-2 text-right">
                    <button
                      v-if="lot.status === 'active' && lot.remaining_amount > 0"
                      type="button"
                      class="btn btn-secondary btn-sm text-xs text-red-600 hover:text-red-700 dark:text-red-400"
                      @click="openReverseModal(lot)"
                    >
                      {{ t('giftWallet.entryType.reverse') }}
                    </button>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <Pagination
            v-if="lotsTotal > 0"
            :total="lotsTotal"
            :page="lotsPage"
            :page-size="lotsPageSize"
            @update:page="reloadLots"
            @update:page-size="(size) => { lotsPageSize = size; reloadLots(1) }"
          />
        </div>
      </div>

      <!-- Tab 3: Gift Ledger -->
      <div v-else-if="activeTab === 'ledger'" class="card p-5 space-y-4">
        <div class="flex flex-wrap items-center gap-3">
          <input
            v-model="ledgerFilter.user_id"
            type="number"
            min="1"
            class="input w-32 text-sm"
            :placeholder="t('giftWallet.admin.userId')"
          />
          <input
            v-model="ledgerFilter.lot_id"
            type="number"
            min="1"
            class="input w-32 text-sm"
            :placeholder="t('giftWallet.admin.columns.lotId')"
          />
          <select v-model="ledgerFilter.entry_type" class="input w-36 text-sm">
            <option value="">{{ t('common.all') }} ({{ t('giftWallet.admin.columns.entryType') }})</option>
            <option value="grant">{{ t('giftWallet.entryType.grant') }}</option>
            <option value="consume">{{ t('giftWallet.entryType.consume') }}</option>
            <option value="refund">{{ t('giftWallet.entryType.refund') }}</option>
            <option value="reverse">{{ t('giftWallet.entryType.reverse') }}</option>
            <option value="expire">{{ t('giftWallet.entryType.expire') }}</option>
            <option value="extend">{{ t('giftWallet.entryType.extend') }}</option>
          </select>
          <input
            v-model.trim="ledgerFilter.request_id"
            type="text"
            class="input w-48 text-sm"
            :placeholder="t('giftWallet.admin.columns.requestId')"
          />
          <button type="button" class="btn btn-primary btn-sm" @click="reloadLedger(1)">
            {{ t('common.search') }}
          </button>
          <button type="button" class="btn btn-secondary btn-sm" @click="resetLedgerFilter">
            {{ t('common.reset') }}
          </button>
        </div>

        <div class="overflow-x-auto">
          <table class="min-w-full text-sm">
            <thead>
              <tr class="border-b border-gray-200 text-left text-xs text-gray-500 dark:border-dark-700 dark:text-dark-400">
                <th class="px-3 py-2">{{ t('giftWallet.admin.columns.createdAt') }}</th>
                <th class="px-3 py-2">{{ t('giftWallet.admin.columns.user') }}</th>
                <th class="px-3 py-2">{{ t('giftWallet.admin.columns.lotId') }}</th>
                <th class="px-3 py-2">{{ t('giftWallet.admin.columns.entryType') }}</th>
                <th class="px-3 py-2 text-right">{{ t('giftWallet.admin.columns.amount') }}</th>
                <th class="px-3 py-2 text-right">{{ t('giftWallet.admin.columns.afterLot') }}</th>
                <th class="px-3 py-2 text-right">{{ t('giftWallet.admin.columns.multiplier') }}</th>
                <th class="px-3 py-2 text-right">{{ t('giftWallet.admin.columns.offset') }}</th>
                <th class="px-3 py-2">{{ t('giftWallet.admin.columns.requestId') }}</th>
                <th class="px-3 py-2">{{ t('giftWallet.admin.columns.reason') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-if="ledgerLoading">
                <td colspan="10" class="py-8 text-center"><LoadingSpinner /></td>
              </tr>
              <tr v-else-if="!ledger.length">
                <td colspan="10" class="py-8 text-center text-gray-500">{{ t('giftWallet.noLedger') }}</td>
              </tr>
              <tr
                v-for="entry in ledger"
                v-else
                :key="entry.id"
                class="border-b border-gray-100 dark:border-dark-700"
              >
                <td class="px-3 py-2 text-xs text-gray-500 whitespace-nowrap">{{ formatDateTime(entry.created_at) }}</td>
                <td class="px-3 py-2 text-xs">#{{ entry.user_id }}</td>
                <td class="px-3 py-2 font-mono text-xs">#{{ entry.lot_id }}</td>
                <td class="px-3 py-2 text-xs">{{ formatEntryType(entry.entry_type) }}</td>
                <td
                  class="px-3 py-2 text-right font-mono font-medium"
                  :class="entry.amount >= 0 ? 'text-emerald-600 dark:text-emerald-400' : 'text-red-600 dark:text-red-400'"
                >
                  {{ entry.amount >= 0 ? '+' : '' }}${{ formatMoney(entry.amount) }}
                </td>
                <td class="px-3 py-2 text-right font-mono text-xs">${{ formatMoney(entry.balance_after_lot) }}</td>
                <td class="px-3 py-2 text-right text-xs">
                  {{ entry.gift_multiplier ? `${trimRate(entry.gift_multiplier)}x` : '-' }}
                </td>
                <td class="px-3 py-2 text-right font-mono text-xs">
                  {{ entry.gift_offset_cost ? `$${formatMoney(entry.gift_offset_cost)}` : '-' }}
                </td>
                <td class="px-3 py-2 font-mono text-xs max-w-[160px] truncate" :title="entry.request_id || ''">
                  {{ entry.request_id || '-' }}
                </td>
                <td class="px-3 py-2 text-xs text-gray-500 max-w-[180px] truncate" :title="entry.reason || ''">
                  {{ entry.reason || '-' }}
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <Pagination
          v-if="ledgerTotal > 0"
          :total="ledgerTotal"
          :page="ledgerPage"
          :page-size="ledgerPageSize"
          @update:page="reloadLedger"
          @update:page-size="(size) => { ledgerPageSize = size; reloadLedger(1) }"
        />
      </div>

      <!-- Tab 4: Registration Telemetry (Phase 1 Observe-only) -->
      <div v-else-if="activeTab === 'telemetry'" class="space-y-4">
        <div class="rounded-xl border border-blue-200 bg-blue-50/70 px-4 py-3 text-sm text-blue-900 dark:border-blue-800/60 dark:bg-blue-950/30 dark:text-blue-200">
          {{ t('giftWallet.admin.telemetryHint') }}
        </div>

        <div class="card p-5 space-y-4">
          <div class="flex flex-wrap items-center gap-3">
            <input
              v-model.trim="telemetryFilter.flow_id"
              type="text"
              class="input w-48 text-sm"
              :placeholder="t('giftWallet.admin.telemetryFlowId')"
            />
            <input
              v-model.trim="telemetryFilter.event_name"
              type="text"
              class="input w-40 text-sm"
              :placeholder="t('giftWallet.admin.telemetryEvent')"
            />
            <select v-model="telemetryFilter.source" class="input w-32 text-sm">
              <option value="">{{ t('common.all') }}</option>
              <option value="client">client</option>
              <option value="server">server</option>
            </select>
            <input
              v-model.trim="telemetryFilter.client_ip"
              type="text"
              class="input w-40 text-sm"
              :placeholder="t('giftWallet.admin.telemetryIP')"
            />
            <button type="button" class="btn btn-primary btn-sm" @click="reloadTelemetry(1)">
              {{ t('common.search') }}
            </button>
            <button type="button" class="btn btn-secondary btn-sm" @click="resetTelemetryFilter">
              {{ t('common.reset') }}
            </button>
          </div>

          <div class="overflow-x-auto">
            <table class="min-w-full text-sm">
              <thead>
                <tr class="border-b border-gray-200 text-left text-xs text-gray-500 dark:border-dark-700 dark:text-dark-400">
                  <th class="px-3 py-2">{{ t('giftWallet.admin.telemetryTime') }}</th>
                  <th class="px-3 py-2">{{ t('giftWallet.admin.telemetryFlowId') }}</th>
                  <th class="px-3 py-2">{{ t('giftWallet.admin.telemetryEvent') }}</th>
                  <th class="px-3 py-2">{{ t('giftWallet.admin.telemetrySource') }}</th>
                  <th class="px-3 py-2">{{ t('giftWallet.admin.telemetryEntry') }}</th>
                  <th class="px-3 py-2">{{ t('giftWallet.admin.telemetryIP') }}</th>
                  <th class="px-3 py-2">{{ t('giftWallet.admin.telemetryOutcome') }}</th>
                  <th class="px-3 py-2">{{ t('giftWallet.admin.columns.reason') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-if="telemetryLoading">
                  <td colspan="8" class="py-8 text-center"><LoadingSpinner /></td>
                </tr>
                <tr v-else-if="!telemetryEvents.length">
                  <td colspan="8" class="py-8 text-center text-gray-500">{{ t('common.noData') }}</td>
                </tr>
                <tr
                  v-for="ev in telemetryEvents"
                  v-else
                  :key="ev.id"
                  class="border-b border-gray-100 dark:border-dark-700"
                >
                  <td class="px-3 py-2 text-xs text-gray-500 whitespace-nowrap">{{ formatDateTime(ev.created_at) }}</td>
                  <td class="px-3 py-2 font-mono text-xs max-w-[140px] truncate" :title="ev.flow_id">{{ ev.flow_id }}</td>
                  <td class="px-3 py-2 font-mono text-xs">{{ ev.event_name }}</td>
                  <td class="px-3 py-2 text-xs">{{ ev.source }}</td>
                  <td class="px-3 py-2 text-xs">{{ ev.entry_type }}</td>
                  <td class="px-3 py-2 font-mono text-xs">{{ ev.client_ip || '-' }}</td>
                  <td class="px-3 py-2 text-xs">{{ ev.outcome || '-' }}</td>
                  <td class="px-3 py-2 text-xs text-gray-500 max-w-[200px] truncate" :title="ev.reason || ''">{{ ev.reason || '-' }}</td>
                </tr>
              </tbody>
            </table>
          </div>

          <Pagination
            v-if="telemetryTotal > 0"
            :total="telemetryTotal"
            :page="telemetryPage"
            :page-size="telemetryPageSize"
            @update:page="reloadTelemetry"
            @update:page-size="(size) => { telemetryPageSize = size; reloadTelemetry(1) }"
          />
        </div>
      </div>

      <!-- Impact confirmation modal when disabling consume or clearing allowed groups -->
      <BaseDialog
        :show="showDisableConfirm"
        :title="t('giftWallet.admin.disableConfirmTitle')"
        width="narrow"
        @close="showDisableConfirm = false"
      >
        <p class="text-sm text-gray-700 dark:text-gray-300">
          {{
            t('giftWallet.admin.disableConfirmMessage', {
              users: holders?.active_user_count ?? 0,
              amount: formatMoney(holders?.total_available ?? 0)
            })
          }}
        </p>
        <template #footer>
          <div class="flex justify-end gap-2">
            <button type="button" class="btn btn-secondary" @click="showDisableConfirm = false">
              {{ t('common.cancel') }}
            </button>
            <button type="button" class="btn btn-primary" :disabled="savingConfig" @click="confirmAndSaveConfig">
              {{ t('common.confirm') }}
            </button>
          </div>
        </template>
      </BaseDialog>

      <!-- Reverse Lot modal -->
      <BaseDialog
        :show="Boolean(reversingLot)"
        :title="t('giftWallet.admin.reverseTitle')"
        width="narrow"
        @close="reversingLot = null"
      >
        <div v-if="reversingLot" class="space-y-4">
          <div class="rounded-lg bg-gray-50 p-3 text-xs text-gray-600 dark:bg-dark-900 dark:text-gray-300">
            <div>{{ t('giftWallet.admin.columns.lotId') }}: #{{ reversingLot.id }}</div>
            <div>{{ t('giftWallet.admin.columns.remaining') }}: ${{ formatMoney(reversingLot.remaining_amount) }}</div>
          </div>
          <div>
            <label class="mb-1 block text-xs text-gray-600 dark:text-gray-300">
              {{ t('giftWallet.admin.amount') }}
            </label>
            <input
              v-model="reverseForm.amount"
              type="number"
              step="0.01"
              min="0.0001"
              :max="reversingLot.remaining_amount"
              class="input w-full"
              :placeholder="t('giftWallet.admin.reverseAmountPlaceholder')"
            />
          </div>
          <div>
            <label class="mb-1 block text-xs text-gray-600 dark:text-gray-300">
              {{ t('giftWallet.admin.reason') }}
            </label>
            <input v-model.trim="reverseForm.reason" type="text" class="input w-full" />
          </div>
        </div>
        <template #footer>
          <div class="flex justify-end gap-2">
            <button type="button" class="btn btn-secondary" @click="reversingLot = null">
              {{ t('common.cancel') }}
            </button>
            <button
              type="button"
              class="btn btn-primary"
              :disabled="reverseSubmitting || !reverseForm.reason.trim()"
              @click="submitReverse"
            >
              {{ reverseSubmitting ? t('common.submitting') : t('giftWallet.admin.submitReverse') }}
            </button>
          </div>
        </template>
      </BaseDialog>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import type {
  GiftWalletConfig,
  GiftWalletHoldersSummary,
  RegistrationTelemetryEvent
} from '@/api/admin/giftWallet'
import type { GiftWalletLedgerEntry, GiftWalletLot } from '@/api/giftWallet'
import { CONCRETE_PLATFORM_OPTIONS } from '@/constants/platforms'
import type { AdminGroup } from '@/types'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'
import AppLayout from '@/components/layout/AppLayout.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import Pagination from '@/components/common/Pagination.vue'

type TabKey = 'config' | 'lots' | 'ledger' | 'telemetry'

const { t } = useI18n()
const appStore = useAppStore()

const activeTab = ref<TabKey>('config')
const tabs = computed<{ key: TabKey; label: string }[]>(() => [
  { key: 'config', label: t('giftWallet.admin.tabConfig') },
  { key: 'lots', label: t('giftWallet.admin.tabLots') },
  { key: 'ledger', label: t('giftWallet.admin.tabLedger') },
  { key: 'telemetry', label: t('giftWallet.admin.tabTelemetry') }
])

// Config state
const configLoading = ref(false)
const savingConfig = ref(false)
const showDisableConfirm = ref(false)
const holders = ref<GiftWalletHoldersSummary | null>(null)
const previousConfig = ref<GiftWalletConfig | null>(null)
const allGroups = ref<AdminGroup[]>([])

const configForm = reactive<GiftWalletConfig>({
  enabled: false,
  grant_enabled: false,
  consume_enabled: false,
  default_multiplier: 2,
  platform_multipliers: {},
  group_multipliers: {},
  allowed_group_ids: [],
  default_validity_days: 30,
  max_overdraft_usd: 2
})

const platformMultiplierInputs = reactive<Record<string, string>>({})
const groupMultiplierInputs = reactive<Record<string, string>>({})

const eligibleCandidateGroups = computed(() =>
  allGroups.value.filter(
    (g) => g.status === 'active' && g.subscription_type === 'standard' && g.platform !== 'composite'
  )
)

function toggleAllowedGroup(groupId: number) {
  const idx = configForm.allowed_group_ids.indexOf(groupId)
  if (idx >= 0) {
    configForm.allowed_group_ids.splice(idx, 1)
  } else {
    configForm.allowed_group_ids.push(groupId)
  }
}

function effectiveMultiplierForGroup(group: AdminGroup): number {
  const gVal = parsePositiveNumber(groupMultiplierInputs[String(group.id)])
  if (gVal !== null) return gVal
  const pVal = parsePositiveNumber(platformMultiplierInputs[group.platform])
  if (pVal !== null) return pVal
  return configForm.default_multiplier > 0 ? configForm.default_multiplier : 2
}

function parsePositiveNumber(raw: string | number | undefined): number | null {
  if (raw === undefined || raw === null || raw === '') return null
  const num = Number(raw)
  return Number.isFinite(num) && num > 0 ? num : null
}

function buildConfigPayload(): GiftWalletConfig {
  const platformMultipliers: Record<string, number> = {}
  for (const [k, v] of Object.entries(platformMultiplierInputs)) {
    const parsed = parsePositiveNumber(v)
    if (parsed !== null) platformMultipliers[k] = parsed
  }
  const groupMultipliers: Record<string, number> = {}
  for (const [k, v] of Object.entries(groupMultiplierInputs)) {
    const parsed = parsePositiveNumber(v)
    if (parsed !== null) groupMultipliers[k] = parsed
  }
  return {
    enabled: Boolean(configForm.enabled),
    grant_enabled: Boolean(configForm.grant_enabled),
    consume_enabled: Boolean(configForm.consume_enabled),
    default_multiplier: Number(configForm.default_multiplier) || 2,
    platform_multipliers: platformMultipliers,
    group_multipliers: groupMultipliers,
    allowed_group_ids: [...new Set(configForm.allowed_group_ids)].sort((a, b) => a - b),
    default_validity_days: Math.max(0, Math.floor(Number(configForm.default_validity_days) || 0)),
    max_overdraft_usd: Math.max(0, Number(configForm.max_overdraft_usd) || 0)
  }
}

function applyConfigResponse(cfg: GiftWalletConfig, h: GiftWalletHoldersSummary) {
  previousConfig.value = JSON.parse(JSON.stringify(cfg))
  holders.value = h
  configForm.enabled = cfg.enabled
  configForm.grant_enabled = cfg.grant_enabled
  configForm.consume_enabled = cfg.consume_enabled
  configForm.default_multiplier = cfg.default_multiplier
  configForm.default_validity_days = cfg.default_validity_days
  configForm.max_overdraft_usd = cfg.max_overdraft_usd
  configForm.allowed_group_ids = [...(cfg.allowed_group_ids ?? [])]

  for (const key of Object.keys(platformMultiplierInputs)) delete platformMultiplierInputs[key]
  for (const [k, v] of Object.entries(cfg.platform_multipliers ?? {})) {
    platformMultiplierInputs[k] = String(v)
  }
  for (const key of Object.keys(groupMultiplierInputs)) delete groupMultiplierInputs[key]
  for (const [k, v] of Object.entries(cfg.group_multipliers ?? {})) {
    groupMultiplierInputs[k] = String(v)
  }
}

async function loadConfig() {
  configLoading.value = true
  try {
    const [resp, groups] = await Promise.all([
      adminAPI.giftWallet.getConfig(),
      adminAPI.groups.getAll()
    ])
    allGroups.value = groups
    applyConfigResponse(resp.config, resp.holders)
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    configLoading.value = false
  }
}

function needsDisableImpactConfirm(nextCfg: GiftWalletConfig): boolean {
  if (!holders.value || holders.value.active_user_count <= 0 || holders.value.total_available <= 0) {
    return false
  }
  const prev = previousConfig.value
  if (!prev) return false
  const disablingWallet = prev.enabled && !nextCfg.enabled
  const disablingConsume = prev.consume_enabled && !nextCfg.consume_enabled
  const clearingGroups = (prev.allowed_group_ids?.length ?? 0) > 0 && nextCfg.allowed_group_ids.length === 0
  return disablingWallet || disablingConsume || clearingGroups
}

function handleSaveClick() {
  const payload = buildConfigPayload()
  if (needsDisableImpactConfirm(payload)) {
    showDisableConfirm.value = true
    return
  }
  void persistConfig(payload)
}

async function confirmAndSaveConfig() {
  showDisableConfirm.value = false
  await persistConfig(buildConfigPayload())
}

async function persistConfig(payload: GiftWalletConfig) {
  savingConfig.value = true
  try {
    const resp = await adminAPI.giftWallet.updateConfig(payload)
    applyConfigResponse(resp.config, resp.holders)
    appStore.showSuccess(t('giftWallet.admin.saveSuccess'))
    void appStore.fetchPublicSettings()
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    savingConfig.value = false
  }
}

// Lots & manual ops state
const lots = ref<GiftWalletLot[]>([])
const lotsTotal = ref(0)
const lotsPage = ref(1)
const lotsPageSize = ref(20)
const lotsLoading = ref(false)
const lotsFilter = reactive({
  user_id: '',
  source_type: '',
  status: ''
})

const grantForm = reactive({
  user_id: 0,
  amount: 0,
  validity_days: '',
  reason: ''
})
const grantSubmitting = ref(false)
const canSubmitGrant = computed(
  () => Number(grantForm.user_id) > 0 && Number(grantForm.amount) > 0 && grantForm.reason.trim().length > 0
)

const extendForm = reactive({
  extend_days: 7,
  campaign_id: '',
  reason: ''
})
const extendSubmitting = ref(false)
const canSubmitExtend = computed(
  () => Number(extendForm.extend_days) > 0 && extendForm.reason.trim().length > 0
)

const reversingLot = ref<GiftWalletLot | null>(null)
const reverseForm = reactive({
  amount: '',
  reason: ''
})
const reverseSubmitting = ref(false)

async function reloadLots(page = lotsPage.value) {
  lotsPage.value = page
  lotsLoading.value = true
  try {
    const res = await adminAPI.giftWallet.listLots({
      page: lotsPage.value,
      page_size: lotsPageSize.value,
      user_id: lotsFilter.user_id ? Number(lotsFilter.user_id) : undefined,
      source_type: lotsFilter.source_type || undefined,
      status: lotsFilter.status || undefined
    })
    lots.value = res.items ?? []
    lotsTotal.value = res.total ?? 0
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    lotsLoading.value = false
  }
}

function resetLotsFilter() {
  lotsFilter.user_id = ''
  lotsFilter.source_type = ''
  lotsFilter.status = ''
  void reloadLots(1)
}

async function submitManualGrant() {
  if (!canSubmitGrant.value) return
  grantSubmitting.value = true
  try {
    const validityDays = grantForm.validity_days === '' ? undefined : Number(grantForm.validity_days)
    await adminAPI.giftWallet.manualGrant({
      user_id: Number(grantForm.user_id),
      amount: Number(grantForm.amount),
      validity_days: validityDays,
      reason: grantForm.reason.trim()
    })
    appStore.showSuccess(t('giftWallet.admin.grantSuccess'))
    grantForm.amount = 0
    grantForm.validity_days = ''
    grantForm.reason = ''
    await Promise.all([reloadLots(1), loadConfig()])
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    grantSubmitting.value = false
  }
}

async function submitBatchExtend() {
  if (!canSubmitExtend.value) return
  extendSubmitting.value = true
  try {
    const res = await adminAPI.giftWallet.batchExtendExpiry({
      extend_days: Number(extendForm.extend_days),
      campaign_id: extendForm.campaign_id ? Number(extendForm.campaign_id) : undefined,
      reason: extendForm.reason.trim()
    })
    appStore.showSuccess(t('giftWallet.admin.extendSuccess', { count: res.updated_lots }))
    extendForm.reason = ''
    await reloadLots(1)
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    extendSubmitting.value = false
  }
}

function openReverseModal(lot: GiftWalletLot) {
  reversingLot.value = lot
  reverseForm.amount = ''
  reverseForm.reason = ''
}

async function submitReverse() {
  if (!reversingLot.value || !reverseForm.reason.trim()) return
  reverseSubmitting.value = true
  try {
    await adminAPI.giftWallet.reverseLot({
      lot_id: reversingLot.value.id,
      amount: reverseForm.amount ? Number(reverseForm.amount) : undefined,
      reason: reverseForm.reason.trim()
    })
    appStore.showSuccess(t('giftWallet.admin.reverseSuccess'))
    reversingLot.value = null
    await Promise.all([reloadLots(lotsPage.value), loadConfig()])
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    reverseSubmitting.value = false
  }
}

// Ledger state
const ledger = ref<GiftWalletLedgerEntry[]>([])
const ledgerTotal = ref(0)
const ledgerPage = ref(1)
const ledgerPageSize = ref(20)
const ledgerLoading = ref(false)
const ledgerFilter = reactive({
  user_id: '',
  lot_id: '',
  entry_type: '',
  request_id: ''
})

async function reloadLedger(page = ledgerPage.value) {
  ledgerPage.value = page
  ledgerLoading.value = true
  try {
    const res = await adminAPI.giftWallet.listLedger({
      page: ledgerPage.value,
      page_size: ledgerPageSize.value,
      user_id: ledgerFilter.user_id ? Number(ledgerFilter.user_id) : undefined,
      lot_id: ledgerFilter.lot_id ? Number(ledgerFilter.lot_id) : undefined,
      entry_type: ledgerFilter.entry_type || undefined,
      request_id: ledgerFilter.request_id || undefined
    })
    ledger.value = res.items ?? []
    ledgerTotal.value = res.total ?? 0
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    ledgerLoading.value = false
  }
}

function resetLedgerFilter() {
  ledgerFilter.user_id = ''
  ledgerFilter.lot_id = ''
  ledgerFilter.entry_type = ''
  ledgerFilter.request_id = ''
  void reloadLedger(1)
}

// Telemetry state
const telemetryEvents = ref<RegistrationTelemetryEvent[]>([])
const telemetryTotal = ref(0)
const telemetryPage = ref(1)
const telemetryPageSize = ref(20)
const telemetryLoading = ref(false)
const telemetryFilter = reactive({
  flow_id: '',
  event_name: '',
  source: '',
  client_ip: ''
})

async function reloadTelemetry(page = telemetryPage.value) {
  telemetryPage.value = page
  telemetryLoading.value = true
  try {
    const res = await adminAPI.giftWallet.listRegistrationTelemetry({
      page: telemetryPage.value,
      page_size: telemetryPageSize.value,
      flow_id: telemetryFilter.flow_id || undefined,
      event_name: telemetryFilter.event_name || undefined,
      source: telemetryFilter.source || undefined,
      client_ip: telemetryFilter.client_ip || undefined
    })
    telemetryEvents.value = res.items ?? []
    telemetryTotal.value = res.total ?? 0
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    telemetryLoading.value = false
  }
}

function resetTelemetryFilter() {
  telemetryFilter.flow_id = ''
  telemetryFilter.event_name = ''
  telemetryFilter.source = ''
  telemetryFilter.client_ip = ''
  void reloadTelemetry(1)
}

function switchTab(tab: TabKey) {
  activeTab.value = tab
  if (tab === 'config' && !previousConfig.value) void loadConfig()
  if (tab === 'lots' && !lots.value.length) void reloadLots(1)
  if (tab === 'ledger' && !ledger.value.length) void reloadLedger(1)
  if (tab === 'telemetry' && !telemetryEvents.value.length) void reloadTelemetry(1)
}

function formatMoney(v: number): string {
  return Number(v || 0).toFixed(Math.abs(v || 0) >= 100 ? 2 : 4)
}

function trimRate(v: number): string {
  return Number(v || 0).toFixed(4).replace(/\.?0+$/, '')
}

function formatDateTime(iso: string): string {
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return iso
  return date.toLocaleString()
}

function formatSourceType(sourceType: string): string {
  if (['register', 'invite', 'lottery', 'admin_manual'].includes(sourceType)) {
    return t(`giftWallet.sourceType.${sourceType}`)
  }
  return sourceType
}

function formatLotStatus(status: string): string {
  if (['active', 'exhausted', 'expired', 'reversed'].includes(status)) {
    return t(`giftWallet.lotStatus.${status}`)
  }
  return status
}

function formatEntryType(entryType: string): string {
  if (['grant', 'consume', 'refund', 'reverse', 'expire', 'extend'].includes(entryType)) {
    return t(`giftWallet.entryType.${entryType}`)
  }
  return entryType
}

function lotStatusBadgeClass(status: string): string {
  switch (status) {
    case 'active':
      return 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/40 dark:text-emerald-300'
    case 'exhausted':
      return 'bg-gray-100 text-gray-600 dark:bg-dark-700 dark:text-gray-300'
    case 'expired':
      return 'bg-amber-100 text-amber-700 dark:bg-amber-900/40 dark:text-amber-300'
    case 'reversed':
      return 'bg-red-100 text-red-700 dark:bg-red-900/40 dark:text-red-300'
    default:
      return 'bg-gray-100 text-gray-600 dark:bg-dark-700 dark:text-gray-300'
  }
}

onMounted(() => {
  void loadConfig()
})
</script>
