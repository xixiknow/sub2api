<template>
  <section class="card min-w-0 p-5">
    <h2 class="font-semibold">{{ t('userConsole.apiAccess') }}</h2>
    <p class="mb-1.5 mt-4 text-xs text-terra-muted dark:text-dark-300">Base URL</p>
    <button
      type="button"
      class="flex w-full items-center gap-3 rounded-lg border border-terra-line bg-terra-surface px-3 py-2.5 text-left transition-colors hover:border-primary-500 dark:border-dark-600 dark:bg-dark-900 dark:hover:border-primary-400"
      :aria-label="t('userConsole.copyUrl')"
      :title="apiBase"
      @click="copyToClipboard(apiBase)"
    >
      <code class="min-w-0 flex-1 truncate text-xs">{{ apiBase }}</code>
      <Icon :name="copied ? 'check' : 'copy'" size="sm" class="shrink-0 text-terra-muted dark:text-dark-300" />
    </button>
    <div class="mt-4 flex flex-wrap gap-2">
      <router-link to="/keys?create=1" class="btn btn-primary grow-[4] gap-1.5 whitespace-nowrap px-2">
        <Icon name="key" size="sm" /> {{ t('dashboard.createApiKey') }}
      </router-link>
      <div v-if="!authStore.isSimpleMode" class="flex gap-2" :class="{ 'grow': canRecharge }">
        <router-link v-if="canRecharge" to="/purchase?tab=recharge" class="btn btn-secondary grow gap-1.5 whitespace-nowrap px-2">
          <Icon name="creditCard" size="sm" /> {{ t('nav.recharge') }}
        </router-link>
        <router-link to="/purchase?tab=redeem" class="btn btn-secondary grow gap-1.5 whitespace-nowrap" :class="{ 'px-2': canRecharge }">
          <Icon name="gift" size="sm" /> {{ t('dashboard.redeemCode') }}
        </router-link>
      </div>
    </div>
    <nav class="mt-4 divide-y divide-terra-line text-sm dark:divide-dark-600" :aria-label="t('dashboard.quickActions')">
      <router-link
        v-for="page in modelPages"
        :key="page.path"
        :to="page.to ?? page.path"
        class="flex items-center gap-2 py-3 hover:text-primary-600 dark:hover:text-primary-300"
      >
        <Icon :name="page.path === '/monitor' ? 'chart' : 'grid'" size="sm" />
        {{ page.label }}
        <Icon name="chevronRight" size="sm" class="ml-auto text-terra-muted dark:text-dark-300" />
      </router-link>
      <a v-if="docUrl" :href="docUrl" target="_blank" rel="noopener noreferrer" class="flex items-center gap-2 pt-3 hover:text-primary-600 dark:hover:text-primary-300">
        <Icon name="book" size="sm" /> {{ t('nav.docs') }}
        <Icon name="arrowRight" size="sm" class="ml-auto -rotate-45 text-terra-muted dark:text-dark-300" />
      </a>
    </nav>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { useClipboard } from '@/composables/useClipboard'
import { useConsoleNavigation } from '@/composables/useConsoleNavigation'
import { sanitizeUrl } from '@/utils/url'

const { t } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()
const { copied, copyToClipboard } = useClipboard()
const { sections } = useConsoleNavigation()
const canRecharge = computed(() => {
  const settings = appStore.cachedPublicSettings
  return settings?.payment_enabled === true && !settings.payment_balance_disabled
})
const modelPages = computed(() => {
  const pages = sections.value.find(section => section.id === 'models')?.pages ?? []
  return pages.filter((page, index) => index === 0 || page.path === '/monitor')
})
const docUrl = computed(() => sanitizeUrl(appStore.docUrl))
const apiBase = computed(() => appStore.cachedPublicSettings?.api_base_url?.trim() || window.location.origin)
</script>
