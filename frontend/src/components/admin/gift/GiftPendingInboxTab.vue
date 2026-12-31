<template>
  <div class="space-y-4">
    <!-- Sub-switch: Activation Reviews | Consumption Abuse Alerts -->
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div class="inline-flex rounded-lg bg-gray-100 p-1 dark:bg-dark-800">
        <button
          type="button"
          class="rounded-md px-3 py-1.5 text-xs font-medium transition-colors"
          :class="subTab === 'queue' ? 'bg-white text-gray-900 shadow-sm dark:bg-dark-700 dark:text-white' : 'text-gray-600 hover:text-gray-900 dark:text-gray-400 dark:hover:text-white'"
          @click="switchSubTab('queue')"
        >
          {{ t('giftWallet.campaignRisk.tabQueue') }}
          <span
            v-if="pendingReviewCount > 0"
            class="ml-1.5 inline-flex items-center rounded-full bg-amber-100 px-1.5 py-0.5 text-[10px] font-semibold text-amber-800 dark:bg-amber-900/50 dark:text-amber-200"
          >
            {{ pendingReviewCount }}
          </span>
        </button>
        <button
          type="button"
          class="rounded-md px-3 py-1.5 text-xs font-medium transition-colors"
          :class="subTab === 'abuse' ? 'bg-white text-gray-900 shadow-sm dark:bg-dark-700 dark:text-white' : 'text-gray-600 hover:text-gray-900 dark:text-gray-400 dark:hover:text-white'"
          @click="switchSubTab('abuse')"
        >
          {{ t('giftWallet.campaigns.tabAbuse') }}
          <span
            v-if="abuseAlerts.length > 0"
            class="ml-1.5 inline-flex items-center rounded-full bg-red-100 px-1.5 py-0.5 text-[10px] font-semibold text-red-700 dark:bg-red-900/50 dark:text-red-200"
          >
            {{ abuseAlerts.length }}
          </span>
        </button>
      </div>
    </div>

    <!-- Sub-tab 1: Activation & Review Queue -->
    <div v-if="subTab === 'queue'" class="card p-5 space-y-4">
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
          <option value="pending_review">{{ t('giftWallet.activation.status.pending_review') }}</option>
          <option value="pending_activation">{{ t('giftWallet.activation.status.pending_activation') }}</option>
          <option value="pending_captcha">{{ t('giftWallet.activation.status.pending_captcha') }}</option>
          <option value="approved">{{ t('giftWallet.activation.status.approved') }}</option>
          <option value="rejected">{{ t('giftWallet.activation.status.rejected') }}</option>
          <option value="expired">{{ t('giftWallet.activation.status.expired') }}</option>
        </select>
        <select v-model="queueFilter.appeal_status" class="input w-36 text-sm">
          <option value="">{{ t('common.all') }} (Appeal)</option>
          <option value="pending">{{ t('giftWallet.activation.appealStatus.pending') }}</option>
          <option value="approved">{{ t('giftWallet.activation.appealStatus.approved') }}</option>
          <option value="rejected">{{ t('giftWallet.activation.appealStatus.rejected') }}</option>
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
        @update:page-size="(size) => { queuePageSize = size; reloadQueue(1) }"
      />
    </div>

    <!-- Sub-tab 2: Consumption-Side Abuse Alerts -->
    <div v-else class="space-y-4">
      <div class="rounded-xl border border-amber-200 bg-amber-50/70 px-4 py-3 text-xs text-amber-900 dark:border-amber-800/60 dark:bg-amber-950/30 dark:text-amber-200">
        {{ t('giftWallet.campaigns.abuse.hint') }}
      </div>
      <div class="card p-5 space-y-4">
        <div class="flex flex-wrap items-end gap-3">
          <div>
            <label class="mb-1 block text-xs text-gray-500">{{ t('giftWallet.campaigns.abuse.lookbackHours') }}</label>
            <select v-model.number="abuseLookbackHours" class="input w-32 text-sm">
              <option :value="6">6h</option>
              <option :value="24">24h</option>
              <option :value="72">72h</option>
              <option :value="168">7d (168h)</option>
            </select>
          </div>
          <div>
            <label class="mb-1 block text-xs text-gray-500">{{ t('giftWallet.campaigns.abuse.minUsers') }}</label>
            <input v-model.number="abuseMinUsers" type="number" min="2" class="input w-28 text-sm" />
          </div>
          <button type="button" class="btn btn-primary btn-sm" :disabled="abuseLoading" @click="loadAbuseAlerts">
            {{ t('common.refresh') }}
          </button>
        </div>

        <div class="overflow-x-auto">
          <table class="min-w-full text-sm">
            <thead>
              <tr class="border-b border-gray-200 text-left text-xs text-gray-500 dark:border-dark-700 dark:text-dark-400">
                <th class="px-3 py-2">{{ t('giftWallet.campaigns.abuse.cluster') }}</th>
                <th class="px-3 py-2">{{ t('giftWallet.campaigns.abuse.users') }}</th>
                <th class="px-3 py-2 text-right">{{ t('giftWallet.campaigns.abuse.consumed') }}</th>
                <th class="px-3 py-2 text-right">{{ t('giftWallet.campaigns.abuse.unused') }}</th>
                <th class="px-3 py-2">Users / Sample UA</th>
                <th class="px-3 py-2 text-right">{{ t('giftWallet.admin.columns.actions') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-if="abuseLoading">
                <td colspan="6" class="py-8 text-center"><LoadingSpinner /></td>
              </tr>
              <tr v-else-if="!abuseAlerts.length">
                <td colspan="6" class="py-8 text-center text-gray-500">{{ t('giftWallet.campaigns.abuse.noAlerts') }}</td>
              </tr>
              <tr
                v-for="a in abuseAlerts"
                :key="a.alert_type + ':' + a.cluster_key"
                class="border-b border-gray-100 dark:border-dark-700"
              >
                <td class="px-3 py-2">
                  <span
                    class="rounded-full px-2 py-0.5 text-[11px] font-medium"
                    :class="
                      a.alert_type === 'shared_ip_cluster'
                        ? 'bg-red-100 text-red-700 dark:bg-red-900/40 dark:text-red-300'
                        : 'bg-amber-100 text-amber-800 dark:bg-amber-900/40 dark:text-amber-200'
                    "
                  >
                    {{
                      a.alert_type === 'shared_ip_cluster'
                        ? t('giftWallet.campaigns.abuse.sharedIP')
                        : t('giftWallet.campaigns.abuse.inviterTree')
                    }}
                  </span>
                  <div class="mt-1 font-mono text-xs font-semibold text-gray-900 dark:text-white">{{ a.cluster_key }}</div>
                  <div v-if="a.inviter_email" class="text-[11px] text-gray-400">{{ a.inviter_email }}</div>
                </td>
                <td class="px-3 py-2 font-mono text-xs">
                  <div>{{ a.user_count }} users</div>
                  <div class="text-gray-400">{{ a.distinct_ip_count }} IP(s) · {{ a.request_count }} reqs</div>
                </td>
                <td class="px-3 py-2 text-right font-mono text-xs">
                  <div>${{ fmt(a.total_gift_consumed_usd) }}</div>
                  <div class="text-gray-400">offset ${{ fmt(a.total_gift_offset_usd) }}</div>
                </td>
                <td class="px-3 py-2 text-right font-mono text-xs font-semibold text-amber-700 dark:text-amber-300">
                  ${{ fmt(a.total_unused_gift_usd) }}
                </td>
                <td class="px-3 py-2 text-xs text-gray-500 max-w-xs">
                  <div class="truncate font-mono">{{ a.user_ids.map((id) => `#${id}`).join(', ') }}</div>
                  <div v-if="a.sample_user_agents?.length" class="truncate text-[11px] text-gray-400">
                    {{ a.sample_user_agents[0] }}
                  </div>
                </td>
                <td class="px-3 py-2 text-right">
                  <button
                    type="button"
                    class="btn btn-secondary btn-sm text-xs text-red-600 dark:text-red-400"
                    :disabled="a.total_unused_gift_usd <= 0"
                    @click="openReverseModal(a)"
                  >
                    {{ t('giftWallet.campaigns.abuse.reverseBtn') }}
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>

    <!-- Activation Detail & Decision Modal -->
    <BaseDialog
      :show="Boolean(selectedDetail)"
      :title="t('giftWallet.campaignRisk.detailTitle')"
      width="wide"
      @close="selectedDetail = null"
    >
      <div v-if="selectedDetail" class="space-y-4 text-sm">
        <div class="grid gap-3 rounded-xl bg-gray-50 p-4 text-xs sm:grid-cols-2 dark:bg-dark-900">
          <div><span class="text-gray-500">ID:</span> #{{ selectedDetail.activation.id }}</div>
          <div>
            <span class="text-gray-500">{{ t('giftWallet.admin.columns.user') }}:</span>
            #{{ selectedDetail.activation.user_id }} {{ selectedDetail.activation.user_email || '' }}
          </div>
          <div>
            <span class="text-gray-500">{{ t('giftWallet.admin.columns.status') }}:</span>
            {{ formatStatus(selectedDetail.activation.status) }}
          </div>
          <div>
            <span class="text-gray-500">Risk:</span>
            {{ selectedDetail.activation.risk_level }}
            <span v-if="selectedDetail.activation.risk_signals?.length" class="font-mono">
              [{{ selectedDetail.activation.risk_signals.join(', ') }}]
            </span>
          </div>
          <div>
            <span class="text-gray-500">QQ OpenID:</span>
            <span class="font-mono">{{ selectedDetail.activation.qq_openid || '-' }}</span>
          </div>
          <div>
            <span class="text-gray-500">Rule Version:</span>
            {{ selectedDetail.activation.rule_version }}
          </div>
          <div>
            <span class="text-gray-500">{{ t('giftWallet.sourceType.register') }}:</span>
            {{ formatRewardStatus(selectedDetail.activation.base_reward_status) }}
          </div>
          <div>
            <span class="text-gray-500">{{ t('giftWallet.sourceType.invite') }}:</span>
            {{ formatRewardStatus(selectedDetail.activation.invite_reward_status) }}
          </div>
        </div>

        <div v-if="selectedDetail.activation.appeal_reason" class="rounded-xl border border-amber-200 bg-amber-50/70 p-3 text-xs dark:border-amber-800/60 dark:bg-amber-950/30">
          <div class="font-semibold">{{ t('giftWallet.activation.appealTitle') }}</div>
          <p class="mt-1">{{ selectedDetail.activation.appeal_reason }}</p>
        </div>

        <div class="space-y-2 border-t border-gray-100 pt-3 dark:border-dark-700">
          <label class="block text-xs font-medium text-gray-700 dark:text-gray-300">
            {{ t('giftWallet.campaignRisk.decisionNote') }}
          </label>
          <input v-model.trim="decisionNote" type="text" class="input w-full text-sm" />
          <div class="flex flex-wrap gap-2 pt-1">
            <button
              v-if="selectedDetail.activation.status === 'pending_review'"
              type="button"
              class="btn btn-primary btn-sm"
              :disabled="deciding || !decisionNote"
              @click="submitDecision('approve')"
            >
              {{ t('giftWallet.campaignRisk.approve') }}
            </button>
            <button
              v-if="selectedDetail.activation.status === 'pending_review'"
              type="button"
              class="btn btn-secondary btn-sm"
              :disabled="deciding || !decisionNote"
              @click="submitDecision('require_captcha')"
            >
              {{ t('giftWallet.campaignRisk.requireCaptcha') }}
            </button>
            <button
              v-if="selectedDetail.activation.status === 'pending_review'"
              type="button"
              class="btn btn-secondary btn-sm text-red-600 dark:text-red-400"
              :disabled="deciding || !decisionNote"
              @click="submitDecision('reject')"
            >
              {{ t('giftWallet.campaignRisk.reject') }}
            </button>
            <button
              v-if="selectedDetail.activation.appeal_status === 'pending'"
              type="button"
              class="btn btn-primary btn-sm"
              :disabled="deciding || !decisionNote"
              @click="submitAppealResolution('approve')"
            >
              {{ t('giftWallet.campaignRisk.resolveAppealApprove') }}
            </button>
            <button
              v-if="selectedDetail.activation.appeal_status === 'pending'"
              type="button"
              class="btn btn-secondary btn-sm text-red-600 dark:text-red-400"
              :disabled="deciding || !decisionNote"
              @click="submitAppealResolution('reject')"
            >
              {{ t('giftWallet.campaignRisk.resolveAppealReject') }}
            </button>
            <button
              v-if="selectedDetail.activation.invite_reward_status === 'reserved'"
              type="button"
              class="btn btn-primary btn-sm"
              :disabled="deciding || !decisionNote"
              @click="submitInviteDecision(true)"
            >
              {{ t('giftWallet.campaignRisk.approveInviteOnly') }}
            </button>
            <button
              v-if="selectedDetail.activation.invite_reward_status === 'reserved'"
              type="button"
              class="btn btn-secondary btn-sm text-red-600 dark:text-red-400"
              :disabled="deciding || !decisionNote"
              @click="submitInviteDecision(false)"
            >
              {{ t('giftWallet.campaignRisk.rejectInviteKeepBase') }}
            </button>
          </div>
        </div>

        <div class="space-y-2 border-t border-gray-100 pt-3 dark:border-dark-700">
          <h4 class="text-xs font-semibold text-gray-700 dark:text-gray-300">
            {{ t('giftWallet.campaignRisk.timelineTitle') }}
          </h4>
          <div class="max-h-52 space-y-1.5 overflow-y-auto text-xs">
            <div
              v-for="ev in selectedDetail.events"
              :key="ev.id"
              class="flex items-start justify-between gap-2 rounded-lg bg-gray-50 px-3 py-2 dark:bg-dark-900"
            >
              <div>
                <span class="font-mono font-medium">{{ ev.event_type }}</span>
                <span class="ml-2 text-gray-400">({{ ev.actor_type }})</span>
              </div>
              <span class="text-gray-400 whitespace-nowrap">{{ formatTime(ev.created_at) }}</span>
            </div>
          </div>
        </div>
      </div>
    </BaseDialog>

    <!-- Reverse Unused Gift Abuse Dialog -->
    <BaseDialog
      :show="Boolean(reverseTarget)"
      :title="t('giftWallet.campaigns.abuse.reverseModalTitle')"
      @close="reverseTarget = null"
    >
      <div v-if="reverseTarget" class="space-y-4">
        <div class="rounded-xl border border-red-200 bg-red-50/70 p-3 text-xs text-red-900 dark:border-red-800/60 dark:bg-red-950/30 dark:text-red-200">
          {{
            t('giftWallet.campaigns.abuse.reverseWarning', {
              count: reverseTarget.user_ids.length,
              unused: fmt(reverseTarget.total_unused_gift_usd)
            })
          }}
        </div>
        <div>
          <label class="mb-1 block text-xs font-medium text-gray-700 dark:text-gray-300">
            {{ t('giftWallet.campaigns.abuse.reverseReason') }}
          </label>
          <input v-model.trim="reverseReason" type="text" class="input w-full text-sm" />
        </div>
        <div class="flex justify-end gap-2">
          <button type="button" class="btn btn-secondary btn-sm" @click="reverseTarget = null">{{ t('common.cancel') }}</button>
          <button
            type="button"
            class="btn btn-primary btn-sm bg-red-600 hover:bg-red-700"
            :disabled="reversing || !reverseReason"
            @click="confirmReverseUnused"
          >
            {{ t('giftWallet.campaigns.abuse.reverseBtn') }}
          </button>
        </div>
      </div>
    </BaseDialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import type {
  ConsumptionAbuseAlert,
  GiftActivationDetail
} from '@/api/admin/giftWallet'
import type { GiftNewcomerActivation } from '@/api/giftWallet'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'
import BaseDialog from '@/components/common/BaseDialog.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import Pagination from '@/components/common/Pagination.vue'

const emit = defineEmits<{ 'update:pendingCount': [count: number] }>()

const { t } = useI18n()
const appStore = useAppStore()

const subTab = ref<'queue' | 'abuse'>('queue')

// Queue state
const activations = ref<GiftNewcomerActivation[]>([])
const queueTotal = ref(0)
const pendingReviewCount = ref(0)
const queuePage = ref(1)
const queuePageSize = ref(20)
const queueLoading = ref(false)
const sweeping = ref(false)
const queueFilter = reactive({
  user_id: '',
  status: 'pending_review',
  appeal_status: '',
  overdue_only: false
})

// Detail modal
const selectedDetail = ref<GiftActivationDetail | null>(null)
const decisionNote = ref('')
const deciding = ref(false)

// Abuse alerts state
const abuseLookbackHours = ref(24)
const abuseMinUsers = ref(3)
const abuseLoading = ref(false)
const abuseAlerts = ref<ConsumptionAbuseAlert[]>([])
const reverseTarget = ref<ConsumptionAbuseAlert | null>(null)
const reverseReason = ref('')
const reversing = ref(false)

function emitCombinedBadge() {
  emit('update:pendingCount', pendingReviewCount.value + abuseAlerts.value.length)
}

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
      overdue_only: queueFilter.overdue_only || undefined
    })
    activations.value = res.items ?? []
    queueTotal.value = res.total ?? 0
    if (queueFilter.status === 'pending_review' && !queueFilter.user_id && !queueFilter.appeal_status && !queueFilter.overdue_only) {
      pendingReviewCount.value = queueTotal.value
      emitCombinedBadge()
    }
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

