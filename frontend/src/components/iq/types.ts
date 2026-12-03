/** 测智画廊共享类型（用户画廊与后台画廊共用）。 */

export interface IQArtworkCard {
  id: number
  preview_url?: string
  benchmark: string
  group_name: string
  model: string
  quality: string
  label?: string
  created_at: string
  /** 后台记录才有：非 succeeded 的记录不显示质量徽章。 */
  status?: string
}

export interface IQArtworkDetail extends IQArtworkCard {
  reasoning_effort?: string
  reason?: string
  prompt?: string
  duration_ms?: number
  input_tokens?: number
  output_tokens?: number
  finished_at?: string
  html?: string
}

/** manxue 的分类器只用 gpt-6-astra 训练，其他模型的判定仅供参考。 */
export const IQ_CLASSIFIER_MODEL = 'gpt-6-astra'

export function isIQReferenceModel(model: string | undefined): boolean {
  return !!model && model.trim().toLowerCase() !== IQ_CLASSIFIER_MODEL
}
