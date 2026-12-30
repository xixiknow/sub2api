import { describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import UpstreamBalanceView from '../UpstreamBalanceView.vue'
import Settings from '@/components/admin/upstream-balance/UpstreamBalanceSettingsDialog.vue'

const api = vi.hoisted(() => ({
  getOverview: vi.fn(),
  getHistory: vi.fn(),
  updateInventory: vi.fn(),
  getSettings: vi.fn(),
  updateSettings: vi.fn(),
  sendTestSMS: vi.fn()
}))
vi.mock('@/api/admin', () => ({ adminAPI: { upstreamBalance: api, groups: { getAll: async () => [] } } }))
vi.mock('@/stores/app', () => ({
  useAppStore: () => ({ showError: vi.fn(), showSuccess: vi.fn(), showWarning: vi.fn() })
}))
vi.mock('vue-router', () => ({ useRoute: () => ({ query: {} }) }))
vi.mock('vue-i18n', async () => ({
  ...(await vi.importActual<typeof import('vue-i18n')>('vue-i18n')),
  useI18n: () => ({ t: (key: string) => key })
}))
const stubs = {
  AppLayout: { template: '<div><slot /></div>' },
  Icon: true,
  Select: true,
  Pagination: true,
  RouterLink: true,
  Toggle: true,
  BaseDialog: { props: ['show'], template: '<div v-if="show"><slot /><slot name="footer"/></div>' }
}
describe('upstream funds', () => {
  it('starts on the overview, opens an exact wallet then releases that filter on search', async () => {
    const w = {
      key: 'account:9',
      primary_account_id: 9,
      site: 'relay.example',
      star: true,
      label: 'Example',
      members: [{ account_id: 9, name: 'example-key', cost_24h: 0, cost_7d: 0 }],
      thresholds: { target_days: 7 },
      traffic_share: 0,
      balance: 120,
      category: 'dormant'
    }
    const overview = {
      total: 1,
      verified: 120,
      dormant: 120,
      active: 0,
      watching: 0,
      reserve: 0,
      star_count: 1,
      currencies: ['USD'],
      currency: 'USD',
      generated_at: '2026-11-04T00:00:00Z',
      thresholds: w.thresholds,
      refill_amount: 0,
      pinned: [w],
      wallets: []
    }
    api.getOverview.mockResolvedValueOnce(overview).mockResolvedValue({ ...overview, wallets: [w], total: 1 })
    api.getHistory.mockResolvedValue({ points: [], daily_cost: [] })
    const page = mount(UpstreamBalanceView, { global: { stubs } })
    await flushPromises()
    expect(api.getOverview).toHaveBeenCalledWith(expect.objectContaining({ view: 'dashboard', days: 30 }))
    expect(page.find('table').exists()).toBe(false)
    await page
      .findAll('button')
      .find((b) => b.text().includes('Example'))!
      .trigger('click')
    await flushPromises()
    expect(api.getOverview).toHaveBeenLastCalledWith(
      expect.objectContaining({ view: 'wallets', key: 'account:9' })
    )
    const input = page.get('input[type="search"]')
    await input.setValue('other')
    await input.trigger('keyup.enter')
    await flushPromises()
    expect(api.getOverview).toHaveBeenLastCalledWith(
      expect.objectContaining({ search: 'other', key: undefined })
    )
    page.unmount()
  })
  it('tests a Max draft without saving and shows partial failures', async () => {
    api.getSettings.mockResolvedValue({
      enabled: false,
      phones: [],
      sms: {},
      serverchan: {},
      channel: 'serverchan'
    })
    api.sendTestSMS.mockResolvedValue({
      id: 2,
      status: 'sent',
      error: 'failed',
      receipts: [{ recipient: '#2', failure: 'Delivery error' }]
    })
    const dialog = mount(Settings, { props: { show: true }, global: { stubs } })
    await flushPromises()
    await dialog.get('textarea').setValue('scx-123-AbCd')
    await dialog
      .findAll('button')
      .find((b) => b.text().endsWith('config.test'))!
      .trigger('click')
    await flushPromises()
    expect(api.updateSettings).not.toHaveBeenCalled()
    expect(api.sendTestSMS).toHaveBeenCalledWith(
      expect.objectContaining({ serverchan: { send_keys: ['scx-123-AbCd'] } }),
      undefined
    )
    expect(dialog.text()).toContain('Delivery error')
    dialog.unmount()
  })
})
