import { apiClient } from '../client'
import type { PaginatedResponse } from '@/types'
import type {
  GiftLotteryDrawRecord,
  GiftLotteryEntry,
  GiftLotteryPrizeConfig,
  GiftNewcomerActivation,
  GiftWalletLedgerEntry,
  GiftWalletLot,
  LotteryPrizeType,
} from '../giftWallet'

export interface GiftWalletConfig {
  enabled: boolean
  grant_enabled: boolean
  consume_enabled: boolean
  default_multiplier: number
  platform_multipliers: Record<string, number>
  group_multipliers: Record<string, number>
  allowed_group_ids: number[]
  default_validity_days: number
  max_overdraft_usd: number
}

export interface GiftWalletHoldersSummary {
  active_user_count: number
  active_lot_count: number
  total_available: number
}

export interface GiftWalletAdminConfigResponse {
  config: GiftWalletConfig
  holders: GiftWalletHoldersSummary
}

export interface GiftWalletManualGrantRequest {
  user_id: number
  amount: number
  validity_days?: number | null
  expires_at?: string | null
  reason: string
}

export interface GiftWalletReverseRequest {
  lot_id: number
  amount?: number | null
  reason: string
}

export interface GiftWalletBatchExtendRequest {
  lot_ids?: number[]
  campaign_id?: number | null
  extend_days: number
  reason: string
}

export interface GiftWalletBatchExtendResult {
  updated_lots: number
  affected_user_ids: number[]
}

export interface RegistrationTelemetryEvent {
  id: number
  flow_id: string
  event_name: string
  source: 'client' | 'server' | string
  entry_type: string
  user_id?: number | null
  email_hash?: string | null
  invite_code?: string | null
  browser_fp_hash?: string | null
  client_ip?: string | null
  user_agent?: string | null
  captcha_verified?: boolean | null
  email_verified?: boolean | null
  outcome?: string | null
  reason?: string | null
  meta?: Record<string, unknown>
  created_at: string
}

export async function getConfig(): Promise<GiftWalletAdminConfigResponse> {
  const { data } = await apiClient.get<GiftWalletAdminConfigResponse>('/admin/gift-wallet/config')
  return data
}

export async function updateConfig(config: GiftWalletConfig): Promise<GiftWalletAdminConfigResponse> {
  const { data } = await apiClient.put<GiftWalletAdminConfigResponse>('/admin/gift-wallet/config', config)
  return data
}

export async function listLots(params: {
  page?: number
  page_size?: number
  user_id?: number
  source_type?: string
  status?: string
  campaign_id?: number
} = {}): Promise<PaginatedResponse<GiftWalletLot>> {
  const { data } = await apiClient.get<PaginatedResponse<GiftWalletLot>>('/admin/gift-wallet/lots', { params })
  return data
}

export async function listLedger(params: {
  page?: number
  page_size?: number
  user_id?: number
  lot_id?: number
  entry_type?: string
  source_type?: string
  request_id?: string
} = {}): Promise<PaginatedResponse<GiftWalletLedgerEntry>> {
  const { data } = await apiClient.get<PaginatedResponse<GiftWalletLedgerEntry>>('/admin/gift-wallet/ledger', { params })
  return data
}

export async function manualGrant(payload: GiftWalletManualGrantRequest): Promise<GiftWalletLot> {
  const { data } = await apiClient.post<GiftWalletLot>('/admin/gift-wallet/grant', payload)
  return data
}

export async function reverseLot(payload: GiftWalletReverseRequest): Promise<GiftWalletLot> {
  const { data } = await apiClient.post<GiftWalletLot>('/admin/gift-wallet/reverse', payload)
  return data
}

export async function batchExtendExpiry(payload: GiftWalletBatchExtendRequest): Promise<GiftWalletBatchExtendResult> {
  const { data } = await apiClient.post<GiftWalletBatchExtendResult>('/admin/gift-wallet/batch-extend', payload)
  return data
}

export async function listRegistrationTelemetry(params: {
  page?: number
  page_size?: number
  flow_id?: string
  event_name?: string
  source?: string
  entry_type?: string
  client_ip?: string
  user_id?: number
} = {}): Promise<PaginatedResponse<RegistrationTelemetryEvent>> {
  const { data } = await apiClient.get<PaginatedResponse<RegistrationTelemetryEvent>>(
    '/admin/gift-wallet/registration-telemetry',
    { params }
  )
  return data
}

