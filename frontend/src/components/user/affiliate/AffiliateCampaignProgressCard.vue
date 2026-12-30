<template>
  <section
    v-if="visible"
    data-testid="affiliate-campaign-progress-card"
    class="card space-y-4 border-primary-200/70 bg-gradient-to-br from-primary-50/40 via-white to-white p-5 dark:border-primary-800/40 dark:from-primary-950/20 dark:via-dark-800 dark:to-dark-800"
  >
    <div class="flex flex-wrap items-start justify-between gap-3">
      <div>
        <div class="flex flex-wrap items-center gap-2">
          <h3 class="text-base font-semibold text-gray-900 dark:text-white">
            {{ progress!.campaign_name || t('giftWallet.inviteProgress.title') }}
          </h3>
          <span
            v-if="progress!.campaign_status"
            class="rounded-full px-2.5 py-0.5 text-xs font-medium"
            :class="campaignStatusClass(progress!.campaign_status)"
          >
            {{ formatCampaignStatus(progress!.campaign_status) }}
          </span>
        </div>
        <p v-if="progress!.invite_reward_enabled" class="mt-1 text-xs text-gray-600 dark:text-dark-300">
          {{
            t('giftWallet.inviteProgress.subtitle', {
              inviter: formatMoney(progress!.inviter_bonus_usd),
              inviteeTotal: formatMoney(progress!.register_bonus_usd + progress!.invitee_bonus_usd)
            })
          }}
        </p>
      </div>
      <button type="button" class="btn btn-secondary btn-sm" :disabled="loading" @click="load">
        {{ t('common.refresh') }}
      </button>
    </div>

    <!-- Summary metrics -->
    <div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
      <div class="rounded-xl border border-gray-200 bg-white/90 p-3 dark:border-dark-700 dark:bg-dark-900/60">
        <div class="text-xs text-gray-500 dark:text-dark-400">{{ t('giftWallet.inviteProgress.earned') }}</div>
        <div class="mt-1 font-mono text-lg font-semibold text-emerald-600 dark:text-emerald-400">
          ${{ formatMoney(progress!.total_earned_usd) }}
        </div>
      </div>
      <div class="rounded-xl border border-gray-200 bg-white/90 p-3 dark:border-dark-700 dark:bg-dark-900/60">
        <div class="text-xs text-gray-500 dark:text-dark-400">{{ t('giftWallet.inviteProgress.pending') }}</div>
        <div class="mt-1 font-mono text-lg font-semibold text-amber-600 dark:text-amber-400">
          ${{ formatMoney(progress!.total_pending_usd) }}
        </div>
      </div>
      <div class="rounded-xl border border-gray-200 bg-white/90 p-3 dark:border-dark-700 dark:bg-dark-900/60">
        <div class="text-xs text-gray-500 dark:text-dark-400">{{ t('giftWallet.inviteProgress.dailyQuota') }}</div>
        <div class="mt-1 font-mono text-lg font-semibold text-gray-900 dark:text-white">
          {{ progress!.inviter_daily_used }} /
          {{ progress!.inviter_daily_cap > 0 ? progress!.inviter_daily_cap : t('giftWallet.inviteProgress.unlimited') }}
        </div>
      </div>
      <div class="rounded-xl border border-gray-200 bg-white/90 p-3 dark:border-dark-700 dark:bg-dark-900/60">
        <div class="text-xs text-gray-500 dark:text-dark-400">{{ t('giftWallet.inviteProgress.totalQuota') }}</div>
        <div class="mt-1 font-mono text-lg font-semibold text-gray-900 dark:text-white">
          {{ progress!.inviter_total_used }} /
          {{ progress!.inviter_total_cap > 0 ? progress!.inviter_total_cap : t('giftWallet.inviteProgress.unlimited') }}
        </div>
      </div>
    </div>

    <!-- Invitee activation progress table -->
    <div v-if="!progress!.items.length" class="rounded-xl border border-dashed border-gray-200 py-6 text-center text-xs text-gray-500 dark:border-dark-700 dark:text-dark-400">
      {{ t('giftWallet.inviteProgress.empty') }}
    </div>
    <div v-else class="overflow-x-auto">
      <table class="min-w-full text-sm">
        <thead>
          <tr class="border-b border-gray-200 text-left text-xs text-gray-500 dark:border-dark-700 dark:text-dark-400">
            <th class="px-3 py-2">{{ t('giftWallet.inviteProgress.inviteeCol') }}</th>
            <th class="px-3 py-2">{{ t('giftWallet.inviteProgress.signedUpCol') }}</th>
            <th class="px-3 py-2">{{ t('giftWallet.inviteProgress.activationCol') }}</th>
            <th class="px-3 py-2 text-right">{{ t('giftWallet.inviteProgress.rewardCol') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="item in progress!.items"
            :key="item.activation_id"
            class="border-b border-gray-100 last:border-b-0 dark:border-dark-700"
          >
            <td class="px-3 py-2 font-mono text-xs text-gray-800 dark:text-gray-200">
              {{ item.invitee_email_masked }}
            </td>
            <td class="px-3 py-2 text-xs text-gray-500 whitespace-nowrap">
              {{ formatTime(item.signed_up_at) }}
            </td>
            <td class="px-3 py-2">
              <span class="rounded-full px-2 py-0.5 text-xs font-medium" :class="activationBadgeClass(item.status)">
                {{ formatActivationStatus(item.status) }}
              </span>
            </td>
            <td class="px-3 py-2 text-right text-xs">
              <span class="rounded-full px-2 py-0.5 font-medium" :class="rewardBadgeClass(item.invite_reward_status)">
                {{ formatRewardStatus(item.invite_reward_status) }}
                <template v-if="item.inviter_reward_usd > 0">
                  · ${{ formatMoney(item.inviter_reward_usd) }}
                </template>
              </span>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import { giftWalletAPI, type UserInviteProgressResponse } from '@/api/giftWallet'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'

const { t } = useI18n()
const authStore = useAuthStore()

const giftWalletEnabled = computed(() => !authStore.isSimpleMode && isFeatureFlagEnabled(FeatureFlags.giftWallet))
const progress = ref<UserInviteProgressResponse | null>(null)
const loading = ref(false)

const visible = computed(() => giftWalletEnabled.value && Boolean(progress.value?.enabled))

async function load() {
  if (!giftWalletEnabled.value) return
  loading.value = true
  try {
    progress.value = await giftWalletAPI.getInviteProgress()
  } catch {
    progress.value = null
  } finally {
    loading.value = false
  }
}

function formatMoney(v: number): string {
  return Number.isFinite(v) ? v.toFixed(2).replace(/\.00$/, '') : '0'
}

function formatTime(iso: string): string {
  const d = new Date(iso)
  return Number.isNaN(d.getTime()) ? iso : d.toLocaleString()
}

function formatCampaignStatus(s: string): string {
  return ['draft', 'active', 'paused', 'ended'].includes(s) ? t(`giftWallet.campaigns.status.${s}`) : s
}

function campaignStatusClass(s: string): string {
  if (s === 'active') return 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/40 dark:text-emerald-300'
  if (s === 'paused') return 'bg-amber-100 text-amber-800 dark:bg-amber-900/40 dark:text-amber-200'
  return 'bg-gray-100 text-gray-600 dark:bg-dark-700 dark:text-gray-300'
}

function formatActivationStatus(s: string): string {
  return ['pending_activation', 'pending_captcha', 'pending_review', 'approved', 'rejected', 'expired'].includes(s)
    ? t(`giftWallet.activation.status.${s}`)
    : s
}

function activationBadgeClass(s: string): string {
  switch (s) {
    case 'approved':
      return 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/40 dark:text-emerald-300'
    case 'pending_activation':
    case 'pending_captcha':
      return 'bg-amber-100 text-amber-800 dark:bg-amber-900/40 dark:text-amber-200'
    case 'pending_review':
      return 'bg-blue-100 text-blue-700 dark:bg-blue-900/40 dark:text-blue-300'
    case 'rejected':
      return 'bg-red-100 text-red-700 dark:bg-red-900/40 dark:text-red-300'
    default:
      return 'bg-gray-100 text-gray-600 dark:bg-dark-700 dark:text-gray-300'
  }
}

function formatRewardStatus(s: string): string {
  return ['none', 'reserved', 'granted', 'rejected', 'expired', 'skipped'].includes(s)
    ? t(`giftWallet.rewardStatus.${s}`)
    : s
}

function rewardBadgeClass(s: string): string {
  switch (s) {
    case 'granted':
      return 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/40 dark:text-emerald-300'
    case 'reserved':
      return 'bg-amber-100 text-amber-800 dark:bg-amber-900/40 dark:text-amber-200'
    case 'rejected':
      return 'bg-red-100 text-red-700 dark:bg-red-900/40 dark:text-red-300'
    default:
      return 'bg-gray-100 text-gray-600 dark:bg-dark-700 dark:text-gray-300'
  }
}

onMounted(() => {
  void load()
})
</script>
