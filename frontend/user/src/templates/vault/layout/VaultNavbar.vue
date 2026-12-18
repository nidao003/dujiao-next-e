<template>
  <header class="vault-navbar theme-navbar fixed inset-x-0 top-0 z-50 bg-background text-foreground">
    <NavbarContainer class="flex h-[70px] items-center gap-3 sm:gap-5 min-[900px]:grid min-[900px]:grid-cols-[var(--navbar-columns)]">
      <RouterLink class="inline-flex min-w-0 max-w-[min(24vw,16rem)] items-center justify-self-start gap-2.5 text-[19px] font-extrabold tracking-[-0.02em] text-foreground" to="/" :title="brandName">
        <img v-if="brandLogo" :src="brandLogo" :alt="brandName" class="h-8 min-w-0 max-w-[120px] rounded-none object-contain sm:max-w-[160px]" />
        <span v-else class="truncate">{{ brandName }}</span>
      </RouterLink>

      <nav class="flex min-w-0 gap-0.5 overflow-x-auto [scrollbar-width:none] max-[900px]:hidden">
        <template v-for="item in menuItems" :key="item.key">
          <RouterLink
            v-if="item.type === 'route'"
            :to="item.path"
            class="whitespace-nowrap rounded-full px-3.5 py-2 text-[15px] font-semibold text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground"
            active-class="!bg-nav-primary/10 !text-nav-primary"
          >{{ item.label }}</RouterLink>
          <a
            v-else
            :href="item.path"
            :target="item.target"
            rel="noopener noreferrer"
            class="whitespace-nowrap rounded-full px-3.5 py-2 text-[15px] font-semibold text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground"
          >{{ item.label }}</a>
        </template>
      </nav>

      <div class="ml-auto flex shrink-0 items-center justify-self-end gap-2">
        <RouterLink v-if="productsEnabled" class="grid h-10 w-10 flex-none place-items-center rounded-full bg-secondary text-muted-foreground transition-colors hover:bg-primary/10 hover:text-primary" to="/products" :aria-label="t('nav.products')"><Search class="h-[18px] w-[18px]" /></RouterLink>
        <NavbarTooltip v-if="!userAuthStore.isAuthenticated" :label="t('navbar.guestOrders')">
          <RouterLink class="grid h-10 w-10 flex-none place-items-center rounded-full bg-secondary text-muted-foreground transition-colors hover:bg-primary/10 hover:text-primary" to="/guest/orders">
            <ClipboardList class="h-[18px] w-[18px]" aria-hidden="true" />
          </RouterLink>
        </NavbarTooltip>
        <NavbarTooltip :label="t('resellerConsole.common.toggleTheme')">
          <button class="grid h-10 w-10 flex-none place-items-center rounded-full bg-secondary text-muted-foreground transition-colors hover:bg-primary/10 hover:text-primary" type="button" @click="toggleTheme">
            <Sun v-if="theme === 'dark'" class="h-[18px] w-[18px]" />
            <Moon v-else class="h-[18px] w-[18px]" />
          </button>
        </NavbarTooltip>
        <RouterLink class="relative grid h-10 w-10 flex-none place-items-center rounded-full bg-secondary text-muted-foreground transition-colors hover:bg-primary/10 hover:text-primary" to="/cart" :aria-label="t('navbar.cart')">
          <ShoppingCart class="h-[18px] w-[18px]" />
          <span v-if="cartCount > 0" class="absolute -right-[3px] -top-[3px] grid h-[19px] min-w-[19px] place-items-center rounded-full bg-nav-primary text-nav-primary-foreground px-[5px] text-[11px] font-bold">{{ cartCount }}</span>
        </RouterLink>

        <!-- 语言切换 -->
        <div class="relative max-[900px]:hidden" ref="langEl">
          <NavbarTooltip :label="t('navbar.switchLanguage')" :hide="langOpen">
            <button class="grid h-10 w-10 flex-none place-items-center rounded-full bg-secondary text-muted-foreground transition-colors hover:bg-primary/10 hover:text-primary" type="button" @click="toggleLang">
              <Globe class="h-[18px] w-[18px]" aria-hidden="true" />
            </button>
          </NavbarTooltip>
          <div v-if="langOpen" class="absolute right-0 top-[calc(100%+8px)] z-[60] flex min-w-[168px] flex-col gap-0.5 rounded-md border bg-card p-2 shadow-card">
            <span class="px-3 pb-0.5 pt-1.5 text-[11px] font-bold uppercase tracking-[0.08em] text-muted-foreground">{{ t('navbar.selectLanguage') }}</span>
            <button v-for="lang in languages" :key="lang.code" class="flex w-full items-center justify-between gap-2.5 rounded-sm px-3 py-2.5 text-left text-sm font-semibold transition-colors hover:bg-secondary hover:text-foreground" :class="appStore.locale === lang.code ? 'text-nav-primary' : 'text-muted-foreground'" @click="changeLanguage(lang.code)">
              {{ lang.name }}
              <span v-if="appStore.locale === lang.code" class="h-[7px] w-[7px] rounded-full bg-current"></span>
            </button>
          </div>
        </div>

        <!-- 登录 / 个人中心 / 退出（桌面） -->
        <template v-if="userAuthStore.isAuthenticated">
          <RouterLink class="inline-flex items-center gap-2 rounded-full border-2 border-hairline-strong px-3.5 py-1.5 text-[13px] font-bold text-foreground transition-colors hover:border-foreground max-[900px]:hidden" to="/me"><User class="h-[18px] w-[18px]" /> {{ t('navbar.personalCenter') }}</RouterLink>
          <button type="button" class="grid h-10 w-10 flex-none place-items-center rounded-full bg-secondary text-muted-foreground transition-colors hover:bg-destructive/10 hover:text-destructive max-[900px]:hidden" :aria-label="t('navbar.logout')" :title="t('navbar.logout')" @click="userAuthStore.logout()"><LogOut class="h-[18px] w-[18px]" /></button>
        </template>
        <RouterLink v-else class="inline-flex items-center gap-2 rounded-full bg-nav-primary text-nav-primary-foreground px-3.5 py-1.5 text-[13px] font-bold transition-opacity hover:opacity-90 max-[900px]:hidden" to="/auth/login">{{ t('navbar.login') }}</RouterLink>

        <!-- 移动端：更多菜单 -->
        <div class="relative hidden max-[900px]:block" ref="moreEl">
          <button class="grid h-10 w-10 flex-none place-items-center rounded-full bg-secondary text-muted-foreground transition-colors hover:bg-primary/10 hover:text-primary" type="button" :aria-label="t('navbar.more')" @click="toggleMore">
            <Menu v-if="!moreOpen" class="pointer-events-none h-[18px] w-[18px]" />
            <X v-else class="pointer-events-none h-[18px] w-[18px]" />
          </button>
          <div v-if="moreOpen" class="absolute right-0 top-[calc(100%+8px)] z-[60] flex min-w-[168px] flex-col gap-0.5 rounded-md border bg-card p-2 shadow-card">
            <template v-for="item in menuItems" :key="`m-${item.key}`">
              <RouterLink v-if="item.type === 'route'" :to="item.path" class="flex w-full items-center gap-2.5 rounded-sm px-3 py-2.5 text-sm font-semibold text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground" @click="moreOpen = false">{{ item.label }}</RouterLink>
              <a v-else :href="item.path" :target="item.target" rel="noopener noreferrer" class="flex w-full items-center gap-2.5 rounded-sm px-3 py-2.5 text-sm font-semibold text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground" @click="moreOpen = false">{{ item.label }}</a>
            </template>
            <RouterLink v-if="!userAuthStore.isAuthenticated" to="/guest/orders" class="flex w-full items-center gap-2.5 rounded-sm px-3 py-2.5 text-sm font-semibold text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground" @click="moreOpen = false">{{ t('navbar.guestOrders') }}</RouterLink>
            <RouterLink v-if="userAuthStore.isAuthenticated" to="/me" class="flex w-full items-center gap-2.5 rounded-sm px-3 py-2.5 text-sm font-semibold text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground" @click="moreOpen = false">{{ t('navbar.personalCenter') }}</RouterLink>
            <RouterLink v-else to="/auth/login" class="flex w-full items-center gap-2.5 rounded-sm px-3 py-2.5 text-sm font-semibold text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground" @click="moreOpen = false">{{ t('navbar.login') }}</RouterLink>
            <button v-if="userAuthStore.isAuthenticated" class="flex w-full items-center gap-2.5 rounded-sm px-3 py-2.5 text-left text-sm font-semibold text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground" @click="userAuthStore.logout(); moreOpen = false">{{ t('navbar.logout') }}</button>
            <span class="px-3 pb-0.5 pt-1.5 text-[11px] font-bold uppercase tracking-[0.08em] text-muted-foreground">{{ t('navbar.selectLanguage') }}</span>
            <button v-for="lang in languages" :key="`ml-${lang.code}`" class="flex w-full items-center justify-between gap-2.5 rounded-sm px-3 py-2.5 text-left text-sm font-semibold transition-colors hover:bg-secondary hover:text-foreground" :class="appStore.locale === lang.code ? 'text-nav-primary' : 'text-muted-foreground'" @click="changeLanguage(lang.code); moreOpen = false">
              {{ lang.name }}
              <span v-if="appStore.locale === lang.code" class="h-[7px] w-[7px] rounded-full bg-current"></span>
            </button>
          </div>
        </div>
      </div>
    </NavbarContainer>
  </header>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import NavbarContainer from '@/components/NavbarContainer.vue'
