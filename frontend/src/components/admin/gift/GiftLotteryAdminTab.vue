<template>
  <div class="space-y-6">
    <!-- Toolbar -->
    <div class="flex flex-wrap items-center justify-between gap-3">
      <select v-model="statusFilter" class="input w-40 text-sm" @change="loadLotteries(1)">
        <option value="">{{ t('common.all') }}</option>
        <option value="active">{{ t('giftWallet.campaigns.status.active') }}</option>
        <option value="paused">{{ t('giftWallet.campaigns.status.paused') }}</option>
        <option value="draft">{{ t('giftWallet.campaigns.status.draft') }}</option>
        <option value="ended">{{ t('giftWallet.campaigns.status.ended') }}</option>
      </select>
      <button type="button" class="btn btn-primary btn-sm" @click="openCreate">
        {{ t('giftWallet.lottery.adminCreateBtn') }}
      </button>
    </div>

    <!-- Lotteries Table -->
    <div class="card p-5">
      <div class="overflow-x-auto">
        <table class="min-w-full text-sm">
          <thead>
            <tr class="border-b border-gray-200 text-left text-xs text-gray-500 dark:border-dark-700 dark:text-dark-400">
              <th class="px-3 py-2">ID / Key</th>
              <th class="px-3 py-2">{{ t('giftWallet.campaigns.fields.name') }}</th>
              <th class="px-3 py-2">{{ t('giftWallet.lottery.fields.lotteryMode') }}</th>
              <th class="px-3 py-2">{{ t('giftWallet.admin.columns.status') }}</th>
              <th class="px-3 py-2">Pool Stock</th>
              <th class="px-3 py-2">Granted / Budget</th>
              <th class="px-3 py-2 text-right">{{ t('giftWallet.admin.columns.actions') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-if="loading">
              <td colspan="7" class="py-8 text-center"><LoadingSpinner /></td>
            </tr>
            <tr v-else-if="!items.length">
              <td colspan="7" class="py-8 text-center text-gray-500">{{ t('common.noData') }}</td>
            </tr>
            <tr v-for="l in items" v-else :key="l.id" class="border-b border-gray-100 dark:border-dark-700">
              <td class="px-3 py-2 font-mono text-xs">
                <div>#{{ l.id }}</div>
                <div class="text-gray-400">{{ l.campaign_key }}</div>
              </td>
              <td class="px-3 py-2">
                <div class="font-medium text-gray-900 dark:text-white">{{ l.name }}</div>
                <div class="text-xs text-gray-400">{{ formatTime(l.starts_at) }} ~ {{ formatTime(l.ends_at) }}</div>
              </td>
              <td class="px-3 py-2 text-xs">
                <div class="font-medium">{{ formatMode(l.lottery_mode) }}</div>
                <div class="text-gray-400">
                  {{ formatDrawLimit(l.draw_limit_mode, l.max_draws_per_period) }} · {{ formatPoolMode(l.pool_mode) }}
                </div>
                <div v-if="l.lottery_mode === 'task_threshold'" class="text-[11px] text-primary-600 dark:text-primary-400">
                  {{ formatTaskType(l.task_type) }} ≥ {{ l.task_threshold }}
                </div>
              </td>
              <td class="px-3 py-2">
                <span class="rounded-full px-2.5 py-0.5 text-xs font-medium" :class="statusClass(l.status)">
                  {{ formatStatus(l.status) }}
                </span>
              </td>
              <td class="px-3 py-2 font-mono text-xs">
                <div>{{ t('giftWallet.lottery.stockSummary', { rem: l.total_remaining_stock, init: l.total_initial_stock }) }}</div>
                <div v-if="l.reserved_chances > 0" class="text-amber-600 dark:text-amber-400">
                  {{ t('giftWallet.lottery.reservedChances', { count: l.reserved_chances }) }}
                </div>
              </td>
              <td class="px-3 py-2 font-mono text-xs">
                <div class="text-emerald-600 dark:text-emerald-400">${{ fmt(l.granted_total_usd) }}</div>
                <div class="text-gray-400">
                  Cap: {{ l.total_budget_usd ? `$${fmt(l.total_budget_usd)}` : t('giftWallet.campaigns.unlimited') }}
                </div>
              </td>
              <td class="px-3 py-2 text-right">
                <div class="flex flex-wrap justify-end gap-1.5">
                  <button v-if="l.status === 'draft' || l.status === 'paused'" type="button" class="btn btn-primary btn-sm text-xs" @click="changeStatus(l.id, 'active')">
                    {{ t('giftWallet.campaigns.actions.activate') }}
                  </button>
                  <button v-if="l.status === 'active'" type="button" class="btn btn-secondary btn-sm text-xs" @click="changeStatus(l.id, 'paused')">
                    {{ t('giftWallet.campaigns.actions.pause') }}
                  </button>
                  <button v-if="l.status === 'active' || l.status === 'paused'" type="button" class="btn btn-secondary btn-sm text-xs text-red-600 dark:text-red-400" @click="changeStatus(l.id, 'ended')">
                    {{ t('giftWallet.campaigns.actions.end') }}
                  </button>
                  <button type="button" class="btn btn-secondary btn-sm text-xs" @click="openEdit(l)">
                    {{ t('common.edit') }}
                  </button>
                  <button type="button" class="btn btn-secondary btn-sm text-xs" @click="filterDrawsByLottery(l.id)">
                    {{ t('giftWallet.lottery.adminDrawsTitle') }}
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <Pagination
        v-if="total > 0"
        :total="total"
        :page="page"
        :page-size="pageSize"
        @update:page="loadLotteries"
        @update:page-size="(s) => { pageSize = s; loadLotteries(1) }"
      />
    </div>

    <!-- Recent Draws Table -->
    <div class="card p-5 space-y-4">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <h3 class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('giftWallet.lottery.adminDrawsTitle') }}</h3>
        <div class="flex flex-wrap items-center gap-2">
          <input v-model="drawsFilter.lottery_id" type="number" min="1" class="input w-28 text-xs" placeholder="Lottery ID" />
          <input v-model="drawsFilter.user_id" type="number" min="1" class="input w-28 text-xs" :placeholder="t('giftWallet.admin.userId')" />
          <button type="button" class="btn btn-primary btn-sm text-xs" @click="loadDraws(1)">{{ t('common.search') }}</button>
          <button type="button" class="btn btn-secondary btn-sm text-xs" @click="resetDrawsFilter">{{ t('common.reset') }}</button>
        </div>
      </div>

      <div class="overflow-x-auto">
        <table class="min-w-full text-sm">
          <thead>
            <tr class="border-b border-gray-200 text-left text-xs text-gray-500 dark:border-dark-700 dark:text-dark-400">
              <th class="px-3 py-2">ID</th>
              <th class="px-3 py-2">Lottery</th>
              <th class="px-3 py-2">{{ t('giftWallet.admin.columns.user') }}</th>
              <th class="px-3 py-2">{{ t('giftWallet.lottery.prizeName') }}</th>
              <th class="px-3 py-2 text-right">{{ t('giftWallet.lottery.prizeValue') }}</th>
              <th class="px-3 py-2">{{ t('giftWallet.admin.columns.createdAt') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-if="drawsLoading">
              <td colspan="6" class="py-6 text-center"><LoadingSpinner /></td>
            </tr>
            <tr v-else-if="!draws.length">
              <td colspan="6" class="py-6 text-center text-gray-500">{{ t('common.noData') }}</td>
            </tr>
            <tr v-for="d in draws" v-else :key="d.id" class="border-b border-gray-100 dark:border-dark-700">
              <td class="px-3 py-2 font-mono text-xs">#{{ d.id }}</td>
              <td class="px-3 py-2 text-xs">#{{ d.lottery_id }} {{ d.lottery_name }}</td>
              <td class="px-3 py-2 text-xs">#{{ d.user_id }} {{ d.user_email }}</td>
              <td class="px-3 py-2 text-xs font-medium">{{ d.prize_name }}</td>
              <td class="px-3 py-2 text-right font-mono text-xs" :class="d.won ? 'text-emerald-600 dark:text-emerald-400 font-semibold' : 'text-gray-400'">
                {{ d.won ? `$${fmt(d.amount_usd)}` : '-' }}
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

    <!-- Create / Edit Lottery Dialog -->
    <BaseDialog
      :show="modalOpen"
      :title="editingId ? t('giftWallet.lottery.adminEditTitle') : t('giftWallet.lottery.adminCreateTitle')"
      width="wide"
      @close="modalOpen = false"
    >
      <div class="space-y-4 text-sm">
        <div class="grid gap-3 sm:grid-cols-2">
          <div>
            <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">{{ t('giftWallet.campaigns.fields.campaignKey') }}</label>
            <input v-model.trim="form.campaign_key" :disabled="Boolean(editingId)" type="text" class="input w-full font-mono text-sm" />
          </div>
          <div>
            <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">{{ t('giftWallet.campaigns.fields.name') }}</label>
            <input v-model.trim="form.name" type="text" class="input w-full text-sm" />
          </div>
        </div>
        <div>
          <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">{{ t('giftWallet.lottery.fields.description') }}</label>
          <input v-model.trim="form.description" type="text" class="input w-full text-sm" />
        </div>
        <div class="grid gap-3 sm:grid-cols-2">
          <div>
            <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">{{ t('giftWallet.campaigns.fields.startsAt') }}</label>
            <input v-model="form.startsAtLocal" type="datetime-local" class="input w-full text-sm" />
          </div>
          <div>
            <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">{{ t('giftWallet.campaigns.fields.endsAt') }}</label>
            <input v-model="form.endsAtLocal" type="datetime-local" class="input w-full text-sm" />
          </div>
        </div>
        <div class="grid gap-3 sm:grid-cols-4">
          <div>
            <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">{{ t('giftWallet.lottery.fields.lotteryMode') }}</label>
            <select v-model="form.lottery_mode" class="input w-full text-sm">
              <option value="no_threshold">{{ t('giftWallet.lottery.mode.no_threshold') }}</option>
              <option value="task_threshold">{{ t('giftWallet.lottery.mode.task_threshold') }}</option>
            </select>
          </div>
          <div v-if="form.lottery_mode === 'no_threshold'">
            <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">{{ t('giftWallet.lottery.fields.drawLimitMode') }}</label>
            <select v-model="form.draw_limit_mode" class="input w-full text-sm">
              <option value="campaign_total">{{ t('giftWallet.lottery.poolMode.campaign_total') }}</option>
              <option value="daily">Daily</option>
            </select>
          </div>
          <div v-if="form.lottery_mode === 'no_threshold'">
            <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">{{ t('giftWallet.lottery.fields.poolMode') }}</label>
            <select v-model="form.pool_mode" class="input w-full text-sm">
              <option value="campaign_total">{{ t('giftWallet.lottery.poolMode.campaign_total') }}</option>
              <option value="daily_reset">{{ t('giftWallet.lottery.poolMode.daily_reset') }}</option>
            </select>
          </div>
          <div>
            <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">{{ t('giftWallet.lottery.fields.maxDraws') }}</label>
            <input v-model.number="form.max_draws_per_period" type="number" min="1" class="input w-full text-sm" />
          </div>
        </div>

        <div v-if="form.lottery_mode === 'task_threshold'" class="grid gap-3 rounded-xl bg-gray-50 p-3 sm:grid-cols-3 dark:bg-dark-900">
          <div>
            <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">{{ t('giftWallet.lottery.fields.taskType') }}</label>
            <select v-model="form.task_type" class="input w-full text-sm">
              <option value="invite_activated">{{ t('giftWallet.lottery.taskType.invite_activated') }}</option>
              <option value="first_api_call">{{ t('giftWallet.lottery.taskType.first_api_call') }}</option>
              <option value="active_days">{{ t('giftWallet.lottery.taskType.active_days') }}</option>
              <option value="recharge_spend">{{ t('giftWallet.lottery.taskType.recharge_spend') }}</option>
            </select>
          </div>
          <div>
            <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">{{ t('giftWallet.lottery.fields.taskThreshold') }}</label>
            <input v-model.number="form.task_threshold" type="number" step="0.01" min="0.01" class="input w-full text-sm" />
          </div>
          <div>
            <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">{{ t('giftWallet.lottery.fields.bufferHours') }}</label>
            <input v-model.number="form.chance_buffer_hours" type="number" min="0" class="input w-full text-sm" />
          </div>
        </div>

        <div class="grid gap-3 sm:grid-cols-2">
          <div>
            <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">{{ t('giftWallet.campaigns.fields.validityDays') }}</label>
            <input v-model.number="form.validity_days" type="number" min="0" class="input w-full text-sm" />
          </div>
          <div>
            <label class="mb-1 block text-xs font-medium text-gray-600 dark:text-gray-300">{{ t('giftWallet.campaigns.fields.totalBudget') }}</label>
            <input v-model="form.totalBudgetStr" type="number" step="0.01" min="0" class="input w-full text-sm" :placeholder="t('giftWallet.campaigns.unlimited')" />
          </div>
        </div>

        <!-- Finite Prize Pool Editor (editable on create or draft status) -->
        <div v-if="!editingId || editingStatus === 'draft'" class="space-y-2 border-t border-gray-100 pt-3 dark:border-dark-700">
          <div class="flex items-center justify-between">
            <span class="text-xs font-semibold text-gray-700 dark:text-gray-300">
              {{ t('giftWallet.lottery.adminPrizesTitle') }}
            </span>
            <button type="button" class="btn btn-secondary btn-sm text-xs" @click="form.prizes.push({ name: '', amount_usd: 0, initial_stock: 10 })">
              {{ t('giftWallet.lottery.addPrize') }}
            </button>
          </div>
          <div v-for="(p, idx) in form.prizes" :key="idx" class="grid grid-cols-12 items-center gap-2">
            <input v-model.trim="p.name" type="text" class="input col-span-4 text-xs" :placeholder="t('giftWallet.lottery.prizeName')" />
            <input v-model.number="p.amount_usd" type="number" step="0.01" min="0" class="input col-span-3 text-xs" :placeholder="t('giftWallet.lottery.prizeValue')" />
            <input v-model.number="p.initial_stock" type="number" min="1" class="input col-span-2 text-xs" :placeholder="t('giftWallet.lottery.fields.initialStock')" />
            <span class="col-span-2 text-right font-mono text-xs text-gray-500">{{ prizeProbPreview(p.initial_stock) }}</span>
            <button type="button" class="col-span-1 text-xs text-red-600 hover:underline dark:text-red-400" @click="form.prizes.splice(idx, 1)">×</button>
          </div>
        </div>

        <div class="flex justify-end gap-2 pt-2">
          <button type="button" class="btn btn-secondary btn-sm" @click="modalOpen = false">{{ t('common.cancel') }}</button>
          <button type="button" class="btn btn-primary btn-sm" :disabled="saving" @click="saveLottery">
            {{ saving ? t('common.saving') : t('common.save') }}
          </button>
        </div>
      </div>
    </BaseDialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import type { GiftLotteryCampaign, GiftLotteryPrizeInput, GiftLotteryUpsertInput } from '@/api/admin/giftWallet'
import type { GiftLotteryDrawRecord } from '@/api/giftWallet'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'
import BaseDialog from '@/components/common/BaseDialog.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import Pagination from '@/components/common/Pagination.vue'

const { t } = useI18n()
const appStore = useAppStore()

const items = ref<GiftLotteryCampaign[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const loading = ref(false)
const statusFilter = ref('')

async function loadLotteries(p = page.value) {
  page.value = p
  loading.value = true
  try {
    const res = await adminAPI.giftWallet.listLotteries({
      page: page.value,
      page_size: pageSize.value,
      status: statusFilter.value || undefined
    })
    items.value = res.items ?? []
    total.value = res.total ?? 0
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    loading.value = false
  }
}

// Draws list
const draws = ref<GiftLotteryDrawRecord[]>([])
const drawsTotal = ref(0)
const drawsPage = ref(1)
const drawsPageSize = ref(20)
const drawsLoading = ref(false)
const drawsFilter = reactive({ lottery_id: '', user_id: '' })

async function loadDraws(p = drawsPage.value) {
  drawsPage.value = p
  drawsLoading.value = true
  try {
    const res = await adminAPI.giftWallet.listLotteryDraws({
      page: drawsPage.value,
      page_size: drawsPageSize.value,
      lottery_id: drawsFilter.lottery_id ? Number(drawsFilter.lottery_id) : undefined,
      user_id: drawsFilter.user_id ? Number(drawsFilter.user_id) : undefined
    })
    draws.value = res.items ?? []
    drawsTotal.value = res.total ?? 0
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    drawsLoading.value = false
  }
}

function filterDrawsByLottery(id: number) {
  drawsFilter.lottery_id = String(id)
  void loadDraws(1)
}

function resetDrawsFilter() {
  drawsFilter.lottery_id = ''
  drawsFilter.user_id = ''
  void loadDraws(1)
}

// Modal
const modalOpen = ref(false)
const editingId = ref<number | null>(null)
const editingStatus = ref('draft')
const saving = ref(false)

const form = reactive({
  campaign_key: '',
  name: '',
  description: '',
  lottery_mode: 'no_threshold',
  startsAtLocal: '',
  endsAtLocal: '',
  draw_limit_mode: 'campaign_total',
  max_draws_per_period: 1,
  pool_mode: 'campaign_total',
  task_type: 'invite_activated',
  task_threshold: 1,
  chance_buffer_hours: 24,
  validity_days: 30,
  totalBudgetStr: '',
  prizes: [] as GiftLotteryPrizeInput[]
})

const totalPreviewStock = computed(() =>
  form.prizes.reduce((acc, p) => acc + (Number(p.initial_stock) > 0 ? Number(p.initial_stock) : 0), 0)
)

function prizeProbPreview(stock: number): string {
  if (!totalPreviewStock.value || !stock || stock <= 0) return '0%'
  return `${((stock / totalPreviewStock.value) * 100).toFixed(1)}%`
}

function toLocal(iso: string): string {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return ''
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`
}

function openCreate() {
  editingId.value = null
  editingStatus.value = 'draft'
  const now = new Date()
  const end = new Date(now.getTime() + 7 * 24 * 3600 * 1000)
  form.campaign_key = `lottery-${now.toISOString().slice(0, 10)}`
  form.name = ''
  form.description = ''
  form.lottery_mode = 'no_threshold'
  form.startsAtLocal = toLocal(now.toISOString())
  form.endsAtLocal = toLocal(end.toISOString())
  form.draw_limit_mode = 'campaign_total'
  form.max_draws_per_period = 1
  form.pool_mode = 'campaign_total'
  form.task_type = 'invite_activated'
  form.task_threshold = 1
  form.chance_buffer_hours = 24
  form.validity_days = 30
  form.totalBudgetStr = ''
  form.prizes = [
    { name: '$100 超级大奖', amount_usd: 100, initial_stock: 2 },
    { name: '$20 幸运赠金', amount_usd: 20, initial_stock: 18 },
    { name: '$5 体验赠金', amount_usd: 5, initial_stock: 50 },
    { name: '谢谢参与', amount_usd: 0, initial_stock: 30 }
  ]
  modalOpen.value = true
}

function openEdit(l: GiftLotteryCampaign) {
  editingId.value = l.id
  editingStatus.value = l.status
  form.campaign_key = l.campaign_key
  form.name = l.name
  form.description = l.description
  form.lottery_mode = l.lottery_mode
  form.startsAtLocal = toLocal(l.starts_at)
  form.endsAtLocal = toLocal(l.ends_at)
  form.draw_limit_mode = l.draw_limit_mode
  form.max_draws_per_period = l.max_draws_per_period
  form.pool_mode = l.pool_mode
  form.task_type = l.task_type || 'invite_activated'
  form.task_threshold = l.task_threshold || 1
  form.chance_buffer_hours = l.chance_buffer_hours
  form.validity_days = l.validity_days
  form.totalBudgetStr = l.total_budget_usd != null ? String(l.total_budget_usd) : ''
  form.prizes = (l.prizes ?? []).map((p) => ({
    name: p.name,
    amount_usd: p.amount_usd,
    initial_stock: p.initial_stock,
    sort_order: p.sort_order
  }))
  modalOpen.value = true
}

async function saveLottery() {
  saving.value = true
  try {
    const budgetNum = Number(form.totalBudgetStr)
    const payload: GiftLotteryUpsertInput = {
      campaign_key: form.campaign_key,
      name: form.name,
      description: form.description,
      lottery_mode: form.lottery_mode,
      starts_at: new Date(form.startsAtLocal).toISOString(),
      ends_at: new Date(form.endsAtLocal).toISOString(),
      draw_limit_mode: form.draw_limit_mode,
      max_draws_per_period: Number(form.max_draws_per_period) || 1,
      pool_mode: form.pool_mode,
      task_type: form.lottery_mode === 'task_threshold' ? form.task_type : '',
      task_threshold: form.lottery_mode === 'task_threshold' ? Number(form.task_threshold) || 1 : 0,
      chance_buffer_hours: Number(form.chance_buffer_hours) || 0,
      validity_days: Number(form.validity_days) || 0,
      total_budget_usd: form.totalBudgetStr.trim() !== '' && budgetNum > 0 ? budgetNum : null,
      prizes: form.prizes.map((p, idx) => ({
        name: p.name,
        amount_usd: Number(p.amount_usd) || 0,
        initial_stock: Number(p.initial_stock) || 0,
        sort_order: idx + 1
      }))
    }
    if (editingId.value) {
      await adminAPI.giftWallet.updateLottery(editingId.value, payload)
    } else {
      await adminAPI.giftWallet.createLottery(payload)
    }
    appStore.showSuccess(t('giftWallet.lottery.saved'))
    modalOpen.value = false
    await loadLotteries(page.value)
    void appStore.fetchPublicSettings(true)
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  } finally {
    saving.value = false
  }
}

async function changeStatus(id: number, status: string) {
  try {
    await adminAPI.giftWallet.setLotteryStatus(id, status)
    appStore.showSuccess(t('giftWallet.lottery.statusUpdated'))
    await loadLotteries(page.value)
    void appStore.fetchPublicSettings(true)
  } catch (err) {
    appStore.showError(extractApiErrorMessage(err, t('common.unknownError')))
  }
}

function fmt(v: number): string {
  return Number.isFinite(v) ? v.toFixed(2) : '0.00'
}
function formatTime(iso: string): string {
  const d = new Date(iso)
  return Number.isNaN(d.getTime()) ? iso : d.toLocaleString()
}
function formatMode(m: string): string {
  return ['no_threshold', 'task_threshold'].includes(m) ? t(`giftWallet.lottery.mode.${m}`) : m
}
function formatDrawLimit(m: string, c: number): string {
  return ['campaign_total', 'daily'].includes(m) ? t(`giftWallet.lottery.drawLimitMode.${m}`, { count: c }) : `${m} ${c}`
}
function formatPoolMode(m: string): string {
  return ['campaign_total', 'daily_reset'].includes(m) ? t(`giftWallet.lottery.poolMode.${m}`) : m
}
function formatTaskType(tt: string): string {
  return ['invite_activated', 'first_api_call', 'active_days', 'recharge_spend'].includes(tt)
    ? t(`giftWallet.lottery.taskType.${tt}`)
    : tt
}
function formatStatus(s: string): string {
  return ['draft', 'active', 'paused', 'ended'].includes(s) ? t(`giftWallet.campaigns.status.${s}`) : s
}
function statusClass(s: string): string {
  switch (s) {
    case 'active':
      return 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/40 dark:text-emerald-300'
    case 'paused':
      return 'bg-amber-100 text-amber-800 dark:bg-amber-900/40 dark:text-amber-200'
    case 'ended':
      return 'bg-gray-200 text-gray-600 dark:bg-dark-700 dark:text-gray-400'
    default:
      return 'bg-blue-100 text-blue-700 dark:bg-blue-900/40 dark:text-blue-300'
  }
}

onMounted(() => {
  void loadLotteries(1)
  void loadDraws(1)
})
</script>
