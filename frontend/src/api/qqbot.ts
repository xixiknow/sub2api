import { apiClient } from './client'

export interface QQBotBinding {
  enabled: boolean
  bound: boolean
  openid?: string
  created_at?: string
}

export interface QQBotBindCode {
  code: string
  expires_at: string
}

export interface QQBotConfig {
  enabled: boolean
  app_id: string
  secret_configured: boolean
  poster: PosterSettings
}

export interface QQBotConfigUpdate {
  enabled: boolean
  app_id: string
  app_secret?: string
  poster?: PosterSettings
}

export async function getMyQQBinding(): Promise<QQBotBinding> {
  return (await apiClient.get<QQBotBinding>('/user/qqbot-binding')).data
}

export async function createQQBindCode(): Promise<QQBotBindCode> {
  return (await apiClient.post<QQBotBindCode>('/user/qqbot-binding/code')).data
}

export async function unbindMyQQ(): Promise<void> {
  await apiClient.delete('/user/qqbot-binding')
}

export async function getQQBotConfig(): Promise<QQBotConfig> {
  return (await apiClient.get<QQBotConfig>('/admin/qqbot/config')).data
}

export async function updateQQBotConfig(payload: QQBotConfigUpdate): Promise<QQBotConfig> {
  return (await apiClient.put<QQBotConfig>('/admin/qqbot/config', payload)).data
}

export interface PosterWindow {
  id: string
  start: number
  end: number
}
export interface PosterCampaign extends PosterWindow {
  name: string
  alias: string
  title: string
  subtitle: string
  description: string
  scope: 'personal' | 'site' | 'all'
  state: 'draft' | 'live' | 'paused'
}

export const holidayThemes = ['spring', 'lantern', 'qingming', 'dragon_boat', 'qixi', 'mid_autumn', 'national', 'christmas', 'new_year'] as const
export interface PosterHoliday extends PosterWindow {
  theme: typeof holidayThemes[number]
  enabled: boolean
  intensity: number
}

export interface PosterSettings {
  promotions: boolean
  decorations: boolean
  campaigns: PosterCampaign[]
  holidays: PosterHoliday[]
  logo_png?: string
}

export interface PosterPreview {
  image: string
  campaign_id: string
  theme: string
  logo_fallback: boolean
}

export async function previewQQPoster(payload: {
  poster: PosterSettings
  site: boolean
  at: number
  sample: number
  campaign_id?: string
  holiday_id?: string
}, signal: AbortSignal): Promise<PosterPreview> {
  return (await apiClient.post<PosterPreview>('/admin/qqbot/poster/preview', payload, { signal })).data
}
