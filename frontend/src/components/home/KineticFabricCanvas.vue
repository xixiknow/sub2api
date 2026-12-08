<template>
  <canvas
    ref="canvasRef"
    class="pointer-events-none absolute inset-0 block h-full w-full"
    aria-hidden="true"
  />
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'

const props = withDefaults(
  defineProps<{
    dark?: boolean
    reducedMotion?: boolean
    hubX?: number
    hubY?: number
  }>(),
  {
    dark: false,
    reducedMotion: false,
    hubX: 0.56,
    hubY: 0.42
  }
)

const canvasRef = ref<HTMLCanvasElement | null>(null)

interface Pulse {
  lane: number
  t: number
  speed: number
  len: number
}

const pulses: Pulse[] = Array.from({ length: 24 }, (_, i) => ({
  lane: i % 9,
  t: Math.random(),
  speed: 0.0017 + Math.random() * 0.0021,
  len: 0.08 + Math.random() * 0.09
}))

const pointer = { x: 0.5, y: 0.4 }
let rafId: number | null = null
let ro: ResizeObserver | null = null
let width = 0
let height = 0

function resize() {
  const canvas = canvasRef.value
  if (!canvas) return
  const rect = canvas.getBoundingClientRect()
  if (rect.width < 2 || rect.height < 2) return
  const dpr = Math.min(window.devicePixelRatio || 1, 2)
  width = rect.width
  height = rect.height
  canvas.width = Math.floor(width * dpr)
  canvas.height = Math.floor(height * dpr)
  const ctx = canvas.getContext('2d')
  if (ctx) {
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0)
  }
}

