<template>
  <div class="card" data-testid="gift-wallet-settings-card">
    <div class="flex flex-wrap items-start justify-between gap-3 border-b border-gray-100 px-6 py-4 dark:border-dark-700">
      <div>
        <h2 class="text-lg font-semibold text-gray-900 dark:text-white">
          {{ t('giftWallet.title') }}
        </h2>
        <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
          {{ t('giftWallet.settingsCard.description') }}
        </p>
      </div>
      <router-link
        to="/admin/gift-campaigns"
        class="inline-flex items-center gap-1 text-xs font-medium text-primary-600 hover:underline dark:text-primary-400"
      >
        {{ t('giftWallet.settingsCard.openCampaigns') }}
        <span aria-hidden="true">→</span>
      </router-link>
    </div>

    <div class="space-y-5 p-6">
      <div v-if="loading" class="flex justify-center py-6">
        <LoadingSpinner />
      </div>
      <div v-else-if="loadError" class="flex items-center justify-between gap-3 rounded-xl border border-red-200 bg-red-50/60 px-4 py-3 text-xs text-red-800 dark:border-red-800/60 dark:bg-red-950/30 dark:text-red-200">
        <span>{{ loadError }}</span>
        <button type="button" class="btn btn-secondary btn-sm shrink-0" @click="loadConfig">
          {{ t('common.refresh') }}
        </button>
      </div>
      <template v-else>
        <!-- Active holders banner -->
        <div
          v-if="holders && (holders.active_user_count > 0 || holders.total_available > 0)"
          class="rounded-xl border border-amber-200 bg-amber-50/70 px-4 py-3 text-xs text-amber-900 dark:border-amber-800/60 dark:bg-amber-950/30 dark:text-amber-200"
        >
          {{
            t('giftWallet.admin.holdersSummary', {
              users: holders.active_user_count,
              lots: holders.active_lot_count,
              amount: formatMoney(holders.total_available)
            })
          }}
        </div>

        <!-- Master toggle -->
        <div class="flex items-center justify-between">
          <div>
            <label class="text-sm font-medium text-gray-700 dark:text-gray-300">
              {{ t('giftWallet.admin.enableWallet') }}
            </label>
            <p class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">
              {{ t('giftWallet.settingsCard.enabledHint') }}
            </p>
          </div>
          <Toggle v-model="configForm.enabled" />
        </div>

        <!-- Expanded policy when enabled or when holders exist -->
        <div v-if="configForm.enabled || (holders && holders.active_user_count > 0)" class="space-y-5 border-t border-gray-100 pt-5 dark:border-dark-700">
          <!-- Sub-switches -->
          <div class="grid gap-4 sm:grid-cols-2">
            <div class="flex items-center justify-between rounded-xl border border-gray-200 px-4 py-3 dark:border-dark-700">
              <span class="text-sm font-medium text-gray-800 dark:text-gray-200">
                {{ t('giftWallet.admin.enableGrant') }}
              </span>
              <Toggle v-model="configForm.grant_enabled" />
            </div>
            <div class="flex items-center justify-between rounded-xl border border-gray-200 px-4 py-3 dark:border-dark-700">
              <span class="text-sm font-medium text-gray-800 dark:text-gray-200">
                {{ t('giftWallet.admin.enableConsume') }}
              </span>
              <Toggle v-model="configForm.consume_enabled" />
            </div>
          </div>

          <!-- Core numeric policy -->
          <div class="grid gap-4 md:grid-cols-3">
            <div>
              <label class="input-label">
                {{ t('giftWallet.admin.defaultMultiplier') }}
              </label>
              <input
                v-model.number="configForm.default_multiplier"
                type="number"
                step="0.1"
                min="0.01"
                class="input w-full"
              />
              <p class="mt-1 text-xs text-gray-400 dark:text-dark-400">
                {{ t('giftWallet.admin.defaultMultiplierHint') }}
              </p>
            </div>

            <div>
              <label class="input-label">
                {{ t('giftWallet.admin.defaultValidityDays') }}
              </label>
              <input
                v-model.number="configForm.default_validity_days"
                type="number"
                step="1"
                min="0"
                class="input w-full"
              />
            </div>

            <div>
              <label class="input-label">
                {{ t('giftWallet.admin.maxOverdraftUSD') }}
              </label>
              <input
                v-model.number="configForm.max_overdraft_usd"
                type="number"
                step="0.5"
                min="0"
                class="input w-full"
              />
              <p class="mt-1 text-xs text-gray-400 dark:text-dark-400">
                {{ t('giftWallet.admin.maxOverdraftHint') }}
              </p>
            </div>
          </div>

          <!-- Platform multipliers -->
          <div class="space-y-2.5 border-t border-gray-100 pt-4 dark:border-dark-700">
            <h3 class="text-sm font-semibold text-gray-900 dark:text-white">
              {{ t('giftWallet.admin.platformMultipliers') }}
            </h3>
            <div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
              <div
                v-for="opt in CONCRETE_PLATFORM_OPTIONS"
                :key="opt.value"
                class="rounded-lg border border-gray-200 p-3 dark:border-dark-700"
              >
                <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">
                  {{ opt.label }} ({{ opt.value }})
                </label>
                <input
                  v-model="platformMultiplierInputs[opt.value]"
                  type="number"
                  step="0.1"
                  min="0.01"
                  class="input w-full text-sm"
                  :placeholder="String(configForm.default_multiplier || 1)"
                />
              </div>
            </div>
          </div>

          <!-- Allowed single-platform standard groups -->
          <div class="space-y-2.5 border-t border-gray-100 pt-4 dark:border-dark-700">
            <div>
              <h3 class="text-sm font-semibold text-gray-900 dark:text-white">
                {{ t('giftWallet.admin.allowedGroups') }}
              </h3>
              <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
                {{ t('giftWallet.admin.allowedGroupsHint') }}
              </p>
            </div>

            <div
              v-if="!eligibleCandidateGroups.length"
              class="rounded-lg border border-dashed border-gray-200 p-5 text-center text-xs text-gray-500 dark:border-dark-700"
            >
              {{ t('giftWallet.noEligibleGroups') }}
            </div>
            <div v-else class="overflow-x-auto rounded-lg border border-gray-200 dark:border-dark-700">
              <table class="min-w-full text-sm">
                <thead>
                  <tr class="border-b border-gray-200 bg-gray-50 text-left text-xs text-gray-500 dark:border-dark-700 dark:bg-dark-900/50 dark:text-dark-400">
                    <th class="w-10 px-3 py-2"></th>
                    <th class="px-3 py-2">{{ t('common.name') }}</th>
                    <th class="px-3 py-2">Platform</th>
                    <th class="px-3 py-2 text-right">{{ t('giftWallet.admin.groupRateCol') }}</th>
                    <th class="w-44 px-3 py-2">{{ t('giftWallet.admin.giftMultiplierOverrideCol') }}</th>
                    <th class="px-3 py-2 text-right">{{ t('giftWallet.admin.effectiveGiftRateCol') }}</th>
                  </tr>
                </thead>
                <tbody>
                  <tr
                    v-for="group in eligibleCandidateGroups"
                    :key="group.id"
                    class="border-b border-gray-100 last:border-b-0 dark:border-dark-700"
                  >
                    <td class="px-3 py-2">
                      <input
                        type="checkbox"
                        class="h-4 w-4 rounded"
                        :checked="configForm.allowed_group_ids.includes(group.id)"
                        @change="toggleAllowedGroup(group.id)"
                      />
                    </td>
                    <td class="px-3 py-2 font-medium text-gray-900 dark:text-white">
                      {{ group.name }}
                      <span class="ml-1 text-xs text-gray-400">#{{ group.id }}</span>
                    </td>
                    <td class="px-3 py-2 text-xs text-gray-600 dark:text-gray-300">
                      {{ group.platform }}
                    </td>
                    <td class="px-3 py-2 text-right text-gray-600 dark:text-gray-300">
                      {{ trimRate(group.rate_multiplier) }}x
                    </td>
                    <td class="px-3 py-2">
                      <input
                        v-model="groupMultiplierInputs[String(group.id)]"
                        type="number"
                        step="0.1"
                        min="0.01"
                        class="input w-full py-1 text-xs"
                        :placeholder="t('giftWallet.admin.groupMultiplierPlaceholder')"
                      />
                    </td>
                    <td class="px-3 py-2 text-right font-medium text-amber-600 dark:text-amber-400">
                      {{ trimRate(effectiveMultiplierForGroup(group)) }}x
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>

        <!-- Standalone save button only when not embedded inside SettingsView unified save form -->
        <div v-if="!embedded" class="flex justify-end gap-2">
          <button type="button" class="btn btn-primary" :disabled="saving || !loaded" @click="handleSaveClick">
            {{ saving ? t('common.saving') : t('giftWallet.admin.saveConfig') }}
          </button>
        </div>
      </template>
    </div>

    <!-- Impact confirmation modal when disabling consume or clearing allowed groups -->
    <BaseDialog
      :show="showDisableConfirm"
      :title="t('giftWallet.admin.disableConfirmTitle')"
      width="narrow"
      @close="cancelDisableConfirm"
    >
      <p class="text-sm text-gray-700 dark:text-gray-300">
        {{
          t('giftWallet.admin.disableConfirmMessage', {
            users: holders?.active_user_count ?? 0,
            amount: formatMoney(holders?.total_available ?? 0)
          })
        }}
      </p>
      <template #footer>
        <div class="flex justify-end gap-2">
          <button type="button" class="btn btn-secondary" @click="cancelDisableConfirm">
            {{ t('common.cancel') }}
          </button>
          <button type="button" class="btn btn-primary" :disabled="saving" @click="confirmAndSaveConfig">
            {{ t('common.confirm') }}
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
import type { GiftWalletConfig, GiftWalletHoldersSummary } from '@/api/admin/giftWallet'
import { CONCRETE_PLATFORM_OPTIONS } from '@/constants/platforms'
import type { AdminGroup } from '@/types'
import { useAppStore } from '@/stores'
import { extractApiErrorMessage } from '@/utils/apiError'
import Toggle from '@/components/common/Toggle.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'

