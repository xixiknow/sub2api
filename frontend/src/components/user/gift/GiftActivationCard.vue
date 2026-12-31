<template>
  <section
    v-if="visible"
    data-testid="gift-activation-card"
    class="card space-y-4 border-amber-200/80 bg-gradient-to-br from-amber-50/50 via-white to-white p-5 dark:border-amber-800/50 dark:from-amber-950/20 dark:via-dark-800 dark:to-dark-800"
  >
    <div class="flex flex-wrap items-start justify-between gap-3">
      <div>
        <div class="flex flex-wrap items-center gap-2">
          <h3 class="text-base font-semibold text-gray-900 dark:text-white">
            {{ t('giftWallet.activation.title') }}
          </h3>
          <span
            v-if="activation"
            class="rounded-full px-2.5 py-0.5 text-xs font-medium"
            :class="statusBadgeClass(activation.status)"
          >
            {{ formatStatus(activation.status) }}
          </span>
        </div>
        <p v-if="activation?.status === 'pending_activation'" class="mt-1 text-xs text-gray-600 dark:text-dark-300">
          {{ t('giftWallet.activation.subtitle') }}
        </p>
        <div v-if="expectedBaseBonus > 0" class="mt-2 flex flex-wrap items-center gap-2 text-xs">
          <span class="rounded-lg bg-amber-100/80 px-2 py-0.5 font-mono font-medium text-amber-900 dark:bg-amber-950/50 dark:text-amber-200">
            {{ t('giftWallet.sourceType.register') }}: ${{ formatBonus(expectedBaseBonus) }}
            <template v-if="activation?.base_reward_status && activation.base_reward_status !== 'none'">
              · {{ formatRewardStatus(activation.base_reward_status) }}
            </template>
          </span>
          <span
            v-if="showInviteeBonusPill"
            class="rounded-lg bg-emerald-100/80 px-2 py-0.5 font-mono font-medium text-emerald-900 dark:bg-emerald-950/50 dark:text-emerald-200"
          >
            {{ t('giftWallet.sourceType.invite') }}: +${{ formatBonus(expectedInviteeBonus) }}
            <template v-if="activation?.invite_reward_status && activation.invite_reward_status !== 'none'">
              · {{ formatRewardStatus(activation.invite_reward_status) }}
            </template>
          </span>
        </div>
      </div>
      <button
        type="button"
        class="btn btn-secondary btn-sm"
        :disabled="loading"
        @click="loadStatus"
      >
        {{ t('giftWallet.activation.refreshStatus') }}
      </button>
    </div>

    <!-- Approved state -->
    <div
      v-if="activation?.status === 'approved'"
      class="rounded-xl border border-emerald-200 bg-emerald-50/70 p-3 text-sm text-emerald-900 dark:border-emerald-800/60 dark:bg-emerald-950/30 dark:text-emerald-200"
    >
      <p class="font-medium">{{ t('giftWallet.activation.approvedTitle') }}</p>
      <p class="mt-1 text-xs opacity-90">{{ t('giftWallet.activation.approvedDesc') }}</p>
    </div>

    <!-- Pending Activation: 3-step minimal guide + 5s auto-polling -->
    <div v-else-if="activation?.status === 'pending_activation'" class="space-y-4">
      <div class="grid gap-3 md:grid-cols-3">
        <!-- Step 1 -->
        <div class="rounded-xl border border-gray-200 bg-white/90 p-3.5 dark:border-dark-700 dark:bg-dark-900/60">
          <p class="text-xs font-semibold text-gray-900 dark:text-white">
            {{ t('giftWallet.activation.step1Title') }}
          </p>
          <div v-if="status?.whitelisted_groups?.length" class="mt-2 space-y-1.5">
            <div
              v-for="group in status.whitelisted_groups"
              :key="group.group_number + group.name"
              class="flex flex-wrap items-center justify-between gap-2 rounded-lg bg-gray-50 px-2.5 py-1.5 text-xs dark:bg-dark-800"
            >
              <div>
                <div class="font-medium text-gray-800 dark:text-gray-200">{{ group.name || group.group_number }}</div>
                <div v-if="group.group_number" class="font-mono text-[11px] text-gray-500">
                  {{ t('giftWallet.activation.groupNumber', { number: group.group_number }) }}
                </div>
              </div>
              <a
                v-if="group.join_url"
                :href="sanitizeUrl(group.join_url)"
                target="_blank"
                rel="noopener noreferrer"
                class="text-xs font-medium text-primary-600 hover:underline dark:text-primary-400"
              >
                {{ t('giftWallet.activation.joinGroup') }}
              </a>
            </div>
          </div>
          <p v-else class="mt-2 text-xs leading-5 text-gray-600 dark:text-dark-300">
            {{ t('giftWallet.activation.step1FallbackHint') }}
          </p>
        </div>

        <!-- Step 2 -->
        <div class="rounded-xl border border-gray-200 bg-white/90 p-3.5 dark:border-dark-700 dark:bg-dark-900/60">
          <p class="text-xs font-semibold text-gray-900 dark:text-white">
            {{ t('giftWallet.activation.step2Title') }}
          </p>
          <div class="mt-2 space-y-2">
            <template v-if="activeCode">
              <div class="flex items-center gap-2">
                <code class="rounded bg-amber-50 px-2 py-1 font-mono text-xs font-semibold text-amber-900 dark:bg-amber-950/40 dark:text-amber-200">
                  {{ activateCommand }}
                </code>
                <button type="button" class="btn btn-primary btn-sm text-xs" @click="copyCommand">
                  {{ copied ? t('common.copied') : t('giftWallet.activation.copyCommand') }}
                </button>
              </div>
              <p class="text-[11px] text-gray-500 dark:text-dark-400">
                {{ t('giftWallet.activation.codeExpires', { seconds: codeRemaining }) }}
              </p>
            </template>
            <button
              v-else
              type="button"
              class="btn btn-primary btn-sm"
              :disabled="generating || !status?.can_generate_code"
              @click="generateCode"
            >
              {{ codeInfo ? t('giftWallet.activation.regenerateCode') : t('giftWallet.activation.generateCode') }}
            </button>
          </div>
        </div>

        <!-- Step 3 -->
        <div class="rounded-xl border border-gray-200 bg-white/90 p-3.5 dark:border-dark-700 dark:bg-dark-900/60">
          <p class="text-xs font-semibold text-gray-900 dark:text-white">
            {{ t('giftWallet.activation.step3Title') }}
          </p>
          <p class="mt-2 text-xs leading-5 text-gray-600 dark:text-dark-300">
            {{ t('giftWallet.activation.step3Desc') }}
          </p>
        </div>
      </div>

      <p v-if="activation.window_expires_at" class="text-xs text-gray-500 dark:text-dark-400">
        {{ t('giftWallet.activation.deadlineHint', { time: formatTime(activation.window_expires_at) }) }}
      </p>
    </div>

    <!-- Pending Secondary Captcha -->
    <div v-else-if="activation?.status === 'pending_captcha'" class="space-y-3">
      <div class="rounded-xl border border-amber-200 bg-amber-50/70 p-3.5 text-sm text-amber-900 dark:border-amber-800/60 dark:bg-amber-950/30 dark:text-amber-200">
        <p class="font-medium">{{ t('giftWallet.activation.captchaTitle') }}</p>
        <p class="mt-1 text-xs opacity-90">{{ t('giftWallet.activation.captchaDesc') }}</p>
        <p v-if="activation.window_expires_at" class="mt-1 text-xs opacity-80">
          {{ t('giftWallet.activation.deadlineHint', { time: formatTime(activation.window_expires_at) }) }}
        </p>
      </div>

      <div v-if="captchaReady" class="space-y-3">
        <CaptchaChallenge
          ref="captchaRef"
          :turnstile-enabled="!!publicSettings?.turnstile_enabled"
          :turnstile-site-key="publicSettings?.turnstile_site_key || ''"
          :tencent-enabled="!!publicSettings?.tencent_captcha_enabled"
          :tencent-app-id="publicSettings?.tencent_captcha_app_id || ''"
          :tencent-region="publicSettings?.tencent_captcha_region"
          :aliyun-enabled="!!publicSettings?.aliyun_captcha_enabled"
          :aliyun-scene-id="publicSettings?.aliyun_captcha_scene_id"
          :aliyun-prefix="publicSettings?.aliyun_captcha_prefix"
          :aliyun-region="publicSettings?.aliyun_captcha_region"
          @verify="onCaptchaVerify"
          @expire="clearCaptcha"
          @error="clearCaptcha"
        />
        <button
          type="button"
          class="btn btn-primary btn-sm"
          :disabled="verifyingCaptcha || (!!publicSettings?.turnstile_enabled && !captchaToken)"
          @click="submitCaptcha"
        >
          {{ verifyingCaptcha ? t('common.verifying') : t('giftWallet.activation.submitCaptcha') }}
        </button>
      </div>
    </div>

    <!-- Pending Review -->
    <div v-else-if="activation?.status === 'pending_review'" class="space-y-3">
      <div class="rounded-xl border border-blue-200 bg-blue-50/70 p-3.5 text-sm text-blue-900 dark:border-blue-800/60 dark:bg-blue-950/30 dark:text-blue-200">
        <p class="font-medium">{{ t('giftWallet.activation.reviewTitle') }}</p>
        <p class="mt-1 text-xs opacity-90">{{ t('giftWallet.activation.reviewDesc') }}</p>
      </div>
    </div>

    <!-- Rejected -->
    <div v-else-if="activation?.status === 'rejected'" class="space-y-3">
      <div class="rounded-xl border border-red-200 bg-red-50/70 p-3.5 text-sm text-red-900 dark:border-red-800/60 dark:bg-red-950/30 dark:text-red-200">
        <p class="font-medium">{{ t('giftWallet.activation.rejectedTitle') }}</p>
        <p v-if="activation.review_note" class="mt-1 text-xs opacity-90">{{ activation.review_note }}</p>
      </div>
    </div>

    <!-- Expired -->
    <div v-else-if="activation?.status === 'expired'" class="rounded-xl border border-gray-200 bg-gray-50 p-3.5 text-sm text-gray-700 dark:border-dark-700 dark:bg-dark-900 dark:text-gray-300">
      <p class="font-medium">{{ t('giftWallet.activation.expiredTitle') }}</p>
      <p class="mt-1 text-xs opacity-80">{{ t('giftWallet.activation.expiredDesc') }}</p>
    </div>

    <!-- Single-attempt Appeal Box -->
    <div
      v-if="activation && (status?.can_appeal || activation.appeal_status !== 'none')"
      class="border-t border-gray-200 pt-3 dark:border-dark-700"
    >
      <div v-if="activation.appeal_status !== 'none'" class="text-xs text-gray-600 dark:text-gray-300 space-y-1">
        <span class="font-medium">{{ formatAppealStatus(activation.appeal_status) }}</span>
        <p v-if="activation.appeal_reason" class="text-gray-500">{{ activation.appeal_reason }}</p>
        <p v-if="activation.appeal_resolution_note" class="text-primary-600 dark:text-primary-400">
          {{ activation.appeal_resolution_note }}
        </p>
      </div>
      <div v-else-if="status?.can_appeal" class="space-y-2">
        <p class="text-xs font-medium text-gray-700 dark:text-gray-300">{{ t('giftWallet.activation.appealTitle') }}</p>
        <div class="flex flex-wrap gap-2">
          <input
            v-model.trim="appealReason"
            type="text"
            maxlength="500"
            class="input flex-1 text-xs"
            :placeholder="t('giftWallet.activation.appealPlaceholder')"
          />
          <button
            type="button"
            class="btn btn-secondary btn-sm"
            :disabled="submittingAppeal || !appealReason"
            @click="submitAppeal"
          >
            {{ submittingAppeal ? t('common.submitting') : t('giftWallet.activation.submitAppeal') }}
          </button>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { giftWalletAPI, type GiftActivationCode, type UserGiftActivationStatus } from '@/api/giftWallet'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'
