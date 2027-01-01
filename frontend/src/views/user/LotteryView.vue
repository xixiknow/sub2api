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
        class="flex flex-wrap items-center justify-between gap-3 rounded-xl border p-4 text-sm"
        :class="
          lastDrawResult.won
            ? 'border-emerald-300 bg-emerald-50 text-emerald-900 dark:border-emerald-700 dark:bg-emerald-950/40 dark:text-emerald-200'
            : 'border-gray-200 bg-gray-50 text-gray-800 dark:border-dark-700 dark:bg-dark-800 dark:text-gray-200'
        "
      >
        <div>
          <span class="font-semibold">
            {{
              lastDrawResult.won
                ? t('giftWallet.lottery.winGenericBanner', { prize: lastDrawResult.prize_name })
                : t('giftWallet.lottery.missBanner', { prize: lastDrawResult.prize_name })
            }}
          </span>
          <span v-if="lastDrawResult.replayed" class="ml-1 text-xs opacity-75">
            {{ t('giftWallet.lottery.replayedNote') }}
          </span>
        </div>
        <button
          v-if="lastDrawResult.won"
          type="button"
          class="btn btn-primary btn-sm text-xs"
          @click="openRewardDetail(lastDrawResult)"
        >
          {{ t('giftWallet.lottery.rewardDetailBtn') }}
        </button>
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
                  <span
                    v-if="l.draw_mode === 'scheduled'"
                    class="rounded-full bg-violet-100 px-2.5 py-0.5 text-xs font-medium text-violet-700 dark:bg-violet-900/40 dark:text-violet-300"
                  >
                    {{ t('giftWallet.lottery.drawModeShort.scheduled') }}
                  </span>
                  <span class="rounded-full bg-primary-100 px-2.5 py-0.5 text-xs font-medium text-primary-700 dark:bg-primary-900/40 dark:text-primary-300">
                    {{ formatMode(l.lottery_mode) }}
                  </span>
                  <span
                    v-if="l.audience_filter && l.audience_filter !== 'all'"
                    class="rounded-full bg-indigo-100 px-2 py-0.5 text-[11px] font-medium text-indigo-700 dark:bg-indigo-900/40 dark:text-indigo-300"
                  >
                    {{ formatAudience(l.audience_filter) }}
                  </span>
                </div>
                <p v-if="l.description" class="mt-1 text-xs text-gray-600 dark:text-dark-300">{{ l.description }}</p>
                <p v-if="l.draw_mode === 'scheduled'" class="mt-1 text-[11px] text-gray-400">
                  {{ t('giftWallet.lottery.scheduledDrawTime', { time: formatTime(l.ends_at) }) }}
                  <template v-if="!l.settled_at && formatCountdown(l.ends_at)">
                    · <span class="font-medium text-violet-600 dark:text-violet-400">{{ t('giftWallet.lottery.countdownLabel', { time: formatCountdown(l.ends_at) }) }}</span>
                  </template>
                </p>
                <p v-else class="mt-1 text-[11px] text-gray-400">
                  {{ formatTime(l.starts_at) }} ~ {{ formatTime(l.ends_at) }}
                  · {{ formatDrawLimit(l.draw_limit_mode, l.max_draws_per_period) }}
                </p>
              </div>
              <span
                v-if="l.draw_mode === 'scheduled'"
                class="rounded-full px-2.5 py-0.5 text-xs font-medium"
                :class="
                  l.settled_at
                    ? 'bg-gray-200 text-gray-700 dark:bg-dark-700 dark:text-gray-300'
                    : 'bg-violet-100 text-violet-700 dark:bg-violet-900/40 dark:text-violet-300'
                "
              >
                {{
                  l.settled_at
                    ? t('giftWallet.lottery.settledBadge')
                    : t('giftWallet.lottery.enrolledCountBadge', { count: l.entry_count || 0 })
                }}
              </span>
              <span
                v-else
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

            <!-- Scheduled Raffle Status / Personal Result Banners -->
            <template v-if="l.draw_mode === 'scheduled'">
              <div
                v-if="l.settled_at"
                class="space-y-2"
              >
                <div
                  v-if="l.user_enrolled && l.user_entry?.status === 'won'"
                  class="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-emerald-300 bg-emerald-50 px-3.5 py-3 text-xs text-emerald-900 dark:border-emerald-700 dark:bg-emerald-950/40 dark:text-emerald-200"
                >
                  <span class="font-semibold">
                    {{ t('giftWallet.lottery.scheduledWonBanner', { prize: l.user_entry.prize_name || '' }) }}
                  </span>
                  <button
                    v-if="l.user_draw_record"
                    type="button"
                    class="btn btn-primary btn-sm text-xs"
                    @click="openRewardDetail(l.user_draw_record)"
                  >
                    {{ t('giftWallet.lottery.rewardDetailBtn') }}
                  </button>
                </div>
                <div
                  v-else-if="l.user_enrolled"
                  class="rounded-xl border border-gray-200 bg-gray-50 px-3.5 py-2.5 text-xs text-gray-700 dark:border-dark-700 dark:bg-dark-900 dark:text-gray-300"
                >
                  {{ t('giftWallet.lottery.scheduledLostBanner') }}
                </div>
              </div>
              <div
                v-else-if="l.user_enrolled && l.user_entry"
                class="rounded-xl border border-emerald-200 bg-emerald-50/70 px-3.5 py-2.5 text-xs text-emerald-900 dark:border-emerald-800/60 dark:bg-emerald-950/30 dark:text-emerald-200"
              >
                ✓ {{ t('giftWallet.lottery.enrolledWaitingBanner', { id: l.user_entry.id, time: formatTime(l.ends_at) }) }}
              </div>
            </template>

            <!-- Audience ineligibility notice -->
            <div
              v-if="l.audience_eligible === false"
              class="rounded-xl border border-amber-200 bg-amber-50/70 px-3.5 py-2.5 text-xs text-amber-800 dark:border-amber-800/60 dark:bg-amber-950/30 dark:text-amber-200"
            >
              {{ t('giftWallet.lottery.audienceNotEligibleHint', { audience: formatAudience(l.audience_filter) }) }}
            </div>

            <!-- Task Progress Panel (task_threshold only; hidden once scheduled draw settles) -->
            <div
              v-if="l.lottery_mode === 'task_threshold' && !l.settled_at"
              class="rounded-xl border border-amber-200/80 bg-amber-50/50 p-3.5 text-xs space-y-2 dark:border-amber-800/50 dark:bg-amber-950/20"
            >
              <div class="flex flex-wrap items-center justify-between gap-2">
                <span class="font-medium text-amber-900 dark:text-amber-200">{{ formatTaskType(l.task_type) }}</span>
                <span class="font-mono font-semibold text-amber-900 dark:text-amber-200">
                  {{
                    t('giftWallet.lottery.taskProgress', {
                      current: fmtTask(l.task_current_value),
                      target: fmtTask(l.draw_mode === 'scheduled' ? l.task_threshold : (l.task_next_threshold || l.task_threshold))
                    })
                  }}
                </span>
              </div>
              <div class="h-2 w-full overflow-hidden rounded-full bg-amber-200/70 dark:bg-amber-900/40">
                <div
                  class="h-full rounded-full bg-amber-500 transition-all"
                  :style="{ width: `${Math.min(100, (l.task_current_value / Math.max((l.draw_mode === 'scheduled' ? l.task_threshold : (l.task_next_threshold || l.task_threshold)), 1)) * 100)}%` }"
                />
              </div>
              <div v-if="l.draw_mode === 'scheduled'" class="text-[11px] text-gray-600 dark:text-gray-300">
                {{ t('giftWallet.lottery.taskEnrollPendingHint') }}
              </div>
              <div v-else class="flex flex-wrap items-center justify-between gap-2 pt-1">
                <span class="text-gray-600 dark:text-gray-300">
                  {{
                    t('giftWallet.lottery.taskStepStatus', {
                      earned: l.task_earned_chances,
                      claimed: l.claimed_chances_total,
                      max: l.max_draws_per_period
                    })
                  }}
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

            <!-- Interactive Wheel Visual (instant mode + visual_style === 'wheel' & 2..12 prizes) -->
            <div v-if="l.draw_mode !== 'scheduled' && (l.visual_style || 'wheel') === 'wheel' && l.prizes.length >= 2 && l.prizes.length <= 12" class="py-2">
              <LotteryWheel
                :prizes="l.prizes"
                :rotation="wheelRotations[l.id] || 0"
                :spinning="Boolean(wheelSpinning[l.id])"
              />
            </div>

            <!-- Cards Visual (visual_style === 'cards') -->
            <div v-else-if="l.visual_style === 'cards'" class="grid grid-cols-2 gap-2.5 sm:grid-cols-3">
              <div
                v-for="p in l.prizes"
                :key="p.id"
                class="rounded-xl border p-3 text-xs transition-all"
                :class="[
                  highlightedPrizeId[l.id] === p.id
                    ? 'border-emerald-500 bg-emerald-50 ring-2 ring-emerald-400 dark:bg-emerald-950/40'
                    : l.draw_mode !== 'scheduled' && p.availability === 'sold_out'
                      ? 'border-gray-200 bg-gray-50 opacity-60 dark:border-dark-700 dark:bg-dark-900'
                      : 'border-gray-200 bg-white dark:border-dark-700 dark:bg-dark-800'
                ]"
              >
                <div class="font-semibold text-gray-900 dark:text-white truncate">{{ p.name }}</div>
                <div class="mt-1 text-[11px] text-primary-600 dark:text-primary-400">{{ p.summary_hint || formatPrizeType(p.prize_type) }}</div>
                <div class="mt-2 flex items-center justify-between text-[11px]">
                  <template v-if="l.draw_mode === 'scheduled'">
                    <span class="font-mono font-semibold text-violet-600 dark:text-violet-400">
                      {{ t('giftWallet.lottery.prizeQuantityUnit', { count: p.initial_stock || 0 }) }}
                    </span>
                  </template>
                  <template v-else>
                    <span class="font-mono text-gray-400">{{ (p.initial_probability * 100).toFixed(1) }}%</span>
                    <span :class="p.availability === 'available' ? 'text-emerald-600 dark:text-emerald-400' : 'text-gray-400'">
                      {{ p.availability === 'available' ? t('giftWallet.lottery.availability.available') : t('giftWallet.lottery.availability.sold_out') }}
                    </span>
                  </template>
                </div>
              </div>
            </div>

            <!-- Prize Table -->
            <div class="overflow-x-auto rounded-xl border border-gray-200 dark:border-dark-700">
              <table class="min-w-full text-xs">
                <thead>
                  <tr class="border-b border-gray-200 bg-gray-50 text-left text-gray-500 dark:border-dark-700 dark:bg-dark-900 dark:text-dark-400">
                    <th class="px-3 py-2">{{ t('giftWallet.lottery.prizeName') }}</th>
                    <th class="px-3 py-2">{{ t('giftWallet.lottery.prizeSummaryCol') }}</th>
                    <th v-if="l.draw_mode === 'scheduled'" class="px-3 py-2 text-right">{{ t('giftWallet.lottery.prizeQuantityCol') }}</th>
                    <template v-else>
                      <th class="px-3 py-2 text-right">{{ t('giftWallet.lottery.initialProb') }}</th>
                      <th class="px-3 py-2 text-right">{{ t('giftWallet.lottery.stockStatus') }}</th>
                    </template>
                  </tr>
                </thead>
                <tbody>
                  <tr
                    v-for="p in l.prizes"
                    :key="p.id"
                    class="border-b border-gray-100 last:border-b-0 dark:border-dark-700"
                    :class="highlightedPrizeId[l.id] === p.id ? 'bg-emerald-50/70 dark:bg-emerald-950/30' : ''"
                  >
                    <td class="px-3 py-2 font-medium text-gray-900 dark:text-white">{{ p.name }}</td>
                    <td class="px-3 py-2 text-gray-600 dark:text-gray-300">
                      {{ p.summary_hint || formatPrizeType(p.prize_type) }}
                    </td>
                    <td v-if="l.draw_mode === 'scheduled'" class="px-3 py-2 text-right font-mono font-semibold text-violet-600 dark:text-violet-400">
                      {{ t('giftWallet.lottery.prizeQuantityUnit', { count: p.initial_stock || 0 }) }}
                    </td>
                    <template v-else>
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
                    </template>
                  </tr>
                </tbody>
              </table>
            </div>

            <!-- Public Winners Announcement (settled scheduled draws only) -->
            <div
              v-if="l.draw_mode === 'scheduled' && l.settled_at"
              class="rounded-xl border border-gray-200 bg-gray-50/70 p-3.5 text-xs space-y-2 dark:border-dark-700 dark:bg-dark-900/50"
            >
              <div class="flex items-center justify-between">
                <span class="font-semibold text-gray-800 dark:text-gray-200">
                  {{ t('giftWallet.lottery.publicWinnersTitle', { count: l.winners?.length || 0 }) }}
                </span>
                <span class="text-[11px] text-gray-400">
                  {{ t('giftWallet.lottery.settledSummary', { entries: l.entry_count || 0, winners: l.winner_count || 0 }) }}
                </span>
              </div>
              <div v-if="l.winners?.length" class="max-h-44 overflow-y-auto divide-y divide-gray-200/70 dark:divide-dark-700">
                <div
                  v-for="(w, idx) in l.winners"
                  :key="idx"
                  class="flex items-center justify-between gap-2 py-1.5"
                >
                  <span class="font-mono text-gray-700 dark:text-gray-300">{{ w.masked_user }}</span>
                  <span class="font-medium text-emerald-700 dark:text-emerald-400">{{ w.prize_name }}</span>
                </div>
              </div>
              <p v-else class="text-gray-400">{{ t('giftWallet.lottery.noWinnersYet') }}</p>
            </div>
          </div>

          <!-- Footer Action -->
          <div class="flex flex-wrap items-center justify-between gap-2 border-t border-gray-100 pt-3 dark:border-dark-700">
            <template v-if="l.draw_mode === 'scheduled'">
              <span class="text-xs text-gray-500 dark:text-dark-400">
                {{
                  l.settled_at
                    ? t('giftWallet.lottery.settledSummary', { entries: l.entry_count || 0, winners: l.winner_count || 0 })
                    : t('giftWallet.lottery.scheduledLimitHint')
                }}
              </span>
              <button
                v-if="!l.settled_at"
                type="button"
                class="btn btn-primary btn-sm"
                :disabled="!l.can_enroll || l.user_enrolled"
                @click="openEnrollModal(l)"
              >
                {{ l.user_enrolled ? t('giftWallet.lottery.entryStatus.enrolled') : t('giftWallet.lottery.enrollBtn') }}
              </button>
            </template>
            <template v-else>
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
                :disabled="!l.can_draw || Boolean(wheelSpinning[l.id])"
                @click="openDrawModal(l)"
              >
                {{ wheelSpinning[l.id] ? t('giftWallet.lottery.drawing') : t('giftWallet.lottery.drawBtn') }}
              </button>
            </template>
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
                <th class="px-3 py-2">{{ t('giftWallet.lottery.deliveryCol') }}</th>
                <th class="px-3 py-2">{{ t('giftWallet.admin.columns.createdAt') }}</th>
                <th class="px-3 py-2 text-right">{{ t('giftWallet.admin.columns.actions') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-if="!draws.length">
                <td colspan="5" class="py-6 text-center text-gray-500">{{ t('giftWallet.lottery.noHistory') }}</td>
              </tr>
              <tr v-for="d in draws" v-else :key="d.id" class="border-b border-gray-100 dark:border-dark-700">
                <td class="px-3 py-2 text-xs font-medium text-gray-900 dark:text-white">{{ d.lottery_name || `#${d.lottery_id}` }}</td>
                <td class="px-3 py-2 text-xs">
                  <div class="font-medium">{{ d.prize_name }}</div>
                  <div class="text-[11px] text-gray-400">{{ formatPrizeType(d.prize_type) }}</div>
                </td>
                <td class="px-3 py-2 text-xs">
                  <template v-if="d.won">
                    <span class="rounded-full px-2 py-0.5 text-[10px] font-medium" :class="fulfillmentStatusClass(d.fulfillment_status)">
                      {{ formatFulfillmentStatus(d.fulfillment_status) }}
                    </span>
                    <span class="ml-1.5 font-mono text-gray-700 dark:text-gray-300">{{ summarizeUserDelivery(d) }}</span>
                  </template>
                  <span v-else class="text-gray-400">-</span>
                </td>
                <td class="px-3 py-2 text-xs text-gray-500 whitespace-nowrap">{{ formatTime(d.created_at) }}</td>
                <td class="px-3 py-2 text-right">
                  <button
                    v-if="d.won"
                    type="button"
                    class="btn btn-secondary btn-sm text-xs"
                    @click="openRewardDetail(d)"
                  >
                    {{ t('giftWallet.lottery.rewardDetailBtn') }}
                  </button>
                  <span v-else class="text-xs text-gray-400">-</span>
                </td>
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
              @click="executeAction"
            >
              {{
                activeModalMode === 'enroll'
                  ? (drawing ? t('giftWallet.lottery.enrolling') : t('giftWallet.lottery.enrollBtn'))
                  : (drawing ? t('giftWallet.lottery.drawing') : t('giftWallet.lottery.drawBtn'))
              }}
            </button>
          </div>
        </div>
      </BaseDialog>

      <!-- Reward Detail / Codes / Accounts / One-Click Redeem Modal -->
      <BaseDialog
        :show="Boolean(detailRecord)"
        :title="detailRecord ? `${t('giftWallet.lottery.rewardDetailTitle')} · ${detailRecord.prize_name}` : ''"
        width="wide"
        @close="detailRecord = null"
      >
        <div v-if="detailRecord" class="space-y-4 text-sm">
          <div class="flex flex-wrap items-center justify-between gap-2 rounded-xl bg-gray-50 p-3.5 text-xs dark:bg-dark-900">
            <div>
              <div class="font-semibold text-gray-900 dark:text-white">{{ detailRecord.prize_name }}</div>
              <div class="mt-0.5 text-gray-500">
                {{ formatPrizeType(detailRecord.prize_type) }} · {{ formatTime(detailRecord.created_at) }}
              </div>
            </div>
            <span class="rounded-full px-2.5 py-0.5 text-xs font-medium" :class="fulfillmentStatusClass(detailRecord.fulfillment_status)">
              {{ formatFulfillmentStatus(detailRecord.fulfillment_status) }}
            </span>
          </div>

          <!-- Gift Wallet -->
          <div v-if="detailRecord.prize_type === 'gift_wallet' || !detailRecord.prize_type" class="space-y-3 rounded-xl border border-emerald-200 bg-emerald-50/50 p-4 text-xs dark:border-emerald-800/50 dark:bg-emerald-950/20">
            <p class="font-medium text-emerald-900 dark:text-emerald-200">
              {{ t('giftWallet.lottery.giftWalletIssuedDesc', { amount: fmt(detailRecord.amount_usd) }) }}
            </p>
            <router-link to="/gift-wallet" class="btn btn-primary btn-sm inline-flex text-xs" @click="detailRecord = null">
              {{ t('giftWallet.lottery.goGiftWallet') }} →
            </router-link>
          </div>

          <!-- Main Balance -->
          <div v-else-if="detailRecord.prize_type === 'main_balance'" class="rounded-xl border border-emerald-200 bg-emerald-50/50 p-4 text-xs text-emerald-900 dark:border-emerald-800/50 dark:bg-emerald-950/20 dark:text-emerald-200">
            {{ t('giftWallet.lottery.mainBalanceIssuedDesc', { amount: fmt(detailRecord.amount_usd) }) }}
          </div>

          <!-- Redeem Codes (1 or multiple!) -->
          <div v-else-if="detailRecord.prize_type === 'redeem_code'" class="space-y-3">
            <div class="flex items-center justify-between">
              <span class="text-xs font-semibold text-gray-800 dark:text-gray-200">
                {{ t('giftWallet.lottery.codesIssuedTitle', { count: detailRecord.fulfillment_payload?.codes?.length ?? 0 }) }}
              </span>
              <button
                v-if="(detailRecord.fulfillment_payload?.codes?.length ?? 0) > 1"
                type="button"
                class="btn btn-secondary btn-sm text-xs"
                @click="copyText((detailRecord.fulfillment_payload?.codes ?? []).join('\n'))"
              >
                {{ t('giftWallet.lottery.copyAllBtn') }}
              </button>
            </div>
            <div class="space-y-2">
              <div
                v-for="code in detailRecord.fulfillment_payload?.codes ?? []"
                :key="code"
                class="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-gray-200 bg-gray-50 px-3 py-2 dark:border-dark-700 dark:bg-dark-900"
              >
                <code class="font-mono text-xs text-gray-900 dark:text-white break-all">{{ code }}</code>
                <div class="flex items-center gap-1.5">
                  <button type="button" class="btn btn-secondary btn-sm text-xs" @click="copyText(code)">
                    {{ t('giftWallet.lottery.copyBtn') }}
                  </button>
                  <button
                    v-if="detailRecord.fulfillment_payload?.redeem_type !== 'invitation' && !redeemedCodes[code]"
                    type="button"
                    class="btn btn-primary btn-sm text-xs"
                    :disabled="redeemingCode === code"
                    @click="redeemCodeInline(code)"
                  >
                    {{ t('giftWallet.lottery.oneClickRedeemBtn') }}
                  </button>
                  <span v-else-if="redeemedCodes[code]" class="text-xs font-medium text-emerald-600 dark:text-emerald-400">
                    ✓ {{ t('giftWallet.lottery.redeemedTag') }}
                  </span>
                </div>
              </div>
            </div>
          </div>

          <!-- External Item Pool (Accounts / CDKeys) -->
          <div v-else-if="detailRecord.prize_type === 'external_item_pool'" class="space-y-3">
            <div class="flex items-center justify-between">
              <span class="text-xs font-semibold text-gray-800 dark:text-gray-200">
                {{ t('giftWallet.lottery.itemsIssuedTitle', { count: detailRecord.fulfillment_payload?.items?.length ?? 0 }) }}
              </span>
              <button
                v-if="(detailRecord.fulfillment_payload?.items?.length ?? 0) > 1"
                type="button"
                class="btn btn-secondary btn-sm text-xs"
                @click="copyText((detailRecord.fulfillment_payload?.items ?? []).map((i) => i.label ? `${i.label}: ${i.payload}` : i.payload).join('\n'))"
              >
                {{ t('giftWallet.lottery.copyAllBtn') }}
              </button>
            </div>
            <div class="space-y-2">
              <div
                v-for="(item, idx) in detailRecord.fulfillment_payload?.items ?? []"
                :key="item.item_id || idx"
                class="space-y-1.5 rounded-lg border border-gray-200 bg-gray-50 p-3 dark:border-dark-700 dark:bg-dark-900"
              >
                <div class="flex items-center justify-between gap-2">
                  <span v-if="item.label" class="text-xs font-semibold text-gray-800 dark:text-gray-200">{{ item.label }}</span>
                  <button type="button" class="btn btn-secondary btn-sm ml-auto text-xs" @click="copyText(item.payload)">
                    {{ t('giftWallet.lottery.copyBtn') }}
                  </button>
                </div>
                <pre class="whitespace-pre-wrap break-all font-mono text-xs text-gray-900 dark:text-white">{{ item.payload }}</pre>
              </div>
            </div>
          </div>

          <!-- Subscription -->
          <div v-else-if="detailRecord.prize_type === 'subscription'" class="space-y-3 rounded-xl border border-emerald-200 bg-emerald-50/50 p-4 text-xs dark:border-emerald-800/50 dark:bg-emerald-950/20">
            <p class="font-medium text-emerald-900 dark:text-emerald-200">
              {{
                t('giftWallet.lottery.subscriptionIssuedDesc', {
                  group: detailRecord.fulfillment_payload?.group_name || `#${detailRecord.fulfillment_payload?.group_id ?? ''}`,
                  days: detailRecord.fulfillment_payload?.validity_days || 0
                })
              }}
            </p>
            <router-link to="/subscriptions" class="btn btn-primary btn-sm inline-flex text-xs" @click="detailRecord = null">
              {{ t('giftWallet.lottery.goSubscriptions') }} →
            </router-link>
          </div>

          <!-- Manual Fulfillment -->
          <div v-else-if="detailRecord.prize_type === 'manual_fulfill'" class="space-y-3 text-xs">
            <div v-if="detailRecord.fulfillment_payload?.instructions" class="rounded-xl border border-blue-200 bg-blue-50/60 p-3.5 text-blue-900 dark:border-blue-800/60 dark:bg-blue-950/30 dark:text-blue-200">
              {{ detailRecord.fulfillment_payload.instructions }}
            </div>
            <div v-if="detailRecord.fulfillment_status === 'pending'" class="rounded-xl border border-amber-200 bg-amber-50/60 p-3.5 text-amber-900 dark:border-amber-800/60 dark:bg-amber-950/30 dark:text-amber-200">
              {{ t('giftWallet.lottery.manualPendingDesc', { id: detailRecord.id }) }}
            </div>
            <div v-if="detailRecord.fulfillment_payload?.delivered_payload" class="space-y-1.5 rounded-xl border border-emerald-200 bg-emerald-50/50 p-3.5 dark:border-emerald-800/50 dark:bg-emerald-950/20">
              <div class="flex items-center justify-between">
                <span class="font-semibold text-emerald-900 dark:text-emerald-200">{{ t('giftWallet.lottery.manualDeliveredTitle') }}</span>
                <button type="button" class="btn btn-secondary btn-sm text-xs" @click="copyText(detailRecord.fulfillment_payload.delivered_payload)">
                  {{ t('giftWallet.lottery.copyBtn') }}
                </button>
              </div>
              <pre class="whitespace-pre-wrap break-all font-mono text-gray-900 dark:text-white">{{ detailRecord.fulfillment_payload.delivered_payload }}</pre>
            </div>
            <div v-if="detailRecord.fulfillment_note" class="text-gray-500">
              {{ detailRecord.fulfillment_note }}
            </div>
          </div>

          <div class="flex justify-end pt-2">
            <button type="button" class="btn btn-secondary btn-sm" @click="detailRecord = null">{{ t('common.close') }}</button>
          </div>
        </div>
      </BaseDialog>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { giftWalletAPI, type GiftLotteryDrawRecord, type UserLotteryView } from '@/api/giftWallet'
import { redeemAPI } from '@/api/redeem'
import { extractApiErrorMessage } from '@/utils/apiError'
import AppLayout from '@/components/layout/AppLayout.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import CaptchaChallenge from '@/components/CaptchaChallenge.vue'
import LotteryWheel from '@/components/user/LotteryWheel.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import Pagination from '@/components/common/Pagination.vue'

const { t } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()
const publicSettings = computed(() => appStore.cachedPublicSettings)

const loading = ref(false)
const lotteries = ref<UserLotteryView[]>([])
const claimingId = ref<number | null>(null)
const lastDrawResult = ref<GiftLotteryDrawRecord | null>(null)

const draws = ref<GiftLotteryDrawRecord[]>([])
const drawsTotal = ref(0)
const drawsPage = ref(1)
const drawsPageSize = ref(10)

// Visual wheel & card animation state per lottery ID
const wheelRotations = reactive<Record<number, number>>({})
const wheelSpinning = reactive<Record<number, boolean>>({})
const highlightedPrizeId = reactive<Record<number, number | null>>({})

// Draw / Enroll modal + captcha + idempotency key
const activeDrawLottery = ref<UserLotteryView | null>(null)
const activeModalMode = ref<'draw' | 'enroll'>('draw')
const activeIdempotencyKey = ref('')
const drawing = ref(false)
const nowMs = ref(Date.now())
let countdownTimer: ReturnType<typeof setInterval> | null = null
const captchaRef = ref<InstanceType<typeof CaptchaChallenge> | null>(null)
const captchaToken = ref('')
const captchaRandstr = ref('')

// Reward detail modal & inline redeem tracking
const detailRecord = ref<GiftLotteryDrawRecord | null>(null)
const redeemingCode = ref<string | null>(null)
const redeemedCodes = reactive<Record<string, boolean>>({})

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
  activeModalMode.value = 'draw'
  activeDrawLottery.value = l
  activeIdempotencyKey.value = newIdempotencyKey()
  clearCaptcha()
}

function openEnrollModal(l: UserLotteryView) {
  activeModalMode.value = 'enroll'
  activeDrawLottery.value = l
  activeIdempotencyKey.value = ''
  clearCaptcha()
}

function formatCountdown(endsAtIso: string): string {
  const diffSec = Math.floor((new Date(endsAtIso).getTime() - nowMs.value) / 1000)
  if (!Number.isFinite(diffSec) || diffSec <= 0) return ''
  const d = Math.floor(diffSec / 86400)
  const h = Math.floor((diffSec % 86400) / 3600)
  const m = Math.floor((diffSec % 3600) / 60)
  const s = diffSec % 60
  const pad = (n: number) => String(n).padStart(2, '0')
  return d > 0 ? `${d}d ${pad(h)}:${pad(m)}:${pad(s)}` : `${pad(h)}:${pad(m)}:${pad(s)}`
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

async function playWinAnimation(lottery: UserLotteryView, prizeId: number) {
  const idx = lottery.prizes.findIndex((p) => p.id === prizeId)
  if (idx < 0) return
  const reducedMotion = typeof window !== 'undefined' && window.matchMedia('(prefers-reduced-motion: reduce)').matches

  if ((lottery.visual_style || 'wheel') === 'wheel' && lottery.prizes.length >= 2 && lottery.prizes.length <= 12) {
    const stepDeg = 360 / lottery.prizes.length
    const targetMod = (360 - idx * stepDeg) % 360
    const base = Math.ceil((wheelRotations[lottery.id] || 0) / 360) * 360
    wheelSpinning[lottery.id] = true
    wheelRotations[lottery.id] = base + 1440 + targetMod
    if (!reducedMotion) {
      await new Promise((r) => setTimeout(r, 3150))
    }
    wheelSpinning[lottery.id] = false
  }
  highlightedPrizeId[lottery.id] = prizeId
}

async function executeAction() {
  if (!activeDrawLottery.value) return
  const targetLottery = activeDrawLottery.value
  const mode = activeModalMode.value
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
    const captchaPayload = s?.tencent_captcha_enabled
      ? { tencent_captcha_ticket: token, tencent_captcha_randstr: randstr }
      : { turnstile_token: token }

    if (mode === 'enroll') {
      await giftWalletAPI.enrollLottery(targetLottery.id, captchaPayload)
      closeDrawModal()
      appStore.showSuccess(t('giftWallet.lottery.enrollSuccess'))
      await loadLotteries()
      return
    }

    const res = await giftWalletAPI.drawLottery(targetLottery.id, {
      idempotency_key: activeIdempotencyKey.value,
      ...captchaPayload
    })
    closeDrawModal()
    await playWinAnimation(targetLottery, res.prize_id)
    lastDrawResult.value = res
    if (res.won) {
      detailRecord.value = res
      if (res.prize_type === 'main_balance' || res.prize_type === 'subscription') {
        await authStore.refreshUser().catch(() => {})
      }
    }
    await loadAll()
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
    captchaRef.value?.reset()
    clearCaptcha()
  } finally {
    drawing.value = false
  }
}

function openRewardDetail(rec: GiftLotteryDrawRecord) {
  detailRecord.value = rec
}

async function copyText(text: string) {
  try {
    await navigator.clipboard.writeText(text)
    appStore.showSuccess(t('giftWallet.lottery.copied'))
  } catch {
    appStore.showError(t('common.unknownError'))
  }
}

async function redeemCodeInline(code: string) {
  redeemingCode.value = code
  try {
    await redeemAPI.redeem(code)
    redeemedCodes[code] = true
    appStore.showSuccess(t('giftWallet.lottery.redeemSuccess'))
    await authStore.refreshUser().catch(() => {})
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    redeemingCode.value = null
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
function formatAudience(af: string): string {
  return ['all', 'paid_users', 'new_users'].includes(af) ? t(`giftWallet.lottery.audience.${af}`) : af
}
function formatPrizeType(pt: string): string {
  const valid = ['gift_wallet', 'main_balance', 'redeem_code', 'external_item_pool', 'subscription', 'manual_fulfill', 'none']
  return valid.includes(pt) ? t(`giftWallet.lottery.prizeTypes.${pt}`) : pt
}
function formatFulfillmentStatus(s: string): string {
  return ['delivered', 'pending', 'cancelled'].includes(s) ? t(`giftWallet.lottery.fulfillmentStatus.${s}`) : s
}
function fulfillmentStatusClass(s: string): string {
  switch (s) {
    case 'pending':
      return 'bg-amber-100 text-amber-800 dark:bg-amber-900/40 dark:text-amber-200'
    case 'cancelled':
      return 'bg-red-100 text-red-700 dark:bg-red-900/40 dark:text-red-300'
    default:
      return 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/40 dark:text-emerald-300'
  }
}
function summarizeUserDelivery(d: GiftLotteryDrawRecord): string {
  const p = d.fulfillment_payload || {}
  switch (d.prize_type) {
    case 'gift_wallet':
    case 'main_balance':
      return `+$${fmt(d.amount_usd)}`
    case 'redeem_code':
      return p.codes?.length ? `${p.codes.length} × ${p.codes[0]}` : ''
    case 'external_item_pool':
      return p.items?.length ? `${p.items.length} item(s)` : ''
    case 'subscription':
      return `${p.group_name || ''} (${p.validity_days || 0}d)`
    case 'manual_fulfill':
      return p.delivered_payload ? t('giftWallet.lottery.manualDeliveredTitle') : t('giftWallet.lottery.awaitingManual')
    default:
      return d.amount_usd > 0 ? `+$${fmt(d.amount_usd)}` : ''
  }
}

onMounted(() => {
  void loadAll()
  countdownTimer = setInterval(() => {
    nowMs.value = Date.now()
  }, 1000)
})

onUnmounted(() => {
  if (countdownTimer) clearInterval(countdownTimer)
})
</script>
