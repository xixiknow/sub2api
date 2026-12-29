import { onMounted, onUnmounted, ref } from 'vue'

export const modelColors = [
  '#188579', '#5a798d', '#dda65d', '#9dbfb5', '#a57993', '#7383c6',
  '#9eae68', '#ce7250', '#9374bc', '#4badae', '#ce7889', '#67716d'
]

// Chart.js reads resolved colors and does not follow Tailwind's dark: classes.
export function useChartDarkMode() {
  const root = document.documentElement
  const dark = ref(root.classList.contains('dark'))
  const observer = new MutationObserver(() => { dark.value = root.classList.contains('dark') })
  onMounted(() => observer.observe(root, { attributes: true, attributeFilter: ['class'] }))
  onUnmounted(() => observer.disconnect())
  return dark
}
