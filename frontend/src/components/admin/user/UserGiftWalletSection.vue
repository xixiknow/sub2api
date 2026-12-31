<template>
  <div class="space-y-4">
    <!-- Summary + Quick Manual Grant button -->
    <div class="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-amber-200/80 bg-amber-50/50 px-4 py-3 dark:border-amber-800/50 dark:bg-amber-950/20">
      <div>
        <p class="text-xs text-amber-800/80 dark:text-amber-300/80">
          {{ t('giftWallet.balanceLabel') }} ({{ t('giftWallet.eligibleOnlyHint') }})
        </p>
        <p class="mt-0.5 font-mono text-xl font-bold text-amber-700 dark:text-amber-300">
          ${{ formatMoney(availableGiftBalance) }}
        </p>
      </div>
      <div class="flex items-center gap-2">
        <button
          v-if="!hideActions"
          type="button"
          class="btn btn-primary btn-sm"
          @click="showGrantForm = !showGrantForm"
        >
          {{ showGrantForm ? t('common.cancel') : t('giftWallet.admin.submitGrant') }}
        </button>
        <button type="button" class="btn btn-secondary btn-sm" :disabled="lotsLoading || ledgerLoading" @click="reloadAll">
          {{ t('common.refresh') }}
        </button>
      </div>
    </div>

    <!-- Inline Manual Grant for this user -->
    <div v-if="showGrantForm && !hideActions" class="rounded-xl border border-gray-200 bg-gray-50/70 p-4 space-y-3 dark:border-dark-600 dark:bg-dark-800/60">
      <h4 class="text-xs font-semibold text-gray-900 dark:text-white">
        {{ t('giftWallet.admin.manualGrantTitle') }}
      </h4>
      <div class="grid gap-3 sm:grid-cols-2">
        <div>
          <label class="mb-1 block text-xs text-gray-600 dark:text-gray-300">
            {{ t('giftWallet.admin.amount') }}
          </label>
          <input v-model.number="grantForm.amount" type="number" step="0.01" min="0.0001" class="input w-full text-sm" />
        </div>
        <div>
          <label class="mb-1 block text-xs text-gray-600 dark:text-gray-300">
            {{ t('giftWallet.admin.validityDays') }}
          </label>
          <input v-model="grantForm.validity_days" type="number" min="0" class="input w-full text-sm" />
        </div>
      </div>
      <div>
        <label class="mb-1 block text-xs text-gray-600 dark:text-gray-300">
          {{ t('giftWallet.admin.reason') }}
        </label>
        <input v-model.trim="grantForm.reason" type="text" class="input w-full text-sm" />
      </div>
      <div class="flex justify-end gap-2">
        <button type="button" class="btn btn-secondary btn-sm" @click="showGrantForm = false">
          {{ t('common.cancel') }}
        </button>
        <button
          type="button"
          class="btn btn-primary btn-sm"
          :disabled="grantSubmitting || !canSubmitGrant"
          @click="submitManualGrant"
        >
          {{ grantSubmitting ? t('common.submitting') : t('giftWallet.admin.submitGrant') }}
        </button>
      </div>
    </div>

    <!-- Inline Reverse form -->
    <div v-if="reversingLot && !hideActions" class="rounded-xl border border-red-200 bg-red-50/50 p-4 space-y-3 dark:border-red-800/60 dark:bg-red-950/20">
      <div class="flex items-center justify-between">
        <h4 class="text-xs font-semibold text-red-900 dark:text-red-200">
          {{ t('giftWallet.admin.reverseTitle') }} · #{{ reversingLot.id }} (${{ formatMoney(reversingLot.remaining_amount) }})
        </h4>
        <button type="button" class="text-xs text-gray-500 hover:underline" @click="reversingLot = null">
          {{ t('common.cancel') }}
        </button>
      </div>
      <div class="grid gap-3 sm:grid-cols-2">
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
            class="input w-full text-sm"
            :placeholder="t('giftWallet.admin.reverseAmountPlaceholder')"
          />
        </div>
        <div>
          <label class="mb-1 block text-xs text-gray-600 dark:text-gray-300">
            {{ t('giftWallet.admin.reason') }}
          </label>
          <input v-model.trim="reverseForm.reason" type="text" class="input w-full text-sm" />
        </div>
      </div>
      <div class="flex justify-end gap-2">
        <button type="button" class="btn btn-secondary btn-sm" @click="reversingLot = null">
          {{ t('common.cancel') }}
        </button>
        <button
          type="button"
          class="btn btn-danger btn-sm"
          :disabled="reverseSubmitting || !reverseForm.reason.trim()"
          @click="submitReverse"
        >
          {{ reverseSubmitting ? t('common.submitting') : t('giftWallet.admin.submitReverse') }}
        </button>
      </div>
    </div>

    <!-- Lots / Ledger sub-switch -->
    <div class="flex items-center gap-2 border-b border-gray-200 pb-2 dark:border-dark-700">
      <button
        type="button"
        class="rounded-md px-3 py-1.5 text-xs font-medium transition-colors"
        :class="subTab === 'lots' ? 'bg-primary-600 text-white' : 'text-gray-600 hover:bg-gray-100 dark:text-gray-300 dark:hover:bg-dark-700'"
        @click="switchSubTab('lots')"
      >
        {{ t('giftWallet.lotsTitle') }} ({{ lotsTotal }})
      </button>
      <button
        type="button"
        class="rounded-md px-3 py-1.5 text-xs font-medium transition-colors"
        :class="subTab === 'ledger' ? 'bg-primary-600 text-white' : 'text-gray-600 hover:bg-gray-100 dark:text-gray-300 dark:hover:bg-dark-700'"
        @click="switchSubTab('ledger')"
      >
        {{ t('giftWallet.ledgerTitle') }}
      </button>
    </div>

    <!-- Lots Table -->
    <div v-if="subTab === 'lots'" class="space-y-3">
      <div class="max-h-[22rem] overflow-auto">
        <table class="min-w-full text-xs">
          <thead>
            <tr class="border-b border-gray-200 text-left text-gray-500 dark:border-dark-700 dark:text-dark-400">
              <th class="px-2 py-2">{{ t('giftWallet.admin.columns.lotId') }}</th>
              <th class="px-2 py-2">{{ t('giftWallet.admin.columns.source') }}</th>
              <th class="px-2 py-2 text-right">{{ t('giftWallet.admin.columns.initial') }}</th>
              <th class="px-2 py-2 text-right">{{ t('giftWallet.admin.columns.remaining') }}</th>
              <th class="px-2 py-2">{{ t('giftWallet.admin.columns.expiresAt') }}</th>
              <th class="px-2 py-2">{{ t('giftWallet.admin.columns.status') }}</th>
              <th v-if="!hideActions" class="px-2 py-2 text-right">{{ t('giftWallet.admin.columns.actions') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-if="lotsLoading">
              <td :colspan="hideActions ? 6 : 7" class="py-6 text-center text-gray-400">{{ t('common.loading') }}</td>
            </tr>
            <tr v-else-if="!lots.length">
              <td :colspan="hideActions ? 6 : 7" class="py-6 text-center text-gray-400">{{ t('giftWallet.noLots') }}</td>
            </tr>
            <tr v-for="lot in lots" v-else :key="lot.id" class="border-b border-gray-100 dark:border-dark-700">
              <td class="px-2 py-2 font-mono">#{{ lot.id }}</td>
              <td class="px-2 py-2">{{ formatSourceType(lot.source_type) }}</td>
              <td class="px-2 py-2 text-right font-mono">${{ formatMoney(lot.initial_amount) }}</td>
              <td class="px-2 py-2 text-right font-mono font-semibold text-amber-600 dark:text-amber-400">
                ${{ formatMoney(lot.remaining_amount) }}
              </td>
              <td class="px-2 py-2 text-gray-500 dark:text-dark-400">
                {{ lot.expires_at ? formatTime(lot.expires_at) : t('giftWallet.neverExpires') }}
              </td>
              <td class="px-2 py-2">{{ formatLotStatus(lot.status) }}</td>
              <td v-if="!hideActions" class="px-2 py-2 text-right">
                <button
                  v-if="lot.status === 'active' && lot.remaining_amount > 0"
                  type="button"
                  class="text-xs font-medium text-red-600 hover:underline dark:text-red-400"
                  @click="startReverse(lot)"
                >
                  {{ t('giftWallet.admin.submitReverse') }}
                </button>
                <span v-else class="text-gray-400">-</span>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <div v-if="lotsTotalPages > 1" class="flex items-center justify-center gap-2 pt-1">
        <button :disabled="lotsPage <= 1" class="btn btn-secondary px-2.5 py-1 text-xs" @click="loadLots(lotsPage - 1)">
          {{ t('pagination.previous') }}
        </button>
        <span class="text-xs text-gray-500">{{ lotsPage }} / {{ lotsTotalPages }}</span>
        <button :disabled="lotsPage >= lotsTotalPages" class="btn btn-secondary px-2.5 py-1 text-xs" @click="loadLots(lotsPage + 1)">
          {{ t('pagination.next') }}
        </button>
      </div>
    </div>

    <!-- Ledger Table -->
    <div v-else class="space-y-3">
      <div class="max-h-[22rem] overflow-auto">
        <table class="min-w-full text-xs">
          <thead>
            <tr class="border-b border-gray-200 text-left text-gray-500 dark:border-dark-700 dark:text-dark-400">
              <th class="px-2 py-2">{{ t('giftWallet.admin.columns.createdAt') }}</th>
              <th class="px-2 py-2">{{ t('giftWallet.admin.columns.lotId') }}</th>
              <th class="px-2 py-2">{{ t('giftWallet.admin.columns.entryType') }}</th>
              <th class="px-2 py-2 text-right">{{ t('giftWallet.admin.columns.amount') }}</th>
              <th class="px-2 py-2 text-right">{{ t('giftWallet.admin.columns.multiplier') }}</th>
              <th class="px-2 py-2">{{ t('giftWallet.admin.columns.reason') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-if="ledgerLoading">
              <td colspan="6" class="py-6 text-center text-gray-400">{{ t('common.loading') }}</td>
            </tr>
            <tr v-else-if="!ledger.length">
              <td colspan="6" class="py-6 text-center text-gray-400">{{ t('giftWallet.noLedger') }}</td>
            </tr>
            <tr v-for="entry in ledger" v-else :key="entry.id" class="border-b border-gray-100 dark:border-dark-700">
              <td class="px-2 py-2 whitespace-nowrap text-gray-500 dark:text-dark-400">{{ formatTime(entry.created_at) }}</td>
              <td class="px-2 py-2 font-mono">#{{ entry.lot_id }}</td>
              <td class="px-2 py-2">{{ formatEntryType(entry.entry_type) }}</td>
              <td
                class="px-2 py-2 text-right font-mono font-medium"
                :class="entry.amount >= 0 ? 'text-emerald-600 dark:text-emerald-400' : 'text-red-600 dark:text-red-400'"
              >
                {{ entry.amount >= 0 ? '+' : '' }}${{ formatMoney(entry.amount) }}
              </td>
              <td class="px-2 py-2 text-right">
                {{ entry.gift_multiplier ? `${trimRate(entry.gift_multiplier)}x` : '-' }}
              </td>
              <td class="px-2 py-2 text-gray-500 dark:text-dark-400">{{ entry.reason || '-' }}</td>
            </tr>
          </tbody>
        </table>
      </div>
      <div v-if="ledgerTotalPages > 1" class="flex items-center justify-center gap-2 pt-1">
        <button :disabled="ledgerPage <= 1" class="btn btn-secondary px-2.5 py-1 text-xs" @click="loadLedger(ledgerPage - 1)">
          {{ t('pagination.previous') }}
        </button>
        <span class="text-xs text-gray-500">{{ ledgerPage }} / {{ ledgerTotalPages }}</span>
        <button :disabled="ledgerPage >= ledgerTotalPages" class="btn btn-secondary px-2.5 py-1 text-xs" @click="loadLedger(ledgerPage + 1)">
          {{ t('pagination.next') }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import type { GiftWalletLedgerEntry, GiftWalletLot } from '@/api/giftWallet'
import type { AdminUser } from '@/types'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'

const props = defineProps<{ user: AdminUser; hideActions?: boolean }>()
const { t } = useI18n()
const appStore = useAppStore()

const subTab = ref<'lots' | 'ledger'>('lots')
const lots = ref<GiftWalletLot[]>([])
const lotsTotal = ref(0)
const lotsPage = ref(1)
const lotsLoading = ref(false)
const pageSize = 15

const ledger = ref<GiftWalletLedgerEntry[]>([])
const ledgerTotal = ref(0)
const ledgerPage = ref(1)
const ledgerLoading = ref(false)

const showGrantForm = ref(false)
const grantSubmitting = ref(false)
const grantForm = reactive({
  amount: 0,
  validity_days: '',
  reason: ''
})

const reversingLot = ref<GiftWalletLot | null>(null)
const reverseSubmitting = ref(false)
const reverseForm = reactive({
  amount: '',
  reason: ''
})

const canSubmitGrant = computed(() => Number(grantForm.amount) > 0 && grantForm.reason.trim().length > 0)
const lotsTotalPages = computed(() => Math.max(1, Math.ceil(lotsTotal.value / pageSize)))
const ledgerTotalPages = computed(() => Math.max(1, Math.ceil(ledgerTotal.value / pageSize)))

const availableGiftBalance = computed(() => {
  const now = Date.now()
  return lots.value.reduce((acc, lot) => {
    if (lot.status !== 'active') return acc
    if (lot.expires_at && new Date(lot.expires_at).getTime() <= now) return acc
    return acc + Number(lot.remaining_amount || 0)
  }, 0)
})

async function loadLots(page = 1) {
  lotsPage.value = page
  lotsLoading.value = true
  try {
    const res = await adminAPI.giftWallet.listLots({
      user_id: props.user.id,
      page,
      page_size: pageSize
    })
    lots.value = res.items ?? []
    lotsTotal.value = res.total ?? 0
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    lotsLoading.value = false
  }
}

async function loadLedger(page = 1) {
  ledgerPage.value = page
  ledgerLoading.value = true
  try {
    const res = await adminAPI.giftWallet.listLedger({
      user_id: props.user.id,
      page,
      page_size: pageSize
    })
    ledger.value = res.items ?? []
    ledgerTotal.value = res.total ?? 0
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    ledgerLoading.value = false
  }
}

function reloadAll() {
  void loadLots(1)
  if (subTab.value === 'ledger') void loadLedger(1)
}

function switchSubTab(tab: 'lots' | 'ledger') {
  subTab.value = tab
  if (tab === 'ledger' && !ledger.value.length) void loadLedger(1)
}

async function submitManualGrant() {
  if (!canSubmitGrant.value) return
  grantSubmitting.value = true
  try {
    const validityDays = grantForm.validity_days === '' ? undefined : Number(grantForm.validity_days)
    await adminAPI.giftWallet.manualGrant({
      user_id: props.user.id,
      amount: Number(grantForm.amount),
      validity_days: validityDays,
      reason: grantForm.reason.trim()
    })
    appStore.showSuccess(t('giftWallet.admin.grantSuccess'))
    grantForm.amount = 0
    grantForm.validity_days = ''
    grantForm.reason = ''
    showGrantForm.value = false
    await Promise.all([loadLots(1), loadLedger(1)])
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    grantSubmitting.value = false
  }
}

function startReverse(lot: GiftWalletLot) {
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
    await Promise.all([loadLots(lotsPage.value), loadLedger(1)])
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    reverseSubmitting.value = false
  }
}

function formatMoney(v: number): string {
  return Number(v || 0).toFixed(Math.abs(v || 0) >= 100 ? 2 : 4)
}

function trimRate(v: number): string {
  return Number(v || 0).toFixed(4).replace(/\.?0+$/, '')
}

function formatTime(iso: string): string {
  const d = new Date(iso)
  return Number.isNaN(d.getTime()) ? iso : d.toLocaleString()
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

watch(
  () => props.user.id,
  () => {
    subTab.value = 'lots'
    showGrantForm.value = false
    reversingLot.value = null
    ledger.value = []
    void loadLots(1)
  },
  { immediate: true }
)
</script>