withDefaults(defineProps<{ embedded?: boolean }>(), {
  embedded: false
})

const { t } = useI18n()
const appStore = useAppStore()

const loading = ref(true)
const loaded = ref(false)
const loadError = ref('')
const saving = ref(false)
const showDisableConfirm = ref(false)
const holders = ref<GiftWalletHoldersSummary | null>(null)
const previousConfig = ref<GiftWalletConfig | null>(null)
const allGroups = ref<AdminGroup[]>([])

let pendingConfirmResolver: ((confirmed: boolean) => void) | null = null

const configForm = reactive<GiftWalletConfig>({
  enabled: false,
  grant_enabled: false,
  consume_enabled: false,
  default_multiplier: 1,
  platform_multipliers: {},
  group_multipliers: {},
  allowed_group_ids: [],
  default_validity_days: 30,
  max_overdraft_usd: 2
})

const platformMultiplierInputs = reactive<Record<string, string>>({})
const groupMultiplierInputs = reactive<Record<string, string>>({})

const eligibleCandidateGroups = computed(() =>
  allGroups.value.filter(
    (g) => g.status === 'active' && g.subscription_type === 'standard' && g.platform !== 'composite'
  )
)

function parsePositiveNumber(raw: string | number | undefined): number | null {
  if (raw === undefined || raw === null || raw === '') return null
  const num = Number(raw)
  return Number.isFinite(num) && num > 0 ? num : null
}

