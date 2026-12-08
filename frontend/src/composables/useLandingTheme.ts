import { ref } from 'vue'

/**
 * 落地页 / 认证页的亮暗主题，与全站控制台共享 localStorage 'theme' 与 <html>.dark：
 * - 若访客已手动选择过主题，则沿用该选择；
 * - 未选择时默认浅色模式（纯净黑白方案在浅色下清爽克制，深色同样无缝衔接）。
 */
const landingDark = ref(false)

function readLandingTheme(): boolean {
  try {
    const saved = localStorage.getItem('theme')
    if (saved === 'dark') return true
    if (saved === 'light') return false
    return document.documentElement.classList.contains('dark')
  } catch {
    return false
  }
}

export function useLandingTheme() {
  landingDark.value = readLandingTheme()
  document.documentElement.classList.toggle('dark', landingDark.value)

  function toggleLandingTheme() {
    landingDark.value = !landingDark.value
    try {
      localStorage.setItem('theme', landingDark.value ? 'dark' : 'light')
    } catch {
      // 隐私模式等无法写入时仅本次生效
    }
    document.documentElement.classList.toggle('dark', landingDark.value)
  }

  return { landingDark, toggleLandingTheme }
}
