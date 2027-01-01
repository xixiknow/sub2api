import { describe, expect, it } from 'vitest'
import { baseCompile } from '@intlify/message-compiler'
import { createI18n } from 'vue-i18n'

import enGiftWallet from '../locales/en/giftWallet'
import zhGiftWallet from '../locales/zh/giftWallet'

function collectLeaves(obj: unknown, prefix = ''): Array<{ key: string; value: string }> {
  if (typeof obj === 'string') {
    return [{ key: prefix, value: obj }]
  }
  if (!obj || typeof obj !== 'object' || Array.isArray(obj)) {
    return []
  }
  return Object.entries(obj as Record<string, unknown>).flatMap(([k, v]) =>
    collectLeaves(v, prefix ? `${prefix}.${k}` : k)
  )
}

describe('giftWallet i18n message syntax', () => {
  it('compiles every zh and en giftWallet message without vue-i18n syntax errors', () => {
    const errors: string[] = []
    for (const [locale, tree] of Object.entries({ zh: zhGiftWallet, en: enGiftWallet })) {
      for (const { key, value } of collectLeaves(tree)) {
        baseCompile(value, {
          onError: (err) => {
            errors.push(`${locale}.${key}: code=${err.code} ${err.message}`)
          }
        })
      }
    }
    expect(errors).toEqual([])
  })

  it('renders literal @ and | characters cleanly in lottery pool hints', () => {
    const i18n = createI18n({
      legacy: false,
      locale: 'zh',
      messages: { zh: zhGiftWallet, en: enGiftWallet }
    })
    expect(i18n.global.t('giftWallet.lottery.importPoolTitle')).toContain('"备注 | 凭证内容"')
    expect(i18n.global.t('giftWallet.lottery.fields.accountLinesPlaceholder')).toContain('user1@mail.com')
    expect(i18n.global.t('giftWallet.lottery.fields.accountLinesPlaceholder')).toContain(' | ')

    i18n.global.locale.value = 'en'
    expect(i18n.global.t('giftWallet.lottery.importPoolTitle')).toContain('"Label | Payload"')
    expect(i18n.global.t('giftWallet.lottery.fields.accountLinesPlaceholder')).toContain('user1@mail.com')
    expect(i18n.global.t('giftWallet.lottery.fields.accountLinesPlaceholder')).toContain(' | ')
  })
})