function toggleAllowedGroup(groupId: number) {
  const idx = configForm.allowed_group_ids.indexOf(groupId)
  if (idx >= 0) {
    configForm.allowed_group_ids.splice(idx, 1)
  } else {
    configForm.allowed_group_ids.push(groupId)
  }
}

function effectiveMultiplierForGroup(group: AdminGroup): number {
  const gVal = parsePositiveNumber(groupMultiplierInputs[String(group.id)])
  if (gVal !== null) return gVal
  const pVal = parsePositiveNumber(platformMultiplierInputs[group.platform])
  if (pVal !== null) return pVal
  return configForm.default_multiplier > 0 ? configForm.default_multiplier : 1
}

function buildConfigPayload(): GiftWalletConfig {
  const platformMultipliers: Record<string, number> = {}
  for (const [k, v] of Object.entries(platformMultiplierInputs)) {
    const parsed = parsePositiveNumber(v)
    if (parsed !== null) platformMultipliers[k] = parsed
  }
  const groupMultipliers: Record<string, number> = {}
  for (const [k, v] of Object.entries(groupMultiplierInputs)) {
    const parsed = parsePositiveNumber(v)
    if (parsed !== null) groupMultipliers[k] = parsed
  }
  return {
    enabled: Boolean(configForm.enabled),
    grant_enabled: Boolean(configForm.grant_enabled),
    consume_enabled: Boolean(configForm.consume_enabled),
    default_multiplier: Number(configForm.default_multiplier) || 1,
    platform_multipliers: platformMultipliers,
    group_multipliers: groupMultipliers,
    allowed_group_ids: [...new Set(configForm.allowed_group_ids)].sort((a, b) => a - b),
    default_validity_days: Math.max(0, Math.floor(Number(configForm.default_validity_days) || 0)),
    max_overdraft_usd: Math.max(0, Number(configForm.max_overdraft_usd) || 0)
  }
}

