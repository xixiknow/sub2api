<template>
  <BaseDialog
    :show="show"
    :title="t('giftWallet.workspace.activationRulesTitle')"
    width="wide"
    @close="$emit('close')"
  >
    <div v-if="loading" class="flex justify-center py-10">
      <LoadingSpinner />
    </div>
    <div v-else class="space-y-5 text-sm">
      <!-- Main toggles -->
      <div class="grid gap-3 sm:grid-cols-2">
        <label class="flex cursor-pointer items-center justify-between rounded-xl border border-gray-200 p-3.5 dark:border-dark-700">
          <span class="text-sm font-medium text-gray-900 dark:text-white">
            {{ t('giftWallet.campaignRisk.enableActivation') }}
          </span>
          <Toggle v-model="configForm.enabled" />
        </label>
        <label class="flex cursor-pointer items-center justify-between rounded-xl border border-gray-200 p-3.5 dark:border-dark-700">
          <span class="text-sm font-medium text-gray-900 dark:text-white">
            {{ t('giftWallet.campaignRisk.requireQQGroup') }}
          </span>
          <Toggle v-model="configForm.require_qq_group_activation" />
        </label>
      </div>

      <!-- Private-bot QQ group note (no whitelist needed) -->
      <div class="rounded-xl border border-blue-200 bg-blue-50/70 px-3.5 py-2.5 text-xs text-blue-900 dark:border-blue-800/60 dark:bg-blue-950/30 dark:text-blue-200">
        {{ t('giftWallet.workspace.privateBotGroupHint') }}
      </div>

      <!-- New/Old user cutoff + window -->
      <div class="grid gap-4 sm:grid-cols-2">
        <div>
          <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">
            {{ t('giftWallet.campaignRisk.campaignStartAt') }}
          </label>
          <input v-model="campaignStartLocal" type="datetime-local" class="input w-full text-sm" />
          <p class="mt-1 text-xs text-gray-400 dark:text-dark-400">
            {{ t('giftWallet.campaignRisk.campaignStartAtHint') }}
          </p>
        </div>
        <div>
          <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">
            {{ t('giftWallet.campaignRisk.activationWindowHours') }}
          </label>
          <input v-model.number="configForm.activation_window_hours" type="number" min="1" class="input w-full text-sm" />
        </div>
      </div>

      <!-- Advanced anti-abuse thresholds (collapsed by default) -->
      <details class="rounded-xl border border-gray-200 p-3.5 dark:border-dark-700">
        <summary class="cursor-pointer select-none text-xs font-semibold text-gray-700 dark:text-gray-200">
          {{ t('giftWallet.workspace.advancedRiskSettings') }}
        </summary>
        <div class="mt-4 space-y-4">
          <div class="grid gap-3 sm:grid-cols-3">
            <div>
              <label class="mb-1 block text-xs text-gray-600 dark:text-gray-300">
                {{ t('giftWallet.campaignRisk.captchaWindowHours') }}
              </label>
              <input v-model.number="configForm.captcha_window_hours" type="number" min="1" class="input w-full text-sm" />
            </div>
            <div>
              <label class="mb-1 block text-xs text-gray-600 dark:text-gray-300">
                {{ t('giftWallet.campaignRisk.reviewSLAHours') }}
              </label>
              <input v-model.number="configForm.review_sla_hours" type="number" min="1" class="input w-full text-sm" />
            </div>
            <div>
              <label class="mb-1 block text-xs text-gray-600 dark:text-gray-300">
                {{ t('giftWallet.campaignRisk.ruleVersion') }}
              </label>
              <input v-model.trim="configForm.rule_version" type="text" class="input w-full text-sm" />
            </div>
          </div>

          <div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
            <div>
              <label class="mb-1 block text-xs text-gray-600 dark:text-gray-300">
                {{ t('giftWallet.campaignRisk.browserFPWindowHours') }}
              </label>
              <input v-model.number="configForm.browser_fp_window_hours" type="number" min="1" class="input w-full text-sm" />
            </div>
            <div>
              <label class="mb-1 block text-xs text-gray-600 dark:text-gray-300">
                {{ t('giftWallet.campaignRisk.browserFPMaxAccounts') }}
              </label>
              <input v-model.number="configForm.browser_fp_max_accounts" type="number" min="1" class="input w-full text-sm" />
            </div>
            <div>
              <label class="mb-1 block text-xs text-gray-600 dark:text-gray-300">
                {{ t('giftWallet.campaignRisk.ipWindowMinutes') }}
              </label>
              <input v-model.number="configForm.ip_window_minutes" type="number" min="1" class="input w-full text-sm" />
            </div>
            <div>
              <label class="mb-1 block text-xs text-gray-600 dark:text-gray-300">
                {{ t('giftWallet.campaignRisk.ipMaxAccounts') }}
              </label>
              <input v-model.number="configForm.ip_max_accounts" type="number" min="1" class="input w-full text-sm" />
            </div>
          </div>

          <div class="grid gap-3 sm:grid-cols-2">
            <label class="flex cursor-pointer items-center gap-2 text-xs text-gray-700 dark:text-gray-300">
              <input v-model="configForm.enable_missing_web_flow_signal" type="checkbox" class="h-4 w-4 rounded" />
              {{ t('giftWallet.campaignRisk.enableSignalA') }}
            </label>
            <label class="flex cursor-pointer items-center gap-2 text-xs text-gray-700 dark:text-gray-300">
              <input v-model="configForm.enable_invite_relation_signal" type="checkbox" class="h-4 w-4 rounded" />
              {{ t('giftWallet.campaignRisk.enableSignalD') }}
            </label>
          </div>
        </div>
      </details>
    </div>

    <template #footer>
      <div class="flex justify-end gap-2">
        <button type="button" class="btn btn-secondary btn-sm" @click="$emit('close')">
          {{ t('common.cancel') }}
        </button>
        <button type="button" class="btn btn-primary btn-sm" :disabled="saving || loading" @click="saveConfig">
          {{ saving ? t('common.saving') : t('giftWallet.admin.saveConfig') }}
        </button>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import type { CampaignActivationConfig } from '@/api/admin/giftWallet'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Toggle from '@/components/common/Toggle.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'

