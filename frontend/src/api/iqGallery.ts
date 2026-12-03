/**
 * 测智画廊 API（fork 扩展，用户侧）
 * 列出用户可见、且开启了公开测智的分组状态与作品。
 */
import { apiClient } from './client'
import type { BasePaginationResponse, FetchOptions } from '@/types'

export type IQGalleryVerdict = 'passed' | 'failed' | 'unknown' | ''
export type IQGalleryBenchmark = 'pelican' | 'creative'

export interface IQGalleryGroup {
  group_id: number
  group_name: string
  platform: string
  verdict: IQGalleryVerdict
  model: string
  benchmarks: IQGalleryBenchmark[]
  last_tested_at?: string
  artwork_count: number
}

export interface IQGalleryItem {
  id: number
  group_id: number
  group_name: string
  benchmark: IQGalleryBenchmark
  model: string
  reasoning_effort: string
  quality: 'normal' | 'degraded' | 'unknown' | 'suspicious' | ''
  label: string
  reason: string
  prompt: string
  duration_ms: number
  input_tokens: number
  output_tokens: number
  created_at: string
  finished_at?: string
  preview_url?: string
  html?: string
}

export interface IQGalleryQuery {
  group_id?: number
  benchmark?: string
  page?: number
  page_size?: number
}

export async function listGroups(options?: FetchOptions): Promise<IQGalleryGroup[]> {
  const { data } = await apiClient.get<IQGalleryGroup[] | null>('/iq-gallery/groups', { signal: options?.signal })
  return data ?? []
}

export async function listItems(params: IQGalleryQuery, options?: FetchOptions): Promise<BasePaginationResponse<IQGalleryItem>> {
  const { data } = await apiClient.get<BasePaginationResponse<IQGalleryItem>>('/iq-gallery/items', {
    params: {
      ...params,
      group_id: params.group_id || undefined,
      benchmark: params.benchmark || undefined
    },
    signal: options?.signal
  })
  return { ...data, items: data.items ?? [] }
}

export async function getItem(id: number): Promise<IQGalleryItem> {
  const { data } = await apiClient.get<IQGalleryItem>(`/iq-gallery/items/${id}`)
  return data
}

export const iqGalleryAPI = { listGroups, listItems, getItem }

export default iqGalleryAPI
