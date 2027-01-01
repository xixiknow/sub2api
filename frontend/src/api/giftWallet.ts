import { apiClient } from './client'
import type { PaginatedResponse } from '@/types'

export interface GiftEligibleGroupInfo {
  group_id: number
  group_name: string
  platform: string
  gift_multiplier: number
}

export interface GiftWalletSummary {
  enabled: boolean
  consume_enabled: boolean
  available_balance: number
  pending_balance: number
  active_lot_count: number
  expiring_soon: number
  total_granted: number
  total_consumed: number
  total_expired: number
  total_reversed: number
  eligible_groups: GiftEligibleGroupInfo[]
}

export interface GiftWalletLot {
  id: number
  user_id: number
  user_email?: string
  source_type: 'register' | 'invite' | 'lottery' | 'admin_manual' | string
  campaign_id?: number | null
  source_ref_id?: string | null
  initial_amount: number
  remaining_amount: number
  expires_at?: string | null
  expired_amount: number
  reversed_amount: number
  status: 'active' | 'exhausted' | 'expired' | 'reversed' | string
  reason?: string | null
  operator_id?: number | null
  created_at: string
  updated_at: string
}

export interface GiftWalletLedgerEntry {
  id: number
  user_id: number
  user_email?: string
  lot_id: number
  entry_type: 'grant' | 'consume' | 'refund' | 'reverse' | 'expire' | 'extend' | string
  amount: number
  balance_after_lot: number
  request_id?: string | null
  api_key_id?: number | null
  usage_log_id?: number | null
  gift_multiplier?: number | null
  gift_offset_cost?: number | null
  source_type: string
  campaign_id?: number | null
  reason?: string | null
  operator_id?: number | null
  created_at: string
}

export async function getSummary(): Promise<GiftWalletSummary> {
  const { data } = await apiClient.get<GiftWalletSummary>('/user/gift-wallet/summary')
  return data
}

export async function listLots(params: {
  page?: number
  page_size?: number
  source_type?: string
  status?: string
} = {}): Promise<PaginatedResponse<GiftWalletLot>> {
  const { data } = await apiClient.get<PaginatedResponse<GiftWalletLot>>('/user/gift-wallet/lots', { params })
  return data
}

export async function listLedger(params: {
  page?: number
  page_size?: number
  entry_type?: string
  source_type?: string
  request_id?: string
} = {}): Promise<PaginatedResponse<GiftWalletLedgerEntry>> {
  const { data } = await apiClient.get<PaginatedResponse<GiftWalletLedgerEntry>>('/user/gift-wallet/ledger', { params })
  return data
}

export interface PublicQQWhitelistGroup {
  group_number: string
  name: string
  join_url?: string
  qr_code_url?: string
}

export interface GiftNewcomerActivation {
  id: number
  campaign_id?: number | null
  campaign_key: string
  user_id: number
  user_email?: string
  username?: string
  user_created_at?: string
  app_id?: string
  qq_openid?: string
  qq_openid_masked?: string
  union_openid?: string
  group_openid?: string
  inviter_user_id?: number | null
  status: 'pending_activation' | 'pending_captcha' | 'pending_review' | 'approved' | 'rejected' | 'expired' | string
  base_reward_usd?: number
  invitee_reward_usd?: number
  inviter_reward_usd?: number
  base_reward_status?: 'none' | 'reserved' | 'granted' | 'rejected' | 'expired' | 'skipped' | string
  invite_reward_status?: 'none' | 'reserved' | 'granted' | 'rejected' | 'expired' | 'skipped' | string
  reserved_stat_date?: string | null
  base_lot_id?: number | null
  invitee_lot_id?: number | null
  inviter_lot_id?: number | null
  risk_level: 'none' | 'low' | 'medium' | 'high' | string
  risk_signals: string[]
  risk_facts: Record<string, unknown>
  rule_version: string
  captcha_verified_at?: string | null
  activated_at?: string | null
  window_expires_at: string
  reviewed_by?: number | null
  reviewed_at?: string | null
  review_note?: string | null
  appeal_status: 'none' | 'pending' | 'approved' | 'rejected' | string
  appeal_reason?: string | null
  appealed_at?: string | null
  appeal_resolved_by?: number | null
  appeal_resolved_at?: string | null
  appeal_resolution_note?: string | null
  overdue?: boolean
  created_at: string
  updated_at: string
}

