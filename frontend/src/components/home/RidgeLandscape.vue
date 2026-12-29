<template>
  <div ref="ridge" class="ridge" :class="{ blending }" aria-hidden="true">
    <div class="mountain far"></div>
    <DayNightSky />
    <div class="mist high"></div>
    <div class="mountain peak"></div>
    <div class="mist valley"></div>
    <div class="mountain near"></div>
    <div class="mist low"></div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useEventListener } from '@vueuse/core'
import DayNightSky from '@/components/common/DayNightSky.vue'

const props = defineProps<{ dark: boolean }>()
const blending = ref(false)
watch(() => props.dark, () => { blending.value = true }, { once: true })

const ridge = ref<HTMLElement | null>(null)
const interactive = window.matchMedia?.('(any-hover: hover) and (prefers-reduced-motion: no-preference)')
// The decorative background never intercepts links or form controls.
const area = computed(() => ridge.value?.parentElement)

function moveMist(event: PointerEvent) {
  const el = ridge.value
  if (!el || event.pointerType !== 'mouse' || !interactive?.matches) return

  const { left, top, width, height } = el.getBoundingClientRect()
  if (!width || !height) return
  const x = (event.clientX - left) / width - 0.5
  const y = (event.clientY - top) / height - 0.5
  el.style.setProperty('--wind-x', String(x))
  el.style.setProperty('--wind-y', String(Math.max(-0.5, y)))
}

function resetMist() {
  ridge.value?.style.removeProperty('--wind-x')
  ridge.value?.style.removeProperty('--wind-y')
}

useEventListener(area, 'pointermove', moveMist)
useEventListener(area, 'pointerleave', resetMist)
</script>

<style scoped>
.ridge {
  overflow: hidden;
  pointer-events: none;
  --mist-strength: 1;
}

.mountain,
.mountain::before {
  position: absolute;
  inset: 0;
  background-position: 78% bottom;
  background-size: var(--ridge-fit, 100% 100%);
  background-repeat: no-repeat;
}

.far {
  mask-image: var(--sky-fade, none);
  --day: url('/brand/ridge-far.webp');
  --night: url('/brand/ridge-night-far.webp');
  --dusk: 720ms;
  --dawn: 410ms;
}

.peak {
  --day: url('/brand/ridge-peak.webp');
  --night: url('/brand/ridge-night-peak.webp');
  --dusk: 540ms;
  --dawn: 540ms;
}

.near {
  --day: url('/brand/ridge-near.webp');
  --night: url('/brand/ridge-night-near.webp');
  --dusk: 340ms;
  --dawn: 680ms;
}

/* Only load the current landscape until the first theme change. */
.mountain { background-image: var(--day); }
.dark .mountain { background-image: var(--night); }
.dark .ridge { --mist-strength: .36; }

@media (prefers-reduced-motion: no-preference) {
  .dark .mountain { background-image: none; }
  .blending .mountain { background-image: var(--day); }

  .mountain::before {
    content: '';
    opacity: 0;
    transition: opacity var(--dawn) cubic-bezier(.2, .55, .25, 1);
  }

  .dark .mountain::before,
  .blending .mountain::before {
    background-image: var(--night);
  }

  .dark .mountain::before {
    opacity: 1;
    transition-duration: var(--dusk);
  }

  .mist {
    position: absolute;
    background: url('/brand/ridge-mist.webp') center / 100% 100% no-repeat;
    /* Pointer motion eases independently of the wind's continuous drift. */
    translate: calc(var(--wind-x, 0) * var(--reach)) calc(var(--wind-y, 0) * 17%);
    transition: translate 1.3s cubic-bezier(.17, .68, .28, 1);
    animation: drift 21s ease-in-out -7s infinite alternate;
  }

  .dark .mist {
    mask-image: linear-gradient(to right, transparent, #000 44%, #000 80%, transparent);
  }

  .dark .high { --mist-strength: .22; }

  .high {
    inset: 22% -7% 40% 22%;
    --reach: 8%;
    --density: .64;
  }

  .valley {
    inset: 41% -15% 9% 31%;
    --reach: 15%;
    --density: .54;
    animation-duration: 16s;
    animation-direction: alternate-reverse;
  }

  .low {
    inset: 63% -13% -9% 36%;
    --reach: 22%;
    --density: .29;
    transition-duration: .95s;
    animation-duration: 13s;
    animation-delay: -4s;
  }

  @keyframes drift {
    from { transform: translate(-21%, 12%); opacity: calc(.12 * var(--mist-strength)); }
    50% { opacity: calc(var(--density) * var(--mist-strength)); }
    to { transform: translate(21%, -12%); opacity: calc(.18 * var(--mist-strength)); }
  }
}
</style>
