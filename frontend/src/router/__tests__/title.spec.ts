import { describe, expect, it, vi } from 'vitest'
import { PURCHASE_ROUTE_NAME, resolveDocumentTitle, resolveRouteDocumentTitle, resolveRouteMetaKeys } from '@/router/title'

// 语言包在测试环境是懒加载的，这里只提供本文件用到的几个 key，其余原样返回 key（触发 meta.title 回退）。
vi.mock('@/i18n', () => {
  const messages: Record<string, string> = {
    'nav.rechargeRedeem': '充值兑换',
    'nav.subscribeRedeem': '订阅兑换',
    'nav.recharge': '充值',
    'nav.subscribe': '订阅',
    'nav.buySubscription': '充值/订阅',
  }
  return { i18n: { global: { t: (key: string) => messages[key] ?? key } } }
})

describe('resolveDocumentTitle', () => {
  it('路由存在标题时，使用“路由标题 - 站点名”格式', () => {
    expect(resolveDocumentTitle('Usage Records', 'My Site')).toBe('Usage Records - My Site')
  })

  it('路由无标题时，回退到站点名', () => {
    expect(resolveDocumentTitle(undefined, 'My Site')).toBe('My Site')
  })

  it('站点名为空时，回退默认站点名', () => {
    expect(resolveDocumentTitle('Dashboard', '')).toBe('Dashboard - Sub2API')
    expect(resolveDocumentTitle(undefined, '   ')).toBe('Sub2API')
  })

  it('站点名变更时仅影响后续路由标题计算', () => {
    const before = resolveDocumentTitle('Admin Dashboard', 'Alpha')
    const after = resolveDocumentTitle('Admin Dashboard', 'Beta')

    expect(before).toBe('Admin Dashboard - Alpha')
    expect(after).toBe('Admin Dashboard - Beta')
  })
})

describe('resolveRouteDocumentTitle', () => {
  it('自定义页面菜单加载后，使用菜单名称作为标题', () => {
    const route = {
      name: 'CustomPage',
      params: { id: 'scheduler' },
      meta: {
        title: 'Custom Page'
      }
    }

    expect(resolveRouteDocumentTitle(route, 'EzouAPI')).toBe('Custom Page - EzouAPI')
    expect(resolveRouteDocumentTitle(route, 'EzouAPI', [
      {
        id: 'scheduler',
        label: '账号调度器',
        icon_svg: '',
        url: 'https://example.com',
        visibility: 'admin',
        sort_order: 0
      }
    ])).toBe('账号调度器 - EzouAPI')
  })
})

describe('resolveRouteMetaKeys', () => {
  const purchaseRoute = {
    name: PURCHASE_ROUTE_NAME,
    meta: { titleKey: 'nav.rechargeRedeem', descriptionKey: 'purchase.rechargeRedeemDescription' }
  }

  it('默认（充值 & 订阅或仅充值）使用充值兑换标题与描述', () => {
    expect(resolveRouteMetaKeys(purchaseRoute)).toEqual({
      titleKey: 'nav.rechargeRedeem',
      descriptionKey: 'purchase.rechargeRedeemDescription'
    })
    expect(resolveRouteMetaKeys(purchaseRoute, { billingMode: 'recharge_and_subscription' })).toEqual({
      titleKey: 'nav.rechargeRedeem',
      descriptionKey: 'purchase.rechargeRedeemDescription'
    })
    expect(resolveRouteMetaKeys(purchaseRoute, { billingMode: 'recharge_only' })).toEqual({
      titleKey: 'nav.rechargeRedeem',
      descriptionKey: 'purchase.rechargeRedeemDescription'
    })
  })

  it('仅订阅时 /purchase 切换为订阅兑换文案', () => {
    expect(resolveRouteMetaKeys(purchaseRoute, { billingMode: 'subscription_only' })).toEqual({
      titleKey: 'nav.subscribeRedeem',
      descriptionKey: 'purchase.subscriptionRedeemDescription'
    })
  })

  it('站点类型不影响其他路由', () => {
    const route = { name: 'Subscriptions', meta: { titleKey: 'userSubscriptions.title' } }
    expect(resolveRouteMetaKeys(route, { billingMode: 'recharge_only' })).toEqual({
      titleKey: 'userSubscriptions.title',
      descriptionKey: undefined
    })
  })
})

describe('resolveRouteDocumentTitle 站点类型', () => {
  const purchaseRoute = {
    name: PURCHASE_ROUTE_NAME,
    params: {},
    meta: { title: 'Recharge & Redeem', titleKey: 'nav.rechargeRedeem' }
  }

  it('仅充值与默认模式下 document.title 显示「充值兑换」', () => {
    expect(resolveRouteDocumentTitle(purchaseRoute, 'EzouAPI', [], { billingMode: 'recharge_only' })).toBe('充值兑换 - EzouAPI')
    expect(resolveRouteDocumentTitle(purchaseRoute, 'EzouAPI', [], { billingMode: 'recharge_and_subscription' })).toBe('充值兑换 - EzouAPI')
  })

  it('仅订阅时 document.title 显示「订阅兑换」', () => {
    const title = resolveRouteDocumentTitle(purchaseRoute, 'EzouAPI', [], { billingMode: 'subscription_only' })
    expect(title).toBe('订阅兑换 - EzouAPI')
  })
})