export interface QQWhitelistGroup {
  group_openid: string
  group_number: string
  name: string
  join_url?: string
  qr_code_url?: string
  active: boolean
}

export interface CampaignActivationConfig {
  enabled: boolean
  campaign_start_at: string | null
  require_qq_group_activation: boolean
  whitelisted_groups: QQWhitelistGroup[]
  activation_window_hours: number
  captcha_window_hours: number
  review_sla_hours: number
  rule_version: string
  browser_fp_window_hours: number
  browser_fp_max_accounts: number
  ip_window_minutes: number
  ip_max_accounts: number
  enable_missing_web_flow_signal: boolean
  enable_invite_relation_signal: boolean
}

export interface GiftActivationEvent {
  id: number
  activation_id: number
  user_id: number
  event_type: string
  actor_type: string
  actor_id?: number | null
  detail: Record<string, unknown>
  created_at: string
}

export interface GiftActivationDetail {
  activation: GiftNewcomerActivation
  events: GiftActivationEvent[]
}

export interface QQBindingHistoryEntry {
  id: number
  app_id: string
  qq_openid: string
  union_openid?: string
  user_id: number
  user_email?: string
  user_created_at: string
  scene: string
  group_openid?: string
  bound_at: string
  unbound_at?: string | null
}

export async function getActivationConfig(): Promise<CampaignActivationConfig> {
  const { data } = await apiClient.get<CampaignActivationConfig>('/admin/campaign-risk/config')
  return data
}

export async function updateActivationConfig(config: CampaignActivationConfig): Promise<CampaignActivationConfig> {
  const { data } = await apiClient.put<CampaignActivationConfig>('/admin/campaign-risk/config', config)
  return data
}

export async function listActivations(params: {
  page?: number
  page_size?: number
  user_id?: number
  status?: string
  appeal_status?: string
  risk_level?: string
  signal?: string
  qq_openid?: string
  overdue_only?: boolean
} = {}): Promise<PaginatedResponse<GiftNewcomerActivation>> {
  const { data } = await apiClient.get<PaginatedResponse<GiftNewcomerActivation>>('/admin/campaign-risk/activations', {
    params,
  })
  return data
}

export async function getActivationDetail(id: number): Promise<GiftActivationDetail> {
  const { data } = await apiClient.get<GiftActivationDetail>(`/admin/campaign-risk/activations/${id}`)
  return data
}

export async function decideActivation(
  id: number,
  decision: 'approve' | 'reject' | 'require_captcha',
  note: string
): Promise<GiftNewcomerActivation> {
  const { data } = await apiClient.post<GiftNewcomerActivation>(`/admin/campaign-risk/activations/${id}/decide`, {
    decision,
    note,
  })
  return data
}

export async function resolveActivationAppeal(
  id: number,
  decision: 'approve' | 'reject',
  note: string
): Promise<GiftNewcomerActivation> {
  const { data } = await apiClient.post<GiftNewcomerActivation>(
    `/admin/campaign-risk/activations/${id}/resolve-appeal`,
    { decision, note }
  )
  return data
}

export async function expireTimedOutActivations(): Promise<{ expired_count: number }> {
  const { data } = await apiClient.post<{ expired_count: number }>('/admin/campaign-risk/activations/expire-sweep')
  return data
}

export async function listQQBindingHistory(params: {
  page?: number
  page_size?: number
  app_id?: string
  user_id?: number
  qq_openid?: string
} = {}): Promise<PaginatedResponse<QQBindingHistoryEntry>> {
  const { data } = await apiClient.get<PaginatedResponse<QQBindingHistoryEntry>>(
    '/admin/campaign-risk/qq-binding-history',
    { params }
  )
  return data
}

export interface InviterQuotaOverride {
  daily_cap?: number | null
  total_cap?: number | null
}

export interface GiftCampaign {
  id: number
  campaign_key: string
  name: string
  campaign_type: string
  status: 'draft' | 'active' | 'paused' | 'ended' | string
  starts_at: string
  ends_at?: string | null
  register_bonus_usd: number
  invitee_bonus_usd: number
  inviter_bonus_usd: number
  invite_reward_enabled: boolean
  validity_days: number
  total_budget_usd?: number | null
  daily_grant_cap_usd?: number | null
  inviter_daily_cap?: number | null
  inviter_total_cap?: number | null
  inviter_overrides: Record<string, InviterQuotaOverride>
  daily_grant_alert_usd?: number | null
  daily_consume_alert_usd?: number | null
  granted_total_usd: number
  reserved_total_usd: number
  created_by?: number | null
  updated_by?: number | null
  created_at: string
  updated_at: string
}