function serializeComparable(cfg: GiftWalletConfig | null): string {
  if (!cfg) return ''
  const sortObj = (obj: Record<string, number> | undefined) =>
    Object.keys(obj ?? {})
      .sort()
      .reduce<Record<string, number>>((acc, k) => {
        acc[k] = (obj ?? {})[k]
        return acc
      }, {})
  return JSON.stringify({
    enabled: Boolean(cfg.enabled),
    grant_enabled: Boolean(cfg.grant_enabled),
    consume_enabled: Boolean(cfg.consume_enabled),
    default_multiplier: Number(cfg.default_multiplier) || 0,
    platform_multipliers: sortObj(cfg.platform_multipliers),
    group_multipliers: sortObj(cfg.group_multipliers),
    allowed_group_ids: [...new Set(cfg.allowed_group_ids ?? [])].sort((a, b) => a - b),
    default_validity_days: Number(cfg.default_validity_days) || 0,
    max_overdraft_usd: Number(cfg.max_overdraft_usd) || 0
  })
}

const isDirty = computed(() => {
  if (!loaded.value || !previousConfig.value) return false
  return serializeComparable(buildConfigPayload()) !== serializeComparable(previousConfig.value)
})

function applyConfigResponse(cfg: GiftWalletConfig, h: GiftWalletHoldersSummary) {
  previousConfig.value = JSON.parse(JSON.stringify(cfg))
  holders.value = h
  configForm.enabled = cfg.enabled
  configForm.grant_enabled = cfg.grant_enabled
  configForm.consume_enabled = cfg.consume_enabled
  configForm.default_multiplier = cfg.default_multiplier
  configForm.default_validity_days = cfg.default_validity_days
  configForm.max_overdraft_usd = cfg.max_overdraft_usd
  configForm.allowed_group_ids = [...(cfg.allowed_group_ids ?? [])]

  for (const key of Object.keys(platformMultiplierInputs)) delete platformMultiplierInputs[key]
  for (const [k, v] of Object.entries(cfg.platform_multipliers ?? {})) {
    platformMultiplierInputs[k] = String(v)
  }
  for (const key of Object.keys(groupMultiplierInputs)) delete groupMultiplierInputs[key]
  for (const [k, v] of Object.entries(cfg.group_multipliers ?? {})) {
    groupMultiplierInputs[k] = String(v)
  }
}

