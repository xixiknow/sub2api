<template>
  <div class="grid grid-cols-1 gap-4 lg:grid-cols-3" data-test="iq-manxue-config-panel">
    <div class="card space-y-4 p-4 lg:col-span-2">
      <h2 class="text-base font-semibold text-gray-900 dark:text-white">{{ t('admin.iqTest.manxue.title') }}</h2>
      <div>
        <label class="input-label">{{ t('admin.iqTest.manxue.baseUrl') }}</label>
        <Input v-model="form.baseUrl" placeholder="https://manxue.ai" />
        <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">{{ t('admin.iqTest.manxue.baseUrlHint') }}</p>
      </div>
      <div>
        <label class="input-label">{{ t('admin.iqTest.manxue.proxy') }}</label>
        <Select v-model="form.proxyId" :options="proxyOptions" />
        <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">{{ t('admin.iqTest.manxue.proxyHint') }}</p>
      </div>
      <div>
        <label class="input-label">{{ t('admin.iqTest.manxue.siteBaseUrl') }}</label>
        <Input v-model="form.siteBaseUrl" :placeholder="t('admin.iqTest.manxue.siteBaseUrlPlaceholder')" />
        <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">{{ t('admin.iqTest.manxue.siteBaseUrlHint') }}</p>
      </div>
      <div class="rounded-lg bg-gray-50 p-3 text-sm dark:bg-dark-900/40" data-test="iq-manxue-effective">
        <span class="text-gray-500 dark:text-dark-400">{{ t('admin.iqTest.manxue.effective') }}：</span>
        <span v-if="config?.effective_site_base_url" class="break-all font-medium text-gray-900 dark:text-white">{{ config.effective_site_base_url }}</span>
        <span v-else-if="config?.site_base_url_error" class="text-red-600">{{ t('admin.iqTest.manxue.effectiveError', { error: config.site_base_url_error }) }}</span>
        <span v-else class="text-gray-400">—</span>
      </div>
      <div class="flex justify-end">
        <button type="button" class="btn btn-primary" :disabled="saving || loading" data-test="iq-manxue-save" @click="save">{{ t('common.save') }}</button>
      </div>
    </div>

    <div class="card space-y-2 p-4 text-sm">
      <div class="font-medium text-gray-900 dark:text-white">{{ t('admin.iqTest.manxue.tips') }}</div>
      <ul class="list-disc space-y-1 pl-5 text-gray-600 dark:text-gray-300">
        <li>{{ t('admin.iqTest.manxue.tip1') }}</li>
        <li>{{ t('admin.iqTest.manxue.tip2') }}</li>
        <li>{{ t('admin.iqTest.manxue.tip3') }}</li>
        <li>{{ t('admin.iqTest.group.costHint') }}</li>
      </ul>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Input from '@/components/common/Input.vue'
import Select, { type SelectOption } from '@/components/common/Select.vue'
import { adminAPI } from '@/api/admin'
import type { IQManxueConfig } from '@/api/admin/iq'
import type { Proxy } from '@/types'
import { useAppStore } from '@/stores/app'

const { t } = useI18n()
const appStore = useAppStore()

const config = ref<IQManxueConfig | null>(null)
const proxies = ref<Proxy[]>([])
const loading = ref(false)
const saving = ref(false)
const form = reactive({ baseUrl: '', proxyId: 0 as number, siteBaseUrl: '' })

const proxyOptions = computed<SelectOption[]>(() => [
  { value: 0, label: t('admin.iqTest.manxue.proxyNone') },
  ...proxies.value.map((p) => ({ value: p.id, label: `${p.name} (${p.protocol}://${p.host}:${p.port})` }))
])

function applyConfig(c: IQManxueConfig) {
  config.value = c
  form.baseUrl = c.base_url
  form.proxyId = c.proxy_id || 0
  form.siteBaseUrl = c.site_base_url
}

async function load() {
  loading.value = true
  try {
    const [c, list] = await Promise.all([adminAPI.iq.getManxueConfig(), adminAPI.proxies.getAll().catch(() => [] as Proxy[])])
    proxies.value = list
    applyConfig(c)
  } catch (e: any) {
    appStore.showError(e?.message || 'Failed')
  } finally {
    loading.value = false
  }
}

async function save() {
  saving.value = true
  try {
    applyConfig(
      await adminAPI.iq.updateManxueConfig({
        base_url: form.baseUrl.trim(),
        proxy_id: Number(form.proxyId) || 0,
        site_base_url: form.siteBaseUrl.trim()
      })
    )
    appStore.showSuccess(t('admin.iqTest.manxue.saved'))
  } catch (e: any) {
    appStore.showError(e?.message || 'Failed')
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>