export interface GiftCampaignUpsertInput {
  campaign_key: string
  name: string
  status?: string
  starts_at: string
  ends_at?: string | null
  register_bonus_usd: number
  invitee_bonus_usd: number
  inviter_bonus_usd: number
  invite_reward_enabled: boolean
  validity_days: number
  total_budget_usd?: number | null
  daily_grant_cap_usd?: number | null
  inviter_daily_cap?: number | null
  inviter_total_cap?: number | null
  inviter_overrides?: Record<string, InviterQuotaOverride>
  daily_grant_alert_usd?: number | null
  daily_consume_alert_usd?: number | null
  reason: string
}

export interface GiftCampaignConfigAudit {
  id: number
  campaign_id: number
  operator_id?: number | null
  operator_email?: string
  action: string
  effective_at: string
  reason: string
  before_snapshot: Record<string, unknown>
  after_snapshot: Record<string, unknown>
  created_at: string
}

export interface GiftCampaignDailyPoint {
  date: string
  granted_usd: number
  consumed_gift_usd: number
  gift_offset_usd: number
  upstream_cost_usd: number
  requests: number
}

export interface GiftCampaignReport {
  campaign: GiftCampaign
  start_date: string
  end_date: string
  granted_usd: number
  register_granted_usd: number
  invite_granted_usd: number
  reserved_usd: number
  consumed_usd: number
  expired_usd: number
  reversed_usd: number
  active_remaining_usd: number
  identity_diff_usd: number
  identity_balanced: boolean
  grant_window_face_usd: number
  consume_window_gift_deducted_usd: number
  consume_window_gift_offset_usd: number
  consume_window_upstream_cost_usd: number
  consume_window_requests: number
  today_granted_usd: number
  today_consumed_gift_usd: number
  today_consumed_upstream_cost: number
  daily_grant_alert_triggered: boolean
  daily_consume_alert_triggered: boolean
  manual_granted_usd: number
  manual_consumed_usd: number
  manual_active_remaining_usd: number
  qualified_newcomers: number
  activated_count: number
  approved_count: number
  pending_review_count: number
  pending_captcha_count: number
  rejected_count: number
  expired_count: number
  invited_approved_count: number
  first_call_users: number
  paid_converted_users: number
  first_call_rate: number
  paid_conversion_rate: number
  daily_series: GiftCampaignDailyPoint[]
}

export interface ConsumptionAbuseAlert {
  alert_type: 'shared_ip_cluster' | 'inviter_tree_cluster' | string
  cluster_key: string
  inviter_user_id?: number | null
  inviter_email?: string
  user_count: number
  distinct_ip_count: number
  user_ids: number[]
  user_emails: string[]
  total_gift_consumed_usd: number
  total_gift_offset_usd: number
  total_unused_gift_usd: number
  request_count: number
  sample_user_agents?: string[]
  last_seen_at: string
}

export interface ReverseAbuseUnusedGiftResult {
  reversed_lots: number
  reversed_amount_usd: number
  affected_users: number[]
}

export async function listCampaigns(params: {
  page?: number
  page_size?: number
  status?: string
} = {}): Promise<PaginatedResponse<GiftCampaign>> {
  const { data } = await apiClient.get<PaginatedResponse<GiftCampaign>>('/admin/gift-campaigns', { params })
  return data
}

export async function getCampaign(id: number): Promise<GiftCampaign> {
  const { data } = await apiClient.get<GiftCampaign>(`/admin/gift-campaigns/${id}`)
  return data
}

export async function createCampaign(payload: GiftCampaignUpsertInput): Promise<GiftCampaign> {
  const { data } = await apiClient.post<GiftCampaign>('/admin/gift-campaigns', payload)
  return data
}

export async function updateCampaign(id: number, payload: GiftCampaignUpsertInput): Promise<GiftCampaign> {
  const { data } = await apiClient.put<GiftCampaign>(`/admin/gift-campaigns/${id}`, payload)
  return data
}

export async function setCampaignStatus(id: number, status: string, reason: string): Promise<GiftCampaign> {
  const { data } = await apiClient.post<GiftCampaign>(`/admin/gift-campaigns/${id}/status`, { status, reason })
  return data
}