import NavbarTooltip from '@/components/NavbarTooltip.vue'
import {
  Search, Moon, Sun, ShoppingCart, Globe, Menu, X, User, ClipboardList, LogOut, LayoutGrid,
} from 'lucide-vue-next'
import { useAppStore } from '../../../stores/app'
import { useCartStore } from '../../../stores/cart'
import { useUserAuthStore } from '../../../stores/userAuth'
import { useNavConfig, type NavItem } from '../../../composables/useNavConfig'
import { useTheme } from '../../../utils/theme'
import { useFooterConfig } from '../../../composables/useFooterConfig'
import '../styles/vault.css'

const { t } = useI18n()
const appStore = useAppStore()
const cartStore = useCartStore()
const userAuthStore = useUserAuthStore()
const { theme, toggleTheme } = useTheme()

const langOpen = ref(false)
const moreOpen = ref(false)
const langEl = ref<HTMLElement | null>(null)
const moreEl = ref<HTMLElement | null>(null)

const { brandSiteName: brandName, brandLogo } = useFooterConfig({ fallbackSiteName: 'D&J Studio' })
const { productsEnabled, showProductsNav, secondaryNavItems } = useNavConfig()

const menuItems = computed<NavItem[]>(() => {
  const items: NavItem[] = []
  if (showProductsNav.value) {
    items.push({ key: 'products', path: '/products', label: t('products.allCategories'), icon: LayoutGrid, type: 'route', target: '_self' })
  }
  // 内置（博客/公告/关于）+ 后台自定义导航项
  items.push(...secondaryNavItems.value)
  return items
})

const cartCount = computed(() => cartStore.totalItems)

const languages = [
  { code: 'zh-CN', name: '简体中文' },
  { code: 'zh-TW', name: '繁體中文' },
  { code: 'en-US', name: 'English' },
]

const changeLanguage = (code: string) => {
  appStore.setLocale(code)
  langOpen.value = false
}

const toggleLang = () => { langOpen.value = !langOpen.value; moreOpen.value = false }
const toggleMore = () => { moreOpen.value = !moreOpen.value; langOpen.value = false }

const onDocClick = (e: MouseEvent) => {
  const target = e.target as Node
  if (langOpen.value && langEl.value && !langEl.value.contains(target)) langOpen.value = false
  if (moreOpen.value && moreEl.value && !moreEl.value.contains(target)) moreOpen.value = false
}

onMounted(() => document.addEventListener('click', onDocClick))
onUnmounted(() => document.removeEventListener('click', onDocClick))
</script>
