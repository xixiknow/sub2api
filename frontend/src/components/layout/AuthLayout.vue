<template>
  <div class="auth-mono min-h-screen bg-terra-bg text-terra-ink dark:bg-dark-950 dark:text-dark-50" :class="{ dark: landingDark }">
    <div class="grid min-h-screen lg:grid-cols-2">
      <aside v-if="splitLayout" class="auth-visual flex flex-col overflow-hidden border-r border-terra-line px-12 pt-12 dark:border-dark-700 xl:px-16 xl:pt-16">
        <router-link to="/home" class="inline-flex max-w-full items-center gap-2.5 self-start">
          <img :src="siteLogo || '/logo.svg'" alt="" class="h-9 w-9 shrink-0 object-contain" />
          <span class="brand-name truncate">{{ siteName }}</span>
        </router-link>
        <div v-if="!hideIntro" class="mt-[10vh]">
          <h2 class="whitespace-pre-line text-[clamp(36px,3.6vw,64px)] font-bold leading-[1.18] tracking-tight">
            {{ t('home.mono.authTitle') }}
          </h2>
          <p class="mt-4 max-w-md leading-7 text-terra-muted dark:text-dark-100">
            {{ t('home.mono.authDesc') }}
          </p>
        </div>
        <RidgeLandscape class="auth-landscape -mx-12 xl:-mx-16" :dark="landingDark" />
      </aside>

      <div class="auth-stage relative isolate flex min-h-screen flex-col justify-between bg-terra-bg px-5 py-6 dark:bg-[#1b2028] sm:px-10 sm:py-8">
        <RidgeLandscape v-if="!splitLayout" class="auth-backdrop" :dark="landingDark" />
        <!-- Top Navigation -->
        <header class="flex items-center justify-between gap-3">
          <router-link to="/home" class="inline-flex min-w-0 items-center gap-2 lg:invisible">
            <img :src="siteLogo || '/logo.svg'" alt="" class="h-8 w-8 shrink-0 object-contain" />
            <span class="brand-name truncate">{{ siteName }}</span>
          </router-link>

          <div class="flex shrink-0 items-center gap-2">
            <LocaleSwitcher />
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
              class="hidden h-8 sm:inline-flex items-center gap-1.5 rounded-md border border-terra-line bg-terra-elevated px-3 text-[13px] font-medium text-terra-muted transition-colors hover:bg-terra-surface hover:text-terra-ink dark:border-dark-700 dark:bg-dark-900 dark:text-dark-300 dark:hover:bg-dark-800 dark:hover:text-white"
            >
              <Icon name="arrowLeft" size="xs" :stroke-width="2" />
              <span>{{ t('home.star.auth.backHome') }}</span>
            </router-link>
          </div>
        </header>

        <main class="auth-form mx-auto mb-10 mt-24 w-full max-w-[400px] sm:mt-10">
          <div class="auth-card">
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
import { computed, onMounted } from 'vue'
import { useMediaQuery } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores'
import { sanitizeUrl } from '@/utils/url'
import Icon from '@/components/icons/Icon.vue'
import RidgeLandscape from '@/components/home/RidgeLandscape.vue'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import { useTheme } from '@/composables/useTheme'

defineProps<{ hideIntro?: boolean }>()

const { t } = useI18n()
const appStore = useAppStore()
const { isDark: landingDark, toggleTheme: toggleLandingTheme } = useTheme()
const splitLayout = useMediaQuery('(min-width: 1024px)')

const siteName = computed(() => appStore.siteName)
const siteLogo = computed(() => sanitizeUrl(appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true }))
const currentYear = computed(() => new Date().getFullYear())

onMounted(() => {
  appStore.fetchPublicSettings()
})
</script>

<style scoped>
.auth-visual { background: #fafafa; }

.auth-stage { --paper: 250 250 249; }
.dark .auth-stage { --paper: 27 32 40; }

.auth-backdrop {
  position: absolute;
  inset: 0;
  z-index: -1;
  --sky-x: 83%;
  --sky-y: clamp(112px, 24%, 260px);
  --sky-size: clamp(52px, 8.5vw, 82px);
  /* Crop wide artwork to the actual page height, including long forms. */
  container-type: size;
  --ridge-fit: max(100%, 142cqh) 76%;
  --sky-fade: linear-gradient(transparent 24%, #000 53%);
  background: linear-gradient(160deg, #fff 6%, #faf9f6 44%, #f4f4f3);
}

.dark .auth-backdrop {
  background: linear-gradient(155deg, #1b2028 9%, #303b4b 53%, #151c26);
}

/* Keep the form and copyright legible while leaving the edges of the ridge clear. */
.auth-backdrop::after {
  content: '';
  position: absolute;
  inset: 0;
  background:
    radial-gradient(ellipse 325px 49% at 50% 55%, rgb(var(--paper) / .97) 25%, rgb(var(--paper) / .85) 58%, transparent),
    linear-gradient(transparent 79%, rgb(var(--paper) / .96) 98%);
}

@media (width < 640px) {
  .auth-backdrop {
    --sky-y: clamp(98px, 14svh, 120px);
    --sky-size: clamp(44px, 12vw, 58px);
    --ridge-fit: max(120%, 106cqh) 58%;
    --sky-fade: linear-gradient(transparent 42%, #000 67%);
  }

  .auth-backdrop::after {
    background: linear-gradient(transparent 86%, rgb(var(--paper) / .98) 97%);
  }

  .auth-form {
    position: relative;
    isolation: isolate;
  }

  /* Anchor the haze to the last field/link, not to a viewport percentage. */
  .auth-form::before {
    content: '';
    position: absolute;
    z-index: -1;
    pointer-events: none;
    inset: -2rem -.75rem -2.5rem;
    border-radius: 35% / 12%;
    background: linear-gradient(transparent, rgb(var(--paper) / .78) 45%, rgb(var(--paper) / .97));
    filter: blur(1.35rem);
  }
}

.auth-landscape {
  position: relative;
  flex: 1 0 280px;
  container-type: size;
  /* Keep the entire sky in view even when the form is short. */
  --ridge-fit: max(100%, 213.33cqh) 100%;
  --sky-fade: linear-gradient(transparent, #000 37%);
  --sky-size: clamp(52px, min(5.7vw, 18cqh), 100px);
  --sky-x: 57%;
  --sky-y: 22%;
}
.dark .auth-visual {
  background: linear-gradient(160deg, #202631 8%, #495769 47%, #9aa9b9 68%, #303946);
}

.dark .auth-landscape {
  --sky-fade: linear-gradient(transparent, #000 25%);
}

.auth-card :deep(.input),
.auth-card :deep(.btn-primary),
.auth-card :deep(.btn-secondary) {
  min-height: 46px;
  border-radius: 10px;
}

.auth-mono :deep(a.text-primary-600) { text-underline-offset: 3px; }

@media (max-width: 640px) {
  .auth-card :deep(input.input) { font-size: 16px; }
}
</style>
