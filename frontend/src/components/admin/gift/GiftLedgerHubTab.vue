<template>
  <div class="space-y-4">
    <!-- Sub-switch: Lots | Ledger | QQ Binding History -->
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div class="inline-flex rounded-lg bg-gray-100 p-1 dark:bg-dark-800">
        <button
          type="button"
          class="rounded-md px-3 py-1.5 text-xs font-medium transition-colors"
          :class="subTab === 'lots' ? 'bg-white text-gray-900 shadow-sm dark:bg-dark-700 dark:text-white' : 'text-gray-600 hover:text-gray-900 dark:text-gray-400 dark:hover:text-white'"
          @click="switchSubTab('lots')"
        >
          {{ t('giftWallet.lotsTitle') }}
        </button>
        <button
          type="button"
          class="rounded-md px-3 py-1.5 text-xs font-medium transition-colors"
          :class="subTab === 'ledger' ? 'bg-white text-gray-900 shadow-sm dark:bg-dark-700 dark:text-white' : 'text-gray-600 hover:text-gray-900 dark:text-gray-400 dark:hover:text-white'"
          @click="switchSubTab('ledger')"
        >
          {{ t('giftWallet.ledgerTitle') }}
        </button>
        <button
          type="button"
          class="rounded-md px-3 py-1.5 text-xs font-medium transition-colors"
          :class="subTab === 'qq' ? 'bg-white text-gray-900 shadow-sm dark:bg-dark-700 dark:text-white' : 'text-gray-600 hover:text-gray-900 dark:text-gray-400 dark:hover:text-white'"
          @click="switchSubTab('qq')"
        >
          {{ t('giftWallet.campaignRisk.tabHistory') }}
        </button>
      </div>

      <button
        v-if="subTab === 'lots'"
        type="button"
        class="btn btn-secondary btn-sm"
        @click="extendModalOpen = true"
      >
        {{ t('giftWallet.admin.batchExtendTitle') }}
      </button>
    </div>

    <!-- Sub-tab 1: Lots -->
    <div v-if="subTab === 'lots'" class="card p-5 space-y-4">
      <div class="flex flex-wrap items-center gap-3">
        <input v-model="lotsFilter.user_id" type="number" min="1" class="input w-28 text-sm" :placeholder="t('giftWallet.admin.userId')" />
        <select v-model="lotsFilter.source_type" class="input w-36 text-sm">
          <option value="">{{ t('common.all') }} ({{ t('giftWallet.admin.columns.source') }})</option>
          <option value="register">{{ t('giftWallet.sourceType.register') }}</option>
          <option value="invite">{{ t('giftWallet.sourceType.invite') }}</option>
          <option value="lottery">{{ t('giftWallet.sourceType.lottery') }}</option>
          <option value="admin_manual">{{ t('giftWallet.sourceType.admin_manual') }}</option>
        </select>
        <select v-model="lotsFilter.status" class="input w-32 text-sm">
          <option value="">{{ t('common.all') }} ({{ t('giftWallet.admin.columns.status') }})</option>
          <option value="active">{{ t('giftWallet.lotStatus.active') }}</option>
          <option value="exhausted">{{ t('giftWallet.lotStatus.exhausted') }}</option>
          <option value="expired">{{ t('giftWallet.lotStatus.expired') }}</option>
          <option value="reversed">{{ t('giftWallet.lotStatus.reversed') }}</option>
        </select>
        <button type="button" class="btn btn-primary btn-sm" @click="reloadLots(1)">{{ t('common.search') }}</button>
        <button type="button" class="btn btn-secondary btn-sm" @click="resetLotsFilter">{{ t('common.reset') }}</button>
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
              <th class="px-3 py-2 text-right">{{ t('giftWallet.admin.columns.actions') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-if="lotsLoading">
              <td colspan="8" class="py-8 text-center"><LoadingSpinner /></td>
            </tr>
            <tr v-else-if="!lots.length">
              <td colspan="8" class="py-8 text-center text-gray-500">{{ t('giftWallet.noLots') }}</td>
            </tr>
            <tr v-for="lot in lots" v-else :key="lot.id" class="border-b border-gray-100 dark:border-dark-700">
              <td class="px-3 py-2 font-mono text-xs">#{{ lot.id }}</td>
              <td class="px-3 py-2 text-xs">
                <div class="font-medium text-gray-900 dark:text-white">#{{ lot.user_id }}</div>
                <div v-if="lot.user_email" class="text-gray-400">{{ lot.user_email }}</div>
              </td>
              <td class="px-3 py-2 text-xs">{{ formatSourceType(lot.source_type) }}</td>
              <td class="px-3 py-2 text-right font-mono text-xs">${{ formatMoney(lot.initial_amount) }}</td>
              <td class="px-3 py-2 text-right font-mono text-xs font-semibold text-amber-600 dark:text-amber-400">
                ${{ formatMoney(lot.remaining_amount) }}
              </td>
              <td class="px-3 py-2 text-xs text-gray-500">
                {{ lot.expires_at ? formatDateTime(lot.expires_at) : t('giftWallet.neverExpires') }}
              </td>
              <td class="px-3 py-2 text-xs">
                <span class="rounded-full px-2 py-0.5 font-medium" :class="lotStatusBadgeClass(lot.status)">
                  {{ formatLotStatus(lot.status) }}
                </span>
              </td>
              <td class="px-3 py-2 text-right">
                <button
                  v-if="lot.status === 'active' && lot.remaining_amount > 0"
                  type="button"
                  class="text-xs font-medium text-red-600 hover:underline dark:text-red-400"
                  @click="openReverseModal(lot)"
                >
                  {{ t('giftWallet.admin.submitReverse') }}
                </button>
                <span v-else class="text-xs text-gray-400">-</span>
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

    <!-- Sub-tab 2: Global Ledger -->
    <div v-else-if="subTab === 'ledger'" class="card p-5 space-y-4">
      <div class="flex flex-wrap items-center gap-3">
        <input v-model="ledgerFilter.user_id" type="number" min="1" class="input w-28 text-sm" :placeholder="t('giftWallet.admin.userId')" />
        <input v-model="ledgerFilter.lot_id" type="number" min="1" class="input w-28 text-sm" :placeholder="t('giftWallet.admin.columns.lotId')" />
        <select v-model="ledgerFilter.entry_type" class="input w-36 text-sm">
          <option value="">{{ t('common.all') }} ({{ t('giftWallet.admin.columns.entryType') }})</option>
          <option value="grant">{{ t('giftWallet.entryType.grant') }}</option>
          <option value="consume">{{ t('giftWallet.entryType.consume') }}</option>
          <option value="refund">{{ t('giftWallet.entryType.refund') }}</option>
          <option value="reverse">{{ t('giftWallet.entryType.reverse') }}</option>
          <option value="expire">{{ t('giftWallet.entryType.expire') }}</option>
          <option value="extend">{{ t('giftWallet.entryType.extend') }}</option>
        </select>
        <input v-model.trim="ledgerFilter.request_id" type="text" class="input w-44 text-sm" :placeholder="t('giftWallet.admin.columns.requestId')" />
        <button type="button" class="btn btn-primary btn-sm" @click="reloadLedger(1)">{{ t('common.search') }}</button>
        <button type="button" class="btn btn-secondary btn-sm" @click="resetLedgerFilter">{{ t('common.reset') }}</button>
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
              <th class="px-3 py-2 text-right">{{ t('giftWallet.admin.columns.multiplier') }}</th>
              <th class="px-3 py-2 text-right">{{ t('giftWallet.admin.columns.offset') }}</th>
              <th class="px-3 py-2">{{ t('giftWallet.admin.columns.reason') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-if="ledgerLoading">
              <td colspan="8" class="py-8 text-center"><LoadingSpinner /></td>
            </tr>
            <tr v-else-if="!ledger.length">
              <td colspan="8" class="py-8 text-center text-gray-500">{{ t('giftWallet.noLedger') }}</td>
            </tr>
            <tr v-for="entry in ledger" v-else :key="entry.id" class="border-b border-gray-100 dark:border-dark-700">
              <td class="px-3 py-2 whitespace-nowrap text-xs text-gray-500">{{ formatDateTime(entry.created_at) }}</td>
              <td class="px-3 py-2 text-xs font-mono">#{{ entry.user_id }}</td>
              <td class="px-3 py-2 text-xs font-mono">#{{ entry.lot_id }}</td>
              <td class="px-3 py-2 text-xs">{{ formatEntryType(entry.entry_type) }}</td>
              <td
                class="px-3 py-2 text-right font-mono text-xs font-medium"
                :class="entry.amount >= 0 ? 'text-emerald-600 dark:text-emerald-400' : 'text-red-600 dark:text-red-400'"
              >
                {{ entry.amount >= 0 ? '+' : '' }}${{ formatMoney(entry.amount) }}
              </td>
              <td class="px-3 py-2 text-right text-xs">
                {{ entry.gift_multiplier ? `${trimRate(entry.gift_multiplier)}x` : '-' }}
              </td>
              <td class="px-3 py-2 text-right font-mono text-xs">
                {{ entry.gift_offset_cost ? `$${formatMoney(entry.gift_offset_cost)}` : '-' }}
              </td>
              <td class="px-3 py-2 text-xs text-gray-500 max-w-xs truncate" :title="entry.reason || ''">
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

    <!-- Sub-tab 3: Permanent QQ Binding History -->
    <div v-else class="space-y-4">
      <div class="rounded-xl border border-amber-200 bg-amber-50/70 px-4 py-3 text-xs text-amber-900 dark:border-amber-800/60 dark:bg-amber-950/30 dark:text-amber-200">
        {{ t('giftWallet.campaignRisk.historyHint') }}
      </div>
      <div class="card p-5 space-y-4">
        <div class="flex flex-wrap items-center gap-3">
          <input v-model="historyFilter.user_id" type="number" min="1" class="input w-28 text-sm" :placeholder="t('giftWallet.admin.userId')" />
          <input v-model.trim="historyFilter.qq_openid" type="text" class="input w-64 text-sm font-mono" placeholder="QQ OpenID" />
          <button type="button" class="btn btn-primary btn-sm" @click="reloadHistory(1)">{{ t('common.search') }}</button>
          <button type="button" class="btn btn-secondary btn-sm" @click="resetHistoryFilter">{{ t('common.reset') }}</button>
        </div>

        <div class="overflow-x-auto">
          <table class="min-w-full text-sm">
            <thead>
              <tr class="border-b border-gray-200 text-left text-xs text-gray-500 dark:border-dark-700 dark:text-dark-400">
                <th class="px-3 py-2">{{ t('giftWallet.admin.columns.user') }}</th>
                <th class="px-3 py-2">{{ t('giftWallet.campaignRisk.userCreatedAt') }}</th>
                <th class="px-3 py-2">QQ OpenID</th>
                <th class="px-3 py-2">Scene / Group</th>
                <th class="px-3 py-2">{{ t('giftWallet.campaignRisk.boundAt') }}</th>
                <th class="px-3 py-2">{{ t('giftWallet.campaignRisk.unboundAt') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-if="historyLoading">
                <td colspan="6" class="py-8 text-center"><LoadingSpinner /></td>
              </tr>
              <tr v-else-if="!historyItems.length">
                <td colspan="6" class="py-8 text-center text-gray-500">{{ t('common.noData') }}</td>
              </tr>
              <tr v-for="item in historyItems" v-else :key="item.id" class="border-b border-gray-100 dark:border-dark-700">
                <td class="px-3 py-2 text-xs">
                  <div class="font-medium text-gray-900 dark:text-white">#{{ item.user_id }}</div>
                  <div v-if="item.user_email" class="text-gray-400">{{ item.user_email }}</div>
                </td>
                <td class="px-3 py-2 text-xs text-gray-500 whitespace-nowrap">{{ formatDateTime(item.user_created_at) }}</td>
                <td class="px-3 py-2 font-mono text-xs">{{ item.qq_openid }}</td>
                <td class="px-3 py-2 text-xs">{{ item.scene || '-' }} {{ item.group_openid ? `(${item.group_openid})` : '' }}</td>
                <td class="px-3 py-2 text-xs text-gray-500 whitespace-nowrap">{{ formatDateTime(item.bound_at) }}</td>
                <td class="px-3 py-2 text-xs text-gray-500 whitespace-nowrap">{{ item.unbound_at ? formatDateTime(item.unbound_at) : '-' }}</td>
              </tr>
            </tbody>
          </table>
        </div>

        <Pagination
          v-if="historyTotal > 0"
          :total="historyTotal"
          :page="historyPage"
          :page-size="historyPageSize"
          @update:page="reloadHistory"
          @update:page-size="(size) => { historyPageSize = size; reloadHistory(1) }"
        />
      </div>
    </div>

    <!-- Batch Extend Expiry Modal -->
    <BaseDialog
      :show="extendModalOpen"
      :title="t('giftWallet.admin.batchExtendTitle')"
      width="narrow"
      @close="extendModalOpen = false"
    >
      <div class="space-y-4 text-sm">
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
        <div>
          <label class="mb-1 block text-xs text-gray-600 dark:text-gray-300">
            {{ t('giftWallet.admin.reason') }}
          </label>
          <input v-model.trim="extendForm.reason" type="text" class="input w-full" />
        </div>
      </div>
      <template #footer>
        <div class="flex justify-end gap-2">
          <button type="button" class="btn btn-secondary btn-sm" @click="extendModalOpen = false">{{ t('common.cancel') }}</button>
          <button
            type="button"
            class="btn btn-primary btn-sm"
            :disabled="extendSubmitting || !canSubmitExtend"
            @click="submitBatchExtend"
          >
            {{ extendSubmitting ? t('common.submitting') : t('giftWallet.admin.submitExtend') }}
          </button>
        </div>
      </template>
    </BaseDialog>

    <!-- Reverse Lot Modal -->
    <BaseDialog
      :show="Boolean(reversingLot)"
      :title="t('giftWallet.admin.reverseTitle')"
      width="narrow"
      @close="reversingLot = null"
    >
      <div v-if="reversingLot" class="space-y-4 text-sm">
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
          <button type="button" class="btn btn-secondary btn-sm" @click="reversingLot = null">{{ t('common.cancel') }}</button>
          <button
            type="button"
            class="btn btn-primary btn-sm"
            :disabled="reverseSubmitting || !reverseForm.reason.trim()"
            @click="submitReverse"
          >
            {{ reverseSubmitting ? t('common.submitting') : t('giftWallet.admin.submitReverse') }}
          </button>
        </div>
      </template>
    </BaseDialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import type { QQBindingHistoryEntry } from '@/api/admin/giftWallet'
import type { GiftWalletLedgerEntry, GiftWalletLot } from '@/api/giftWallet'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'
import BaseDialog from '@/components/common/BaseDialog.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import Pagination from '@/components/common/Pagination.vue'

const { t } = useI18n()
const appStore = useAppStore()

const subTab = ref<'lots' | 'ledger' | 'qq'>('lots')

// Lots
const lots = ref<GiftWalletLot[]>([])
const lotsTotal = ref(0)
const lotsPage = ref(1)
const lotsPageSize = ref(20)
const lotsLoading = ref(false)
const lotsFilter = reactive({ user_id: '', source_type: '', status: '' })

// Batch extend modal
const extendModalOpen = ref(false)
const extendSubmitting = ref(false)
const extendForm = reactive({ extend_days: 7, campaign_id: '', reason: '' })
const canSubmitExtend = computed(() => Number(extendForm.extend_days) > 0 && extendForm.reason.trim().length > 0)

// Reverse modal
const reversingLot = ref<GiftWalletLot | null>(null)
const reverseSubmitting = ref(false)
const reverseForm = reactive({ amount: '', reason: '' })

// Ledger
const ledger = ref<GiftWalletLedgerEntry[]>([])
const ledgerTotal = ref(0)
const ledgerPage = ref(1)
const ledgerPageSize = ref(20)
const ledgerLoading = ref(false)
const ledgerFilter = reactive({ user_id: '', lot_id: '', entry_type: '', request_id: '' })

// QQ binding history
const historyItems = ref<QQBindingHistoryEntry[]>([])
const historyTotal = ref(0)
const historyPage = ref(1)
const historyPageSize = ref(20)
const historyLoading = ref(false)
const historyFilter = reactive({ user_id: '', qq_openid: '' })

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
    extendModalOpen.value = false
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
    await reloadLots(lotsPage.value)
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    reverseSubmitting.value = false
  }
}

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

async function reloadHistory(page = historyPage.value) {
  historyPage.value = page
  historyLoading.value = true
  try {
    const res = await adminAPI.giftWallet.listQQBindingHistory({
      page: historyPage.value,
      page_size: historyPageSize.value,
      user_id: historyFilter.user_id ? Number(historyFilter.user_id) : undefined,
      qq_openid: historyFilter.qq_openid || undefined
    })
    historyItems.value = res.items ?? []
    historyTotal.value = res.total ?? 0
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    historyLoading.value = false
  }
}

function resetHistoryFilter() {
  historyFilter.user_id = ''
  historyFilter.qq_openid = ''
  void reloadHistory(1)
}

function switchSubTab(tab: 'lots' | 'ledger' | 'qq') {
  subTab.value = tab
  if (tab === 'ledger' && !ledger.value.length) void reloadLedger(1)
  if (tab === 'qq' && !historyItems.value.length) void reloadHistory(1)
}

function formatMoney(v: number): string {
  return Number(v || 0).toFixed(Math.abs(v || 0) >= 100 ? 2 : 4)
}

function trimRate(v: number): string {
  return Number(v || 0).toFixed(4).replace(/\.?0+$/, '')
}

function formatDateTime(iso: string): string {
  const d = new Date(iso)
  return Number.isNaN(d.getTime()) ? iso : d.toLocaleString()
}

function formatSourceType(sourceType: string): string {
  return ['register', 'invite', 'lottery', 'admin_manual'].includes(sourceType)
    ? t(`giftWallet.sourceType.${sourceType}`)
    : sourceType
}

function formatLotStatus(status: string): string {
  return ['active', 'exhausted', 'expired', 'reversed'].includes(status)
    ? t(`giftWallet.lotStatus.${status}`)
    : status
}

function formatEntryType(entryType: string): string {
  return ['grant', 'consume', 'refund', 'reverse', 'expire', 'extend'].includes(entryType)
    ? t(`giftWallet.entryType.${entryType}`)
    : entryType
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
  void reloadLots(1)
})
</script>
