import { describe, expect, it, vi } from 'vitest'
import { defineComponent, h, nextTick } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'

vi.mock('vue-i18n', async (importOriginal) => {
  const actual = await importOriginal<typeof import('vue-i18n')>()
  return { ...actual, useI18n: () => ({ t: (key: string) => key }) }
})

const { listGroups } = vi.hoisted(() => ({ listGroups: vi.fn() }))
vi.mock('@/api/iqGallery', () => ({ iqGalleryAPI: { listGroups } }))

import IQArtworkFrame from '../IQArtworkFrame.vue'
import IQGalleryGrid from '../IQGalleryGrid.vue'
import IQQualityBadge from '../IQQualityBadge.vue'
import { pickIQGroupStatus, provideIQGroupStatus } from '../useIQGroupStatus'
import StatusCard from '@/components/user/monitor/status-board/StatusCard.vue'
import type { StatusCardModel } from '@/components/user/monitor/status-board/types'
import type { IQGalleryGroup } from '@/api/iqGallery'

const card = (i: number) => ({
  id: i,
  preview_url: `/api/v1/iq-preview/token-${i}`,
  benchmark: 'pelican',
  group_name: `Group ${i}`,
  model: 'gpt-6-astra',
  quality: 'normal',
  created_at: '2026-11-25T12:00:00Z',
})

describe('IQArtworkFrame', () => {
  it('renders a script-only sandbox iframe without same-origin access', () => {
    const wrapper = mount(IQArtworkFrame, { props: { src: '/api/v1/iq-preview/abc', eager: true } })
    const iframe = wrapper.get('[data-test="iq-artwork-iframe"]')
    expect(iframe.attributes('src')).toBe('/api/v1/iq-preview/abc')
    expect(iframe.attributes('sandbox')).toBe('allow-scripts')
    expect(iframe.attributes('referrerpolicy')).toBe('no-referrer')
    expect(iframe.attributes('srcdoc')).toBeUndefined()
  })

  it('waits for the viewport before mounting the iframe', () => {
    const wrapper = mount(IQArtworkFrame, { props: { src: '/api/v1/iq-preview/abc' } })
    expect(wrapper.find('[data-test="iq-artwork-iframe"]').exists()).toBe(false)
    expect(wrapper.find('[data-test="iq-artwork-placeholder"]').exists()).toBe(true)
  })

  it('shows a placeholder when there is no preview url', () => {
    const wrapper = mount(IQArtworkFrame, { props: { src: '', eager: true } })
    expect(wrapper.find('iframe').exists()).toBe(false)
    expect(wrapper.text()).toContain('iqGallery.previewUnavailable')
  })
})

describe('IQGalleryGrid', () => {
  it('renders cards and emits open', async () => {
    const wrapper = mount(IQGalleryGrid, { props: { items: [card(1), card(2)] } })
    expect(wrapper.findAll('[data-test="iq-gallery-card"]')).toHaveLength(2)
    await wrapper.findAll('[data-test="iq-gallery-card"] button')[0].trigger('click')
    expect(wrapper.emitted('open')?.[0]?.[0]).toMatchObject({ id: 1 })
  })

  it('shows the empty state', () => {
    const wrapper = mount(IQGalleryGrid, { props: { items: [], emptyText: 'nothing' } })
    expect(wrapper.get('[data-test="iq-gallery-empty"]').text()).toBe('nothing')
  })
})

describe('IQQualityBadge', () => {
  it('colours verdicts and qualities', () => {
    expect(mount(IQQualityBadge, { props: { verdict: 'passed' } }).text()).toBe('iqGallery.verdict.passed')
    expect(mount(IQQualityBadge, { props: { verdict: 'failed' } }).classes().join(' ')).toContain('text-red-700')
    expect(mount(IQQualityBadge, { props: { quality: 'degraded' } }).text()).toBe('iqGallery.quality.degraded')
    expect(mount(IQQualityBadge, { props: { quality: '' } }).text()).toBe('iqGallery.quality.unknown')
  })
})

describe('group IQ status on channel status cards', () => {
  const group = (id: number, verdict: IQGalleryGroup['verdict']): IQGalleryGroup => ({
    group_id: id,
    group_name: `G${id}`,
    platform: 'openai',
    verdict,
    model: 'gpt-6-astra',
    benchmarks: ['pelican'],
    artwork_count: 1,
  })

  it('picks the worst verdict among a card’s groups', () => {
    const map = new Map([
      [1, group(1, 'passed')],
      [2, group(2, 'failed')],
      [3, group(3, 'unknown')],
    ])
    expect(pickIQGroupStatus(map, [1, 3])?.group_id).toBe(3)
    expect(pickIQGroupStatus(map, [1, 2, 3])?.group_id).toBe(2)
    expect(pickIQGroupStatus(map, [9])).toBeNull()
    expect(pickIQGroupStatus(new Map(), [1])).toBeNull()
  })

  const statusCard = (groupIds: number[]): StatusCardModel => ({
    key: 'k',
    title: 'GPT',
    platform: 'openai',
    platformLabel: 'OpenAI',
    rate: null,
    baseRate: null,
    status: 'operational',
    metrics: [],
    bars: [],
    barsLabel: '',
    sort: { rate: null, success: null, cache: null, latency: null },
    searchText: '',
    groupIds,
  })

  function mountWithProvider(groupIds: number[]) {
    const Host = defineComponent({
      setup() {
        provideIQGroupStatus()
        return () => h(StatusCard, { card: statusCard(groupIds) })
      },
    })
    return mount(Host, { global: { stubs: { ProviderIcon: true, StatusBars: true } } })
  }

  it('shows the IQ badge only for groups with a published plan', async () => {
    listGroups.mockResolvedValue([group(1, 'failed')])
    const wrapper = mountWithProvider([1])
    await flushPromises()
    await nextTick()
    expect(wrapper.get('[data-test="status-card-iq"]').text()).toContain('iqGallery.verdict.failed')

    const other = mountWithProvider([2])
    await flushPromises()
    expect(other.find('[data-test="status-card-iq"]').exists()).toBe(false)
  })

  it('renders no badge without a provider', () => {
    const wrapper = mount(StatusCard, { props: { card: statusCard([1]) }, global: { stubs: { ProviderIcon: true, StatusBars: true } } })
    expect(wrapper.find('[data-test="status-card-iq"]').exists()).toBe(false)
  })
})