const props = defineProps<{ show: boolean }>()
const emit = defineEmits<{ close: []; saved: [cfg: CampaignActivationConfig] }>()

const { t } = useI18n()
const appStore = useAppStore()

const loading = ref(false)
const saving = ref(false)
const campaignStartLocal = ref('')

const configForm = reactive<CampaignActivationConfig>({
  enabled: false,
  campaign_start_at: null,
  require_qq_group_activation: true,
  whitelisted_groups: [],
  activation_window_hours: 72,
  captcha_window_hours: 72,
  review_sla_hours: 24,
  rule_version: 'v1',
  browser_fp_window_hours: 24,
  browser_fp_max_accounts: 3,
  ip_window_minutes: 10,
  ip_max_accounts: 5,
  enable_missing_web_flow_signal: true,
  enable_invite_relation_signal: true
})

function toDateTimeLocal(iso: string | null): string {
  if (!iso) return ''
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return ''
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`
}

async function loadConfig() {
  loading.value = true
  try {
    const cfg = await adminAPI.giftWallet.getActivationConfig()
    Object.assign(configForm, {
      ...cfg,
      whitelisted_groups: []
    })
    campaignStartLocal.value = toDateTimeLocal(cfg.campaign_start_at)
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    loading.value = false
  }
}

async function saveConfig() {
  saving.value = true
  try {
    const payload: CampaignActivationConfig = {
      ...configForm,
      campaign_start_at: campaignStartLocal.value ? new Date(campaignStartLocal.value).toISOString() : null,
      whitelisted_groups: []
    }
    const saved = await adminAPI.giftWallet.updateActivationConfig(payload)
    Object.assign(configForm, {
      ...saved,
      whitelisted_groups: []
    })
    campaignStartLocal.value = toDateTimeLocal(saved.campaign_start_at)
    appStore.showSuccess(t('giftWallet.campaignRisk.saveSuccess'))
    emit('saved', saved)
    emit('close')
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    saving.value = false
  }
}

watch(
  () => props.show,
  (open) => {
    if (open) void loadConfig()
  },
  { immediate: true }
)
</script>