import { extractApiErrorMessage } from '@/utils/apiError'
import { sanitizeUrl } from '@/utils/url'
import { useClipboard } from '@/composables/useClipboard'
import CaptchaChallenge from '@/components/CaptchaChallenge.vue'

const { t } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()
const { copied, copyToClipboard } = useClipboard()

const giftWalletEnabled = computed(() => !authStore.isSimpleMode && isFeatureFlagEnabled(FeatureFlags.giftWallet))
const publicSettings = computed(() => appStore.cachedPublicSettings)
const status = ref<UserGiftActivationStatus | null>(null)
const loading = ref(false)
const generating = ref(false)
const codeInfo = ref<GiftActivationCode | null>(null)
const nowMs = ref(Date.now())
let timer: ReturnType<typeof setInterval> | undefined
let tickCount = 0

// Secondary captcha state
const captchaRef = ref<InstanceType<typeof CaptchaChallenge> | null>(null)
const captchaToken = ref('')
const captchaRandstr = ref('')
const verifyingCaptcha = ref(false)

// Appeal state
const appealReason = ref('')
const submittingAppeal = ref(false)

const activation = computed(() => status.value?.activation ?? null)
const expectedBaseBonus = computed(() =>
  Number(activation.value?.base_reward_usd || status.value?.register_bonus_usd || 0)
)
const expectedInviteeBonus = computed(() =>
  Number(activation.value?.invitee_reward_usd || status.value?.invitee_bonus_usd || 0)
)
const showInviteeBonusPill = computed(() =>
  expectedInviteeBonus.value > 0 &&
  Boolean(status.value?.has_inviter || activation.value?.inviter_user_id) &&
  (Boolean(status.value?.invite_reward_enabled) ||
    Boolean(activation.value?.invite_reward_status && activation.value.invite_reward_status !== 'none'))
)