export interface UserGiftActivationStatus {
  enabled: boolean
  eligible: boolean
  is_legacy_user: boolean
  campaign_start_at?: string | null
  campaign_id?: number | null
  campaign_name?: string
  campaign_status?: string
  register_bonus_usd?: number
  invitee_bonus_usd?: number
  inviter_bonus_usd?: number
  invite_reward_enabled?: boolean
  has_inviter?: boolean
  whitelisted_groups: PublicQQWhitelistGroup[]
  activation?: GiftNewcomerActivation | null
  can_generate_code: boolean
  can_verify_captcha: boolean
  can_appeal: boolean
}

export interface PublicActiveCampaign {
  active: boolean
  campaign_id?: number
  campaign_key?: string
  name?: string
  starts_at?: string
  ends_at?: string | null
  register_bonus_usd?: number
  invitee_bonus_usd?: number
  inviter_bonus_usd?: number
  invite_reward_enabled?: boolean
  validity_days?: number
  require_qq_group?: boolean
  whitelisted_groups?: PublicQQWhitelistGroup[]
  default_multiplier?: number
  eligible_group_count?: number
}

export interface UserInviteProgressItem {
  activation_id: number
  invitee_user_id: number
  invitee_email_masked: string
  status: string
  base_reward_status: string
  invite_reward_status: string
  inviter_reward_usd: number
  signed_up_at: string
  activated_at?: string | null
  window_expires_at: string
}

export interface UserInviteProgressResponse {
  enabled: boolean
  campaign_id?: number
  campaign_name?: string
  campaign_status?: string
  register_bonus_usd: number
  invitee_bonus_usd: number
  inviter_bonus_usd: number
  invite_reward_enabled: boolean
  inviter_daily_used: number
  inviter_daily_cap: number
  inviter_total_used: number
  inviter_total_cap: number
  total_earned_usd: number
  total_pending_usd: number
  items: UserInviteProgressItem[]
}

export interface GiftActivationCode {
  code: string
  expires_at: string
}

export interface GiftActivationCaptchaPayload {
  turnstile_token?: string
  tencent_captcha_ticket?: string
  tencent_captcha_randstr?: string
}

export async function getActivationStatus(): Promise<UserGiftActivationStatus> {
  const { data } = await apiClient.get<UserGiftActivationStatus>('/user/gift-wallet/activation/status')
  return data
}

export async function createActivationCode(): Promise<GiftActivationCode> {
  const { data } = await apiClient.post<GiftActivationCode>('/user/gift-wallet/activation/code')
  return data
}

export async function verifyActivationCaptcha(
  payload: GiftActivationCaptchaPayload
): Promise<GiftNewcomerActivation> {
  const { data } = await apiClient.post<GiftNewcomerActivation>('/user/gift-wallet/activation/verify-captcha', payload)
  return data
}

export async function submitActivationAppeal(reason: string): Promise<GiftNewcomerActivation> {
  const { data } = await apiClient.post<GiftNewcomerActivation>('/user/gift-wallet/activation/appeal', { reason })
  return data
}

export async function getInviteProgress(): Promise<UserInviteProgressResponse> {
  const { data } = await apiClient.get<UserInviteProgressResponse>('/user/gift-wallet/invite-progress')
  return data
}

export type LotteryPrizeType =
  | 'gift_wallet'
  | 'main_balance'
  | 'redeem_code'
  | 'external_item_pool'
  | 'subscription'
  | 'manual_fulfill'
  | 'none'

export interface GiftLotteryPrizeConfig {
  redeem_mode?: 'auto_generate' | 'pool' | string
  redeem_type?: 'balance' | 'subscription' | 'concurrency' | 'invitation' | string
  redeem_value?: number
  group_id?: number | null
  group_name?: string
  validity_days?: number
  code_count?: number
  code_expires_days?: number
  items_per_win?: number
  instructions?: string
}

export interface GiftLotteryDeliveredItem {
  item_id?: number
  label?: string
  payload: string
}

export interface GiftLotteryFulfillmentPayload {
  lot_id?: number | null
  amount_usd?: number
  validity_days?: number
  codes?: string[]
  redeem_type?: string
  redeem_value?: number
  auto_generated?: boolean
  items?: GiftLotteryDeliveredItem[]
  group_id?: number | null
  group_name?: string
  expires_at?: string | null
  instructions?: string
  delivered_payload?: string
}

export interface PublicLotteryPrize {
  id: number
  name: string
  prize_type: LotteryPrizeType | string
  amount_usd: number
  summary_hint?: string
  initial_stock?: number
  initial_probability: number
  availability: 'available' | 'sold_out' | string
  sort_order: number
}

export interface GiftLotteryEntry {
  id: number
  lottery_id: number
  user_id: number
  user_email?: string
  status: 'enrolled' | 'won' | 'lost' | string
  draw_id?: number | null
  prize_id?: number | null
  prize_name?: string
  prize_type?: LotteryPrizeType | string
  created_at: string
  settled_at?: string | null
}