export async function listCampaignAudit(
  id: number,
  params: { page?: number; page_size?: number } = {}
): Promise<PaginatedResponse<GiftCampaignConfigAudit>> {
  const { data } = await apiClient.get<PaginatedResponse<GiftCampaignConfigAudit>>(
    `/admin/gift-campaigns/${id}/audit`,
    { params }
  )
  return data
}

export async function getCampaignReport(
  id: number,
  params: { start_date?: string; end_date?: string } = {}
): Promise<GiftCampaignReport> {
  const { data } = await apiClient.get<GiftCampaignReport>(`/admin/gift-campaigns/${id}/report`, { params })
  return data
}

export async function decideInviteReward(
  activationId: number,
  approve: boolean,
  note: string
): Promise<GiftNewcomerActivation> {
  const { data } = await apiClient.post<GiftNewcomerActivation>(
    `/admin/gift-campaigns/activations/${activationId}/decide-invite`,
    { approve, note }
  )
  return data
}

export async function listConsumptionAbuseAlerts(params: {
  lookback_hours?: number
  min_users?: number
} = {}): Promise<ConsumptionAbuseAlert[]> {
  const { data } = await apiClient.get<ConsumptionAbuseAlert[]>('/admin/gift-campaigns/abuse-alerts', { params })
  return data
}

export async function reverseAbuseUnusedGift(
  userIds: number[],
  reason: string
): Promise<ReverseAbuseUnusedGiftResult> {
  const { data } = await apiClient.post<ReverseAbuseUnusedGiftResult>(
    '/admin/gift-campaigns/abuse-alerts/reverse-unused',
    { user_ids: userIds, reason }
  )
  return data
}

// ---- Phase 4: Lotteries & Complete Operations Review Report ----

export interface GiftLotteryPrize {
  id: number
  lottery_id: number
  name: string
  prize_type: LotteryPrizeType | string
  amount_usd: number
  initial_stock: number
  remaining_stock: number
  available_pool_items: number
  initial_probability: number
  sort_order: number
  prize_config: GiftLotteryPrizeConfig
}

export interface GiftLotterySettleResult {
  lottery_id: number
  already_settled: boolean
  total_entries: number
  winner_count: number
  settled_at: string
}

export interface GiftLotteryCampaign {
  id: number
  campaign_key: string
  name: string
  description: string
  lottery_mode: 'no_threshold' | 'task_threshold' | string
  draw_mode: 'instant' | 'scheduled' | string
  status: 'draft' | 'active' | 'paused' | 'ended' | string
  starts_at: string
  ends_at: string
  settled_at?: string | null
  draw_limit_mode: 'campaign_total' | 'daily' | string
  max_draws_per_period: number
  pool_mode: 'campaign_total' | 'daily_reset' | string
  task_type: string
  task_threshold: number
  task_grant_mode: 'step' | 'once' | string
  visual_style: 'wheel' | 'cards' | 'table' | string
  audience_filter: 'all' | 'paid_users' | 'new_users' | string
  chance_buffer_hours: number
  validity_days: number
  total_budget_usd?: number | null
  granted_total_usd: number
  reserved_chances: number
  total_initial_stock: number
  total_remaining_stock: number
  entry_count: number
  winner_count: number
  pending_fulfillments: number
  prizes: GiftLotteryPrize[]
  created_at: string
  updated_at: string
}

export interface GiftLotteryPrizeItemInput {
  item_label?: string
  item_payload: string
}

export interface GiftLotteryPrizeInput {
  id?: number
  name: string
  prize_type?: LotteryPrizeType | string
  amount_usd: number
  initial_stock: number
  sort_order?: number
  prize_config?: GiftLotteryPrizeConfig
  initial_items?: GiftLotteryPrizeItemInput[]
  raw_pool_lines?: string
}

export interface GiftLotteryUpsertInput {
  campaign_key: string
  name: string
  description: string
  lottery_mode: string
  draw_mode?: string
  status?: string
  starts_at: string
  ends_at: string
  draw_limit_mode: string
  max_draws_per_period: number
  pool_mode: string
  task_type: string
  task_threshold: number
  task_grant_mode?: string
  visual_style?: string
  audience_filter?: string
  chance_buffer_hours: number
  validity_days: number
  total_budget_usd?: number | null
  prizes: GiftLotteryPrizeInput[]
}

