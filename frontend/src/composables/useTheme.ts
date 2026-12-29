import { nextTick, ref } from 'vue'

// main.ts applies the saved or system theme before the first component mounts.
const isDark = ref(false)

function applyTheme() {
  isDark.value = !isDark.value
  document.documentElement.classList.toggle('dark', isDark.value)
  try {
    localStorage.setItem('theme', isDark.value ? 'dark' : 'light')
  } catch {
    // Private browsing may only allow the change for the current page.
  }
}

function toggleTheme() {
  if (!document.startViewTransition || window.matchMedia?.('(prefers-reduced-motion: reduce)').matches) {
    applyTheme()
    return
  }

  const root = document.documentElement
  if (root.classList.contains('theme-switching')) return
  root.classList.add('theme-switching')
  const transition = document.startViewTransition(async () => {
    applyTheme()
    await nextTick()
  })
  transition.ready.catch(() => {
    // The browser can skip the transition if the tab is hidden.
  })
  transition.finished.finally(() => root.classList.remove('theme-switching'))
}

export function useTheme() {
  isDark.value = document.documentElement.classList.contains('dark')
  return { isDark, toggleTheme }
}