async function loadConfig() {
  loading.value = true
  loadError.value = ''
  try {
    if (!adminAPI.giftWallet?.getConfig) {
      loaded.value = false
      return
    }
    const [resp, groups] = await Promise.all([
      adminAPI.giftWallet.getConfig(),
      adminAPI.groups.getAll()
    ])
    allGroups.value = groups ?? []
    applyConfigResponse(resp.config, resp.holders)
    loaded.value = true
  } catch (err) {
    loadError.value = extractApiErrorMessage(err, t('common.unknownError'))
  } finally {
    loading.value = false
  }
}

function needsDisableImpactConfirm(nextCfg: GiftWalletConfig): boolean {
  if (!holders.value || holders.value.active_user_count <= 0 || holders.value.total_available <= 0) {
    return false
  }
  const prev = previousConfig.value
  if (!prev) return false
  const disablingWallet = prev.enabled && !nextCfg.enabled
  const disablingConsume = prev.consume_enabled && !nextCfg.consume_enabled
  const clearingGroups = (prev.allowed_group_ids?.length ?? 0) > 0 && nextCfg.allowed_group_ids.length === 0
  return disablingWallet || disablingConsume || clearingGroups
}

function waitForDisableConfirm(): Promise<boolean> {
  showDisableConfirm.value = true
  return new Promise<boolean>((resolve) => {
    pendingConfirmResolver = resolve
  })
}

function cancelDisableConfirm() {
  showDisableConfirm.value = false
  if (pendingConfirmResolver) {
    const r = pendingConfirmResolver
    pendingConfirmResolver = null
    r(false)
  }
}

function handleSaveClick() {
  const payload = buildConfigPayload()
  if (needsDisableImpactConfirm(payload)) {
    showDisableConfirm.value = true
    return
  }
  void persistConfig(payload, false)
}

async function confirmAndSaveConfig() {
  showDisableConfirm.value = false
  if (pendingConfirmResolver) {
    const r = pendingConfirmResolver
    pendingConfirmResolver = null
    r(true)
    return
  }
  await persistConfig(buildConfigPayload(), false)
}

async function persistConfig(payload: GiftWalletConfig, silentSuccess: boolean): Promise<boolean> {
  saving.value = true
  try {
    const resp = await adminAPI.giftWallet.updateConfig(payload)
    applyConfigResponse(resp.config, resp.holders)
    if (!silentSuccess) {
      appStore.showSuccess(t('giftWallet.admin.saveSuccess'))
      void appStore.fetchPublicSettings(true)
    }
    return true
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
    return false
  } finally {
    saving.value = false
  }
}

/**
 * Invoked by SettingsView's unified Save button so Gift Wallet configuration
 * persists alongside all other feature toggles with a single save action.
 */
async function saveFromParent(): Promise<'saved' | 'unchanged' | 'cancelled' | 'error'> {
  if (!loaded.value || !isDirty.value) {
    return 'unchanged'
  }
  const payload = buildConfigPayload()
  if (needsDisableImpactConfirm(payload)) {
    const confirmed = await waitForDisableConfirm()
    if (!confirmed) {
      return 'cancelled'
    }
  }
  const ok = await persistConfig(payload, true)
  return ok ? 'saved' : 'error'
}

defineExpose({
  isDirty,
  saveFromParent
})

function formatMoney(v: number): string {
  return Number(v || 0).toFixed(Math.abs(v || 0) >= 100 ? 2 : 4)
}

function trimRate(v: number): string {
  return Number(v || 0).toFixed(4).replace(/\.?0+$/, '')
}

onMounted(() => {
  void loadConfig()
})
</script>