function formatBonus(v: number): string {
  return Number.isFinite(v) ? v.toFixed(2).replace(/\.00$/, '') : '0'
}

function formatRewardStatus(s: string): string {
  return ['none', 'reserved', 'granted', 'rejected', 'expired', 'skipped'].includes(s)
    ? t(`giftWallet.rewardStatus.${s}`)
    : s
}
const visible = computed(() =>
  giftWalletEnabled.value &&
  Boolean(status.value?.enabled) &&
  Boolean(status.value?.eligible) &&
  !status.value?.is_legacy_user
)

const codeRemaining = computed(() => {
  if (!codeInfo.value) return 0
  return Math.max(0, Math.ceil((new Date(codeInfo.value.expires_at).getTime() - nowMs.value) / 1000))
})
const activeCode = computed(() => codeRemaining.value > 0)
const activateCommand = computed(() => `/激活 ${codeInfo.value?.code ?? ''}`)

const actionCaptchaEnabled = computed(() => {
  const s = publicSettings.value
  return Boolean(
    (s?.tencent_captcha_enabled && s?.tencent_captcha_app_id) ||
    (s?.aliyun_captcha_enabled && s?.aliyun_captcha_scene_id && s?.aliyun_captcha_prefix)
  )
})
const captchaReady = computed(() => {
  const s = publicSettings.value
  return Boolean((s?.turnstile_enabled && s?.turnstile_site_key) || actionCaptchaEnabled.value)
})

