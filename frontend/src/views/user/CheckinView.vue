<template>
  <AppLayout>
    <div class="mx-auto max-w-6xl space-y-4">
      <div v-if="loading && !status" class="flex justify-center py-16"><LoadingSpinner /></div>
      <div v-if="error" class="card flex items-center justify-between gap-3 p-4 text-sm text-red-600 dark:text-red-400" role="alert">
        {{ error }}
        <button class="btn btn-secondary btn-sm shrink-0" :disabled="busy || loading" @click="load">
          {{ t('checkin.retry') }}
        </button>
      </div>

      <template v-if="status">
        <section class="draw-panel" :aria-label="t('checkin.title')">
          <div class="draw-summary">
            <div class="flex flex-wrap items-center justify-center gap-2 text-sm text-gray-300 md:justify-start">
              <span class="flex items-center gap-2 font-medium text-primary-200">
                <Icon v-if="status.checked_in" name="checkCircle" size="sm" aria-hidden="true" />
                <span v-else class="h-2 w-2 rounded-full bg-primary-300" />
                {{ t(status.checked_in ? 'checkin.done' : 'checkin.pending') }}
              </span>
              <span class="h-3 border-l border-white/25" />
              <time :datetime="status.date" class="tabular-nums">{{ status.date.replace(/-/g, '.') }}</time>
              <button
                class="-m-1 rounded-md p-1 text-gray-300 hover:text-white"
                :aria-label="t('checkin.refresh')"
                :title="t('checkin.refresh')"
                :disabled="busy || loading"
                @click="load"
              >
                <Icon name="refresh" size="sm" :class="{ 'motion-safe:animate-spin': loading }" />
              </button>
            </div>
            <div role="status" aria-atomic="true">
              <div v-if="status.checked_in" class="reward-result">
                <h2 class="draw-amount">+{{ money(status.reward_cents) }}</h2>
                <p>{{ t('checkin.won') }}</p>
              </div>
              <template v-else>
                <h2 class="draw-amount">{{ prizeRange }}</h2>
                <p>{{ t('checkin.autoCredit') }}</p>
              </template>
            </div>
          </div>

          <div class="draw-illustration">
            <CheckinWheel :labels="status.snapshot.prizes.map(prizeLabel)" :rotation="rotation" :claimed="status.checked_in" />
          </div>

          <div class="draw-actions">
            <template v-if="!status.checked_in">
              <p v-if="!captchaReady" class="mb-3 text-sm text-amber-200">{{ t('checkin.verifyUnavailable') }}</p>
              <p v-else-if="captchaSettings?.turnstile_enabled && !captchaToken" class="mb-2 text-sm text-gray-200">
                {{ t('checkin.verifyHint') }}
              </p>
              <CaptchaChallenge
                v-if="captchaReady"
                ref="captchaRef"
                :turnstile-enabled="!!captchaSettings?.turnstile_enabled"
                :turnstile-site-key="captchaSettings?.turnstile_site_key || ''"
                :tencent-enabled="!!captchaSettings?.tencent_captcha_enabled"
                :tencent-app-id="captchaSettings?.tencent_captcha_app_id || ''"
                :tencent-region="captchaSettings?.tencent_captcha_region"
                :aliyun-enabled="!!captchaSettings?.aliyun_captcha_enabled"
                :aliyun-scene-id="captchaSettings?.aliyun_captcha_scene_id"
                :aliyun-prefix="captchaSettings?.aliyun_captcha_prefix"
                :aliyun-region="captchaSettings?.aliyun_captcha_region"
                @verify="onCaptchaVerify"
                @expire="clearCaptcha"
                @error="onCaptchaError"
              />
            </template>
            <div class="flex flex-wrap items-center justify-center gap-x-5 gap-y-2 md:justify-start">
              <button
                class="claim-button btn"
                :class="{ claimed: status.checked_in }"
                :disabled="busy || loading || status.checked_in || !captchaReady || (!!captchaSettings?.turnstile_enabled && !captchaToken)"
                @click="spin"
              >
                <Icon :name="status.checked_in ? 'check' : busy ? 'refresh' : 'gift'" :class="{ 'motion-safe:animate-spin': busy }" aria-hidden="true" />
                {{ t(verifying ? 'checkin.verifying' : status.checked_in ? 'checkin.tomorrow' : busy ? 'checkin.spinning' : 'checkin.spin') }}
              </button>
              <button class="inline-flex items-center gap-1.5 py-2 text-sm text-gray-200 hover:text-white hover:underline" @click="dialog = 'rules'">
                <Icon name="infoCircle" size="sm" aria-hidden="true" />
                {{ t('checkin.rules') }}
              </button>
            </div>
            <div class="mt-2 flex flex-wrap items-center justify-center gap-x-4 gap-y-1 text-xs text-gray-300 md:mt-4 md:justify-start">
              <span class="flex items-center gap-1.5">
                <Icon name="clock" size="sm" aria-hidden="true" />{{ t('checkin.reset') }}
              </span>
              <span>{{ t('checkin.balance') }} <b class="ml-1 font-medium text-white">${{ (auth.user?.balance ?? 0).toFixed(2) }}</b></span>
            </div>
          </div>
        </section>

        <div class="grid gap-4 md:grid-cols-2">
          <section class="card min-w-0 p-4 sm:p-6">
            <div class="flex flex-wrap items-start justify-between gap-2">
              <div>
                <h2 class="flex items-center gap-1.5 text-sm font-medium">
                  <Icon name="fire" size="sm" class="text-amber-600 dark:text-amber-400" aria-hidden="true" />
                  {{ t('checkin.streak') }}
                </h2>
                <div class="mt-1 text-3xl font-bold tracking-tight">
                  {{ completedStreak }}<span class="ml-1.5 text-sm font-medium">{{ t('checkin.dayUnit', completedStreak) }}</span>
                </div>
              </div>
              <div class="text-right">
                <p class="text-sm text-terra-muted dark:text-dark-300">{{ t('checkin.weeklyReward') }}</p>
                <p class="mt-1 text-3xl font-bold tracking-tight text-primary-600 dark:text-primary-300">+{{ money(weeklyReward) }}</p>
              </div>
            </div>
            <ol class="mt-5 grid grid-cols-7 gap-1 sm:gap-2" :aria-label="t('checkin.footprints')">
              <li
                v-for="day in days"
                :key="day.date"
                class="stamp"
                :class="{ signed: day.signed, today: day.date === status.date }"
                :aria-current="day.date === status.date ? 'date' : undefined"
              >
                <time :datetime="day.date">{{ day.date === status.date ? t('checkin.today') : day.date.slice(5).replace('-', '/') }}</time>
                <span class="stamp-mark" aria-hidden="true">
                  <Icon v-if="day.signed" name="check" size="sm" :stroke-width="2.5" />
                  <Icon v-else-if="day.date === status.date" name="gift" size="sm" />
                  <span v-else class="h-px w-2 bg-current" />
                </span>
                <span class="sr-only">{{ t(day.signed ? 'checkin.signed' : day.date === status.date ? 'checkin.waiting' : 'checkin.missed') }}</span>
              </li>
            </ol>
            <p class="mt-3 text-xs text-terra-muted dark:text-dark-400">
              {{ t(completedStreak >= 7 ? 'checkin.streakMax' : 'checkin.streakReset') }}
            </p>

            <div class="mt-5 flex items-center justify-between border-t border-terra-line pt-4 dark:border-dark-700">
              <h2 class="font-semibold">{{ t('checkin.recentRewards') }}</h2>
              <button
                v-if="status.history.length > 3"
                class="flex items-center gap-1 text-sm text-terra-muted hover:text-primary-600 dark:text-dark-300 dark:hover:text-primary-300"
                @click="dialog = 'history'"
              >
                {{ t('checkin.viewHistory') }} <Icon name="chevronRight" size="sm" aria-hidden="true" />
              </button>
            </div>
            <p v-if="!status.history.length" class="flex flex-col items-center gap-2 py-6 text-sm text-terra-muted dark:text-dark-400">
              <Icon name="calendar" size="lg" aria-hidden="true" />{{ t('checkin.empty') }}
            </p>
            <ul v-else class="mt-2">
              <li v-for="record in status.history.slice(0, 3)" :key="record.date" class="reward-row">
                <Icon name="gift" size="sm" class="text-terra-muted dark:text-dark-400" aria-hidden="true" />
                <time :datetime="record.date">{{ record.date }}</time>
                <strong>+{{ money(record.reward_cents) }}</strong>
              </li>
            </ul>
          </section>

          <section class="card min-w-0 p-4 sm:p-6">
            <div class="flex items-center justify-between gap-3">
              <div>
                <h2 class="font-semibold">{{ t('checkin.score') }}</h2>
                <p class="mt-1 text-xs leading-5 text-terra-muted dark:text-dark-400">
                  {{ t(status.checked_in ? 'checkin.lockedScore' : 'checkin.factorsHint') }}
                </p>
              </div>
              <div class="score-ring" :style="{ '--score': status.snapshot.score + '%' }">
                <strong class="text-xl leading-6">{{ status.snapshot.score.toFixed(1) }}</strong>
                <span class="text-[11px] text-terra-muted dark:text-dark-300">/ 100</span>
              </div>
            </div>
            <div class="mt-4 space-y-4">
              <div v-for="factor in factors" :key="factor.key">
                <div class="flex items-center justify-between gap-1.5 text-sm">
                  <h3 class="font-medium">{{ t(`checkin.${factor.key}`) }}</h3>
                  <span class="ml-auto text-xs text-terra-muted dark:text-dark-300">{{ factor.value }}</span>
                  <span class="w-[4.5rem] shrink-0 text-right tabular-nums">
                    <strong>{{ Number(factor.score.toFixed(1)) }}</strong>
                    <span class="text-xs text-terra-muted dark:text-dark-400"> / {{ factor.max }}</span>
                  </span>
                </div>
                <div
                  class="my-1.5 h-1.5 overflow-hidden rounded-full bg-terra-sunken dark:bg-dark-600"
                  role="progressbar"
                  :aria-label="t(`checkin.${factor.key}`)"
                  :aria-valuenow="factor.score"
                  :aria-valuemin="0"
                  :aria-valuemax="factor.max"
                >
                  <span class="block h-full rounded-full bg-primary-500 dark:bg-primary-400" :style="{ width: `${factor.score / factor.max * 100}%` }" />
                </div>
                <p class="text-xs leading-4 text-terra-muted dark:text-dark-400">{{ t(`checkin.${factor.key}Hint`) }}</p>
              </div>
            </div>
          </section>
        </div>

        <BaseDialog :show="dialog === 'rules'" :title="t('checkin.rules')" close-on-click-outside @close="dialog = null">
          <div class="space-y-4 text-sm leading-6 text-terra-muted dark:text-dark-300">
            <p>{{ t('checkin.rulesBody') }}</p>
            <table class="table text-left tabular-nums">
              <thead>
                <tr>
                  <th>{{ t('checkin.amount') }}</th>
                  <th class="!text-right">{{ t(status.checked_in ? 'checkin.finalOdds' : 'checkin.previewOdds') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="(prize, index) in status.snapshot.prizes" :key="index">
                  <td>{{ prizeLabel(prize) }}</td>
                  <td class="text-right">{{ prize.probability.toFixed(2) }}%</td>
                </tr>
              </tbody>
            </table>
            <p>{{ t('checkin.oddsNote') }}</p>
            <p>{{ t('checkin.thresholds') }}</p>
            <p>{{ t('checkin.frozen') }}</p>
          </div>
        </BaseDialog>

        <BaseDialog :show="dialog === 'history'" :title="t('checkin.history')" close-on-click-outside @close="dialog = null">
          <ul class="divide-y divide-terra-line dark:divide-dark-700">
            <li v-for="record in status.history" :key="record.date" class="reward-row">
              <Icon name="gift" size="sm" aria-hidden="true" />
              <time :datetime="record.date">{{ record.date }}</time>
              <strong>+{{ money(record.reward_cents) }}</strong>
            </li>
          </ul>
        </BaseDialog>
      </template>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import CheckinWheel from '@/components/user/CheckinWheel.vue'
import AppLayout from '@/components/layout/AppLayout.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import CaptchaChallenge from '@/components/CaptchaChallenge.vue'
import { useAppStore } from '@/stores/app'
import type { ActionCaptchaRequestProof, PublicSettings } from '@/types'
import { useAuthStore } from '@/stores/auth'
import { claimCheckin, getCheckin, type CheckinPrize, type CheckinStatus } from '@/api/checkin'

const { t } = useI18n()
const auth = useAuthStore()
const app = useAppStore()
const captchaSettings = ref<PublicSettings | null>(null)
const captchaRef = ref<InstanceType<typeof CaptchaChallenge> | null>(null)
const captchaToken = ref('')
const verifying = ref(false)
const captchaReady = computed(() => {
  const c = captchaSettings.value
  if (!c || [c.turnstile_enabled, c.tencent_captcha_enabled, c.aliyun_captcha_enabled].filter(Boolean).length !== 1) return false
  return Boolean(c.turnstile_enabled && c.turnstile_site_key || c.tencent_captcha_enabled && c.tencent_captcha_app_id || c.aliyun_captcha_enabled && c.aliyun_captcha_scene_id && c.aliyun_captcha_prefix)
})
function onCaptchaVerify(token: string) { captchaToken.value = token }
function clearCaptcha() { captchaToken.value = '' }
function onCaptchaError() { clearCaptcha(); error.value = t('checkin.verifyFailed') }
const status = ref<CheckinStatus | null>(null)
const loading = ref(false)
const busy = ref(false)
const error = ref('')
const dialog = ref<'rules' | 'history' | null>(null)
const rotation = ref(0)
let disposed = false
let animationTimer: ReturnType<typeof setTimeout> | undefined
let resetTimer: ReturnType<typeof setInterval> | undefined
let finishAnimation: (() => void) | undefined
const money = (cents: number) => `$${(cents / 100).toFixed(2)}`
// Whole-dollar bounds read shorter on the wheel: $1–3 instead of $1.00–3.00.
const bound = (cents: number) => cents % 100 === 0 ? String(cents / 100) : (cents / 100).toFixed(2)
const prizeLabel = (p: CheckinPrize) => p.min_cents === p.max_cents ? money(p.min_cents) : `$${bound(p.min_cents)}–${bound(p.max_cents)}`
const prizeRange = computed(() => {
  const prizes = status.value?.snapshot.prizes ?? []
  return prizes.length ? `${money(Math.min(...prizes.map(p => p.min_cents)))} – ${money(Math.max(...prizes.map(p => p.max_cents)))}` : ''
})
const factors = computed(() => {
  if (!status.value) return []
  const s = status.value.snapshot
  return [
    { key: 'activity', max: 40, score: s.activity_score, value: t('checkin.days', { count: s.active_days }) },
    { key: 'streak', max: 40, score: s.streak_score, value: t('checkin.days', { count: s.streak_days }) },
    { key: 'spending', max: 15, score: s.spend_score, value: `$${s.spend.toFixed(2)}` },
    { key: 'recharge', max: 5, score: s.recharge_score, value: t(s.has_recharge ? 'checkin.earned' : 'checkin.notEarned') }
  ]
})
const completedStreak = computed(() => {
  if (!status.value) return 0
  const signed = new Set(status.value.history.map(r => r.date))
  const today = Date.parse(`${status.value.date}T00:00:00Z`)
  let count = 0
  for (let offset = status.value.checked_in ? 0 : 1; count < 7; offset++) {
    if (!signed.has(new Date(today - offset * 86400000).toISOString().slice(0, 10))) break
    count++
  }
  return count
})
const days = computed(() => {
  if (!status.value) return []
  const date = new Date(`${status.value.date}T00:00:00Z`)
  const signed = new Set(status.value.history.map(r => r.date))
  return Array.from({ length: 7 }, (_, i) => {
    const day = new Date(date.getTime() - (6 - i) * 86400000).toISOString().slice(0, 10)
    return { date: day, signed: signed.has(day) }
  })
})
const weeklyReward = computed(() => status.value?.history.filter(r => r.date >= (days.value[0]?.date ?? '') && r.date <= status.value!.date).reduce((sum, r) => sum + r.reward_cents, 0) ?? 0)

async function load() {
  if (loading.value || busy.value) return
  loading.value = true
  error.value = ''
  try {
    const [result, settings] = await Promise.all([getCheckin(), app.fetchPublicSettings()])
    if (!disposed) {
      captchaSettings.value = settings
      status.value = result
      const target = result.checked_in ? (360 - result.reward_tier * 72) % 360 : 0
      if (rotation.value % 360 !== target) rotation.value = target
    }
  } catch { if (!disposed) error.value = t('checkin.loadError') }
  finally { loading.value = false }
}

async function spin() {
  if (busy.value || loading.value || !status.value || status.value.checked_in || !captchaReady.value) return
  busy.value = true
  error.value = ''
  try {
    let proof: ActionCaptchaRequestProof
    if (captchaSettings.value?.turnstile_enabled) {
      if (!captchaToken.value) { error.value = t('checkin.verifyHint'); return }
      proof = { turnstile_token: captchaToken.value }
    } else {
      verifying.value = true
      const challenge = await captchaRef.value?.verifyAction()
      if (!challenge || disposed) return
      proof = captchaSettings.value?.tencent_captcha_enabled
        ? { tencent_captcha_ticket: challenge.token, tencent_captcha_randstr: challenge.randstr }
        : { turnstile_token: challenge.token }
    }
    verifying.value = false
    // Server commits the award before the visual animation starts.
    const result = await claimCheckin(proof)
    if (disposed) return
    rotation.value = Math.ceil(rotation.value / 360) * 360 + 1440 + (360 - result.reward_tier * 72) % 360
    await new Promise<void>(resolve => {
      finishAnimation = resolve
      animationTimer = setTimeout(resolve, window.matchMedia('(prefers-reduced-motion: reduce)').matches ? 0 : 3300)
    })
    if (disposed) return
    status.value = result
    // A profile refresh failure must not turn an already committed reward into an error.
    await auth.refreshUser().catch(() => {})
  } catch { if (!disposed) error.value = t('checkin.claimError') }
  finally {
    busy.value = false; verifying.value = false; finishAnimation = undefined
    clearCaptcha()
    if (!disposed) captchaRef.value?.reset()
  }
}

function refreshOnFocus() { if (!document.hidden) void load() }
onMounted(() => {
  void load()
  window.addEventListener('focus', refreshOnFocus)
  document.addEventListener('visibilitychange', refreshOnFocus)
  resetTimer = setInterval(() => {
    if (!document.hidden && status.value && Date.now() >= Date.parse(status.value.next_reset_at)) void load()
  }, 30000)
})
onUnmounted(() => {
  disposed = true
  clearInterval(resetTimer)
  clearTimeout(animationTimer)
  finishAnimation?.()
  window.removeEventListener('focus', refreshOnFocus)
  document.removeEventListener('visibilitychange', refreshOnFocus)
})
</script>

<style scoped>
.draw-panel {
  @apply relative isolate grid items-center overflow-hidden rounded-xl border border-gray-800 text-white dark:border-dark-700;
  padding: 1.5rem 1rem;
  background: linear-gradient(115deg, #101719 15%, #18332f 80%, #27423e);
}

.draw-panel::before {
  content: '';
  position: absolute;
  inset: 0;
  z-index: -1;
  background: url('/brand/ridge.webp') center bottom / cover no-repeat;
  filter: grayscale(1) invert(1);
  opacity: .4;
  mask-image: linear-gradient(transparent, #000 55%, #0002 87%);
}

.draw-summary { @apply text-center text-sm text-gray-200; }
.draw-amount {
  @apply mb-2 mt-4 font-display font-bold leading-none tracking-tight text-white;
  font-size: clamp(2rem, 9vw, 3.5rem);
}
.reward-result .draw-amount { @apply text-primary-200; }
.draw-illustration { @apply my-6 flex w-full justify-center; }
.draw-actions { @apply min-w-0 text-center; }
.draw-actions :deep(.turnstile-wrapper) { @apply mx-auto mb-3; }
.claim-button {
  @apply min-h-11 w-full rounded-lg bg-primary-200 px-6 text-base font-semibold text-primary-950 enabled:hover:bg-primary-100;
}
.claim-button.claimed { @apply border border-white/20 bg-white/10 text-white opacity-100; }

@media (min-width: 768px) {
  .draw-panel {
    grid-template-columns: minmax(0, 1.15fr) minmax(0, 1fr);
    padding: 1.75rem clamp(2rem, 4vw, 4rem);
    column-gap: 1rem;
  }
  .draw-panel::before { mask-image: linear-gradient(to right, #0002, #000 80%); }
  .draw-summary { @apply self-end text-left; }
  .draw-actions { @apply mt-6 self-start text-left; }
  .draw-actions :deep(.turnstile-wrapper) { @apply ml-0; }
  .draw-amount { font-size: clamp(2.5rem, 4vw, 3.5rem); }
  .draw-illustration { @apply col-start-2 row-span-2 row-start-1 my-0; }
  .claim-button { @apply w-auto min-w-44; }
}

.stamp {
  @apply flex flex-col items-center gap-2 rounded-lg bg-terra-surface px-0.5 py-3 text-[11px] font-medium text-terra-muted dark:bg-dark-900 dark:text-dark-300 sm:text-xs;
}
.stamp-mark { @apply flex h-6 w-6 items-center justify-center rounded-full text-gray-400; }
.stamp.signed { @apply bg-primary-50 text-primary-700 dark:bg-primary-900/50 dark:text-primary-200; }
.signed .stamp-mark { @apply bg-primary-600 text-white dark:bg-primary-300 dark:text-primary-950; }
.stamp.today { @apply ring-1 ring-inset ring-primary-500 dark:ring-primary-400; }
.today:not(.signed) .stamp-mark { @apply text-primary-600 dark:text-primary-300; }

.reward-row { @apply flex items-center gap-2.5 py-2 text-sm tabular-nums text-terra-muted dark:text-dark-300; }
.reward-row strong { @apply ml-auto font-semibold text-primary-600 dark:text-primary-300; }

.score-ring {
  @apply relative isolate flex h-20 w-20 shrink-0 flex-col items-center justify-center rounded-full bg-terra-sunken text-primary-500 dark:bg-dark-600 dark:text-primary-400;
  background-image: conic-gradient(currentColor var(--score), transparent 0);
}
.score-ring::before {
  content: '';
  @apply absolute inset-[5px] -z-10 rounded-full bg-white dark:bg-dark-800;
}
.score-ring strong { @apply text-terra-ink dark:text-white; }
</style>
