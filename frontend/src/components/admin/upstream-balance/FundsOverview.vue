<template>
  <div class="space-y-4 tabular-nums">
    <div class="card grid grid-cols-2 overflow-hidden lg:grid-cols-4">
      <button v-for="k in metrics" :key="k.key" class="metric group" @click="emit('browse', k.key)">
        <span class="flex items-center justify-between text-sm text-gray-500 dark:text-gray-400">
          {{ f(k.key) }} <span class="text-gray-400 group-hover:text-primary-500">↗</span>
        </span>
        <strong class="my-1 block text-2xl font-semibold tracking-tight" :class="k.color">{{
          k.value
        }}</strong>
        <span class="text-xs text-gray-500 dark:text-gray-400">{{ k.hint }}</span>
      </button>
    </div>

    <section class="card p-5">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <h3 class="font-semibold">
          {{ f('allocation') }}
          <span class="ml-2 text-sm font-normal text-gray-500"
            >{{ f('verified') }} · {{ money(data.verified) }}</span
          >
        </h3>
        <button v-if="data.due" class="text-sm text-orange-600" @click="emit('browse', 'due')">
          {{ f('due') }} · {{ data.due }} →
        </button>
        <button v-if="data.reused_cost" class="text-sm text-primary-600" @click="emit('browse', 'reused')">
          {{ f('reusedCost') }} · USD {{ data.reused_cost.toFixed(2) }} →
        </button>
      </div>
      <div class="mt-4 flex h-2.5 overflow-hidden rounded-full bg-gray-100 dark:bg-dark-700">
        <span
          v-for="part in allocation"
          :key="part.key"
          :class="part.color"
          :style="{ width: data.verified ? (100 * part.value) / data.verified + '%' : '0' }"
        />
      </div>
      <div class="mt-3 grid grid-cols-2 gap-3 md:grid-cols-4">
        <button
          v-for="part in allocation"
          :key="part.key"
          class="flex flex-wrap items-center gap-x-2 text-left text-sm hover:underline"
          @click="emit('browse', part.key)"
        >
          <span class="h-2 w-2 rounded-full" :class="part.color" />
          <span class="text-gray-500 dark:text-gray-400">{{ f(part.key) }}</span>
          <b class="font-medium">{{ money(part.value) }}</b>
        </button>
      </div>
    </section>

    <div class="grid gap-4 lg:grid-cols-2">
      <section
        v-for="panel in panels"
        :key="panel.key"
        class="card min-w-0 px-5 py-4"
        :class="panel.wide && 'lg:col-span-2'"
      >
        <header class="mb-2 flex items-center justify-between gap-3">
          <h3 class="flex items-center gap-2 font-semibold">
            <span class="h-4 w-1 rounded-full" :class="panel.accent" />
            {{ f(panel.key) }}
            <span v-if="panel.key === 'dormant'" class="text-xs font-normal text-gray-500">{{
              f('period', { days })
            }}</span>
          </h3>
          <button
            class="text-xs font-medium text-primary-600 dark:text-primary-400"
            @click="emit('browse', panel.key)"
          >
            {{ f('view') }} →
          </button>
        </header>
        <p v-if="!panel.items?.length" class="grid min-h-24 place-items-center text-sm text-gray-500">
          {{ f(panel.empty) }}
        </p>
        <div
          v-for="w in panel.items"
          :key="w.key"
          class="flex flex-wrap items-center gap-3 border-t border-gray-100 py-3 first-of-type:border-0 dark:border-dark-700"
        >
          <button class="min-w-0 flex-1 text-left" @click="emit('open', w)">
            <b class="block truncate text-sm font-semibold hover:text-primary-500">{{ name(w) }}</b>
            <span class="mt-0.5 block truncate text-xs text-gray-500 dark:text-gray-400"
              >{{ w.members[0].name }} · {{ groups(w) || w.site }}</span
            >
          </button>
          <div class="text-right">
            <div class="text-sm font-semibold">{{ w.balance != null ? money(w.balance) : '—' }}</div>
            <div v-if="panel.key === 'dormant'" class="text-xs text-gray-500">
              {{
                w.inactive
                  ? f('inactive')
                  : w.last_used
                    ? new Date(w.last_used).toLocaleDateString()
                    : f('period', { days })
              }}
            </div>
            <div v-else class="text-xs" :class="w.urgent ? 'text-red-500' : 'text-gray-500'">
              {{ runway(w) }}
            </div>
          </div>
          <div v-if="panel.key === 'tasks'" class="text-right">
            <a
              v-if="w.link"
              :href="w.link"
              rel="noopener noreferrer"
              target="_blank"
              class="text-xs text-primary-600"
              >{{ f('recharge') }} ↗</a
            >
            <div v-if="w.suggest_recharge" class="text-xs text-gray-500">
              + {{ money(w.suggest_recharge) }}
            </div>
          </div>
          <button v-if="panel.key === 'tasks'" class="btn btn-secondary btn-sm" @click="emit('compare', w)">
            {{ f('substitutes') }}
          </button>
          <button v-else class="btn btn-secondary btn-sm" @click="emit('manage', w)">
            {{ f(panel.wide ? 'edit' : 'reserveSet') }}
          </button>
        </div>
      </section>
    </div>
  </div>
