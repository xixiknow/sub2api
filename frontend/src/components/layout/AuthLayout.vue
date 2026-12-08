<template>
  <div class="auth-mono min-h-screen bg-terra-bg text-terra-ink dark:bg-dark-950 dark:text-dark-50" :class="{ dark: landingDark }">
    <div class="grid min-h-screen lg:grid-cols-[1.12fr_0.88fr]">
      <!-- Left: Theme-Adaptive Full-Height Kinetic Monochrome Brand Panel -->
      <aside class="auth-visual relative hidden flex-col justify-between overflow-hidden border-r border-terra-line bg-terra-surface p-10 dark:border-dark-600/80 dark:bg-dark-900 lg:flex xl:p-14">
        <KineticFabricCanvas :dark="landingDark" :reduced-motion="reducedMotion" :hub-x="0.54" :hub-y="0.44" />
        <div class="auth-feather pointer-events-none absolute inset-0" aria-hidden="true"></div>

        <!-- Top Brand -->
        <div class="relative z-10">
          <router-link to="/home" class="inline-flex items-center gap-2.5">
            <span class="flex h-8 w-8 shrink-0 items-center justify-center overflow-hidden rounded-md border border-terra-line bg-terra-elevated p-1 dark:border-dark-700 dark:bg-dark-800">
              <img :src="siteLogo || '/logo.svg'" alt="Logo" class="h-full w-full object-contain" />
            </span>
            <span class="truncate text-[15px] font-semibold tracking-tight text-terra-ink dark:text-white">{{ siteName }}</span>
          </router-link>
        </div>

        <!-- Center Editorial Statement -->
        <div class="relative z-10 max-w-lg">
          <div class="font-mono text-xs uppercase tracking-[0.08em] text-terra-muted dark:text-dark-400">
            {{ t('home.mono.kicker') }}
          </div>
          <h2 class="mt-4 whitespace-pre-line text-4xl font-semibold leading-[1.14] tracking-[-0.03em] text-terra-ink dark:text-white xl:text-[44px]">
            {{ t('home.mono.authTitle') }}
          </h2>
          <p class="mt-5 text-[15px] leading-[1.8] text-terra-muted dark:text-dark-300">
            {{ t('home.mono.authDesc') }}
          </p>
        </div>

        <!-- Bottom Quiet Telemetry Specs -->
        <div class="relative z-10 flex flex-wrap items-center gap-x-6 gap-y-2 font-mono text-xs text-terra-muted dark:text-dark-400">
          <span>{{ t('home.mono.authSpec1') }}</span>
          <span>{{ t('home.mono.authSpec2') }}</span>
          <span>{{ t('home.mono.authSpec3') }}</span>
        </div>
      </aside>

      <!-- Right: Clean Monochrome Form Area -->
      <div class="flex min-h-screen flex-col justify-between bg-terra-bg px-5 py-6 dark:bg-dark-950 sm:px-10 sm:py-8">
        <!-- Top Navigation -->
        <header class="flex items-center justify-between gap-3">
          <router-link to="/home" class="inline-flex items-center gap-2.5 lg:invisible">
            <span class="flex h-8 w-8 shrink-0 items-center justify-center overflow-hidden rounded-md border border-terra-line bg-terra-elevated p-1 dark:border-dark-700 dark:bg-dark-800">
              <img :src="siteLogo || '/logo.svg'" alt="Logo" class="h-full w-full object-contain" />
            </span>
            <span class="truncate text-[15px] font-semibold tracking-tight text-terra-ink dark:text-white">{{ siteName }}</span>
          </router-link>

          <div class="flex items-center gap-2">
            <button
              type="button"
              class="inline-flex h-8 w-8 items-center justify-center rounded-md border border-terra-line bg-terra-elevated text-terra-muted transition-colors hover:bg-terra-surface hover:text-terra-ink dark:border-dark-700 dark:bg-dark-900 dark:text-dark-300 dark:hover:bg-dark-800 dark:hover:text-white"
              :title="landingDark ? t('home.switchToLight') : t('home.switchToDark')"
              @click="toggleLandingTheme"
            >
              <Icon :name="landingDark ? 'sun' : 'moon'" size="sm" />
            </button>
            <router-link
              to="/home"
              class="inline-flex h-8 items-center gap-1.5 rounded-md border border-terra-line bg-terra-elevated px-3 text-[13px] font-medium text-terra-muted transition-colors hover:bg-terra-surface hover:text-terra-ink dark:border-dark-700 dark:bg-dark-900 dark:text-dark-300 dark:hover:bg-dark-800 dark:hover:text-white"
            >
              <Icon name="arrowLeft" size="xs" :stroke-width="2" />
              <span>{{ t('home.star.auth.backHome') }}</span>
            </router-link>
          </div>
        </header>

        <!-- Form Card -->
        <main class="mx-auto my-10 w-full max-w-[404px]">
          <div class="auth-card rounded-lg border border-terra-line bg-terra-elevated p-7 shadow-card dark:border-dark-600 dark:bg-dark-800 sm:p-8">
            <slot />
          </div>

          <div class="mt-6 text-center text-sm text-terra-muted dark:text-dark-300">
            <slot name="footer" />
          </div>
        </main>

        <!-- Footer Copyright -->
        <footer class="text-center text-xs text-terra-muted/80 dark:text-dark-400">
          &copy; {{ currentYear }} {{ siteName }}. {{ t('home.footer.allRightsReserved') }}
        </footer>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores'
import { sanitizeUrl } from '@/utils/url'
import Icon from '@/components/icons/Icon.vue'
import KineticFabricCanvas from '@/components/home/KineticFabricCanvas.vue'
import { useLandingTheme } from '@/composables/useLandingTheme'

const { t } = useI18n()
const appStore = useAppStore()
const { landingDark, toggleLandingTheme } = useLandingTheme()

const siteName = computed(() => appStore.siteName || 'Sub2API')
const siteLogo = computed(() => sanitizeUrl(appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true }))
const currentYear = computed(() => new Date().getFullYear())

const reducedMotion = ref(false)
let motionMediaQuery: MediaQueryList | null = null
const onMotionChange = (event: MediaQueryListEvent) => {
  reducedMotion.value = event.matches
}

onMounted(() => {
  if (typeof window !== 'undefined' && typeof window.matchMedia === 'function') {
    motionMediaQuery = window.matchMedia('(prefers-reduced-motion: reduce)')
    reducedMotion.value = Boolean(motionMediaQuery?.matches)
    if (typeof motionMediaQuery?.addEventListener === 'function') {
      motionMediaQuery.addEventListener('change', onMotionChange)
    }
  }
  appStore.fetchPublicSettings()
})

onBeforeUnmount(() => {
  if (motionMediaQuery && typeof motionMediaQuery.removeEventListener === 'function') {
    motionMediaQuery.removeEventListener('change', onMotionChange)
  }
})
</script>

<style scoped>
.auth-feather {
  background: linear-gradient(180deg, transparent 0%, transparent 62%, #f7f7f9 100%);
}

.auth-mono.dark .auth-feather {
  background: linear-gradient(180deg, transparent 0%, transparent 62%, #161a22 100%);
}

.auth-mono :deep(.input) {
  border-radius: 6px;
}

.auth-mono :deep(.btn-primary) {
  border-radius: 6px;
}

.auth-mono :deep(.btn-secondary) {
  border-radius: 6px;
}

.auth-mono :deep(a.text-primary-600) {
  text-underline-offset: 3px;
}
</style>
