<template>
  <div class="wheel" role="img" :aria-label="t('checkin.wheel') + ': ' + labels.join(', ')">
    <div class="disc" :class="{ spinning: rotation >= 360 }" :style="{ transform: `rotate(${rotation}deg)` }">
      <svg class="absolute inset-0" viewBox="0 0 300 300" aria-hidden="true">
        <path
          v-for="(color, index) in colors"
          :key="color"
          :transform="`rotate(${index * 72} 150 150)`"
          d="M150 150 L61.83 28.65 A150 150 0 0 1 238.17 28.65 Z"
          :fill="color" stroke="#fbffff" stroke-width="1.5"
        />
        <circle
          v-for="(_, index) in colors"
          :key="index"
          :transform="`rotate(${index * 72} 150 150)`"
          cx="66.5" cy="35" r="3.5" fill="#62968a" stroke="#fff" stroke-width="1.5"
        />
      </svg>
      <span
        v-for="(label, index) in labels"
        :key="label"
        class="prize"
        :class="{ jackpot: index === labels.length - 1 }"
        :style="prizeStyle(index)"
      >{{ label }}</span>
    </div>
    <div class="hub">
      <Icon v-if="claimed" name="check" size="xl" :stroke-width="2" />
      <Icon v-else name="gift" size="xl" />
    </div>
    <svg class="pointer" viewBox="0 0 32 40" aria-hidden="true">
      <path d="M16 38C13 38 2 22 2 16a14 14 0 1 1 28 0c0 6-11 22-14 22Z" fill="#ffc575" stroke="#fff4de" stroke-width="2" />
      <circle cx="16" cy="16" r="5.5" fill="#694422" />
    </svg>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'

const props = defineProps<{ labels: string[]; rotation: number; claimed: boolean }>()
const { t } = useI18n()
const colors = ['#f5faf7', '#c6ebe0', '#e0f2ec', '#99d8c9', '#116256']

// Keep the amounts horizontal while the five equal sectors turn under the pointer.
function prizeStyle(index: number) {
  const angle = index * 2 * Math.PI / 5
  return {
    left: `${50 + 33 * Math.sin(angle)}%`,
    top: `${50 - 33 * Math.cos(angle)}%`,
    transform: `translate(-50%, -50%) rotate(${-props.rotation}deg)`
  }
}
</script>

<style scoped>
.wheel {
  --rim: #e7f3f0;
  position: relative;
  width: min(100%, 19rem);
  aspect-ratio: 1;
  container-type: inline-size;
  color: #173d37;
  border-radius: 50%;
  border: 1px solid #ffffff91;
  background: linear-gradient(145deg, #fff, #b3cbc5 55%, #f7ffff);
  box-shadow: 0 18px 40px #07181355, 0 0 0 8px #ffffff10, 0 0 0 9px #ffffff25;
}
.disc {
  position: absolute;
  inset: 3.5%;
  overflow: hidden;
  border-radius: 50%;
  outline: 2px solid #87ada5;
  background: var(--rim);
}
.prize {
  position: absolute;
  white-space: nowrap;
  font-size: 4.25cqi;
  font-weight: 700;
  letter-spacing: -.025em;
}
.jackpot { color: white; font-size: 5.5cqi; }
.hub {
  @apply absolute inset-[39%] flex items-center justify-center rounded-full bg-gray-950 text-white;
  border: 1.4cqi solid var(--rim);
  box-shadow: 0 3px 9px #06231e38;
}
.hub svg { width: 10cqi; height: 10cqi; }
.pointer {
  position: absolute;
  width: 10%;
  left: 45%;
  top: -3%;
  filter: drop-shadow(0 3px 2px #081a1833);
}
@media (prefers-reduced-motion: no-preference) {
  .disc.spinning, .spinning .prize { transition: transform 3.2s cubic-bezier(.14, .65, .12, 1); }
}
</style>
