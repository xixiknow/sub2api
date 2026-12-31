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
      <GiftWalletPanel v-if="giftWalletEnabled" />

      <RedeemPanel history-only />
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import RedeemPanel from '@/components/user/payment/RedeemPanel.vue'
import GiftActivationCard from '@/components/user/gift/GiftActivationCard.vue'
import GiftWalletPanel from '@/components/user/gift/GiftWalletPanel.vue'
import { useAuthStore } from '@/stores/auth'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'

const { t } = useI18n()
const authStore = useAuthStore()
const paymentEnabled = computed(() => isFeatureFlagEnabled(FeatureFlags.payment))
const giftWalletEnabled = computed(() => !authStore.isSimpleMode && isFeatureFlagEnabled(FeatureFlags.giftWallet))
</script>
