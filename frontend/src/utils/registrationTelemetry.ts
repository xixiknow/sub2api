/**
 * Phase 1 privacy-preserving registration funnel telemetry (observe-only).
 * Never collects passwords, verification codes, raw form content, or input trajectories.
 */

const FLOW_STORAGE_KEY = 'reg_telemetry_flow_id'
const BROWSER_TOKEN_KEY = 'reg_telemetry_browser_token'

export type RegistrationTelemetryEventName = 'page_ready' | 'verify_enter' | 'submit_click'

function randomHex(bytes: number): string {
  try {
    const arr = new Uint8Array(bytes)
    crypto.getRandomValues(arr)
    return Array.from(arr, (b) => b.toString(16).padStart(2, '0')).join('')
  } catch {
    return `${Date.now().toString(16)}${Math.random().toString(16).slice(2, 14)}`
  }
}

export function getOrCreateRegFlowId(): string {
  try {
    const existing = sessionStorage.getItem(FLOW_STORAGE_KEY)
    if (existing && existing.length >= 8) return existing
    const created = `rf_${randomHex(12)}`
    sessionStorage.setItem(FLOW_STORAGE_KEY, created)
    return created
  } catch {
    return `rf_${randomHex(12)}`
  }
}

export function getSiteBrowserFpHash(): string {
  try {
    const existing = localStorage.getItem(BROWSER_TOKEN_KEY)
    if (existing && existing.length >= 16) return existing
    const created = `bfp_${randomHex(16)}`
    localStorage.setItem(BROWSER_TOKEN_KEY, created)
    return created
  } catch {
    return ''
  }
}

function setTelemetryCookie(name: string, value: string, maxAgeSeconds: number): void {
  if (typeof document === 'undefined' || !value) return
  try {
    document.cookie = `${name}=${encodeURIComponent(value)}; path=/; max-age=${maxAgeSeconds}; SameSite=Lax`
  } catch {
    // Ignore cookie errors in restricted environments.
  }
}

export function getRegistrationTelemetryContext(): { flow_id: string; browser_fp_hash: string } {
  const flow_id = getOrCreateRegFlowId()
  const browser_fp_hash = getSiteBrowserFpHash()
  setTelemetryCookie('reg_flow_id', flow_id, 1800)
  if (browser_fp_hash) {
    setTelemetryCookie('reg_browser_fp', browser_fp_hash, 1800)
  }
  return {
    flow_id,
    browser_fp_hash,
  }
}

export function getRegistrationTelemetryHeaders(): Record<string, string> {
  const { flow_id, browser_fp_hash } = getRegistrationTelemetryContext()
  const headers: Record<string, string> = {}
  if (flow_id) headers['X-Reg-Flow-ID'] = flow_id
  if (browser_fp_hash) headers['X-Reg-Browser-FP'] = browser_fp_hash
  return headers
}

export function sendRegTelemetryEvent(
  eventName: RegistrationTelemetryEventName,
  options: { entryType?: string; inviteCode?: string } = {}
): void {
  const { flow_id, browser_fp_hash } = getRegistrationTelemetryContext()
  if (typeof fetch !== 'function') return
  const apiBase = ((import.meta.env.VITE_API_BASE_URL as string | undefined) || '/api/v1').replace(/\/$/, '')
  try {
    const req = fetch(`${apiBase}/auth/telemetry`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      credentials: 'same-origin',
      keepalive: true,
      body: JSON.stringify({
        flow_id,
        event_name: eventName,
        entry_type: options.entryType || 'email',
        invite_code: options.inviteCode || '',
        browser_fp_hash,
      }),
    })
    if (req && typeof req.catch === 'function') {
      void req.catch(() => {
        // Telemetry is strictly observe-only and must never affect signup UX.
      })
    }
  } catch {
    // Telemetry is strictly observe-only and must never affect signup UX.
  }
}
