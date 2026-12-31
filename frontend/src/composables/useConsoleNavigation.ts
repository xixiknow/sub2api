import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { FeatureFlags, isFeatureFlagEnabled as enabled } from '@/utils/featureFlags'
import { useBatchImageAccess } from './useBatchImageAccess'

type SectionId = 'overview' | 'keys' | 'usage' | 'models' | 'studio' | 'billing' | 'benefits'

interface Page {
  path: string
  label: string
  to?: string
  visible?: boolean
}

interface Section {
  id: SectionId
  label: string
  pages: Page[]
}

// The sidebar and the secondary links must agree on both visibility and the
// landing page, including when the user's batch-image access resolves late.
export function useConsoleNavigation() {
  const route = useRoute()
  const auth = useAuthStore()
  const { t } = useI18n()
  const { canUseBatchImage } = useBatchImageAccess()
  const sections = computed(() => {
    if (auth.isAdmin) return []
    const full = !auth.isSimpleMode
    const items: Section[] = [
      { id: 'overview', label: t('userConsole.overview'), pages: [
        { path: '/dashboard', label: t('userConsole.overview') },
      ] },
      { id: 'keys', label: t('nav.apiKeys'), pages: [
        { path: '/keys', label: t('nav.apiKeys') },
      ] },
      { id: 'usage', label: t('userConsole.usage'), pages: [
        { path: '/usage', label: t('userConsole.usage'), visible: full },
      ] },
      { id: 'models', label: t('userConsole.models'), pages: [
        { path: '/model-plaza', to: '/model-plaza?embedded=1', label: t('nav.modelPlaza'), visible: enabled(FeatureFlags.modelPlaza) },
        { path: '/available-channels', label: t('nav.availableChannels'), visible: full && enabled(FeatureFlags.availableChannels) },
        { path: '/monitor', label: t('nav.channelStatus'), visible: enabled(FeatureFlags.channelMonitor) },
      ] },
      { id: 'studio', label: t('userConsole.studio'), pages: [
        { path: '/image-workbench', label: t('userConsole.generate'), visible: full && enabled(FeatureFlags.imageWorkbench) },
        { path: '/batch-image', label: t('nav.batchImage'), visible: full && canUseBatchImage.value },
        { path: '/image-workbench/history', label: t('userConsole.history'), visible: full && enabled(FeatureFlags.imageWorkbench) },
      ] },
      { id: 'billing', label: t('userConsole.billing'), pages: [
        { path: '/purchase', label: t('userConsole.wallet'), visible: full },
        { path: '/gift-wallet', label: t('giftWallet.title'), visible: full && enabled(FeatureFlags.giftWallet) },
        { path: '/subscriptions', label: t('nav.mySubscriptions'), visible: full && enabled(FeatureFlags.subscription) },
        { path: '/purchase/activity', label: t('userConsole.records'), visible: full },
      ] },
      { id: 'benefits', label: t('userConsole.benefits'), pages: [
        { path: '/checkin', label: t('checkin.title'), visible: full && enabled(FeatureFlags.checkin) },
        { path: '/lottery', label: t('nav.lottery'), visible: full && enabled(FeatureFlags.giftWallet) && enabled(FeatureFlags.activeLottery) },
        { path: '/affiliate', label: t('nav.affiliate'), visible: full && enabled(FeatureFlags.affiliate) },
        { path: '/rewards/history', label: t('userConsole.rewardsHistory'), visible: full && (enabled(FeatureFlags.checkin) || enabled(FeatureFlags.affiliate)) },
      ] },
    ]
    return items.map(section => ({
      ...section,
      pages: section.pages.filter(page => page.visible !== false),
    })).filter(section => section.pages.length > 0)
  })

  const currentPath = computed(() => route.path === '/docs/batch-image' ? '/batch-image' : route.path)
  const currentSection = computed(() =>
    sections.value.find(section => section.pages.some(page => page.path === currentPath.value))
  )
  return { sections, currentSection, currentPath }
}
