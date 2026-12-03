/** 分组测智的检测频率预设（fork）。cron 与后端一致：5 段、两次至少间隔 5 分钟。 */

export const IQ_GROUP_SCHEDULE_PRESETS = [
  { key: 'manual', cron: '', runsPerDay: 0 },
  { key: 'm10', cron: '*/10 * * * *', runsPerDay: 144 },
  { key: 'm30', cron: '*/30 * * * *', runsPerDay: 48 },
  { key: 'h1', cron: '0 * * * *', runsPerDay: 24 },
  { key: 'h6', cron: '0 */6 * * *', runsPerDay: 4 },
  { key: 'd1', cron: '0 3 * * *', runsPerDay: 1 }
] as const

export type IQGroupSchedulePresetKey = (typeof IQ_GROUP_SCHEDULE_PRESETS)[number]['key'] | 'custom'

/** 单次检测大约消耗的 Token（鹈鹕实测约 2 万输入 + 4 千输出）。 */
export const IQ_GROUP_TOKENS_PER_TEST = 24000

export function normalizeIQCron(cron: string | null | undefined): string {
  return (cron ?? '').trim().split(/\s+/).filter(Boolean).join(' ')
}

export function presetForCron(cron: string | null | undefined): IQGroupSchedulePresetKey {
  const normalized = normalizeIQCron(cron)
  const preset = IQ_GROUP_SCHEDULE_PRESETS.find((p) => p.cron === normalized)
  return preset ? preset.key : 'custom'
}

export function cronForPreset(key: IQGroupSchedulePresetKey, custom = ''): string {
  if (key === 'custom') return normalizeIQCron(custom)
  return IQ_GROUP_SCHEDULE_PRESETS.find((p) => p.key === key)?.cron ?? ''
}

export function presetRunsPerDay(key: IQGroupSchedulePresetKey): number | null {
  if (key === 'custom') return null
  return IQ_GROUP_SCHEDULE_PRESETS.find((p) => p.key === key)?.runsPerDay ?? 0
}
