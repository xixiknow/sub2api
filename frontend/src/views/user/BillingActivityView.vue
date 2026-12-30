<template>
  <AppLayout>
    <div class="mx-auto max-w-4xl space-y-5">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <h2 class="font-semibold">{{ t('userConsole.records') }}</h2>
        <div class="flex flex-wrap gap-2">
          <router-link to="/usage?metric=cost" class="btn btn-secondary">
            {{ t('userConsole.charges') }} <Icon name="arrowRight" size="sm" />
          </router-link>
          <router-link v-if="paymentEnabled" to="/purchase?tab=orders" class="btn btn-secondary">
            {{ t('userConsole.orders') }} <Icon name="arrowRight" size="sm" />
          </router-link>
        </div>
      </div>

      <!-- Newcomer QQ Group Activation Guide (hidden for legacy users & simple mode) -->
      <GiftActivationCard v-if="giftWalletEnabled" />

      <!-- Gift Wallet Summary & Records -->
      <section v-if="giftWalletEnabled" class="card space-y-4 p-5">
        <div class="flex flex-wrap items-start justify-between gap-4">
          <div>
            <div class="flex items-center gap-2">
              <h3 class="text-base font-semibold text-gray-900 dark:text-white">
                {{ t('giftWallet.title') }}
              </h3>
              <span class="rounded-full bg-amber-100 px-2 py-0.5 text-xs font-medium text-amber-800 dark:bg-amber-900/40 dark:text-amber-200">
                {{ t('giftWallet.eligibleOnlyHint') }}
              </span>
            </div>
            <p class="mt-1 font-mono text-2xl font-bold text-amber-700 dark:text-amber-300">
              ${{ formatMoney(giftSummary?.available_balance ?? authStore.user?.gift_balance ?? 0) }}
            </p>
            <div v-if="giftSummary" class="mt-2 flex flex-wrap gap-x-4 gap-y-1 text-xs text-gray-500 dark:text-dark-400">
              <span v-if="giftSummary.expiring_soon > 0" class="text-amber-600 dark:text-amber-400">
                {{ t('giftWallet.expiringSoon') }}: ${{ formatMoney(giftSummary.expiring_soon) }}
              </span>
              <span>{{ t('giftWallet.totalGranted') }}: ${{ formatMoney(giftSummary.total_granted) }}</span>
              <span>{{ t('giftWallet.totalConsumed') }}: ${{ formatMoney(giftSummary.total_consumed) }}</span>
              <span v-if="giftSummary.total_expired > 0">{{ t('giftWallet.totalExpired') }}: ${{ formatMoney(giftSummary.total_expired) }}</span>
              <span v-if="giftSummary.total_reversed > 0">{{ t('giftWallet.totalReversed') }}: ${{ formatMoney(giftSummary.total_reversed) }}</span>
            </div>
          </div>

          <button
            type="button"
            class="btn btn-secondary btn-sm"
            @click="showEligibleGroups = !showEligibleGroups"
          >
            {{ t('giftWallet.viewEligibleGroups') }}
          </button>
        </div>

        <!-- Eligible groups & real-time multipliers -->
        <div
          v-if="showEligibleGroups"
          class="rounded-xl border border-amber-200/80 bg-amber-50/50 p-4 dark:border-amber-800/50 dark:bg-amber-950/20"
        >
          <p class="mb-2 text-xs font-semibold text-amber-900 dark:text-amber-200">
            {{ t('giftWallet.eligibleGroupsTitle') }}
          </p>
          <div v-if="giftSummary?.eligible_groups?.length" class="flex flex-wrap gap-2">
            <span
              v-for="group in giftSummary.eligible_groups"
              :key="group.group_id"
              class="inline-flex items-center gap-1.5 rounded-full border border-amber-200 bg-white px-3 py-1 text-xs font-medium text-gray-800 dark:border-amber-700/60 dark:bg-dark-800 dark:text-gray-200"
            >
              <span>{{ group.group_name }}</span>
              <span class="text-gray-400">({{ group.platform }})</span>
              <span class="font-semibold text-amber-600 dark:text-amber-400">{{ trimRate(group.gift_multiplier) }}x</span>
            </span>
          </div>
          <p v-else class="text-xs text-gray-500 dark:text-dark-400">
            {{ t('giftWallet.noEligibleGroups') }}
          </p>
        </div>

        <!-- Lots / Ledger Tabs -->
        <div class="flex gap-2 border-b border-gray-200 pb-2 dark:border-dark-700">
          <button
            type="button"
            class="rounded-md px-3 py-1.5 text-xs font-medium transition-colors"
            :class="
              giftTab === 'lots'
                ? 'bg-primary-600 text-white'
                : 'text-gray-600 hover:bg-gray-100 dark:text-gray-300 dark:hover:bg-dark-700'
            "
            @click="switchGiftTab('lots')"
          >
            {{ t('giftWallet.lotsTitle') }}
          </button>
          <button
            type="button"
            class="rounded-md px-3 py-1.5 text-xs font-medium transition-colors"
            :class="
              giftTab === 'ledger'
                ? 'bg-primary-600 text-white'
                : 'text-gray-600 hover:bg-gray-100 dark:text-gray-300 dark:hover:bg-dark-700'
            "
            @click="switchGiftTab('ledger')"
          >
            {{ t('giftWallet.ledgerTitle') }}
          </button>
        </div>

        <!-- Lots Table -->
        <div v-if="giftTab === 'lots'" class="space-y-3">
          <div class="overflow-x-auto">
            <table class="min-w-full text-xs">
              <thead>
                <tr class="border-b border-gray-200 text-left text-gray-500 dark:border-dark-700 dark:text-dark-400">
                  <th class="px-2 py-2">{{ t('giftWallet.admin.columns.lotId') }}</th>
                  <th class="px-2 py-2">{{ t('giftWallet.admin.columns.source') }}</th>
                  <th class="px-2 py-2 text-right">{{ t('giftWallet.admin.columns.initial') }}</th>
                  <th class="px-2 py-2 text-right">{{ t('giftWallet.admin.columns.remaining') }}</th>
                  <th class="px-2 py-2">{{ t('giftWallet.admin.columns.expiresAt') }}</th>
                  <th class="px-2 py-2">{{ t('giftWallet.admin.columns.status') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-if="lotsLoading">
                  <td colspan="6" class="py-6 text-center text-gray-400">{{ t('common.loading') }}</td>
                </tr>
                <tr v-else-if="!lots.length">
                  <td colspan="6" class="py-6 text-center text-gray-400">{{ t('giftWallet.noLots') }}</td>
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
                </tr>
              </tbody>
            </table>
          </div>
          <Pagination
            v-if="lotsTotal > lotsPageSize"
            :total="lotsTotal"
            :page="lotsPage"
            :page-size="lotsPageSize"
            :show-page-size-selector="false"
            @update:page="loadLots"
          />
        </div>

        <!-- Ledger Table -->
        <div v-else class="space-y-3">
          <div class="overflow-x-auto">
            <table class="min-w-full text-xs">
              <thead>
                <tr class="border-b border-gray-200 text-left text-gray-500 dark:border-dark-700 dark:text-dark-400">
                  <th class="px-2 py-2">{{ t('giftWallet.admin.columns.createdAt') }}</th>
                  <th class="px-2 py-2">{{ t('giftWallet.admin.columns.lotId') }}</th>
                  <th class="px-2 py-2">{{ t('giftWallet.admin.columns.entryType') }}</th>
                  <th class="px-2 py-2 text-right">{{ t('giftWallet.admin.columns.amount') }}</th>
                  <th class="px-2 py-2 text-right">{{ t('giftWallet.admin.columns.multiplier') }}</th>
                  <th class="px-2 py-2 text-right">{{ t('giftWallet.admin.columns.offset') }}</th>
                  <th class="px-2 py-2">{{ t('giftWallet.admin.columns.reason') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-if="ledgerLoading">
                  <td colspan="7" class="py-6 text-center text-gray-400">{{ t('common.loading') }}</td>
                </tr>
                <tr v-else-if="!ledger.length">
                  <td colspan="7" class="py-6 text-center text-gray-400">{{ t('giftWallet.noLedger') }}</td>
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
                  <td class="px-2 py-2 text-right font-mono">
                    {{ entry.gift_offset_cost ? `$${formatMoney(entry.gift_offset_cost)}` : '-' }}
                  </td>
                  <td class="px-2 py-2 text-gray-500 dark:text-dark-400">{{ entry.reason || '-' }}</td>
                </tr>
              </tbody>
            </table>
          </div>
          <Pagination
            v-if="ledgerTotal > ledgerPageSize"
            :total="ledgerTotal"
            :page="ledgerPage"
            :page-size="ledgerPageSize"
            :show-page-size-selector="false"
            @update:page="loadLedger"
          />
        </div>
      </section>

      <RedeemPanel history-only />
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import Pagination from '@/components/common/Pagination.vue'
import RedeemPanel from '@/components/user/payment/RedeemPanel.vue'
import GiftActivationCard from '@/components/user/gift/GiftActivationCard.vue'
import { useAuthStore } from '@/stores/auth'
import { giftWalletAPI, type GiftWalletLedgerEntry, type GiftWalletLot, type GiftWalletSummary } from '@/api/giftWallet'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'

const { t } = useI18n()
const authStore = useAuthStore()
const paymentEnabled = computed(() => isFeatureFlagEnabled(FeatureFlags.payment))
const giftWalletEnabled = computed(() => !authStore.isSimpleMode && isFeatureFlagEnabled(FeatureFlags.giftWallet))

const giftSummary = ref<GiftWalletSummary | null>(null)
const showEligibleGroups = ref(false)
const giftTab = ref<'lots' | 'ledger'>('lots')

const lots = ref<GiftWalletLot[]>([])
const lotsTotal = ref(0)
const lotsPage = ref(1)
const lotsPageSize = 10
const lotsLoading = ref(false)

const ledger = ref<GiftWalletLedgerEntry[]>([])
const ledgerTotal = ref(0)
const ledgerPage = ref(1)
const ledgerPageSize = 10
const ledgerLoading = ref(false)

async function loadSummary() {
  try {
    giftSummary.value = await giftWalletAPI.getSummary()
  } catch {
    giftSummary.value = null
  }
}

async function loadLots(page = 1) {
  lotsPage.value = page
  lotsLoading.value = true
  try {
    const res = await giftWalletAPI.listLots({ page, page_size: lotsPageSize })
    lots.value = res.items ?? []
    lotsTotal.value = res.total ?? 0
  } catch {
    lots.value = []
  } finally {
    lotsLoading.value = false
  }
}

async function loadLedger(page = 1) {
  ledgerPage.value = page
  ledgerLoading.value = true
  try {
    const res = await giftWalletAPI.listLedger({ page, page_size: ledgerPageSize })
    ledger.value = res.items ?? []
    ledgerTotal.value = res.total ?? 0
  } catch {
    ledger.value = []
  } finally {
    ledgerLoading.value = false
  }
}

function switchGiftTab(tab: 'lots' | 'ledger') {
  giftTab.value = tab
  if (tab === 'lots' && !lots.value.length) void loadLots(1)
  if (tab === 'ledger' && !ledger.value.length) void loadLedger(1)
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

onMounted(() => {
  if (giftWalletEnabled.value) {
    void loadSummary()
    void loadLots(1)
  }
})
</script>
