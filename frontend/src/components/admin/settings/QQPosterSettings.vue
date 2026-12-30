<template>
  <section class="border-t border-gray-100 pt-5 dark:border-dark-700">
    <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
      <div>
        <h3 class="text-base font-semibold">{{ label('title') }}</h3>
        <p class="mt-1 text-xs text-gray-500 dark:text-dark-300">{{ label('description') }}</p>
      </div>
      <button type="button" class="btn btn-secondary" :aria-expanded="open" @click="open = !open">
        {{ label(open ? 'collapse' : 'manage') }}
      </button>
    </div>
    <div v-if="open" class="poster-workspace">
      <div class="min-w-0">
        <div class="mb-4 flex gap-1 rounded-xl bg-gray-100 p-1 dark:bg-dark-900">
          <button v-for="tab in tabs" :key="tab" type="button"
            class="flex-1 rounded-lg px-2 py-2 text-sm font-medium"
            :class="kind === tab ? 'bg-white shadow-sm dark:bg-dark-700' : 'text-gray-500'"
            :aria-pressed="kind === tab" @click="kind = tab; editing = ''">
            {{ label(tab) }} · {{ model[tab].length }}
          </button>
        </div>
        <div class="flex items-center gap-3">
          <Toggle v-if="promos" v-model="model.promotions" :aria-label="label('promotions')" />
          <Toggle v-else v-model="model.decorations" :aria-label="label('decorations')" />
          <span class="text-sm font-medium">{{ label(promos ? 'promotions' : 'decorations') }}</span>
          <button type="button" class="btn btn-primary ml-auto shrink-0" :disabled="rows.length >= 50" @click="add()">
            + {{ label(promos ? 'newCampaign' : 'newHoliday') }}
          </button>
        </div>
        <p class="mb-4 mt-3 text-xs leading-5 text-gray-500 dark:text-dark-300">{{ label(promos ? 'campaignHelp' : 'holidayHelp') }}</p>
        <div v-if="!rows.length" class="rounded-xl border border-dashed border-gray-200 p-6 text-center text-sm text-gray-500 dark:border-dark-600">
          {{ label(promos ? 'emptyCampaign' : 'emptyHoliday') }}
        </div>
        <VueDraggable v-model="rows" handle=".poster-grip" :animation="150" class="space-y-3">
          <article v-for="(item, index) in rows" :key="item.id" class="rounded-xl border border-gray-200 p-3 dark:border-dark-600">
            <div class="flex items-center gap-3">
              <span class="poster-grip cursor-grab select-none text-lg text-gray-400" :title="label('drag')">⠿</span>
              <button type="button" :aria-expanded="editing === item.id" class="min-w-0 flex-1 text-left" @click="editing = editing === item.id ? '' : item.id">
                <span class="block truncate font-medium">{{ index + 1 }}. {{ itemName(item) }}</span>
                <span class="mt-1 block text-xs text-gray-500 dark:text-dark-300">{{ display(item.start) }} → {{ display(item.end) }}</span>
              </button>
              <span class="rounded-md bg-gray-100 px-2 py-1 text-xs dark:bg-dark-700"
                :class="{ 'text-emerald-700 dark:text-emerald-300': status(item) === 'active' }">{{ label(status(item)) }}</span>
              <button type="button" class="text-sm font-medium" @click="editing = editing === item.id ? '' : item.id">
                {{ label(editing === item.id ? 'done' : 'edit') }}
              </button>
            </div>
            <p v-if="overlap(item, index)" class="mt-2 text-xs text-amber-700 dark:text-amber-300">{{ label('overlap') }}</p>
            <div v-if="editing === item.id" class="poster-fields mt-4">
              <template v-if="'alias' in item">
                <label>{{ label('name') }}<input v-model.trim="item.name" class="input" maxlength="16" :placeholder="label('exampleName')" /></label>
                <label>{{ label('alias') }}<input v-model.trim="item.alias" class="input" maxlength="12" :disabled="locked.has(item.id)" :placeholder="label('exampleAlias')" /></label>
                <label>{{ label('line1') }}<input v-model.trim="item.title" class="input" maxlength="24" :placeholder="label('exampleTitle')" /></label>
                <label>{{ label('line2') }}<input v-model.trim="item.subtitle" class="input" maxlength="24" :placeholder="label('exampleSubtitle')" /></label>
                <label class="col-span-full">{{ label('details') }}<input v-model.trim="item.description" class="input" maxlength="100" /></label>
                <label>{{ label('scope') }}
                  <select v-model="item.scope" class="input">
                    <option v-for="value in scopes" :key="value" :value="value">{{ label(value) }}</option>
                  </select>
                </label>
                <label>{{ label('publication') }}
                  <select v-model="item.state" class="input">
                    <option v-for="value in states" :key="value" :value="value" :disabled="value === 'draft' && locked.has(item.id)">{{ label(value) }}</option>
                  </select>
                </label>
              </template>
              <template v-else>
                <label>{{ label('theme') }}
                  <select v-model="item.theme" class="input">
                    <option v-for="theme in holidayThemes" :key="theme" :value="theme">{{ label(theme) }}</option>
                  </select>
                </label>
                <label>{{ label('intensity') }}
                  <select v-model.number="item.intensity" class="input">
                    <option v-for="(name, i) in ['soft','normal','rich']" :key="name" :value="i + 1">{{ label(name) }}</option>
                  </select>
                </label>
                <div class="col-span-full flex items-center gap-2">
                  <Toggle v-model="item.enabled" :aria-label="label('enabled')" />{{ label('enabled') }}
                </div>
              </template>
              <label v-for="field in bounds" :key="field">
                {{ label(field) }}
                <input class="input" type="datetime-local" :value="dateInput(item[field])" @change="item[field] = timestamp($event)" />
              </label>
              <p v-if="item.end <= item.start || !item.start" class="col-span-full text-red-600">{{ label('invalidDates') }}</p>
              <div class="col-span-full flex flex-wrap items-center gap-x-4 gap-y-2 pt-1">
                <button type="button" class="font-semibold text-primary-600 dark:text-primary-300" @click="trial = item.id">{{ label('trial') }}</button>
                <button type="button" :disabled="!index" class="disabled:opacity-30" @click="move(index,-1)">↑ {{ label('up') }}</button>
                <button type="button" :disabled="index === rows.length-1" class="disabled:opacity-30" @click="move(index,1)">↓ {{ label('down') }}</button>
                <button type="button" :disabled="rows.length >= 50" @click="add(item)">{{ label('duplicate') }}</button>
                <button type="button" class="ml-auto text-red-600 dark:text-red-400" @click="remove(item)">{{ label('remove') }}</button>
              </div>
            </div>
          </article>
        </VueDraggable>
        <p class="mt-4 text-xs leading-5 text-gray-500 dark:text-dark-300">{{ label('timeHelp') }}</p>
      </div>

      <aside class="min-w-0 self-start rounded-2xl bg-gray-50 p-4 dark:bg-dark-900">
        <div class="mb-3 flex flex-wrap items-center justify-between gap-2">
          <h4 class="text-sm font-semibold">{{ label(trial ? 'singlePreview' : 'preview') }}</h4>
          <button v-if="trial" type="button" class="text-xs font-medium underline" @click="trial = ''">{{ label('reset') }}</button>
        </div>
        <div class="flex flex-wrap gap-2">
          <select v-model="site" class="input min-w-0 flex-1 text-xs" :aria-label="label('scope')">
            <option :value="false">{{ label('personal') }}</option>
            <option :value="true">{{ label('site') }}</option>
          </select>
          <select v-model.number="sample" class="input min-w-0 flex-1 text-xs" :aria-label="label('landscape')">
            <option v-for="(name,i) in ['ink', 'dawn','night']" :key="name" :value="samples[i]">{{ label(name) }}</option>
          </select>
        </div>
        <label class="mt-2 block text-xs">{{ label('at') }}
          <input type="datetime-local" class="input mt-1" :value="dateInput(at)" @change="setPreviewTime" />
        </label>
        <p v-if="previewError" role="alert" class="mt-3 break-words text-sm text-red-600 dark:text-red-400">{{ previewError }}</p>
        <div v-else class="relative mx-auto mt-4 aspect-[2/3] w-full max-w-[286px]">
          <img v-if="result" :src="'data:image/jpeg;base64,' + result.image" :alt="label('preview')" class="h-full w-full rounded-lg shadow-md" :class="{ 'opacity-40': busy }" />
          <span v-if="busy" class="absolute inset-0 grid place-content-center text-sm">{{ label('generating') }}</span>
        </div>
        <div v-if="result && !previewError" class="mt-4 space-y-1 text-xs leading-5">
          <p class="font-medium">{{ selectedCampaign?.name || label('regular') }} · {{ result.theme ? label(result.theme) : label('plain') }}</p>
          <p v-if="result.logo_fallback" class="text-amber-700 dark:text-amber-300">{{ label('logoWarning') }}</p>
          <p class="text-gray-500 dark:text-dark-300">{{ label('previewHint') }}</p>
        </div>
      </aside>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { VueDraggable } from 'vue-draggable-plus'
