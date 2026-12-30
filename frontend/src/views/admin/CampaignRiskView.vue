<template>
  <AppLayout>
    <div class="space-y-6">
      <!-- Tabs -->
      <div class="flex flex-wrap items-center gap-2 border-b border-gray-200 pb-3 dark:border-dark-700">
        <button
          v-for="tab in tabs"
          :key="tab.key"
          type="button"
          class="rounded-lg px-4 py-2 text-sm font-medium transition-colors"
          :class="
            activeTab === tab.key
              ? 'bg-primary-600 text-white'
              : 'bg-white text-gray-600 hover:bg-gray-100 dark:bg-dark-800 dark:text-gray-300 dark:hover:bg-dark-700'
          "
          @click="switchTab(tab.key)"
        >
          {{ tab.label }}
        </button>
      </div>

      <!-- Tab 1: Whitelist & Rules -->
      <div v-if="activeTab === 'config'" class="card p-6">
        <div v-if="configLoading" class="flex justify-center py-12"><LoadingSpinner /></div>
        <div v-else class="space-y-6">
          <div class="grid gap-4 md:grid-cols-2">
            <label class="flex cursor-pointer items-center justify-between rounded-xl border border-gray-200 p-4 dark:border-dark-700">
              <span class="text-sm font-medium text-gray-900 dark:text-white">
                {{ t('giftWallet.campaignRisk.enableActivation') }}
              </span>
              <input v-model="configForm.enabled" type="checkbox" class="h-4 w-4 rounded" />
            </label>
            <label class="flex cursor-pointer items-center justify-between rounded-xl border border-gray-200 p-4 dark:border-dark-700">
              <span class="text-sm font-medium text-gray-900 dark:text-white">
                {{ t('giftWallet.campaignRisk.requireQQGroup') }}
              </span>
              <input v-model="configForm.require_qq_group_activation" type="checkbox" class="h-4 w-4 rounded" />
            </label>
          </div>

          <div class="grid gap-4 md:grid-cols-2">
            <div>
              <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">
                {{ t('giftWallet.campaignRisk.campaignStartAt') }}
              </label>
              <input v-model="campaignStartLocal" type="datetime-local" class="input w-full" />
              <p class="mt-1 text-xs text-gray-400 dark:text-dark-400">
                {{ t('giftWallet.campaignRisk.campaignStartAtHint') }}
              </p>
            </div>
            <div>
              <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">
                {{ t('giftWallet.campaignRisk.ruleVersion') }}
              </label>
              <input v-model.trim="configForm.rule_version" type="text" class="input w-full" />
            </div>
          </div>

          <div class="grid gap-4 sm:grid-cols-3">
            <div>
              <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">
                {{ t('giftWallet.campaignRisk.activationWindowHours') }}
              </label>
              <input v-model.number="configForm.activation_window_hours" type="number" min="1" class="input w-full" />
            </div>
            <div>
              <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">
                {{ t('giftWallet.campaignRisk.captchaWindowHours') }}
              </label>
              <input v-model.number="configForm.captcha_window_hours" type="number" min="1" class="input w-full" />
            </div>
            <div>
              <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">
                {{ t('giftWallet.campaignRisk.reviewSLAHours') }}
              </label>
              <input v-model.number="configForm.review_sla_hours" type="number" min="1" class="input w-full" />
            </div>
          </div>

          <!-- Risk signal thresholds -->
          <div class="space-y-4 border-t border-gray-100 pt-5 dark:border-dark-700">
            <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
              <div>
                <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">
                  {{ t('giftWallet.campaignRisk.browserFPWindowHours') }}
                </label>
                <input v-model.number="configForm.browser_fp_window_hours" type="number" min="1" class="input w-full" />
              </div>
              <div>
                <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">
                  {{ t('giftWallet.campaignRisk.browserFPMaxAccounts') }}
                </label>
                <input v-model.number="configForm.browser_fp_max_accounts" type="number" min="1" class="input w-full" />
              </div>
              <div>
                <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">
                  {{ t('giftWallet.campaignRisk.ipWindowMinutes') }}
                </label>
                <input v-model.number="configForm.ip_window_minutes" type="number" min="1" class="input w-full" />
              </div>
              <div>
                <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">
                  {{ t('giftWallet.campaignRisk.ipMaxAccounts') }}
                </label>
                <input v-model.number="configForm.ip_max_accounts" type="number" min="1" class="input w-full" />
              </div>
            </div>
            <div class="grid gap-4 md:grid-cols-2">
              <label class="flex cursor-pointer items-center gap-2 text-sm text-gray-700 dark:text-gray-300">
                <input v-model="configForm.enable_missing_web_flow_signal" type="checkbox" class="h-4 w-4 rounded" />
                {{ t('giftWallet.campaignRisk.enableSignalA') }}
              </label>
              <label class="flex cursor-pointer items-center gap-2 text-sm text-gray-700 dark:text-gray-300">
                <input v-model="configForm.enable_invite_relation_signal" type="checkbox" class="h-4 w-4 rounded" />
                {{ t('giftWallet.campaignRisk.enableSignalD') }}
              </label>
            </div>
          </div>

          <!-- Official QQ Group Whitelist -->
          <div class="space-y-3 border-t border-gray-100 pt-5 dark:border-dark-700">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <h3 class="text-sm font-semibold text-gray-900 dark:text-white">
                {{ t('giftWallet.campaignRisk.whitelistTitle') }}
              </h3>
              <button type="button" class="btn btn-secondary btn-sm" @click="addWhitelistGroup">
                {{ t('giftWallet.campaignRisk.addGroup') }}
              </button>
            </div>
            <div class="space-y-3">
              <div
                v-for="(grp, idx) in configForm.whitelisted_groups"
                :key="idx"
                class="grid gap-2 rounded-xl border border-gray-200 p-3 sm:grid-cols-12 dark:border-dark-700"
              >
                <input
                  v-model.trim="grp.group_openid"
                  type="text"
                  class="input text-xs font-mono sm:col-span-3"
                  :placeholder="t('giftWallet.campaignRisk.groupOpenId')"
                />
                <input
                  v-model.trim="grp.group_number"
                  type="text"
                  class="input text-xs font-mono sm:col-span-2"
                  :placeholder="t('giftWallet.campaignRisk.groupNumber')"
                />
                <input
                  v-model.trim="grp.name"
                  type="text"
                  class="input text-xs sm:col-span-2"
                  :placeholder="t('giftWallet.campaignRisk.groupName')"
                />
                <input
                  v-model.trim="grp.join_url"
                  type="text"
                  class="input text-xs sm:col-span-3"
                  :placeholder="t('giftWallet.campaignRisk.joinUrl')"
                />
                <div class="flex items-center justify-between gap-2 sm:col-span-2">
                  <label class="flex items-center gap-1.5 text-xs text-gray-700 dark:text-gray-300">
                    <input v-model="grp.active" type="checkbox" class="h-4 w-4 rounded" />
                    {{ t('giftWallet.campaignRisk.active') }}
                  </label>
                  <button
                    type="button"
                    class="text-xs text-red-600 hover:underline dark:text-red-400"
                    @click="configForm.whitelisted_groups.splice(idx, 1)"
                  >
                    {{ t('common.delete') }}
                  </button>
                </div>
              </div>
            </div>
          </div>

          <div class="flex justify-end gap-3 border-t border-gray-100 pt-4 dark:border-dark-700">
            <button type="button" class="btn btn-secondary" :disabled="configLoading" @click="loadConfig">
              {{ t('common.refresh') }}
            </button>
            <button type="button" class="btn btn-primary" :disabled="savingConfig" @click="saveConfig">
              {{ savingConfig ? t('common.saving') : t('giftWallet.admin.saveConfig') }}
            </button>
          </div>
        </div>
      </div>

      <!-- Tab 2: Activation & Review Queue -->
      <div v-else-if="activeTab === 'queue'" class="card p-5 space-y-4">
        <div class="flex flex-wrap items-center gap-3">
          <input
            v-model="queueFilter.user_id"
            type="number"
            min="1"
            class="input w-28 text-sm"
            :placeholder="t('giftWallet.admin.userId')"
          />
          <select v-model="queueFilter.status" class="input w-40 text-sm">
            <option value="">{{ t('common.all') }} ({{ t('giftWallet.admin.columns.status') }})</option>
            <option value="pending_activation">{{ t('giftWallet.activation.status.pending_activation') }}</option>
            <option value="pending_captcha">{{ t('giftWallet.activation.status.pending_captcha') }}</option>
            <option value="pending_review">{{ t('giftWallet.activation.status.pending_review') }}</option>
            <option value="approved">{{ t('giftWallet.activation.status.approved') }}</option>
            <option value="rejected">{{ t('giftWallet.activation.status.rejected') }}</option>
            <option value="expired">{{ t('giftWallet.activation.status.expired') }}</option>
          </select>
          <select v-model="queueFilter.appeal_status" class="input w-36 text-sm">
            <option value="">{{ t('common.all') }}</option>
            <option value="pending">{{ t('giftWallet.activation.appealStatus.pending') }}</option>
            <option value="approved">{{ t('giftWallet.activation.appealStatus.approved') }}</option>
            <option value="rejected">{{ t('giftWallet.activation.appealStatus.rejected') }}</option>
          </select>
          <select v-model="queueFilter.signal" class="input w-28 text-sm">
            <option value="">{{ t('common.all') }}</option>
            <option value="A">Signal A</option>
            <option value="B">Signal B</option>
            <option value="C">Signal C</option>
            <option value="D">Signal D</option>
          </select>
          <label class="flex items-center gap-1.5 text-xs text-gray-600 dark:text-gray-300">
            <input v-model="queueFilter.overdue_only" type="checkbox" class="rounded" />
            {{ t('giftWallet.campaignRisk.overdueOnly') }}
          </label>
          <button type="button" class="btn btn-primary btn-sm" @click="reloadQueue(1)">{{ t('common.search') }}</button>
          <button type="button" class="btn btn-secondary btn-sm" @click="resetQueueFilter">{{ t('common.reset') }}</button>
          <button
            type="button"
            class="btn btn-secondary btn-sm ml-auto"
            :disabled="sweeping"
            @click="runExpireSweep"
          >
            {{ t('giftWallet.campaignRisk.expireSweepBtn') }}
          </button>
        </div>

        <div class="overflow-x-auto">
          <table class="min-w-full text-sm">
            <thead>
              <tr class="border-b border-gray-200 text-left text-xs text-gray-500 dark:border-dark-700 dark:text-dark-400">
                <th class="px-3 py-2">ID</th>
                <th class="px-3 py-2">{{ t('giftWallet.admin.columns.user') }}</th>
                <th class="px-3 py-2">QQ</th>
                <th class="px-3 py-2">{{ t('giftWallet.admin.columns.status') }}</th>
                <th class="px-3 py-2">Risk / Signals</th>
                <th class="px-3 py-2">Appeal</th>
                <th class="px-3 py-2">{{ t('giftWallet.admin.columns.expiresAt') }}</th>
                <th class="px-3 py-2 text-right">{{ t('giftWallet.admin.columns.actions') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-if="queueLoading">
                <td colspan="8" class="py-8 text-center"><LoadingSpinner /></td>
              </tr>
              <tr v-else-if="!activations.length">
                <td colspan="8" class="py-8 text-center text-gray-500">{{ t('common.noData') }}</td>
              </tr>
              <tr
                v-for="row in activations"
                v-else
                :key="row.id"
                class="border-b border-gray-100 dark:border-dark-700"
              >
                <td class="px-3 py-2 font-mono text-xs">#{{ row.id }}</td>
                <td class="px-3 py-2">
                  <div class="text-xs font-medium text-gray-900 dark:text-white">#{{ row.user_id }}</div>
                  <div v-if="row.user_email" class="text-xs text-gray-400">{{ row.user_email }}</div>
                </td>
                <td class="px-3 py-2 font-mono text-xs">{{ row.qq_openid_masked || '-' }}</td>
                <td class="px-3 py-2">
                  <div class="flex flex-wrap items-center gap-1">
                    <span class="rounded-full px-2 py-0.5 text-xs font-medium" :class="statusClass(row.status)">
                      {{ formatStatus(row.status) }}
                    </span>
                    <span
                      v-if="row.overdue"
                      class="rounded bg-red-100 px-1.5 py-0.5 text-[10px] font-semibold text-red-700 dark:bg-red-900/40 dark:text-red-300"
                    >
                      {{ t('giftWallet.campaignRisk.overdueBadge') }}
                    </span>
                  </div>
                </td>
                <td class="px-3 py-2 text-xs">
                  <span class="font-medium">{{ row.risk_level }}</span>
                  <span v-if="row.risk_signals?.length" class="ml-1 font-mono text-amber-600 dark:text-amber-400">
                    [{{ row.risk_signals.join(',') }}]
                  </span>
                </td>
                <td class="px-3 py-2 text-xs">
                  {{ row.appeal_status !== 'none' ? formatAppealStatus(row.appeal_status) : '-' }}
                </td>
                <td class="px-3 py-2 text-xs text-gray-500 whitespace-nowrap">{{ formatTime(row.window_expires_at) }}</td>
                <td class="px-3 py-2 text-right">
                  <button type="button" class="btn btn-secondary btn-sm text-xs" @click="openDetail(row.id)">
                    {{ t('common.view') }}
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <Pagination
          v-if="queueTotal > 0"
          :total="queueTotal"
          :page="queuePage"
          :page-size="queuePageSize"
          @update:page="reloadQueue"
          @update:page-size="(s) => { queuePageSize = s; reloadQueue(1) }"
        />
      </div>

      <!-- Tab 3: Permanent QQ Binding History -->
      <div v-else-if="activeTab === 'history'" class="space-y-4">
        <div class="rounded-xl border border-amber-200 bg-amber-50/70 px-4 py-3 text-xs text-amber-900 dark:border-amber-800/60 dark:bg-amber-950/30 dark:text-amber-200">
          {{ t('giftWallet.campaignRisk.historyHint') }}
        </div>
        <div class="card p-5 space-y-4">
          <div class="flex flex-wrap items-center gap-3">
            <input
              v-model="historyFilter.user_id"
              type="number"
              min="1"
              class="input w-32 text-sm"
              :placeholder="t('giftWallet.admin.userId')"
            />
            <input
              v-model.trim="historyFilter.qq_openid"
              type="text"
              class="input w-56 text-sm font-mono"
              placeholder="QQ OpenID"
            />
            <button type="button" class="btn btn-primary btn-sm" @click="reloadHistory(1)">{{ t('common.search') }}</button>
            <button type="button" class="btn btn-secondary btn-sm" @click="resetHistoryFilter">{{ t('common.reset') }}</button>
          </div>

          <div class="overflow-x-auto">
            <table class="min-w-full text-sm">
              <thead>
                <tr class="border-b border-gray-200 text-left text-xs text-gray-500 dark:border-dark-700 dark:text-dark-400">
                  <th class="px-3 py-2">{{ t('giftWallet.admin.columns.user') }}</th>
                  <th class="px-3 py-2">{{ t('giftWallet.campaignRisk.userCreatedAt') }}</th>
                  <th class="px-3 py-2">QQ OpenID</th>
                  <th class="px-3 py-2">Scene / Group</th>
                  <th class="px-3 py-2">{{ t('giftWallet.campaignRisk.boundAt') }}</th>
                  <th class="px-3 py-2">{{ t('giftWallet.campaignRisk.unboundAt') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-if="historyLoading">
                  <td colspan="6" class="py-8 text-center"><LoadingSpinner /></td>
                </tr>
                <tr v-else-if="!historyItems.length">
                  <td colspan="6" class="py-8 text-center text-gray-500">{{ t('common.noData') }}</td>
                </tr>
                <tr v-for="h in historyItems" v-else :key="h.id" class="border-b border-gray-100 dark:border-dark-700">
                  <td class="px-3 py-2">
                    <div class="text-xs font-medium text-gray-900 dark:text-white">#{{ h.user_id }}</div>
                    <div v-if="h.user_email" class="text-xs text-gray-400">{{ h.user_email }}</div>
                  </td>
                  <td class="px-3 py-2 text-xs text-gray-500 whitespace-nowrap">{{ formatTime(h.user_created_at) }}</td>
                  <td class="px-3 py-2 font-mono text-xs">{{ h.qq_openid }}</td>
                  <td class="px-3 py-2 text-xs text-gray-500">{{ h.scene }} {{ h.group_openid ? `(${h.group_openid})` : '' }}</td>
                  <td class="px-3 py-2 text-xs text-gray-500 whitespace-nowrap">{{ formatTime(h.bound_at) }}</td>
                  <td class="px-3 py-2 text-xs text-gray-500 whitespace-nowrap">{{ h.unbound_at ? formatTime(h.unbound_at) : '-' }}</td>
                </tr>
              </tbody>
            </table>
          </div>

          <Pagination
            v-if="historyTotal > 0"
            :total="historyTotal"
            :page="historyPage"
            :page-size="historyPageSize"
            @update:page="reloadHistory"
            @update:page-size="(s) => { historyPageSize = s; reloadHistory(1) }"
          />
        </div>
      </div>

      <!-- Detail & Review Modal -->
      <BaseDialog
        :show="Boolean(selectedDetail)"
        :title="t('giftWallet.campaignRisk.detailTitle')"
        width="wide"
        @close="selectedDetail = null"
      >
        <div v-if="selectedDetail" class="space-y-5 text-xs">
          <div class="grid gap-3 rounded-xl bg-gray-50 p-4 sm:grid-cols-3 dark:bg-dark-900">
            <div><span class="text-gray-400">User:</span> #{{ selectedDetail.activation.user_id }} {{ selectedDetail.activation.user_email }}</div>
            <div><span class="text-gray-400">Status:</span> {{ formatStatus(selectedDetail.activation.status) }}</div>
            <div><span class="text-gray-400">Rule:</span> {{ selectedDetail.activation.rule_version }} / {{ selectedDetail.activation.risk_level }}</div>
            <div><span class="text-gray-400">QQ:</span> {{ selectedDetail.activation.qq_openid_masked || '-' }}</div>
            <div><span class="text-gray-400">Group:</span> {{ selectedDetail.activation.group_openid || '-' }}</div>
            <div><span class="text-gray-400">Signals:</span> {{ selectedDetail.activation.risk_signals.join(', ') || '-' }}</div>
            <div>
              <span class="text-gray-400">Base:</span>
              ${{ Number(selectedDetail.activation.base_reward_usd ?? 0).toFixed(2) }}
              ({{ formatRewardStatus(selectedDetail.activation.base_reward_status || 'none') }})
            </div>
            <div class="sm:col-span-2">
              <span class="text-gray-400">Invite:</span>
              +${{ Number(selectedDetail.activation.invitee_reward_usd ?? 0).toFixed(2) }} /
              +${{ Number(selectedDetail.activation.inviter_reward_usd ?? 0).toFixed(2) }}
              ({{ formatRewardStatus(selectedDetail.activation.invite_reward_status || 'none') }})
            </div>
          </div>

          <!-- Facts -->
          <div>
            <h4 class="mb-1.5 font-semibold text-gray-900 dark:text-white">{{ t('giftWallet.campaignRisk.factsTitle') }}</h4>
            <pre class="max-h-40 overflow-auto rounded-lg bg-gray-900 p-3 font-mono text-[11px] text-gray-100">{{ JSON.stringify(selectedDetail.activation.risk_facts, null, 2) }}</pre>
          </div>

          <!-- Appeal section if present -->
          <div v-if="selectedDetail.activation.appeal_status !== 'none'" class="rounded-xl border border-amber-200 bg-amber-50/50 p-3 dark:border-amber-800/60 dark:bg-amber-950/20">
            <div class="font-semibold">{{ formatAppealStatus(selectedDetail.activation.appeal_status) }}</div>
            <p class="mt-1 text-gray-700 dark:text-gray-300">{{ selectedDetail.activation.appeal_reason }}</p>
          </div>

          <!-- Timeline -->
          <div>
            <h4 class="mb-1.5 font-semibold text-gray-900 dark:text-white">{{ t('giftWallet.campaignRisk.timelineTitle') }}</h4>
            <div class="max-h-44 space-y-1.5 overflow-y-auto rounded-lg border border-gray-200 p-3 dark:border-dark-700">
              <div v-for="ev in selectedDetail.events" :key="ev.id" class="flex items-start justify-between gap-3 border-b border-gray-100 pb-1 last:border-b-0 dark:border-dark-700">
                <div>
                  <span class="font-mono font-semibold text-gray-900 dark:text-white">{{ ev.event_type }}</span>
                  <span class="ml-1.5 text-gray-400">({{ ev.actor_type }})</span>
                </div>
                <span class="text-gray-400 whitespace-nowrap">{{ formatTime(ev.created_at) }}</span>
              </div>
            </div>
          </div>

          <!-- Decision actions -->
          <div class="space-y-3 border-t border-gray-200 pt-4 dark:border-dark-700">
            <label class="block font-medium text-gray-700 dark:text-gray-300">
              {{ t('giftWallet.campaignRisk.decisionNote') }}
            </label>
            <input v-model.trim="decisionNote" type="text" class="input w-full text-sm" />
            <div class="flex flex-wrap gap-2">
              <button type="button" class="btn btn-primary btn-sm" :disabled="deciding || !decisionNote" @click="submitDecision('approve')">
                {{ t('giftWallet.campaignRisk.approve') }}
              </button>
              <button type="button" class="btn btn-secondary btn-sm" :disabled="deciding || !decisionNote" @click="submitDecision('require_captcha')">
                {{ t('giftWallet.campaignRisk.requireCaptcha') }}
              </button>
              <button type="button" class="btn btn-secondary btn-sm text-red-600 dark:text-red-400" :disabled="deciding || !decisionNote" @click="submitDecision('reject')">
                {{ t('giftWallet.campaignRisk.reject') }}
              </button>
              <template v-if="selectedDetail.activation.invite_reward_status === 'reserved'">
                <button type="button" class="btn btn-primary btn-sm" :disabled="deciding || !decisionNote" @click="submitInviteDecision(true)">
                  {{ t('giftWallet.campaignRisk.approveInviteOnly') }}
                </button>
                <button type="button" class="btn btn-secondary btn-sm text-amber-700 dark:text-amber-300" :disabled="deciding || !decisionNote" @click="submitInviteDecision(false)">
                  {{ t('giftWallet.campaignRisk.rejectInviteKeepBase') }}
                </button>
              </template>
              <template v-if="selectedDetail.activation.appeal_status === 'pending'">
                <button type="button" class="btn btn-primary btn-sm ml-auto" :disabled="deciding || !decisionNote" @click="submitAppealResolution('approve')">
                  {{ t('giftWallet.campaignRisk.resolveAppealApprove') }}
                </button>
                <button type="button" class="btn btn-secondary btn-sm text-red-600 dark:text-red-400" :disabled="deciding || !decisionNote" @click="submitAppealResolution('reject')">
                  {{ t('giftWallet.campaignRisk.resolveAppealReject') }}
                </button>
              </template>
            </div>
          </div>
        </div>
      </BaseDialog>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import type {
  CampaignActivationConfig,
  GiftActivationDetail,
  QQBindingHistoryEntry
} from '@/api/admin/giftWallet'
import type { GiftNewcomerActivation } from '@/api/giftWallet'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'
import AppLayout from '@/components/layout/AppLayout.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import Pagination from '@/components/common/Pagination.vue'

type TabKey = 'config' | 'queue' | 'history'

const { t } = useI18n()
const appStore = useAppStore()

const activeTab = ref<TabKey>('config')
const tabs = computed<{ key: TabKey; label: string }[]>(() => [
  { key: 'config', label: t('giftWallet.campaignRisk.tabConfig') },
  { key: 'queue', label: t('giftWallet.campaignRisk.tabQueue') },
  { key: 'history', label: t('giftWallet.campaignRisk.tabHistory') }
])

// Config
const configLoading = ref(false)
const savingConfig = ref(false)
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

function addWhitelistGroup() {
  configForm.whitelisted_groups.push({
    group_openid: '',
    group_number: '',
    name: '',
    join_url: '',
    active: true
  })
}

async function loadConfig() {
  configLoading.value = true
  try {
    const cfg = await adminAPI.giftWallet.getActivationConfig()
    Object.assign(configForm, {
      ...cfg,
      whitelisted_groups: (cfg.whitelisted_groups ?? []).map((g) => ({ ...g }))
    })
    campaignStartLocal.value = toDateTimeLocal(cfg.campaign_start_at)
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    configLoading.value = false
  }
}

async function saveConfig() {
  savingConfig.value = true
  try {
    const payload: CampaignActivationConfig = {
      ...configForm,
      campaign_start_at: campaignStartLocal.value ? new Date(campaignStartLocal.value).toISOString() : null,
      whitelisted_groups: configForm.whitelisted_groups.filter((g) => g.group_openid.trim() !== '')
    }
    const saved = await adminAPI.giftWallet.updateActivationConfig(payload)
    Object.assign(configForm, {
      ...saved,
      whitelisted_groups: (saved.whitelisted_groups ?? []).map((g) => ({ ...g }))
    })
    campaignStartLocal.value = toDateTimeLocal(saved.campaign_start_at)
    appStore.showSuccess(t('giftWallet.campaignRisk.saveSuccess'))
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    savingConfig.value = false
  }
}

// Review queue
const activations = ref<GiftNewcomerActivation[]>([])
const queueTotal = ref(0)
const queuePage = ref(1)
const queuePageSize = ref(20)
const queueLoading = ref(false)
const sweeping = ref(false)
const queueFilter = reactive({
  user_id: '',
  status: '',
  appeal_status: '',
  signal: '',
  overdue_only: false
})

async function reloadQueue(page = queuePage.value) {
  queuePage.value = page
  queueLoading.value = true
  try {
    const res = await adminAPI.giftWallet.listActivations({
      page: queuePage.value,
      page_size: queuePageSize.value,
      user_id: queueFilter.user_id ? Number(queueFilter.user_id) : undefined,
      status: queueFilter.status || undefined,
      appeal_status: queueFilter.appeal_status || undefined,
      signal: queueFilter.signal || undefined,
      overdue_only: queueFilter.overdue_only || undefined
    })
    activations.value = res.items ?? []
    queueTotal.value = res.total ?? 0
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    queueLoading.value = false
  }
}

function resetQueueFilter() {
  queueFilter.user_id = ''
  queueFilter.status = ''
  queueFilter.appeal_status = ''
  queueFilter.signal = ''
  queueFilter.overdue_only = false
  void reloadQueue(1)
}

async function runExpireSweep() {
  sweeping.value = true
  try {
    const res = await adminAPI.giftWallet.expireTimedOutActivations()
    appStore.showSuccess(t('giftWallet.campaignRisk.expireSweepDone', { count: res.expired_count }))
    await reloadQueue(1)
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    sweeping.value = false
  }
}

// Detail modal
const selectedDetail = ref<GiftActivationDetail | null>(null)
const decisionNote = ref('')
const deciding = ref(false)

async function openDetail(id: number) {
  decisionNote.value = ''
  try {
    selectedDetail.value = await adminAPI.giftWallet.getActivationDetail(id)
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  }
}

async function submitDecision(decision: 'approve' | 'reject' | 'require_captcha') {
  if (!selectedDetail.value || !decisionNote.value) return
  deciding.value = true
  try {
    await adminAPI.giftWallet.decideActivation(selectedDetail.value.activation.id, decision, decisionNote.value)
    appStore.showSuccess(t('giftWallet.campaignRisk.decisionSuccess'))
    selectedDetail.value = await adminAPI.giftWallet.getActivationDetail(selectedDetail.value.activation.id)
    decisionNote.value = ''
    await reloadQueue(queuePage.value)
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    deciding.value = false
  }
}

async function submitAppealResolution(decision: 'approve' | 'reject') {
  if (!selectedDetail.value || !decisionNote.value) return
  deciding.value = true
  try {
    await adminAPI.giftWallet.resolveActivationAppeal(selectedDetail.value.activation.id, decision, decisionNote.value)
    appStore.showSuccess(t('giftWallet.campaignRisk.appealResolveSuccess'))
    selectedDetail.value = await adminAPI.giftWallet.getActivationDetail(selectedDetail.value.activation.id)
    decisionNote.value = ''
    await reloadQueue(queuePage.value)
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    deciding.value = false
  }
}

async function submitInviteDecision(approve: boolean) {
  if (!selectedDetail.value || !decisionNote.value) return
  deciding.value = true
  try {
    await adminAPI.giftWallet.decideInviteReward(selectedDetail.value.activation.id, approve, decisionNote.value)
    appStore.showSuccess(t('giftWallet.campaignRisk.inviteDecisionSuccess'))
    selectedDetail.value = await adminAPI.giftWallet.getActivationDetail(selectedDetail.value.activation.id)
    decisionNote.value = ''
    await reloadQueue(queuePage.value)
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    deciding.value = false
  }
}

function formatRewardStatus(s: string): string {
  return ['none', 'reserved', 'granted', 'rejected', 'expired', 'skipped'].includes(s)
    ? t(`giftWallet.rewardStatus.${s}`)
    : s
}

// QQ Binding History
const historyItems = ref<QQBindingHistoryEntry[]>([])
const historyTotal = ref(0)
const historyPage = ref(1)
const historyPageSize = ref(20)
const historyLoading = ref(false)
const historyFilter = reactive({ user_id: '', qq_openid: '' })

async function reloadHistory(page = historyPage.value) {
  historyPage.value = page
  historyLoading.value = true
  try {
    const res = await adminAPI.giftWallet.listQQBindingHistory({
      page: historyPage.value,
      page_size: historyPageSize.value,
      user_id: historyFilter.user_id ? Number(historyFilter.user_id) : undefined,
      qq_openid: historyFilter.qq_openid || undefined
    })
    historyItems.value = res.items ?? []
    historyTotal.value = res.total ?? 0
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    historyLoading.value = false
  }
}

function resetHistoryFilter() {
  historyFilter.user_id = ''
  historyFilter.qq_openid = ''
  void reloadHistory(1)
}

function switchTab(tab: TabKey) {
  activeTab.value = tab
  if (tab === 'queue' && !activations.value.length) void reloadQueue(1)
  if (tab === 'history' && !historyItems.value.length) void reloadHistory(1)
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

function statusClass(s: string): string {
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
  void loadConfig()
})
</script>
