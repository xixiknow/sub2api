<template>
  <span class="sky" :class="'sky-' + variant" aria-hidden="true">
    <span class="sky-light">
      <span class="orb"></span>
    </span>
  </span>
</template>

<script setup lang="ts">
withDefaults(defineProps<{ variant?: 'landscape' | 'header' | 'metric' }>(), {
  variant: 'landscape'
})
</script>

<style scoped>
.sky {
  pointer-events: none;
  user-select: none;
  position: absolute;
  inset: 0;
}

.sky-light {
  --glow: #ffc47b54;
  --beam: #ffcf8838;
  --veil: .48;
  position: absolute;
  left: var(--sky-x, 67%);
  top: var(--sky-y, 21%);
  translate: -50% -50%;
  font-size: var(--sky-size, clamp(68px, 7.1vw, 116px));
  width: 1em;
  height: 1em;
}

.dark .sky-light {
  --glow: #accfff47;
  --beam: #dcefff36;
  --veil: .33;
}

.orb {
  position: absolute;
  inset: 0;
  border-radius: 50%;
  filter: drop-shadow(0 0 .36em #ffc17065) drop-shadow(0 0 .95em #ffb66255);
}

.orb::before,
.orb::after {
  content: '';
  position: absolute;
  inset: 0;
  border-radius: inherit;
}

.orb::before {
  background: linear-gradient(165deg, #edaa63, #ffc986 54%, #ffe7bb 98%);
  box-shadow: inset 0 -.09em .22em #fff7d963;
}

/* The unlit side is transparent so the crescent keeps the actual sky behind it. */
.orb::after {
  background: linear-gradient(140deg, #e4f0ff, #fff 65%, #d4e5fc);
  mask-image: radial-gradient(circle .43em at 69% 32%, transparent 98%, black 100%);
  opacity: 0;
  transform: translateY(.16em) scale(.82);
}

.dark .orb {
  filter: drop-shadow(0 0 .24em #d0e8ff9c) drop-shadow(0 0 .66em #9ec9ff80);
}

.dark .orb::before {
  opacity: 0;
  transform: translateY(.26em) scale(.9);
}

.dark .orb::after {
  opacity: 1;
  transform: translateY(-.12em) scale(.88);
}

@media (prefers-reduced-motion: no-preference) {
  .orb,
  .orb::before,
  .orb::after {
    transition: opacity .34s ease, transform .62s cubic-bezier(.19, .73, .24, 1), filter .5s ease;
  }

  /* The veil and the light share a clock: the light softens as the cloud crosses. */
  .sky-light::before,
  .sky-light::after {
    content: '';
    position: absolute;
    animation: sky-light var(--pass-time, 15s) ease-in-out var(--pass-offset, -5s) infinite alternate;
  }

  .sky-light::before {
    inset: -1.3em -2.6em -3.2em;
    background: radial-gradient(ellipse 47% 31% at 50% 33%, var(--glow), transparent);
    transform-origin: 50% 33%;
  }

  .sky-landscape .sky-light::before {
    background:
      radial-gradient(ellipse 48% 32% at 50% 33%, var(--glow), transparent),
      conic-gradient(at 50% 33%, transparent 140deg, var(--beam) 155deg, transparent 171deg,
        var(--beam) 193deg, transparent 201deg, var(--beam) 216deg, transparent 234deg);
    mask-image: radial-gradient(ellipse 50% 65% at 50% 33%, black 18%, transparent);
  }

  .sky-light::after {
    width: 5.6em;
    height: .84em;
    top: 34%;
    left: -2.3em;
    background: linear-gradient(174deg, #c9b9a0 9%, #fffdf6 43%, #fff 55%, #c3c0b9 82%);
    mask: url('/brand/ridge-mist.webp') center / 100% 100% no-repeat;
    translate: calc(var(--wind-x, 0) * .8em) calc(var(--wind-y, 0) * .32em);
    transition: translate 1.4s ease-out;
    animation-name: sky-veil;
  }

  .dark .sky-light::after {
    background: linear-gradient(174deg, #a7bdd8, #f0f7ff 37%, #8ca1bb 64%, #52647f);
  }

  @keyframes sky-veil {
    from { transform: translate(-54%, 16%); opacity: .08; }
    50% { opacity: var(--veil); }
    to { transform: translate(54%, -10%); opacity: .12; }
  }

  @keyframes sky-light {
    from { transform: rotate(-4deg); opacity: .94; }
    50% { transform: scale(.84); opacity: .24; }
    to { transform: rotate(5deg); opacity: 1; }
  }
}

/* The miniature panorama uses only spare space between the two navigation groups. */
.sky-header {
  position: relative;
  inset: auto;
  align-self: stretch;
  flex: 1 1 0%;
  min-width: 0;
  overflow: hidden;
  container-type: inline-size;
  --pass-time: 21s;
  --pass-offset: -8s;
  --sky-x: 51%;
  --sky-y: 40%;
  --sky-size: clamp(18px, 14cqw, 29px);
}

.sky-header::after {
  content: '';
  position: absolute;
  inset: 0;
  margin-inline: auto;
  max-width: 480px;
  background: url('/brand/ridge-horizon.webp') center bottom / max(100%, 195px) 100% no-repeat;
  mask-image: linear-gradient(90deg, transparent 6%, black 30%, black 66%, transparent 84%),
    linear-gradient(transparent 37%, black 65%);
  -webkit-mask-composite: source-in;
  mask-composite: intersect;
  opacity: .45;
}

.dark .sky-header::after {
  filter: invert(1);
  opacity: .35;
}

@container (width < 48px) {
  .sky-header .sky-light { display: none; }
}

.sky-metric {
  z-index: -2;
  --pass-time: 17s;
  --pass-offset: -11s;
  --sky-x: 60%;
  --sky-y: 22%;
  --sky-size: clamp(16px, 1.45vw, 23px);
}
</style>
