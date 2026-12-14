import { afterEach, describe, expect, it, vi } from 'vitest'
import { createApp, h, nextTick, ref, type App } from 'vue'
import { parseNavbarAlignment, parseStorefrontTemplate, type StorefrontTemplate } from '@/utils/storefrontTemplates'
import SettingsNavbarStyle from './SettingsNavbarStyle.vue'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))

let app: App
const root = document.createElement('div')

function mount(rawNavbar?: string, rawAlignment?: unknown) {
  const storefront = ref<StorefrontTemplate>('vault')
  const navbar = ref(parseStorefrontTemplate(rawNavbar))
  const alignment = ref(parseNavbarAlignment(rawAlignment))
  app = createApp(() => h(SettingsNavbarStyle, {
    storefrontTemplate: storefront.value,
    modelValue: navbar.value,
    alignment: alignment.value,
    'onUpdate:modelValue': (value) => { navbar.value = value },
    'onUpdate:alignment': (value) => { alignment.value = value },
  }))
  document.body.appendChild(root)
  app.mount(root)
  const follow = root.querySelector<HTMLButtonElement>('#navbar-follow-storefront')!
  const selected = () => root.querySelector('[id^="navbar-style-"][role="radio"][aria-checked="true"]')?.getAttribute('value')
  return { storefront, navbar, alignment, follow, selected }
}

afterEach(() => {
  app.unmount()
  root.remove()
})

describe('navigation bar style', () => {
  it.each([undefined, '', 'unknown'])('follows the storefront for %s until the displayed style is selected', async (value) => {
    const { storefront, navbar, follow, selected } = mount(value)
    expect(selected()).toBe('vault')
    expect(follow.getAttribute('aria-checked')).toBe('true')
    storefront.value = 'atelier'
    await nextTick()
    expect(selected()).toBe('atelier')
    root.querySelector<HTMLLabelElement>('label[for="navbar-style-atelier"]')!.click()
    await nextTick()
    expect(navbar.value).toBe('atelier')
    expect(follow.getAttribute('aria-checked')).toBe('false')
    storefront.value = 'classic'
    await nextTick()
    expect(selected()).toBe('atelier')
  })

  it('loads a fixed style, supports direct selection, and restores matching on request', async () => {
    const { storefront, navbar, follow, selected } = mount('classic')
    expect(selected()).toBe('classic')
    expect(follow.getAttribute('aria-checked')).toBe('false')
    follow.click()
    await nextTick()
    expect(navbar.value).toBe('')
    expect(selected()).toBe('vault')
    follow.click()
    await nextTick()
    expect(navbar.value).toBe('vault')
    root.querySelector<HTMLButtonElement>('#navbar-style-atelier')!.click()
    await nextTick()
    expect(selected()).toBe('atelier')
    expect(storefront.value).toBe('vault')
  })

  it.each([undefined, '', 'invalid', false])('centers the desktop links for alignment %s', (value) => {
    mount(undefined, value)
    expect(root.querySelector('#navbar-alignment-center')?.getAttribute('aria-checked')).toBe('true')
  })

  it('updates alignment independently of following or fixing a navbar style', async () => {
    const { alignment, navbar, follow, selected } = mount(undefined, 'right')
    expect(root.querySelector('#navbar-alignment-right')?.getAttribute('aria-checked')).toBe('true')
    root.querySelector<HTMLLabelElement>('label[for="navbar-alignment-left"]')!.click()
    await nextTick()
    expect(alignment.value).toBe('left')
    expect(navbar.value).toBe('')
    expect(selected()).toBe('vault')
    follow.click()
    await nextTick()
    expect(root.querySelector('#navbar-alignment-left')?.getAttribute('aria-checked')).toBe('true')
    root.querySelector<HTMLLabelElement>('label[for="navbar-alignment-center"]')!.click()
    await nextTick()
    expect(alignment.value).toBe('center')
    expect(navbar.value).toBe('vault')
  })
})
