<template>
  <div class="console-canvas min-h-screen bg-terra-surface text-terra-ink dark:bg-dark-950 dark:text-dark-100">
    <!-- Sidebar -->
    <AppSidebar />

    <!-- Main Content Area -->
    <div
      class="relative min-h-screen transition-all duration-300"
      :class="[sidebarCollapsed ? 'lg:ml-[72px]' : 'lg:ml-64']"
    >
      <!-- Header -->
      <AppHeader />

      <!-- Main Content -->
      <main class="relative min-w-0 p-4 md:p-6">
        <div class="relative z-10">
          <nav
            v-if="currentSection && currentSection.pages.length > 1"
            :aria-label="currentSection.label"
            class="mb-5 flex gap-x-5 overflow-x-auto border-b border-terra-line dark:border-dark-600"
          >
            <router-link
              v-for="page in currentSection.pages"
              :key="page.path"
              :to="page.to ?? page.path"
              class="shrink-0 border-b-2 px-0.5 pb-3 pt-1 text-sm transition-colors"
              :class="page.path === currentPath
                ? 'border-terra-ink font-semibold text-terra-ink dark:border-white dark:text-white'
                : 'border-transparent text-terra-muted hover:text-terra-ink dark:text-dark-300 dark:hover:text-white'"
            >
              {{ page.label }}
            </router-link>
          </nav>
          <slot />
        </div>
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import '@/styles/onboarding.css'
import { computed, onMounted } from 'vue'
import { useAppStore } from '@/stores'
import { useAuthStore } from '@/stores/auth'
import { useOnboardingTour } from '@/composables/useOnboardingTour'
import { useConsoleNavigation } from '@/composables/useConsoleNavigation'
import { useOnboardingStore } from '@/stores/onboarding'
import AppSidebar from './AppSidebar.vue'
import AppHeader from './AppHeader.vue'

const appStore = useAppStore()
const authStore = useAuthStore()
const { currentSection, currentPath } = useConsoleNavigation()
const sidebarCollapsed = computed(() => appStore.sidebarCollapsed)
const isAdmin = computed(() => authStore.user?.role === 'admin')

const { replayTour } = useOnboardingTour({
  storageKey: isAdmin.value ? 'admin_guide' : 'user_guide',
  autoStart: true
})

const onboardingStore = useOnboardingStore()

onMounted(() => {
  onboardingStore.setReplayCallback(replayTour)
})

defineExpose({ replayTour })
</script>

<style scoped>
.console-canvas {
  background-image: radial-gradient(ellipse 68% 320px at 58% top, #ffedcf75, transparent);
}

.dark .console-canvas {
  background-image: radial-gradient(ellipse 68% 340px at 58% top, #85baf82b, transparent);
}
</style>
