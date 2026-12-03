import { beforeEach, describe, expect, it, vi } from 'vitest'

const { get, post, put, del } = vi.hoisted(() => ({
  get: vi.fn(),
  post: vi.fn(),
  put: vi.fn(),
  del: vi.fn(),
}))

vi.mock('@/api/client', () => ({
  apiClient: { get, post, put, delete: del },
}))

import {
  createGroupPlans,
  listGroupResults,
  runGroupPlan,
  updateGroupPlan,
  updateManxueConfig,
} from '@/api/admin/iq'
import { getItem, listGroups, listItems } from '@/api/iqGallery'

describe('group IQ test admin API', () => {
  beforeEach(() => {
    get.mockReset()
    post.mockReset()
    put.mockReset()
    del.mockReset()
  })

  it('drops empty filters when listing results and keeps preview flags', async () => {
    get.mockResolvedValue({ data: { items: null, total: 0, page: 1, page_size: 24, pages: 0 } })
    const res = await listGroupResults({ page: 2, page_size: 24, group_id: 0, benchmark: '', status: 'running', has_html: true, with_preview: true })
    expect(res.items).toEqual([])
    expect(get).toHaveBeenCalledWith('/admin/iq/group-results', {
      params: expect.objectContaining({
        page: 2,
        page_size: 24,
        group_id: undefined,
        benchmark: undefined,
        status: 'running',
        has_html: true,
        with_preview: true,
      }),
      signal: undefined,
    })
  })

  it('creates one plan per selected key with the shared settings', async () => {
    post.mockResolvedValue({ data: [{ id: 1 }, { id: 2 }] })
    const payload = {
      api_key_ids: [11, 12],
      benchmarks: ['pelican' as const, 'creative' as const],
      model: 'gpt-6-astra',
      reasoning_effort: 'low',
      service_tier: '',
      base_url: '',
      cron_expression: '*/10 * * * *',
    }
    expect(await createGroupPlans(payload)).toHaveLength(2)
    expect(post).toHaveBeenCalledWith('/admin/iq/group-plans', payload)
  })

  it('targets the plan and config endpoints', async () => {
    put.mockResolvedValue({ data: {} })
    post.mockResolvedValue({ data: null })
    await updateGroupPlan(5, { benchmarks: ['pelican'], model: 'm', reasoning_effort: 'low', service_tier: '', base_url: '', cron_expression: '' })
    expect(put).toHaveBeenCalledWith('/admin/iq/group-plans/5', expect.objectContaining({ model: 'm' }))
    expect(await runGroupPlan(5)).toEqual([])
    expect(post).toHaveBeenCalledWith('/admin/iq/group-plans/5/run', {})
    await updateManxueConfig({ base_url: 'https://manxue.ai', proxy_id: 0, site_base_url: '' })
    expect(put).toHaveBeenCalledWith('/admin/iq/manxue-config', { base_url: 'https://manxue.ai', proxy_id: 0, site_base_url: '' })
  })
})

describe('IQ gallery user API', () => {
  beforeEach(() => {
    get.mockReset()
  })

  it('lists groups, items and a single artwork', async () => {
    get.mockResolvedValueOnce({ data: null })
    expect(await listGroups()).toEqual([])
    expect(get).toHaveBeenLastCalledWith('/iq-gallery/groups', { signal: undefined })

    get.mockResolvedValueOnce({ data: { items: [{ id: 1 }], total: 1, page: 1, page_size: 24, pages: 1 } })
    const page = await listItems({ group_id: 3, benchmark: '', page: 1, page_size: 24 })
    expect(page.items).toHaveLength(1)
    expect(get).toHaveBeenLastCalledWith('/iq-gallery/items', {
      params: { group_id: 3, benchmark: undefined, page: 1, page_size: 24 },
      signal: undefined,
    })

    get.mockResolvedValueOnce({ data: { id: 9 } })
    await getItem(9)
    expect(get).toHaveBeenLastCalledWith('/iq-gallery/items/9')
  })
})