import Toggle from '@/components/common/Toggle.vue'
import {
  holidayThemes, previewQQPoster, type PosterCampaign, type PosterHoliday,
  type PosterSettings, type PosterPreview,
} from '@/api/qqbot'
import { useAppStore } from '@/stores'

type Row = PosterCampaign | PosterHoliday
const model = defineModel<PosterSettings>({ required: true })
const emit = defineEmits<{ 'logo-busy': [busy: boolean] }>()
const { t } = useI18n()
const label = (key: string) => t('qqbot.admin.poster.' + key)
const appStore = useAppStore()
const tabs = ['campaigns', 'holidays'] as const
const bounds = ['start', 'end'] as const
const scopes = ['all', 'personal', 'site']
const states = ['draft', 'live', 'paused']
const samples = [18, 25, 32]
const kind = ref<typeof tabs[number]>('campaigns')
const promos = computed(() => kind.value === 'campaigns')
const open = ref(false)
const editing = ref('')
const trial = ref('')
const at = ref(Math.floor(Date.now() / 60000) * 60)
const site = ref(false)
const sample = ref(samples[0])
const result = ref<PosterPreview>()
const busy = ref(false)
const previewError = ref('')
const locked = ref(new Set<string>())
const selectedCampaign = computed(() => model.value.campaigns.find(c => c.id === result.value?.campaign_id))