export interface GiftLotteryPrizeItem {
  id: number
  lottery_id: number
  prize_id: number
  item_label: string
  item_payload: string
  status: 'available' | 'assigned' | 'voided' | string
  assigned_user_id?: number | null
  assigned_user_email?: string
  draw_id?: number | null
  assigned_at?: string | null
  created_by?: number | null
  created_at: string
  updated_at: string
}

export interface GiftLotteryImportItemsInput {
  items?: GiftLotteryPrizeItemInput[]
  raw_lines?: string
  sync_stock?: boolean
}

export interface GiftLotteryImportItemsResult {
  imported_count: number
  stock_added: number
}

export interface GiftLotteryFulfillDrawInput {
  status: 'delivered' | 'cancelled'
  note: string
  delivered_payload?: string
}

export interface GiftSourceReviewRow {
  source_type: string
  is_marketing: boolean
  granted_usd: number
  consumed_usd: number
  expired_usd: number
  reversed_usd: number
  active_remaining_usd: number
  identity_diff_usd: number
  identity_balanced: boolean
  grant_window_face_usd: number
  consume_window_gift_deducted_usd: number
  consume_window_gift_offset_usd: number
  consume_window_upstream_cost_usd: number
  consume_window_requests: number
}

export interface CampaignReviewSummaryRow {
  campaign_id: number
  campaign_key: string
  name: string
  status: string
  qualified_newcomers: number
  approved_count: number
  first_call_users: number
  paid_converted_users: number
  granted_usd: number
  reserved_usd: number
  active_remaining_usd: number
  window_granted_usd: number
  window_consumed_gift_usd: number
  window_upstream_cost_usd: number
}

export interface LotteryReviewSummaryRow {
  lottery_id: number
  campaign_key: string
  name: string
  lottery_mode: string
  status: string
  total_draws: number
  winning_draws: number
  unique_users: number
  total_initial_stock: number
  total_remaining_stock: number
  granted_usd: number
  active_remaining_usd: number
  window_granted_usd: number
  window_consumed_gift_usd: number
  window_upstream_cost_usd: number
}

export interface GiftOperationsReviewReport {
  start_date: string
  end_date: string
  global_granted_usd: number
  global_consumed_usd: number
  global_expired_usd: number
  global_reversed_usd: number
  global_active_remaining_usd: number
  global_reserved_usd: number
  global_identity_diff_usd: number
  global_identity_balanced: boolean
  total_grant_window_face_usd: number
  total_consume_window_gift_deducted_usd: number
  total_consume_window_gift_offset_usd: number
  total_consume_window_upstream_cost_usd: number
  marketing_granted_window_usd: number
  marketing_consumed_gift_window_usd: number
  marketing_offset_window_usd: number
  marketing_upstream_cost_window_usd: number
  manual_granted_window_usd: number
  manual_consumed_gift_window_usd: number
  manual_offset_window_usd: number
  manual_upstream_cost_window_usd: number
  sum_source_upstream_cost_usd: number
  total_usage_log_gift_subsidy_cost_usd: number
  cost_reconciliation_diff_usd: number
  cost_reconciled: boolean
  sources: GiftSourceReviewRow[]
  register_invite_campaigns: CampaignReviewSummaryRow[]
  lottery_campaigns: LotteryReviewSummaryRow[]
}

export async function listLotteries(params: {
  page?: number
  page_size?: number
  status?: string
} = {}): Promise<PaginatedResponse<GiftLotteryCampaign>> {
  const { data } = await apiClient.get<PaginatedResponse<GiftLotteryCampaign>>('/admin/gift-lotteries', { params })
  return data
}

export async function getLottery(id: number): Promise<GiftLotteryCampaign> {
  const { data } = await apiClient.get<GiftLotteryCampaign>(`/admin/gift-lotteries/${id}`)
  return data
}

export async function createLottery(payload: GiftLotteryUpsertInput): Promise<GiftLotteryCampaign> {
  const { data } = await apiClient.post<GiftLotteryCampaign>('/admin/gift-lotteries', payload)
  return data
}

export async function updateLottery(id: number, payload: GiftLotteryUpsertInput): Promise<GiftLotteryCampaign> {
  const { data } = await apiClient.put<GiftLotteryCampaign>(`/admin/gift-lotteries/${id}`, payload)
  return data
}