async function loadAbuseAlerts() {
  abuseLoading.value = true
  try {
    abuseAlerts.value = await adminAPI.giftWallet.listConsumptionAbuseAlerts({
      lookback_hours: abuseLookbackHours.value,
      min_users: abuseMinUsers.value
    })
    emitCombinedBadge()
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    abuseLoading.value = false
  }
}

function openReverseModal(alert: ConsumptionAbuseAlert) {
  reverseTarget.value = alert
  reverseReason.value = `${alert.alert_type}: ${alert.cluster_key}`
}

async function confirmReverseUnused() {
  if (!reverseTarget.value || !reverseReason.value) return
  reversing.value = true
  try {
    const res = await adminAPI.giftWallet.reverseAbuseUnusedGift(reverseTarget.value.user_ids, reverseReason.value)
    appStore.showSuccess(
      t('giftWallet.campaigns.abuse.reverseSuccess', {
        lots: res.reversed_lots,
        amount: fmt(res.reversed_amount_usd)
      })
    )
    reverseTarget.value = null
    await loadAbuseAlerts()
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    reversing.value = false
  }
}

function switchSubTab(tab: 'queue' | 'abuse') {
  subTab.value = tab
  if (tab === 'abuse' && !abuseAlerts.value.length) void loadAbuseAlerts()
}

function fmt(v: number): string {
  return Number.isFinite(v) ? v.toFixed(2) : '0.00'
}

function formatTime(iso: string): string {
  const d = new Date(iso)
  return Number.isNaN(d.getTime()) ? iso : d.toLocaleString()
}

function formatStatus(s: string): string {
  return ['pending_activation', 'pending_captcha', 'pending_review', 'approved', 'rejected', 'expired'].includes(s)
    ? t(`giftWallet.activation.status.${s}`)
    : s
}

function formatAppealStatus(s: string): string {
  return ['none', 'pending', 'approved', 'rejected'].includes(s)
    ? t(`giftWallet.activation.appealStatus.${s}`)
    : s
}

function formatRewardStatus(s?: string): string {
  if (!s) return '-'
  return ['none', 'reserved', 'granted', 'rejected', 'expired', 'skipped'].includes(s)
    ? t(`giftWallet.rewardStatus.${s}`)
    : s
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
  void Promise.all([reloadQueue(1), loadAbuseAlerts()])
})
</script>