// Only a server-confirmed publication locks the alias.
watch(model, value => {
  locked.value = new Set(value.campaigns.filter(c => c.state !== 'draft').map(c => c.id))
}, { immediate: true })
const rows = computed<Row[]>({
  get: () => model.value[kind.value],
  set: items => {
    if (promos.value) model.value.campaigns = items as PosterCampaign[]
    else model.value.holidays = items as PosterHoliday[]
  }
})

function dateInput(seconds: number) {
  return seconds ? new Date((seconds + 8 * 3600) * 1000).toISOString().slice(0,16) : ''
}
function timestamp(event: Event) {
  const raw = (event.target as HTMLInputElement).value
  return raw ? Date.parse(raw + '+08:00') / 1000 : 0
}
function setPreviewTime(event: Event) {
  at.value = timestamp(event) || Math.floor(Date.now()/60000)*60
  const input = event.target as HTMLInputElement
  input.value = dateInput(at.value)
}
const display = (time: number) => dateInput(time).replace('T',' ') || '—'
function itemName(row: Row) {
  return 'alias' in row ? row.name || label('newCampaign') : label(row.theme)
}
function status(item: Row) {
  if ('state' in item) {
    if (item.state !== 'live') return item.state
    if (item.scope !== 'all' && item.scope !== (site.value ? 'site' : 'personal')) return 'excluded'
  } else if (!item.enabled) return 'paused'
  if (item.end <= at.value) return 'ended'
  if (item.start > at.value) return 'pending'
  if ('state' in item ? !model.value.promotions : !model.value.decorations) return 'disabled'
  return 'active'
}
function overlap(item: Row, index: number) {
  return 'theme' in item && item.enabled && model.value.holidays.slice(0,index)
    .some(h => h.enabled && h.start < item.end && h.end > item.start)
}
function add(source?: Row) {
  const id = Array.from(crypto.getRandomValues(new Uint32Array(4)), n => n.toString(16).padStart(8, '0')).join('')
  const initial = { id, start: at.value || Math.floor(Date.now()/1000), end: 0 }
  initial.end = initial.start + 7*86400
  if (promos.value) {
    model.value.campaigns.push({
      ...initial, name: '', title: '', subtitle: '', description: '', scope: 'all',
      ...(source && 'alias' in source ? source : {}), id, alias: '', state: 'draft'
    })
  } else {
    model.value.holidays.push({
      ...initial, theme: 'spring', intensity: 2,
      ...(source && 'theme' in source ? source : {}), id, enabled: false
    })
  }
  trial.value = ''
  editing.value = id
}
function move(index: number, delta: number) {
  const rowsNow = rows.value.slice()
  rowsNow.splice(index+delta,0,...rowsNow.splice(index,1))
  rows.value = rowsNow
}
function remove(item: Row) {
  rows.value = rows.value.filter(row => row.id !== item.id)
  if (trial.value === item.id) trial.value = ''
  editing.value = ''
}

