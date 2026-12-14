import assert from 'node:assert/strict'
import test from 'node:test'
import { resolveNavbarTemplate, STOREFRONT_TEMPLATES } from '../src/templates/templateNames.ts'

test('an explicit navbar selection stays fixed across all storefronts', () => {
  for (const storefront of STOREFRONT_TEMPLATES) {
    for (const navbar of STOREFRONT_TEMPLATES) {
      assert.equal(resolveNavbarTemplate(navbar, storefront), navbar)
    }
  }
})

test('follow mode, old configurations and unknown navbar values use the active storefront', () => {
  for (const storefront of STOREFRONT_TEMPLATES) {
    for (const value of ['', undefined, null, 'unknown', false, ['vault']]) {
      assert.equal(resolveNavbarTemplate(value, storefront), storefront)
    }
  }
})
