<template>
  <AppLayout>
    <div class="space-y-6">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <p class="text-xs text-gray-500 dark:text-dark-400">
          {{ t('giftWallet.lottery.antiSnipeHint') }}
        </p>
        <button type="button" class="btn btn-secondary btn-sm" :disabled="loading" @click="loadAll">
          {{ t('common.refresh') }}
        </button>
      </div>

      <!-- Last Draw Feedback Banner -->
      <div
        v-if="lastDrawResult"
        class="rounded-xl border p-4 text-sm"
        :class="
          lastDrawResult.won
            ? 'border-emerald-300 bg-emerald-50 text-emerald-900 dark:border-emerald-700 dark:bg-emerald-950/40 dark:text-emerald-200'
            : 'border-gray-200 bg-gray-50 text-gray-800 dark:border-dark-700 dark:bg-dark-800 dark:text-gray-200'
        "
      >
        <span class="font-semibold">
          {{
            lastDrawResult.won
              ? t('giftWallet.lottery.winBanner', {
                  prize: lastDrawResult.prize_name,
                  amount: fmt(lastDrawResult.amount_usd)
                })
              : t('giftWallet.lottery.missBanner', { prize: lastDrawResult.prize_name })
          }}
        </span>
        <span v-if="lastDrawResult.replayed" class="ml-1 text-xs opacity-75">
          {{ t('giftWallet.lottery.replayedNote') }}
        </span>
      </div>

      <!-- Active Lotteries Grid -->
      <div v-if="loading" class="flex justify-center py-12"><LoadingSpinner /></div>
      <div v-else-if="!lotteries.length" class="card py-12 text-center text-sm text-gray-500 dark:text-dark-400">
        {{ t('giftWallet.lottery.noActive') }}
      </div>
      <div v-else class="grid gap-6 lg:grid-cols-2">
        <section
          v-for="l in lotteries"
          :key="l.id"
          class="card flex flex-col justify-between space-y-4 p-5"
        >
          <div class="space-y-4">
            <!-- Header -->
            <div class="flex flex-wrap items-start justify-between gap-2">
              <div>
                <div class="flex flex-wrap items-center gap-2">
                  <h3 class="text-base font-semibold text-gray-900 dark:text-white">{{ l.name }}</h3>
                  <span class="rounded-full bg-primary-100 px-2.5 py-0.5 text-xs font-medium text-primary-700 dark:bg-primary-900/40 dark:text-primary-300">
                    {{ formatMode(l.lottery_mode) }}
                  </span>
                </div>
                <p v-if="l.description" class="mt-1 text-xs text-gray-600 dark:text-dark-300">{{ l.description }}</p>
                <p class="mt-1 text-[11px] text-gray-400">
                  {{ formatTime(l.starts_at) }} ~ {{ formatTime(l.ends_at) }}
                  · {{ formatDrawLimit(l.draw_limit_mode, l.max_draws_per_period) }}
                </p>
              </div>
              <span
                class="rounded-full px-2.5 py-0.5 text-xs font-medium"
                :class="
                  l.pool_has_stock
                    ? 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/40 dark:text-emerald-300'
                    : 'bg-gray-200 text-gray-600 dark:bg-dark-700 dark:text-gray-400'
                "
              >
                {{ l.pool_has_stock ? t('giftWallet.lottery.availability.available') : t('giftWallet.lottery.availability.sold_out') }}
              </span>
            </div>

            <!-- Task Progress Panel (task_threshold only) -->
            <div
              v-if="l.lottery_mode === 'task_threshold'"
              class="rounded-xl border border-amber-200/80 bg-amber-50/50 p-3.5 text-xs space-y-2 dark:border-amber-800/50 dark:bg-amber-950/20"
            >
              <div class="flex flex-wrap items-center justify-between gap-2">
                <span class="font-medium text-amber-900 dark:text-amber-200">{{ formatTaskType(l.task_type) }}</span>
                <span class="font-mono font-semibold text-amber-900 dark:text-amber-200">
                  {{
                    t('giftWallet.lottery.taskProgress', {
                      current: fmtTask(l.task_current_value),
                      target: fmtTask(l.task_threshold)
                    })
                  }}
                </span>
              </div>
              <div class="h-2 w-full overflow-hidden rounded-full bg-amber-200/70 dark:bg-amber-900/40">
                <div
                  class="h-full rounded-full bg-amber-500 transition-all"
                  :style="{ width: `${Math.min(100, (l.task_current_value / Math.max(l.task_threshold, 1)) * 100)}%` }"
                />
              </div>
              <div class="flex flex-wrap items-center justify-between gap-2 pt-1">
                <span class="text-gray-600 dark:text-gray-300">
                  {{ t('giftWallet.lottery.availableChances', { count: l.available_chances }) }}
                </span>
                <button
                  type="button"
                  class="btn btn-primary btn-sm text-xs"
                  :disabled="!l.can_claim_chance || claimingId === l.id"
                  @click="claimChance(l.id)"
                >
                  {{ t('giftWallet.lottery.claimChanceBtn') }}
                </button>
              </div>
            </div>

            <!-- Anti-Snipe Prize Table: fixed initial probability + binary Available/Sold Out ONLY -->
            <div class="overflow-x-auto rounded-xl border border-gray-200 dark:border-dark-700">
              <table class="min-w-full text-xs">
                <thead>
                  <tr class="border-b border-gray-200 bg-gray-50 text-left text-gray-500 dark:border-dark-700 dark:bg-dark-900 dark:text-dark-400">
                    <th class="px-3 py-2">{{ t('giftWallet.lottery.prizeName') }}</th>
                    <th class="px-3 py-2 text-right">{{ t('giftWallet.lottery.prizeValue') }}</th>
                    <th class="px-3 py-2 text-right">{{ t('giftWallet.lottery.initialProb') }}</th>
                    <th class="px-3 py-2 text-right">{{ t('giftWallet.lottery.stockStatus') }}</th>
                  </tr>
                </thead>
                <tbody>
                  <tr
                    v-for="p in l.prizes"
                    :key="p.id"
                    class="border-b border-gray-100 last:border-b-0 dark:border-dark-700"
                  >
                    <td class="px-3 py-2 font-medium text-gray-900 dark:text-white">{{ p.name }}</td>
                    <td class="px-3 py-2 text-right font-mono">
                      {{ p.amount_usd > 0 ? `$${fmt(p.amount_usd)}` : '-' }}
                    </td>
                    <td class="px-3 py-2 text-right font-mono text-gray-500">
                      {{ (p.initial_probability * 100).toFixed(1) }}%
                    </td>
                    <td class="px-3 py-2 text-right">
                      <span
                        class="rounded-full px-2 py-0.5 text-[11px] font-medium"
                        :class="
                          p.availability === 'available'
                            ? 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/40 dark:text-emerald-300'
                            : 'bg-gray-100 text-gray-500 dark:bg-dark-700 dark:text-gray-400'
                        "
                      >
                        {{
                          p.availability === 'available'
                            ? t('giftWallet.lottery.availability.available')
                            : t('giftWallet.lottery.availability.sold_out')
                        }}
                      </span>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>

          <!-- Footer Action -->
          <div class="flex flex-wrap items-center justify-between gap-2 border-t border-gray-100 pt-3 dark:border-dark-700">
            <span class="text-xs text-gray-500 dark:text-dark-400">
              <template v-if="l.lottery_mode === 'task_threshold'">
                {{ t('giftWallet.lottery.availableChances', { count: l.available_chances }) }}
              </template>
              <template v-else>
                {{ t('giftWallet.lottery.drawsRemaining', { remaining: l.draws_remaining_in_period, max: l.max_draws_per_period }) }}
              </template>
            </span>
            <button
              type="button"
              class="btn btn-primary btn-sm"
              :disabled="!l.can_draw"
              @click="openDrawModal(l)"
            >
              {{ t('giftWallet.lottery.drawBtn') }}
            </button>
          </div>
        </section>
      </div>

      <!-- My Draw History -->
      <div class="card p-5 space-y-4">
        <h3 class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('giftWallet.lottery.myHistory') }}</h3>
        <div class="overflow-x-auto">
          <table class="min-w-full text-sm">
            <thead>
              <tr class="border-b border-gray-200 text-left text-xs text-gray-500 dark:border-dark-700 dark:text-dark-400">
                <th class="px-3 py-2">Lottery</th>
                <th class="px-3 py-2">{{ t('giftWallet.lottery.prizeName') }}</th>
                <th class="px-3 py-2 text-right">{{ t('giftWallet.lottery.prizeValue') }}</th>
                <th class="px-3 py-2">{{ t('giftWallet.admin.columns.createdAt') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-if="!draws.length">
                <td colspan="4" class="py-6 text-center text-gray-500">{{ t('giftWallet.lottery.noHistory') }}</td>
              </tr>
              <tr v-for="d in draws" v-else :key="d.id" class="border-b border-gray-100 dark:border-dark-700">
                <td class="px-3 py-2 text-xs font-medium text-gray-900 dark:text-white">{{ d.lottery_name || `#${d.lottery_id}` }}</td>
                <td class="px-3 py-2 text-xs">{{ d.prize_name }}</td>
                <td class="px-3 py-2 text-right font-mono text-xs" :class="d.won ? 'text-emerald-600 dark:text-emerald-400 font-semibold' : 'text-gray-400'">
                  {{ d.won ? `+$${fmt(d.amount_usd)}` : '-' }}
                </td>
                <td class="px-3 py-2 text-xs text-gray-500 whitespace-nowrap">{{ formatTime(d.created_at) }}</td>
              </tr>
            </tbody>
          </table>
        </div>
        <Pagination
          v-if="drawsTotal > 0"
          :total="drawsTotal"
          :page="drawsPage"
          :page-size="drawsPageSize"
          @update:page="loadDraws"
          @update:page-size="(s) => { drawsPageSize = s; loadDraws(1) }"
        />
      </div>

      <!-- Captcha + Idempotent Draw Modal -->
      <BaseDialog
        :show="Boolean(activeDrawLottery)"
        :title="activeDrawLottery?.name || t('giftWallet.lottery.drawBtn')"
        @close="closeDrawModal"
      >
        <div v-if="activeDrawLottery" class="space-y-4">
          <p class="text-xs text-gray-600 dark:text-dark-300">
            {{ t('giftWallet.lottery.captchaHint') }}
          </p>
          <CaptchaChallenge
            v-if="captchaReady"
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
          <div class="flex justify-end gap-2 pt-2">
            <button type="button" class="btn btn-secondary btn-sm" @click="closeDrawModal">{{ t('common.cancel') }}</button>
            <button
              type="button"
              class="btn btn-primary btn-sm"
              :disabled="drawing || (!!publicSettings?.turnstile_enabled && !captchaToken)"
              @click="executeDraw"
            >
              {{ drawing ? t('giftWallet.lottery.drawing') : t('giftWallet.lottery.drawBtn') }}
            </button>
          </div>
        </div>
      </BaseDialog>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { giftWalletAPI, type GiftLotteryDrawRecord, type UserLotteryView } from '@/api/giftWallet'
import { extractApiErrorMessage } from '@/utils/apiError'
import AppLayout from '@/components/layout/AppLayout.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import CaptchaChallenge from '@/components/CaptchaChallenge.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import Pagination from '@/components/common/Pagination.vue'

const { t } = useI18n()
const appStore = useAppStore()
const publicSettings = computed(() => appStore.cachedPublicSettings)

const loading = ref(false)
const lotteries = ref<UserLotteryView[]>([])
const claimingId = ref<number | null>(null)
const lastDrawResult = ref<GiftLotteryDrawRecord | null>(null)

const draws = ref<GiftLotteryDrawRecord[]>([])
const drawsTotal = ref(0)
const drawsPage = ref(1)
const drawsPageSize = ref(10)

// Draw modal + captcha + idempotency key (preserved across network retries for the same attempt)
const activeDrawLottery = ref<UserLotteryView | null>(null)
const activeIdempotencyKey = ref('')
const drawing = ref(false)
const captchaRef = ref<InstanceType<typeof CaptchaChallenge> | null>(null)
const captchaToken = ref('')
const captchaRandstr = ref('')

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

function newIdempotencyKey(): string {
  if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
    return crypto.randomUUID()
  }
  return `draw-${Date.now()}-${Math.random().toString(36).slice(2, 10)}`
}

async function loadLotteries() {
  loading.value = true
  try {
    lotteries.value = await giftWalletAPI.listUserLotteries()
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    loading.value = false
  }
}

async function loadDraws(page = drawsPage.value) {
  drawsPage.value = page
  try {
    const res = await giftWalletAPI.listUserLotteryDraws({ page: drawsPage.value, page_size: drawsPageSize.value })
    draws.value = res.items ?? []
    drawsTotal.value = res.total ?? 0
  } catch {
    // non-fatal
  }
}

async function loadAll() {
  await Promise.all([loadLotteries(), loadDraws(1)])
}

async function claimChance(lotteryId: number) {
  claimingId.value = lotteryId
  try {
    await giftWalletAPI.claimLotteryChance(lotteryId)
    appStore.showSuccess(t('giftWallet.lottery.claimSuccess'))
    await loadLotteries()
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    claimingId.value = null
  }
}

function openDrawModal(l: UserLotteryView) {
  activeDrawLottery.value = l
  activeIdempotencyKey.value = newIdempotencyKey()
  clearCaptcha()
}

function closeDrawModal() {
  activeDrawLottery.value = null
  activeIdempotencyKey.value = ''
  clearCaptcha()
}

function onCaptchaVerify(token: string, randstr = '') {
  captchaToken.value = token
  captchaRandstr.value = randstr
}

function clearCaptcha() {
  captchaToken.value = ''
  captchaRandstr.value = ''
}

async function executeDraw() {
  if (!activeDrawLottery.value) return
  drawing.value = true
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
    const payload = s?.tencent_captcha_enabled
      ? { idempotency_key: activeIdempotencyKey.value, tencent_captcha_ticket: token, tencent_captcha_randstr: randstr }
      : { idempotency_key: activeIdempotencyKey.value, turnstile_token: token }

    const res = await giftWalletAPI.drawLottery(activeDrawLottery.value.id, payload)
    lastDrawResult.value = res
    closeDrawModal()
    await loadAll()
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
    captchaRef.value?.reset()
    clearCaptcha()
  } finally {
    drawing.value = false
  }
}

function fmt(v: number): string {
  return Number.isFinite(v) ? v.toFixed(2).replace(/\.00$/, '') : '0'
}
function fmtTask(v: number): string {
  return Number.isFinite(v) ? Number(v.toFixed(2)).toString() : '0'
}
function formatTime(iso: string): string {
  const d = new Date(iso)
  return Number.isNaN(d.getTime()) ? iso : d.toLocaleString()
}
function formatMode(m: string): string {
  return ['no_threshold', 'task_threshold'].includes(m) ? t(`giftWallet.lottery.mode.${m}`) : m
}
function formatDrawLimit(m: string, c: number): string {
  return ['campaign_total', 'daily'].includes(m) ? t(`giftWallet.lottery.drawLimitMode.${m}`, { count: c }) : `${c}`
}
function formatTaskType(tt: string): string {
  return ['invite_activated', 'first_api_call', 'active_days', 'recharge_spend'].includes(tt)
    ? t(`giftWallet.lottery.taskType.${tt}`)
    : tt
}

onMounted(() => {
  void loadAll()
})
</script>