function drawFrame(time: number, advance: boolean) {
  const canvas = canvasRef.value
  if (!canvas || width < 10 || height < 10) return
  const ctx = canvas.getContext('2d')
  if (!ctx) return

  const isDark = props.dark
  ctx.clearRect(0, 0, width, height)

  const gridColor = isDark ? 'rgba(255,255,255,0.030)' : 'rgba(14,14,17,0.032)'
  const ringRgb = isDark ? '255,255,255' : '14,14,17'
  const baseLine = isDark ? 'rgba(255,255,255,0.075)' : 'rgba(14,14,17,0.075)'
  const inkRgb = isDark ? '255,255,255' : '14,14,17'

  // Subtle architectural coordinate grid
  ctx.strokeStyle = gridColor
  ctx.lineWidth = 1
  const step = 64
  for (let x = step; x < width; x += step) {
    ctx.beginPath()
    ctx.moveTo(x, 0)
    ctx.lineTo(x, height)
    ctx.stroke()
  }
  for (let y = step; y < height; y += step) {
    ctx.beginPath()
    ctx.moveTo(0, y)
    ctx.lineTo(width, y)
    ctx.stroke()
  }

  const cx = width * props.hubX + (pointer.x - 0.5) * 26
  const cy = height * props.hubY + (pointer.y - 0.5) * 16

  // Concentric architectural rings
  ;[110, 210, 340].forEach((r, idx) => {
    ctx.beginPath()
    ctx.arc(cx, cy, r, 0, Math.PI * 2)
    const alpha = (isDark ? 0.06 : 0.065) - idx * 0.016
    ctx.strokeStyle = `rgba(${ringRgb},${alpha})`
    ctx.lineWidth = 1
    ctx.stroke()
  })

  // 9 sweeping Bezier routes spanning full edge-to-edge width
  const lanes: Array<{ startY: number; endY: number; drift: number }> = []
  for (let i = 0; i < 9; i++) {
    const ratio = (i - 4) / 4
    const startY = height * (0.44 + ratio * 0.36)
    const endY = height * (0.42 + ratio * 0.38)
    const drift = Math.sin(time * 0.0005 + i * 0.7) * 16
    lanes.push({ startY, endY, drift })

    ctx.beginPath()
    ctx.moveTo(0, startY)
    ctx.bezierCurveTo(width * 0.24, startY + drift, cx - width * 0.16, cy, cx, cy)
    ctx.bezierCurveTo(cx + width * 0.16, cy, width * 0.78, endY - drift, width, endY)
    ctx.strokeStyle = baseLine
    ctx.lineWidth = 1
    ctx.stroke()
  }

  function evalRoute(lane: { startY: number; endY: number; drift: number }, t: number) {
    const seg = t < 0.5 ? 0 : 1
    const u = seg === 0 ? t * 2 : (t - 0.5) * 2
    const inv = 1 - u
    let x0: number, y0: number, x1: number, y1: number, x2: number, y2: number, x3: number, y3: number
    if (seg === 0) {
      x0 = 0
      y0 = lane.startY
      x1 = width * 0.24
      y1 = lane.startY + lane.drift
      x2 = cx - width * 0.16
      y2 = cy
      x3 = cx
      y3 = cy
    } else {
      x0 = cx
      y0 = cy
      x1 = cx + width * 0.16
      y1 = cy
      x2 = width * 0.78
      y2 = lane.endY - lane.drift
      x3 = width
      y3 = lane.endY
    }
    return {
      x: inv * inv * inv * x0 + 3 * inv * inv * u * x1 + 3 * inv * u * u * x2 + u * u * u * x3,
      y: inv * inv * inv * y0 + 3 * inv * inv * u * y1 + 3 * inv * u * u * y2 + u * u * u * y3
    }
  }

  // Travelling monochrome pulses
  const peak = isDark ? 0.65 : 0.58
  for (const p of pulses) {
    if (advance) {
      p.t = (p.t + p.speed) % 1
    }
    const lane = lanes[p.lane]
    const steps = 14
    for (let s = 0; s < steps; s++) {
      const tA = Math.max(0, p.t - (s / steps) * p.len)
      const tB = Math.max(0, p.t - ((s + 1) / steps) * p.len)
      const a = evalRoute(lane, tA)
      const b = evalRoute(lane, tB)
      const alpha = (1 - s / steps) * peak
      ctx.beginPath()
      ctx.moveTo(a.x, a.y)
      ctx.lineTo(b.x, b.y)
      ctx.strokeStyle = `rgba(${inkRgb},${alpha})`
      ctx.lineWidth = 1.5
      ctx.stroke()
    }
  }

  // Central hub glow + crisp core
  const grad = ctx.createRadialGradient(cx, cy, 0, cx, cy, 56)
  grad.addColorStop(0, isDark ? 'rgba(255,255,255,0.20)' : 'rgba(14,14,17,0.11)')
  grad.addColorStop(1, isDark ? 'rgba(255,255,255,0)' : 'rgba(14,14,17,0)')
  ctx.fillStyle = grad
  ctx.beginPath()
  ctx.arc(cx, cy, 56, 0, Math.PI * 2)
  ctx.fill()

  ctx.beginPath()
  ctx.arc(cx, cy, 4.2, 0, Math.PI * 2)
  ctx.fillStyle = isDark ? '#ffffff' : '#0e0e11'
  ctx.fill()
}

function startLoop() {
  stopLoop()
  if (props.reducedMotion) {
    drawFrame(0, false)
    return
  }
  const tick = (now: number) => {
    drawFrame(now, true)
    rafId = requestAnimationFrame(tick)
  }
  rafId = requestAnimationFrame(tick)
}

function stopLoop() {
  if (rafId !== null) {
    cancelAnimationFrame(rafId)
    rafId = null
  }
}

function onMouseMove(e: MouseEvent) {
  pointer.x = e.clientX / Math.max(1, window.innerWidth)
  pointer.y = e.clientY / Math.max(1, window.innerHeight)
}

onMounted(() => {
  resize()
  window.addEventListener('mousemove', onMouseMove, { passive: true })
  window.addEventListener('resize', resize)
  if (typeof ResizeObserver !== 'undefined' && canvasRef.value) {
    ro = new ResizeObserver(() => {
      resize()
      if (props.reducedMotion) drawFrame(0, false)
    })
    ro.observe(canvasRef.value)
  }
  startLoop()
})

watch(
  () => [props.dark, props.reducedMotion],
  () => {
    if (props.reducedMotion) {
      stopLoop()
      drawFrame(0, false)
    } else if (rafId === null) {
      startLoop()
    }
  }
)

onBeforeUnmount(() => {
  stopLoop()
  window.removeEventListener('mousemove', onMouseMove)
  window.removeEventListener('resize', resize)
  ro?.disconnect()
})
</script>