function stopPolling() {
  if (timer) clearInterval(timer)
  timer = undefined
}

function startPolling() {
  stopPolling()
  tickCount = 0
  timer = setInterval(() => {
    nowMs.value = Date.now()
    if (!activeCode.value) {
      stopPolling()
      return
    }
    if (++tickCount % 5 === 0) {
      void loadStatus().then(() => {
        if (activation.value?.status && activation.value.status !== 'pending_activation') {
          codeInfo.value = null
          stopPolling()
        }
      })
    }
  }, 1000)
}

async function loadStatus() {
  if (!giftWalletEnabled.value) return
  loading.value = true
  try {
    status.value = await giftWalletAPI.getActivationStatus()
  } catch {
    status.value = null
  } finally {
    loading.value = false
  }
}

async function generateCode() {
  generating.value = true
  try {
    codeInfo.value = await giftWalletAPI.createActivationCode()
    nowMs.value = Date.now()
    startPolling()
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
    await loadStatus()
  } finally {
    generating.value = false
  }
}

function copyCommand() {
  void copyToClipboard(activateCommand.value, t('common.copied'))
}

function onCaptchaVerify(token: string, randstr = '') {
  captchaToken.value = token
  captchaRandstr.value = randstr
}

function clearCaptcha() {
  captchaToken.value = ''
  captchaRandstr.value = ''
}

async function submitCaptcha() {
  verifyingCaptcha.value = true
  try {
    let token = captchaToken.value
    let randstr = captchaRandstr.value
    if (actionCaptchaEnabled.value) {
      const proof = await captchaRef.value?.verifyAction()
      if (!proof) return
      token = proof.token
      randstr = proof.randstr
    }
    const s = publicSettings.value
    await giftWalletAPI.verifyActivationCaptcha(
      s?.tencent_captcha_enabled
        ? { tencent_captcha_ticket: token, tencent_captcha_randstr: randstr }
        : { turnstile_token: token }
    )
    appStore.showSuccess(t('giftWallet.activation.captchaSuccess'))
    clearCaptcha()
    await loadStatus()
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
    captchaRef.value?.reset()
    clearCaptcha()
  } finally {
    verifyingCaptcha.value = false
  }
}

async function submitAppeal() {
  if (!appealReason.value) return
  submittingAppeal.value = true
  try {
    await giftWalletAPI.submitActivationAppeal(appealReason.value)
    appStore.showSuccess(t('giftWallet.activation.appealSubmitted'))
    appealReason.value = ''
    await loadStatus()
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    submittingAppeal.value = false
  }
}

function formatTime(iso: string): string {
  const d = new Date(iso)
  return Number.isNaN(d.getTime()) ? iso : d.toLocaleString()
}

function formatStatus(s: string): string {
  if (['pending_activation', 'pending_captcha', 'pending_review', 'approved', 'rejected', 'expired'].includes(s)) {
    return t(`giftWallet.activation.status.${s}`)
  }
  return s
}

function formatAppealStatus(s: string): string {
  if (['none', 'pending', 'approved', 'rejected'].includes(s)) {
    return t(`giftWallet.activation.appealStatus.${s}`)
  }
  return s
}

function statusBadgeClass(s: string): string {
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

onMounted(() => {
  if (giftWalletEnabled.value) {
    void loadStatus()
  }
})

onBeforeUnmount(stopPolling)
</script>