export interface PublicLotteryWinner {
  masked_user: string
  prize_name: string
  prize_type: LotteryPrizeType | string
  amount_usd?: number
  summary_hint?: string
}

export interface UserLotteryView {
  id: number
  campaign_key: string
  name: string
  description: string
  lottery_mode: 'no_threshold' | 'task_threshold' | string
  draw_mode: 'instant' | 'scheduled' | string
  status: string
  starts_at: string
  ends_at: string
  settled_at?: string | null
  draw_limit_mode: 'campaign_total' | 'daily' | string
  max_draws_per_period: number
  pool_mode: 'campaign_total' | 'daily_reset' | string
  task_type: '' | 'invite_activated' | 'first_api_call' | 'active_days' | 'recharge_spend' | string
  task_threshold: number
  task_grant_mode: 'step' | 'once' | string
  visual_style: 'wheel' | 'cards' | 'table' | string
  audience_filter: 'all' | 'paid_users' | 'new_users' | string
  audience_eligible: boolean
  chance_buffer_hours: number
  validity_days: number
  prizes: PublicLotteryPrize[]
  draws_used_in_period: number
  draws_remaining_in_period: number
  available_chances: number
  claimed_chances_total: number
  task_current_value: number
  task_earned_chances: number
  task_next_threshold: number
  task_qualified: boolean
  pool_has_stock: boolean
  can_claim_chance: boolean
  can_draw: boolean
  entry_count: number
  winner_count: number
  user_enrolled: boolean
  user_entry?: GiftLotteryEntry | null
  user_draw_record?: GiftLotteryDrawRecord | null
  can_enroll: boolean
  winners?: PublicLotteryWinner[]
}

export interface GiftLotteryChance {
  id: number
  lottery_id: number
  user_id: number
  source_key: string
  status: string
  expires_at: string
  used_at?: string | null
  draw_id?: number | null
  created_at: string
}

export interface GiftLotteryDrawRecord {
  id: number
  lottery_id: number
  lottery_name?: string
  user_id: number
  user_email?: string
  period_date: string
  pool_date: string
  prize_id: number
  prize_name: string
  prize_type: LotteryPrizeType | string
  amount_usd: number
  won: boolean
  lot_id?: number | null
  chance_id?: number | null
  fulfillment_status: 'delivered' | 'pending' | 'cancelled' | string
  fulfillment_payload: GiftLotteryFulfillmentPayload
  fulfilled_by?: number | null
  fulfilled_at?: string | null
  fulfillment_note?: string
  idempotency_key: string
  replayed?: boolean
  created_at: string
}

export interface GiftLotteryDrawPayload extends GiftActivationCaptchaPayload {
  idempotency_key: string
}

export async function listUserLotteries(): Promise<UserLotteryView[]> {
  const { data } = await apiClient.get<UserLotteryView[]>('/user/gift-wallet/lotteries')
  return data
}

export async function claimLotteryChance(lotteryId: number): Promise<GiftLotteryChance> {
  const { data } = await apiClient.post<GiftLotteryChance>(`/user/gift-wallet/lotteries/${lotteryId}/claim-chance`)
  return data
}

export async function drawLottery(lotteryId: number, payload: GiftLotteryDrawPayload): Promise<GiftLotteryDrawRecord> {
  const { data } = await apiClient.post<GiftLotteryDrawRecord>(`/user/gift-wallet/lotteries/${lotteryId}/draw`, payload)
  return data
}

export async function enrollLottery(lotteryId: number, payload: GiftActivationCaptchaPayload): Promise<GiftLotteryEntry> {
  const { data } = await apiClient.post<GiftLotteryEntry>(`/user/gift-wallet/lotteries/${lotteryId}/enroll`, payload)
  return data
}

export async function listUserLotteryDraws(params: {
  page?: number
  page_size?: number
} = {}): Promise<PaginatedResponse<GiftLotteryDrawRecord>> {
  const { data } = await apiClient.get<PaginatedResponse<GiftLotteryDrawRecord>>('/user/gift-wallet/lotteries/draws', {
    params,
  })
  return data
}

export const giftWalletAPI = {
  getSummary,
  listLots,
  listLedger,
  getActivationStatus,
  createActivationCode,
  verifyActivationCaptcha,
  submitActivationAppeal,
  getInviteProgress,
  listUserLotteries,
  claimLotteryChance,
  drawLottery,
  enrollLottery,
  listUserLotteryDraws,
}

export default giftWalletAPI