// The browser can rasterize uploaded SVG/AVIF data without fetching remote URLs.
// A change of site logo invalidates the saved PNG on the server.
watch([() => appStore.siteLogo, model], async ([src, config], _, onCleanup) => {
  delete config.logo_png
  emit('logo-busy', false)
  if (!src?.startsWith('data:image/') || /^data:image\/(png|jpeg|webp|gif);/i.test(src)) return
  emit('logo-busy', true)
  let stale = false
  onCleanup(() => { stale = true })
  const image = new Image()
  image.src = src
  try {
    await image.decode()
    if (stale) return
    const canvas = document.createElement('canvas')
    const ratio = 160 / Math.max(1, image.naturalWidth, image.naturalHeight)
    canvas.width = Math.max(1, Math.round(ratio * image.naturalWidth))
    canvas.height = Math.max(1, Math.round(ratio * image.naturalHeight))
    const ctx = canvas.getContext('2d')
    if (!ctx) return
    ctx.drawImage(image, 0, 0, canvas.width, canvas.height)
    config.logo_png = canvas.toDataURL('image/png')
  } catch {
    // The preview shows a fallback notice for an unreadable custom logo.
  } finally {
    if (!stale) emit('logo-busy', false)
  }
}, { immediate: true })

watch(kind, () => { trial.value = '' })
watch([open, model, site, at, sample, trial], (_, __, onCleanup) => {
  if (!open.value) return
  busy.value = true
  const controller = new AbortController()
  const timer = window.setTimeout(async () => {
    try {
      const response = await previewQQPoster({
        poster: model.value, site: site.value, sample: sample.value, at: at.value,
        campaign_id: promos.value ? trial.value : '',
        holiday_id: promos.value ? '' : trial.value,
      }, controller.signal)
      if (!controller.signal.aborted) {
        result.value = response
        previewError.value = ''
      }
    } catch (e) {
      if (!controller.signal.aborted) previewError.value = (e as Error).message || label('failed')
    } finally {
      if (!controller.signal.aborted) busy.value = false
    }
  }, 390)
  onCleanup(() => {
    window.clearTimeout(timer)
    controller.abort()
  })
}, { deep: true })
</script>

<style scoped>
.poster-workspace {
  display: grid;
  gap: 1.25rem;
  grid-template-columns: repeat(auto-fit, minmax(min(100%, 21rem), 1fr));
}
.poster-fields {
  display: grid;
  gap: 0.85rem;
  font-size: 0.825rem;
  grid-template-columns: repeat(auto-fit, minmax(min(100%, 11.5rem), 1fr));
}
.poster-fields label {
  min-width: 0;
}
.poster-fields .input {
  margin-top: 0.3rem;
}
@media (min-width: 1024px) {
  .poster-workspace {
    grid-template-columns: minmax(0, 1fr) minmax(17rem, 32%);
  }
  .poster-fields {
    grid-template-columns: repeat(2,minmax(0,1fr));
  }
  .poster-workspace aside {
    position: sticky;
    top: 5rem;
  }
}
</style>
