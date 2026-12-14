import { describe, expect, it, vi } from 'vitest'
import { createApp, nextTick } from 'vue'
import { adminAPI } from '@/api/admin'
import SettingsNavigationTab from './SettingsNavigationTab.vue'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
vi.mock('@/api/admin', () => ({ adminAPI: { getSettings: vi.fn(), updateSettings: vi.fn() } }))
vi.mock('@/utils/notify', () => ({ notifyError: vi.fn(), notifySuccess: vi.fn() }))

describe('storefront navigation', () => {
  it.each([
    { builtin: { blog: false }, toggleId: 'nav-products', products: false, quick_search: true },
    { builtin: { blog: false, products: false, quick_search: false }, toggleId: 'nav-products', products: true, quick_search: false },
    { builtin: { blog: false }, toggleId: 'nav-quick-search', products: true, quick_search: false },
    { builtin: { blog: false, products: false, quick_search: false }, toggleId: 'nav-quick-search', products: false, quick_search: true },
  ])('loads $builtin and saves $toggleId independently', async ({ builtin, toggleId, products, quick_search }) => {
    vi.clearAllMocks()
    vi.mocked(adminAPI.getSettings).mockResolvedValueOnce({ data: { data: { builtin } } } as never)
    const app = createApp(SettingsNavigationTab, { currentLang: 'zh-CN' })
    const root = document.createElement('div')
    const tab = app.mount(root) as InstanceType<typeof SettingsNavigationTab>
    try {
      await vi.waitFor(() => expect(root.querySelector('#nav-quick-search')).not.toBeNull())
      expect(root.querySelector('#nav-products')?.getAttribute('aria-checked')).toBe(String(builtin.products ?? true))
      expect(root.querySelector('#nav-quick-search')?.getAttribute('aria-checked')).toBe(String(builtin.quick_search ?? true))
      root.querySelector<HTMLButtonElement>(`#${toggleId}`)!.click()
      await nextTick()
      await tab.save()
      expect(adminAPI.updateSettings).toHaveBeenCalledTimes(1)
      expect(adminAPI.updateSettings).toHaveBeenCalledWith({
        key: 'nav_config',
        value: {
          builtin: { products, quick_search, blog: false, notice: true, about: true },
          custom_items: [],
        },
      })
    } finally {
      app.unmount()
    }
  })
})
