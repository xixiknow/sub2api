<template>
  <div class="lottery-wheel" role="img" :aria-label="prizes.map((p) => p.name).join(', ')">
    <div
      class="lottery-disc"
      :class="{ spinning }"
      :style="{ transform: `rotate(${rotation}deg)` }"
    >
      <svg class="absolute inset-0 h-full w-full" viewBox="0 0 300 300" aria-hidden="true">
        <g v-for="sector in sectors" :key="sector.id">
          <path
            :d="sector.path"
            :fill="sector.fill"
            stroke="#ffffff"
            stroke-width="1.5"
          />
          <text
            :x="sector.labelX"
            :y="sector.labelY"
            :fill="sector.textColor"
            :transform="`rotate(${sector.textAngle}, ${sector.labelX}, ${sector.labelY})`"
            text-anchor="middle"
            dominant-baseline="middle"
            font-size="11"
            font-weight="600"
          >
            {{ sector.shortName }}
          </text>
        </g>
      </svg>
    </div>
    <div class="lottery-hub">
      <Icon name="gift" size="lg" />
    </div>
    <svg class="lottery-pointer" viewBox="0 0 32 40" aria-hidden="true">
      <path d="M16 38C13 38 2 22 2 16a14 14 0 1 1 28 0c0 6-11 22-14 22Z" fill="#f59e0b" stroke="#fffbeb" stroke-width="2" />
      <circle cx="16" cy="16" r="5" fill="#78350f" />
    </svg>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { PublicLotteryPrize } from '@/api/giftWallet'
import Icon from '@/components/icons/Icon.vue'

const props = defineProps<{
  prizes: PublicLotteryPrize[]
  rotation: number
  spinning: boolean
}>()

const palette = [
  { fill: '#ecfdf5', text: '#065f46' },
  { fill: '#d1fae5', text: '#064e3b' },
  { fill: '#eff6ff', text: '#1e3a8a' },
  { fill: '#fef3c7', text: '#78350f' },
  { fill: '#f3e8ff', text: '#581c87' },
  { fill: '#fce7f3', text: '#831843' },
  { fill: '#e0f2fe', text: '#0c4a6e' },
  { fill: '#f1f5f9', text: '#334155' }
]

const sectors = computed(() => {
  const list = props.prizes
  const n = Math.max(list.length, 2)
  const stepDeg = 360 / n
  const cx = 150
  const cy = 150
  const r = 148
  const labelR = n > 8 ? 102 : 95

  return list.map((p, idx) => {
    const startDeg = idx * stepDeg - stepDeg / 2 - 90
    const endDeg = startDeg + stepDeg
    const startRad = (startDeg * Math.PI) / 180
    const endRad = (endDeg * Math.PI) / 180
    const x1 = cx + r * Math.cos(startRad)
    const y1 = cy + r * Math.sin(startRad)
    const x2 = cx + r * Math.cos(endRad)
    const y2 = cy + r * Math.sin(endRad)
    const largeArc = stepDeg > 180 ? 1 : 0
    const path = `M${cx} ${cy} L${x1.toFixed(2)} ${y1.toFixed(2)} A${r} ${r} 0 ${largeArc} 1 ${x2.toFixed(2)} ${y2.toFixed(2)} Z`

    const midDeg = idx * stepDeg - 90
    const midRad = (midDeg * Math.PI) / 180
    const labelX = cx + labelR * Math.cos(midRad)
    const labelY = cy + labelR * Math.sin(midRad)
    const textAngle = idx * stepDeg

    const isNone = p.prize_type === 'none'
    const swatch = isNone
      ? { fill: '#f3f4f6', text: '#6b7280' }
      : idx === 0
        ? { fill: '#0f766e', text: '#ffffff' }
        : palette[idx % palette.length]

    const maxChars = n > 8 ? 6 : 8
    const shortName = p.name.length > maxChars ? `${p.name.slice(0, maxChars - 1)}…` : p.name

    return {
      id: p.id,
      path,
      fill: swatch.fill,
      textColor: swatch.text,
      labelX: Number(labelX.toFixed(2)),
      labelY: Number(labelY.toFixed(2)),
      textAngle,
      shortName
    }
  })
})
</script>

<style scoped>
.lottery-wheel {
  position: relative;
  width: min(100%, 16rem);
  aspect-ratio: 1;
  margin-inline: auto;
  border-radius: 50%;
  background: linear-gradient(145deg, #ffffff, #cbd5e1 60%, #f8fafc);
  box-shadow: 0 12px 30px rgba(15, 23, 42, 0.16);
}
.lottery-disc {
  position: absolute;
  inset: 3.5%;
  overflow: hidden;
  border-radius: 50%;
  border: 2px solid #0f766e;
}
.lottery-disc.spinning {
  transition: transform 3.1s cubic-bezier(0.14, 0.65, 0.12, 1);
}
@media (prefers-reduced-motion: reduce) {
  .lottery-disc.spinning {
    transition: none;
  }
}
.lottery-hub {
  position: absolute;
  inset: 39%;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 50%;
  background: #0f172a;
  color: #ffffff;
  border: 3px solid #f1f5f9;
  box-shadow: 0 4px 10px rgba(15, 23, 42, 0.25);
}
.lottery-pointer {
  position: absolute;
  width: 11%;
  left: 44.5%;
  top: -3.5%;
  filter: drop-shadow(0 2px 3px rgba(15, 23, 42, 0.3));
}
</style>