export async function setLotteryStatus(id: number, status: string): Promise<GiftLotteryCampaign> {
  const { data } = await apiClient.post<GiftLotteryCampaign>(`/admin/gift-lotteries/${id}/status`, { status })
  return data
}

export async function listLotteryEntries(
  lotteryId: number,
  params: { page?: number; page_size?: number; status?: string } = {}
): Promise<PaginatedResponse<GiftLotteryEntry>> {
  const { data } = await apiClient.get<PaginatedResponse<GiftLotteryEntry>>(
    `/admin/gift-lotteries/${lotteryId}/entries`,
    { params }
  )
  return data
}

export async function settleLottery(lotteryId: number): Promise<GiftLotterySettleResult> {
  const { data } = await apiClient.post<GiftLotterySettleResult>(`/admin/gift-lotteries/${lotteryId}/settle`)
  return data
}

export async function listLotteryDraws(params: {
  page?: number
  page_size?: number
  lottery_id?: number
  user_id?: number
  fulfillment_status?: string
} = {}): Promise<PaginatedResponse<GiftLotteryDrawRecord>> {
  const { data } = await apiClient.get<PaginatedResponse<GiftLotteryDrawRecord>>('/admin/gift-lotteries/draws', {
    params,
  })
  return data
}

export async function restockLotteryPrize(lotteryId: number, prizeId: number, delta: number): Promise<GiftLotteryCampaign> {
  const { data } = await apiClient.post<GiftLotteryCampaign>(
    `/admin/gift-lotteries/${lotteryId}/prizes/${prizeId}/restock`,
    { delta }
  )
  return data
}

export async function listLotteryPrizeItems(
  lotteryId: number,
  prizeId: number,
  params: { page?: number; page_size?: number; status?: string } = {}
): Promise<PaginatedResponse<GiftLotteryPrizeItem>> {
  const { data } = await apiClient.get<PaginatedResponse<GiftLotteryPrizeItem>>(
    `/admin/gift-lotteries/${lotteryId}/prizes/${prizeId}/items`,
    { params }
  )
  return data
}

export async function importLotteryPrizeItems(
  lotteryId: number,
  prizeId: number,
  payload: GiftLotteryImportItemsInput
): Promise<GiftLotteryImportItemsResult> {
  const { data } = await apiClient.post<GiftLotteryImportItemsResult>(
    `/admin/gift-lotteries/${lotteryId}/prizes/${prizeId}/items`,
    payload
  )
  return data
}

export async function deleteLotteryPrizeItem(lotteryId: number, prizeId: number, itemId: number): Promise<void> {
  await apiClient.delete(`/admin/gift-lotteries/${lotteryId}/prizes/${prizeId}/items/${itemId}`)
}

export async function fulfillLotteryDraw(
  drawId: number,
  payload: GiftLotteryFulfillDrawInput
): Promise<GiftLotteryDrawRecord> {
  const { data } = await apiClient.post<GiftLotteryDrawRecord>(
    `/admin/gift-lotteries/draws/${drawId}/fulfill`,
    payload
  )
  return data
}

export async function getOperationsReviewReport(params: {
  start_date?: string
  end_date?: string
} = {}): Promise<GiftOperationsReviewReport> {
  const { data } = await apiClient.get<GiftOperationsReviewReport>('/admin/gift-campaigns/review-report', { params })
  return data
}

export const adminGiftWalletAPI = {
  getConfig,
  updateConfig,
  listLots,
  listLedger,
  manualGrant,
  reverseLot,
  batchExtendExpiry,
  listRegistrationTelemetry,
  getActivationConfig,
  updateActivationConfig,
  listActivations,
  getActivationDetail,
  decideActivation,
  resolveActivationAppeal,
  expireTimedOutActivations,
  listQQBindingHistory,
  listCampaigns,
  getCampaign,
  createCampaign,
  updateCampaign,
  setCampaignStatus,
  listCampaignAudit,
  getCampaignReport,
  decideInviteReward,
  listConsumptionAbuseAlerts,
  reverseAbuseUnusedGift,
  listLotteries,
  getLottery,
  createLottery,
  updateLottery,
  setLotteryStatus,
  listLotteryEntries,
  settleLottery,
  listLotteryDraws,
  restockLotteryPrize,
  listLotteryPrizeItems,
  importLotteryPrizeItems,
  deleteLotteryPrizeItem,
  fulfillLotteryDraw,
  getOperationsReviewReport,
}

export default adminGiftWalletAPI
