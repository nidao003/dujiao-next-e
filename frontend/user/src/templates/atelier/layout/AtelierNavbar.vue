<template>
  <!-- 顶部居中悬浮玻璃岛导航（Floating Island Dock） -->
  <NavbarContainer class="text-foreground pointer-events-none fixed inset-x-0 top-0 z-50 pt-3 sm:pt-3.5">
    <header
      class="prism-dock theme-navbar pointer-events-auto flex h-[54px] w-full items-center justify-between gap-3 rounded-full px-3 backdrop-blur-xl backdrop-saturate-150 sm:px-4 lg:grid lg:grid-cols-[var(--navbar-columns)] lg:gap-5"
    >
      <!-- 品牌与主导航 -->
      <RouterLink
        to="/"
        class="inline-flex min-w-0 max-w-full items-center justify-self-start gap-2.5 text-[15px] font-bold tracking-[-0.025em] text-foreground transition-opacity hover:opacity-85"
        :title="brandSiteName"
      >
        <img
          v-if="brandLogo"
          :src="brandLogo"
          :alt="brandSiteName"
          class="h-6 max-w-[132px] shrink-0 object-contain"
        />
        <span
          v-else
          class="grid h-6 w-6 shrink-0 place-items-center rounded-[7px] bg-nav-primary text-nav-primary-foreground [.atelier-tokens_&]:bg-gradient-to-br from-indigo-500 to-cyan-400 text-[12px] font-extrabold tracking-tight shadow-xs"
        >
          {{ brandInitial }}
        </span>
        <span class="max-w-[38vw] truncate sm:max-w-[12rem]">{{ brandSiteName }}</span>
      </RouterLink>

      <nav class="hidden min-w-0 items-center gap-0.5 overflow-x-auto scrollbar-hide lg:flex" :aria-label="t('nav.home')">
        <template v-for="item in primaryNavItems" :key="item.key">
          <RouterLink
            v-if="item.type === 'route'"
            :to="item.path"
            class="inline-flex h-8 shrink-0 items-center whitespace-nowrap rounded-full px-3 text-[13px] font-medium text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground"
            :active-class="item.path === '/' ? undefined : '!bg-secondary !font-semibold !text-foreground'"
            :exact-active-class="item.path === '/' ? '!bg-secondary !font-semibold !text-foreground' : undefined"
          >
            {{ item.label }}
          </RouterLink>
          <a
            v-else
            :href="item.path"
            :target="item.target"
            rel="noopener noreferrer"
            class="inline-flex h-8 shrink-0 items-center whitespace-nowrap rounded-full px-3 text-[13px] font-medium text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground"
          >
            {{ item.label }}
          </a>
        </template>
      </nav>

      <!-- 右：快捷检索触发器 + 游客查单 + 主题/语言 + 购物车 + 账户入口 -->
      <div class="flex shrink-0 items-center justify-self-end gap-1.5">
        <!-- ⌘K 快捷检索按钮（桌面） -->
        <button
          v-if="canQuickSearch"
          type="button"
          class="hidden h-8 items-center gap-2 rounded-full border bg-secondary/80 px-2.5 text-xs font-medium text-muted-foreground transition-colors hover:border-primary/40 hover:text-foreground md:inline-flex"
          :aria-label="t('atelier.quickSearch')"
          @click="triggerQuickSearch"
        >
          <Search class="h-3.5 w-3.5 shrink-0" aria-hidden="true" />
          <span class="hidden xl:inline">{{ t('atelier.quickSearch') }}</span>
          <kbd class="rounded border bg-card px-1.5 py-0.5 font-mono text-[10px] leading-none text-foreground/80">
            {{ shortcutLabel }}
          </kbd>
        </button>

        <NavbarTooltip v-if="!userAuthStore.isAuthenticated" :label="t('navbar.guestOrders')">
          <RouterLink
            to="/guest/orders"
            class="hidden h-8 w-8 place-items-center rounded-full text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground lg:grid"
          >
            <ClipboardList class="h-4 w-4" aria-hidden="true" />
          </RouterLink>
        </NavbarTooltip>

        <NavbarTooltip :label="t('resellerConsole.common.toggleTheme')">
          <button
            type="button"
            class="grid h-8 w-8 place-items-center rounded-full text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground"
            @click="toggleTheme"
          >
            <Sun v-if="theme === 'dark'" class="h-4 w-4" />
            <Moon v-else class="h-4 w-4" />
          </button>
        </NavbarTooltip>

        <!-- 语言切换（桌面） -->
        <Popover v-model:open="langOpen">
          <PopoverAnchor class="hidden lg:flex">
            <NavbarTooltip :label="t('navbar.switchLanguage')" :hide="langOpen">
              <PopoverTrigger as-child>
                <button
                  type="button"
                  class="grid h-8 w-8 place-items-center rounded-full text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground"
                >
                  <Globe class="h-4 w-4" aria-hidden="true" />
                </button>
              </PopoverTrigger>
            </NavbarTooltip>
          </PopoverAnchor>
          <PopoverContent align="end" class="w-40 rounded-[14px] border bg-card p-1.5 shadow-[var(--ui-shadow-3)]">
            <div class="border-b px-2.5 pb-1.5 pt-1 text-[11px] font-semibold text-muted-foreground">
              {{ t('navbar.selectLanguage') }}
            </div>
            <div class="mt-1 space-y-0.5">
              <button
                v-for="lang in languages"
                :key="lang.code"
                type="button"
                class="flex w-full items-center justify-between rounded-[9px] px-2.5 py-2 text-left text-[13px] transition-colors hover:bg-secondary"
                :class="appStore.locale === lang.code ? 'font-semibold text-nav-primary' : 'text-muted-foreground'"
                @click="changeLanguage(lang.code)"
              >
                <span>{{ lang.name }}</span>
                <span v-if="appStore.locale === lang.code" class="h-1.5 w-1.5 rounded-full bg-current"></span>
              </button>
            </div>
          </PopoverContent>
        </Popover>

        <!-- 购物车胶囊（桌面端显示） -->
        <RouterLink
          to="/cart"
          class="relative hidden h-8 items-center gap-1.5 rounded-full border bg-secondary/70 px-2.5 text-xs font-semibold text-foreground transition-colors hover:border-primary/40 hover:bg-secondary lg:inline-flex"
          :aria-label="t('navbar.cart')"
          :title="t('navbar.cart')"
        >
          <ShoppingCart class="h-3.5 w-3.5" />
          <span
            v-if="cartCount > 0"
            class="inline-grid h-4 min-w-4 place-items-center rounded-full bg-nav-primary text-nav-primary-foreground px-1 font-mono text-[10px] font-bold leading-none"
            :class="{ 'theme-bounce-in': cartBounce }"
          >
            {{ cartCount > 99 ? '99+' : cartCount }}
          </span>
        </RouterLink>

        <!-- 登录 / 个人中心 -->
        <template v-if="userAuthStore.isAuthenticated">
          <RouterLink
            to="/me"
            class="hidden h-8 items-center gap-1.5 rounded-full bg-nav-primary text-nav-primary-foreground px-3.5 text-xs font-semibold transition-opacity hover:opacity-90 lg:inline-flex"
          >
            <User class="h-3.5 w-3.5" />
            <span>{{ t('navbar.personalCenter') }}</span>
          </RouterLink>
          <button
            type="button"
            class="hidden h-8 w-8 place-items-center rounded-full text-muted-foreground transition-colors hover:bg-destructive/10 hover:text-destructive lg:grid"
            :aria-label="t('navbar.logout')"
            :title="t('navbar.logout')"
            @click="userAuthStore.logout()"
          >
            <LogOut class="h-3.5 w-3.5" />
          </button>
        </template>
        <RouterLink
          v-else
          to="/auth/login"
          class="hidden h-8 items-center justify-center rounded-full bg-nav-primary text-nav-primary-foreground px-4 text-xs font-semibold shadow-xs transition-opacity hover:opacity-90 lg:inline-flex"
        >
          {{ t('navbar.login') }}
        </RouterLink>

        <!-- 移动端更多菜单 -->
        <button
          type="button"
          class="grid h-8 w-8 place-items-center rounded-full text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground lg:hidden"
          :aria-label="t('navbar.more')"
          @click="showMobileMenu = !showMobileMenu"
        >
          <Menu class="h-4 w-4" />
        </button>
      </div>
    </header>
  </NavbarContainer>

  <!-- 移动端抽屉 -->
  <Teleport to="body">
    <Transition
      enter-active-class="transition duration-250 ease-out"
      enter-from-class="opacity-0"
      enter-to-class="opacity-100"
      leave-active-class="transition duration-200 ease-in"
      leave-from-class="opacity-100"
      leave-to-class="opacity-0"
    >
      <div
        v-if="showMobileMenu"
        class="fixed inset-0 z-[60] bg-black/50 backdrop-blur-xs lg:hidden"
        @click="showMobileMenu = false"
      ></div>
    </Transition>

    <Transition
      enter-active-class="transition duration-250 ease-out"
      enter-from-class="translate-x-full"
      enter-to-class="translate-x-0"
      leave-active-class="transition duration-200 ease-in"
      leave-from-class="translate-x-0"
      leave-to-class="translate-x-full"
    >
      <div
        v-if="showMobileMenu"
        class="text-foreground fixed bottom-0 right-0 top-0 z-[70] w-72 max-w-[82vw] overflow-y-auto border-l bg-card p-5 shadow-2xl lg:hidden"
      >
        <div class="mb-4 flex items-center justify-between border-b pb-3">
          <span class="font-mono text-xs font-semibold tracking-wider text-muted-foreground uppercase">{{ t('navbar.more') }}</span>
          <button
            type="button"
            class="grid h-8 w-8 place-items-center rounded-full bg-secondary text-foreground"
            @click="showMobileMenu = false"
          >
            <X class="h-4 w-4" />
          </button>
        </div>

        <div class="space-y-1">
          <button
            v-if="canQuickSearch"
            type="button"
            class="flex w-full items-center gap-3 rounded-xl px-3 py-2.5 text-left text-sm font-medium text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground"
            @click="showMobileMenu = false; triggerQuickSearch()"
          >
            <Search class="h-4 w-4 shrink-0 opacity-75" />
            <span>{{ t('atelier.quickSearch') }}</span>
          </button>

          <template v-for="item in secondaryNavItems" :key="item.key">
            <RouterLink
              v-if="item.type === 'route'"
              :to="item.path"
              class="flex items-center gap-3 rounded-xl px-3 py-2.5 text-sm font-medium text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground"
              active-class="!bg-nav-primary/10 !font-semibold !text-nav-primary"
              @click="showMobileMenu = false"
            >
              <component :is="item.icon" class="h-4 w-4 shrink-0 opacity-75" />
              <span>{{ item.label }}</span>
            </RouterLink>
            <a
              v-else
              :href="item.path"
              :target="item.target"
              rel="noopener noreferrer"
              class="flex items-center gap-3 rounded-xl px-3 py-2.5 text-sm font-medium text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground"
              @click="showMobileMenu = false"
            >
              <component :is="item.icon" class="h-4 w-4 shrink-0 opacity-75" />
              <span>{{ item.label }}</span>
            </a>
          </template>

          <RouterLink
            v-if="!userAuthStore.isAuthenticated"
            to="/guest/orders"
            class="flex items-center gap-3 rounded-xl px-3 py-2.5 text-sm font-medium text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground"
            @click="showMobileMenu = false"
          >
            <ClipboardList class="h-4 w-4 shrink-0 opacity-75" />
            <span>{{ t('navbar.guestOrders') }}</span>
          </RouterLink>

          <button
            v-if="userAuthStore.isAuthenticated"
            type="button"
            class="flex w-full items-center gap-3 rounded-xl px-3 py-2.5 text-left text-sm font-medium text-destructive transition-colors hover:bg-destructive/10"
            @click="userAuthStore.logout(); showMobileMenu = false"
          >
            <LogOut class="h-4 w-4 shrink-0 opacity-75" />
            <span>{{ t('navbar.logout') }}</span>
          </button>
        </div>

        <div class="mt-5 border-t pt-4">
          <span class="px-3 text-xs font-semibold text-muted-foreground">{{ t('navbar.selectLanguage') }}</span>
          <div class="mt-2 space-y-1">
            <button
              v-for="lang in languages"
              :key="lang.code"
              type="button"
              class="flex w-full items-center justify-between rounded-xl px-3 py-2 text-sm transition-colors hover:bg-secondary"
              :class="appStore.locale === lang.code ? 'font-semibold text-nav-primary' : 'text-muted-foreground'"
              @click="changeLanguage(lang.code); showMobileMenu = false"
            >
              <span>{{ lang.name }}</span>
              <span v-if="appStore.locale === lang.code" class="h-1.5 w-1.5 rounded-full bg-current"></span>
            </button>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import {
  ClipboardList,
  Globe,
  LogOut,
  Menu,
  Moon,
  Search,
  ShoppingCart,
  Sun,
  User,
  X,
} from 'lucide-vue-next'
import { Popover, PopoverAnchor, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import NavbarContainer from '@/components/NavbarContainer.vue'
import NavbarTooltip from '@/components/NavbarTooltip.vue'
import { useAppStore } from '../../../stores/app'
import { useCartStore } from '../../../stores/cart'
import { useUserAuthStore } from '../../../stores/userAuth'
import { useNavConfig } from '../../../composables/useNavConfig'
import { useFooterConfig } from '../../../composables/useFooterConfig'
import { useTheme } from '../../../utils/theme'
import { getActiveTemplate } from '../../registry'
import '../styles/atelier.css'

const { t } = useI18n()
const router = useRouter()
const route = useRoute()
const appStore = useAppStore()
const cartStore = useCartStore()
const userAuthStore = useUserAuthStore()
const { theme, toggleTheme } = useTheme()
const { isListMode, showProductsNav, quickSearchEnabled, primaryNavItems, secondaryNavItems } = useNavConfig()
const { brandSiteName, brandInitial, brandLogo } = useFooterConfig()

const showMobileMenu = ref(false)
const langOpen = ref(false)
const cartBounce = ref(false)

const isMac = typeof navigator !== 'undefined' && /Mac|iPhone|iPad/i.test(navigator.platform || navigator.userAgent)
const shortcutLabel = isMac ? '⌘K' : 'Ctrl K'

const languages = [
  { code: 'zh-CN', name: '简体中文' },
  { code: 'zh-TW', name: '繁體中文' },
  { code: 'en-US', name: 'English' },
]

const changeLanguage = (code: string) => {
  appStore.setLocale(code)
  langOpen.value = false
}

const cartCount = computed(() => cartStore.totalItems)

const isEditableElement = (target: EventTarget | null): boolean => {
  if (!(target instanceof HTMLElement)) return false
  if (target.isContentEditable) return true
  const tag = target.tagName
  return tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT'
}

// Vault 卡片模式的首页只有精选商品，搜索框在商品中心或分类页。
const homeHasSearch = computed(() => isListMode.value || getActiveTemplate() !== 'vault')
const pageHasSearch = computed(() =>
  route.name === 'products' || route.name === 'category-products' || (route.name === 'home' && homeHasSearch.value),
)
// 等站点配置就绪再显示入口，避免已关闭的快速检索在刷新时短暂出现。
const canQuickSearch = computed(() =>
  !!appStore.config && quickSearchEnabled.value
  && (pageHasSearch.value || homeHasSearch.value || showProductsNav.value),
)

/** 切换页面时，通过 history.state 通知新挂载的商品目录聚焦搜索框。 */
const triggerQuickSearch = async () => {
  if (!pageHasSearch.value) {
    await router.push({
      path: showProductsNav.value ? '/products' : '/',
      state: { focusSearch: true },
    })
    return
  }
  window.dispatchEvent(new CustomEvent('atelier:focus-search'))
}

const onGlobalKeydown = (e: KeyboardEvent) => {
  if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
    // 结算/支付页或正在表单内输入时不劫持快捷键，避免误跳导致已填表单丢失
    const routeName = String(route.name || '')
    if (routeName === 'checkout' || routeName === 'payment' || isEditableElement(e.target)) {
      return
    }
    e.preventDefault()
    void triggerQuickSearch()
  }
}

watch(cartCount, (newVal, oldVal) => {
  if (newVal > oldVal) {
    cartBounce.value = true
    window.setTimeout(() => { cartBounce.value = false }, 400)
  }
})

watch(canQuickSearch, (enabled, _, onCleanup) => {
  if (!enabled) return
  window.addEventListener('keydown', onGlobalKeydown)
  onCleanup(() => window.removeEventListener('keydown', onGlobalKeydown))
}, { immediate: true })
</script>

<style scoped>
.scrollbar-hide {
  -ms-overflow-style: none;
  scrollbar-width: none;
}
.scrollbar-hide::-webkit-scrollbar {
  display: none;
}
</style>
