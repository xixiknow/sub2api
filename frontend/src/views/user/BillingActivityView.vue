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
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'

const { t } = useI18n()
const paymentEnabled = computed(() => isFeatureFlagEnabled(FeatureFlags.payment))
</script>