</template>
<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { UpstreamBalanceOverview, UpstreamWallet } from '@/api/admin/upstreamBalance'

const props = defineProps<{
  data: UpstreamBalanceOverview
  days: number
  groupNames: Map<number, string>
  runway: (w: UpstreamWallet) => string
}>()
const emit = defineEmits<{
  browse: [string]
  open: [UpstreamWallet]
  compare: [UpstreamWallet]
  manage: [UpstreamWallet]
}>()
const { t } = useI18n()
const f = (key: string, params: Record<string, string | number> = {}) =>
  t('admin.upstreamBalanceOps.funds.' + key, params)
const money = (v: number) =>
  (props.data.currency === 'USD' ? '$' : props.data.currency + ' ') +
  v.toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 })
const name = (w: UpstreamWallet) => w.label || w.site || w.members[0].name
const groups = (w: UpstreamWallet) =>
  [...new Set(w.members.flatMap((m) => m.group_ids ?? []))]
    .map((id) => props.groupNames.get(id) || '#' + id)
    .join(' · ')
const metrics = computed(() => {
  const d = props.data
  return [
    {
      key: 'urgent',
      value: d.urgent,
      color: d.urgent ? 'text-red-500' : '',
      hint: f('count', { count: d.count })
    },
    {
      key: 'refill',
      value: money(d.refill_amount),
      color: '',
      hint: t('admin.upstreamBalanceOps.suggestHint', { days: d.thresholds.target_days })
    },
    {
      key: 'dormant',
      value: d.verified ? money(d.dormant) : '—',
      color: 'text-teal-600 dark:text-teal-400',
      hint: d.verified
        ? f('share', { value: ((100 * d.dormant) / d.verified).toFixed(1) + '%' })
        : f('noSample')
    },
    { key: 'verify', value: d.unverified, color: d.unverified ? 'text-amber-600' : '', hint: f('attention') }
  ]
})
const allocation = computed(() => [
  { key: 'active', value: props.data.active, color: 'bg-teal-500' },
  { key: 'reserve', value: props.data.reserve, color: 'bg-sky-500' },
  { key: 'dormant', value: props.data.dormant, color: 'bg-amber-400' },
  { key: 'observe', value: props.data.watching, color: 'bg-slate-400' }
])
const panels = computed(() => [
  { key: 'tasks', accent: 'bg-red-400', items: props.data.tasks, empty: 'noTasks', wide: false },
  { key: 'dormant', accent: 'bg-amber-400', items: props.data.idle_top, empty: 'noIdle', wide: false },
  {
    key: props.data.star_count ? 'star' : 'pinned',
    accent: 'bg-teal-500',
    items: props.data.pinned,
    empty: 'noStar',
    wide: true
  }
])
</script>
<style scoped>
.metric {
  @apply min-w-0 border-b border-r border-gray-100 p-4 text-left transition-colors hover:bg-gray-50 dark:border-dark-700 dark:hover:bg-dark-700;
  overflow-wrap: anywhere;
}
</style>
