<template>
  <AppLayout>
    <div class="space-y-5">
      <section v-if="checkinEnabled" class="card p-5">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <h2 class="font-semibold">{{ t('checkin.history') }}</h2>
          <router-link class="inline-flex items-center gap-1 text-sm hover:underline" to="/purchase/activity">
            {{ t('userConsole.records') }} <Icon name="arrowRight" size="sm" />
          </router-link>
        </div>
        <p v-if="!checkin" class="mt-4 text-sm" role="status">
          {{ t(checkinFailed ? 'common.error' : 'common.loading') }}
        </p>
        <p v-else-if="!checkin.history.length" class="mt-4 text-sm text-terra-muted dark:text-dark-300">{{ t('checkin.empty') }}</p>
        <ul v-else class="mt-3 max-h-72 divide-y divide-terra-line overflow-auto dark:divide-dark-700">
          <li v-for="entry in checkin.history" :key="entry.date" class="flex items-center justify-between py-3 text-sm tabular-nums">
            <time :datetime="entry.date">{{ entry.date }}</time>
            <strong class="text-primary-600 dark:text-primary-300">+${{ (entry.reward_cents / 100).toFixed(2) }}</strong>
          </li>
        </ul>
      </section>
      <template v-if="affiliateEnabled">
        <AffiliateLevelDetails v-if="detail" :detail="detail" :level-rebate-amounts="levelRebateAmounts" />
        <p v-else role="status">{{ t(affiliateFailed ? 'affiliate.loadFailed' : 'common.loading') }}</p>
        <AffiliateWithdrawHistory
          v-if="detail?.withdraw_enabled || detail?.pending_withdraw"
          @changed="loadAffiliate"
        />
      </template>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { getCheckin, type CheckinStatus } from '@/api/checkin'
import userAPI from '@/api/user'
import type { UserAffiliateDetail } from '@/types'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import AffiliateLevelDetails from '@/components/user/affiliate/AffiliateLevelDetails.vue'
import AffiliateWithdrawHistory from '@/components/user/affiliate/AffiliateWithdrawHistory.vue'
import { useAffiliateLevels } from '@/components/user/affiliate/useAffiliateLevels'

const { t } = useI18n()
const checkinEnabled = computed(() => isFeatureFlagEnabled(FeatureFlags.checkin))
const affiliateEnabled = computed(() => isFeatureFlagEnabled(FeatureFlags.affiliate))
const checkin = ref<CheckinStatus | null>(null)
const detail = ref<UserAffiliateDetail | null>(null)
const checkinFailed = ref(false)
const affiliateFailed = ref(false)
const { levelRebateAmounts } = useAffiliateLevels(detail)

async function loadAffiliate() {
  affiliateFailed.value = false
  try {
    detail.value = await userAPI.getAffiliateDetail()
  } catch {
    affiliateFailed.value = true
  }
}

watch(affiliateEnabled, enabled => {
  if (enabled) void loadAffiliate()
}, { immediate: true })

watch(checkinEnabled, async enabled => {
  if (!enabled) return
  checkinFailed.value = false
  try {
    checkin.value = await getCheckin()
  } catch {
    checkinFailed.value = true
  }
}, { immediate: true })
</script>
