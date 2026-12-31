<template>
  <AppLayout>
    <div class="mx-auto max-w-4xl space-y-5">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <h2 class="font-semibold">{{ t('giftWallet.title') }}</h2>
        <div class="flex flex-wrap gap-2">
          <router-link to="/purchase" class="btn btn-secondary">
            {{ t('userConsole.wallet') }} <Icon name="arrowRight" size="sm" />
          </router-link>
          <router-link to="/purchase/activity" class="btn btn-secondary">
            {{ t('userConsole.records') }} <Icon name="arrowRight" size="sm" />
          </router-link>
        </div>
      </div>

      <template v-if="giftWalletEnabled">
        <GiftActivationCard />
        <GiftWalletPanel default-show-eligible-groups />
      </template>

      <div v-else class="card py-14 text-center text-sm text-gray-500 dark:text-dark-400">
        {{ t('giftWallet.disabledHint') }}
      </div>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import GiftActivationCard from '@/components/user/gift/GiftActivationCard.vue'
import GiftWalletPanel from '@/components/user/gift/GiftWalletPanel.vue'
import { useAuthStore } from '@/stores/auth'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'

const { t } = useI18n()
const authStore = useAuthStore()
const giftWalletEnabled = computed(() => !authStore.isSimpleMode && isFeatureFlagEnabled(FeatureFlags.giftWallet))

onMounted(() => {
  void authStore.refreshUser().catch(() => {})
})
</script>
