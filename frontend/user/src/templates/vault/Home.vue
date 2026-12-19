<template>
  <div>
    <!-- Hero：大 banner + 最新动态双栏（对齐 classic 首页 8/12 + 4/12，vault 猫咪渐变） -->
    <section class="mx-auto w-full max-w-[1180px] px-4 pt-4 sm:px-6">
      <div class="grid gap-4 lg:grid-cols-12">
        <div class="min-w-0 lg:h-80" :class="showNewsPanel ? 'lg:col-span-8' : 'lg:col-span-12'">
          <VaultBannerHero embedded />
        </div>

        <aside v-if="showNewsPanel && leadPost" class="hidden flex-col overflow-hidden rounded-3xl border bg-card p-5 pb-3 lg:col-span-4 lg:flex lg:h-80">
          <h2 class="flex items-center justify-between gap-3 px-1 text-[17px] font-bold">
            {{ t('home.latest.title') }}
            <span class="flex gap-1.5">
              <RouterLink v-if="blogEnabled" to="/blog" class="inline-flex items-center gap-1 rounded-full bg-secondary px-2.5 py-1 text-xs font-semibold text-muted-foreground transition hover:text-primary">
                <Newspaper class="h-3.5 w-3.5" aria-hidden="true" />{{ t('nav.blog') }}<ChevronRight class="h-3.5 w-3.5" aria-hidden="true" />
              </RouterLink>
              <RouterLink v-if="noticeEnabled" to="/notice" class="inline-flex items-center gap-1 rounded-full bg-secondary px-2.5 py-1 text-xs font-semibold text-muted-foreground transition hover:text-primary">
                <Bell class="h-3.5 w-3.5" aria-hidden="true" />{{ t('nav.notice') }}<ChevronRight class="h-3.5 w-3.5" aria-hidden="true" />
              </RouterLink>
            </span>
          </h2>

          <!-- 头条：最新一条放大，带类型、摘要和配图 -->
          <RouterLink
            :to="`/blog/${leadPost.slug}`"
            class="group mt-4 flex min-h-0 flex-1 items-start gap-3 px-1 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
          >
            <div class="min-w-0 flex-1">
              <div class="flex items-center gap-2 text-xs text-muted-foreground">
                <span class="inline-flex items-center gap-1 rounded-full bg-[color:var(--red-soft)] px-2 py-0.5 font-semibold text-[color:var(--ink)]">
                  <component :is="postTypeIcon(leadPost)" class="h-3 w-3" aria-hidden="true" />{{ postTypeLabel(leadPost) }}
                </span>
                <time class="tabular-nums">{{ formatDate(leadPost.published_at) }}</time>
              </div>
              <h3 class="mt-2 line-clamp-2 text-xl font-bold leading-snug transition-colors group-hover:text-primary">{{ getLocalizedText(leadPost.title) }}</h3>
              <p v-if="getLocalizedText(leadPost.summary)" class="mt-1.5 line-clamp-2 text-sm text-muted-foreground">{{ getLocalizedText(leadPost.summary) }}</p>
            </div>
            <img v-if="leadPost.thumbnail" :src="getImageUrl(leadPost.thumbnail)" :alt="getLocalizedText(leadPost.title)" class="h-16 w-16 shrink-0 rounded-2xl object-cover" />
          </RouterLink>

          <ol v-if="posts.length > 1" class="mx-1 divide-y border-t">
            <li v-for="post in posts.slice(1)" :key="post.id">
              <RouterLink
                :to="`/blog/${post.slug}`"
                class="flex h-9 items-center gap-2.5 text-sm transition-colors hover:text-primary focus-visible:outline-2 focus-visible:outline-primary"
              >
                <span class="flex h-6 w-6 shrink-0 items-center justify-center rounded-full bg-secondary text-muted-foreground" :title="postTypeLabel(post)">
                  <component :is="postTypeIcon(post)" class="h-3.5 w-3.5" aria-hidden="true" />
                  <span class="sr-only">{{ postTypeLabel(post) }}</span>
                </span>
                <span class="min-w-0 flex-1 truncate font-medium">{{ getLocalizedText(post.title) }}</span>
                <time class="shrink-0 text-xs tabular-nums text-muted-foreground">{{ formatDate(post.published_at) }}</time>
              </RouterLink>
            </li>
          </ol>
        </aside>
      </div>
    </section>

    <!-- 新手引导入口：hero 正下方整宽一条，小白先分流、老用户可关闭（见 BeginnerEntryCard） -->
    <section class="mx-auto w-full max-w-[1180px] px-4 pt-4 sm:px-6">
      <BeginnerEntryCard variant="vault" />
      <!-- 额度重置雷达：新手卡下方、商品区上方；数据拉不到整卡隐藏不占位 -->
      <CodexResetCard variant="vault" class="mt-4" />
    </section>

    <!-- ==================== 列表模式 ==================== -->
    <template v-if="isListMode">
      <section class="mx-auto w-full max-w-[1180px] px-4 py-6 sm:px-6">
        <div class="grid items-start gap-5 lg:grid-cols-[248px_1fr] lg:gap-7">
          <VaultCategorySidebar
            :category-groups="categoryGroups"
            :selected-category="selectedCategory"
            :expanded-parent-ids="expandedParentIds"
            @select="selectCategory"
            @toggle="toggleParentCategory"
          />

          <main class="min-w-0">
            <div class="relative mb-4">
              <Search class="pointer-events-none absolute left-3.5 top-1/2 h-[18px] w-[18px] -translate-y-1/2 text-muted-foreground" />
              <input
                ref="searchInputRef"
                v-model="searchQuery"
                class="h-11 w-full rounded-full border border-border bg-card pl-10 pr-10 text-[15px] text-foreground transition-colors placeholder:text-muted-foreground hover:border-hairline-strong"
                :placeholder="t('products.searchBoxPlaceholder')"
                :aria-label="t('products.searchLabel')"
              />
              <button v-if="searchQuery" type="button" class="absolute right-2.5 top-1/2 grid h-6 w-6 -translate-y-1/2 place-items-center rounded-full text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground" :aria-label="t('blog.searchClear')" @click="clearSearch"><X class="h-3.5 w-3.5" /></button>
            </div>

            <div v-if="listLoading" class="space-y-2.5">
              <div v-for="i in 8" :key="i" class="h-[76px] rounded-2xl border bg-card"></div>
            </div>

            <div v-else-if="listProductGroups.length" class="space-y-6">
              <div v-for="group in listProductGroups" :key="group.categoryId ?? 'uncategorized'">
                <div class="mb-2.5 flex items-center gap-2 px-0.5">
                  <span class="h-4 w-1 flex-none rounded-full bg-primary"></span>
                  <img v-if="group.categoryIcon" :src="getImageUrl(group.categoryIcon)" :alt="group.categoryName" loading="lazy" class="h-5 w-5 flex-none rounded-lg object-cover" />
                  <span class="min-w-0 truncate text-sm font-bold text-foreground">{{ group.categoryName }}</span>
                  <span class="flex-none text-xs text-muted-foreground">({{ group.products.length }})</span>
                </div>
                <div class="space-y-2">
                  <VaultProductListItem
                    v-for="(product, idx) in group.products"
                    :key="product.id"
                    :product="product"
                    :index="idx"
                    @quick-buy="openQuickBuy"
                  />
                </div>
              </div>

              <nav v-if="listTotalPages > 1" class="mt-[30px] flex flex-wrap justify-center gap-2">
                <button class="grid h-[42px] min-w-[42px] place-items-center rounded-full border bg-card px-3 font-bold text-muted-foreground hover:border-primary hover:text-primary disabled:cursor-not-allowed disabled:opacity-40" :disabled="listCurrentPage <= 1" @click="listChangePage(listCurrentPage - 1)"><ChevronLeft class="h-[17px] w-[17px]" /></button>
                <button
                  v-for="p in listPageWindow"
                  :key="p"
                  class="grid h-[42px] min-w-[42px] place-items-center rounded-full border px-3 text-sm font-bold"
                  :class="p === listCurrentPage ? 'border-primary bg-primary text-white' : 'border-border bg-card text-muted-foreground hover:border-primary hover:text-primary'"
                  @click="listChangePage(p)"
                >{{ p }}</button>
                <button class="grid h-[42px] min-w-[42px] place-items-center rounded-full border bg-card px-3 font-bold text-muted-foreground hover:border-primary hover:text-primary disabled:cursor-not-allowed disabled:opacity-40" :disabled="listCurrentPage >= listTotalPages" @click="listChangePage(listCurrentPage + 1)"><ChevronRight class="h-[17px] w-[17px]" /></button>
              </nav>
            </div>

            <div v-else class="flex flex-col items-center gap-3 rounded-2xl border border-dashed py-14 text-center text-muted-foreground">
              <component :is="(searchQuery || selectedCategory) ? SearchX : PackageOpen" class="h-12 w-12 opacity-60" />
              <p>{{ (searchQuery || selectedCategory) ? t('products.emptyFiltered') : t('products.empty') }}</p>
              <Button v-if="searchQuery || selectedCategory" variant="outline" size="sm" class="mt-2 rounded-full" @click="resetFilters">{{ t('products.clearFilters') }}</Button>
            </div>
          </main>
        </div>
      </section>
    </template>

    <!-- ==================== 卡片模式（默认）：按类目分区，首位大推荐卡 + 小卡网格 ==================== -->
    <template v-else>
      <section class="mx-auto w-full max-w-[1180px] px-4 py-6 sm:px-6">
        <div v-if="productsLoading" class="grid grid-cols-2 gap-3 sm:grid-cols-3 sm:gap-4 lg:grid-cols-4 xl:grid-cols-5" aria-hidden="true">
          <div v-for="i in 10" :key="i" class="rounded-2xl border bg-card p-1.5">
            <div class="aspect-[16/10] rounded-[20px] bg-secondary"></div>
            <div class="space-y-2 px-2.5 pb-2 pt-3">
              <div class="h-4 w-full rounded bg-secondary"></div>
              <div class="h-3 w-16 rounded bg-secondary"></div>
              <div class="flex items-end justify-between pt-3">
                <div class="h-6 w-20 rounded bg-secondary"></div>
                <div class="h-9 w-9 rounded-full bg-secondary"></div>
              </div>
            </div>
          </div>
        </div>

        <template v-else-if="productGroups.length">
          <section v-for="group in productGroups" :key="group.categoryId ?? 'uncategorized'" class="mb-9 last:mb-0">
            <div class="mb-4 flex items-center gap-3">
              <img v-if="group.categoryIcon" :src="getImageUrl(group.categoryIcon)" alt="" loading="lazy" class="h-9 w-9 shrink-0 rounded-xl object-cover" />
              <h2 class="min-w-0 truncate text-[19px] font-extrabold tracking-tight md:text-[22px]">{{ group.categoryName }}</h2>
              <RouterLink
                v-if="groupSlug(group)"
                :to="`/categories/${groupSlug(group)}`"
                class="ml-auto inline-flex shrink-0 items-center gap-1 rounded-full bg-card px-3 py-1.5 text-[13px] font-semibold text-muted-foreground transition hover:text-primary"
              >
                {{ t('home.featured.viewAll') }}<ChevronRight class="h-3.5 w-3.5" aria-hidden="true" />
              </RouterLink>
            </div>
            <div class="grid grid-cols-2 gap-3 sm:grid-cols-3 sm:gap-4 lg:grid-cols-4 xl:grid-cols-5">
              <VaultProductCard
                v-for="(product, idx) in group.products"
                :key="product.id"
                :product="product"
                :index="idx"
                :lead="idx === 0 && group.products.length >= LEAD_MIN_GROUP_SIZE"
                @quick-buy="openQuickBuy"
              />
            </div>
          </section>
        </template>

        <div v-else class="flex flex-col items-center gap-3 rounded-2xl border border-dashed py-14 text-center text-muted-foreground">
          <PackageOpen class="h-12 w-12 opacity-60" />
          <p>{{ t('home.featured.empty') }}</p>
        </div>
      </section>
    </template>

    <!-- 小屏 / 无动态双栏时，最新动态在商品区下方兜底（对齐 classic） -->
    <section v-if="latestVisible && posts.length" class="mx-auto w-full max-w-[1180px] px-4 pb-6 sm:px-6" :class="showNewsPanel && 'lg:hidden'">
      <div class="mb-4 flex flex-wrap items-end justify-between gap-3">
        <h2 class="text-[22px] font-extrabold leading-tight">{{ t('home.latest.title') }}</h2>
        <span class="flex gap-1.5">
          <RouterLink v-if="blogEnabled" to="/blog" class="inline-flex items-center gap-1 rounded-full bg-card px-3 py-1.5 text-[13px] font-semibold text-muted-foreground transition hover:text-primary">
            <Newspaper class="h-3.5 w-3.5" aria-hidden="true" />{{ t('nav.blog') }}<ChevronRight class="h-3.5 w-3.5" aria-hidden="true" />
          </RouterLink>
          <RouterLink v-if="noticeEnabled" to="/notice" class="inline-flex items-center gap-1 rounded-full bg-card px-3 py-1.5 text-[13px] font-semibold text-muted-foreground transition hover:text-primary">
            <Bell class="h-3.5 w-3.5" aria-hidden="true" />{{ t('nav.notice') }}<ChevronRight class="h-3.5 w-3.5" aria-hidden="true" />
          </RouterLink>
        </span>
      </div>
      <div class="grid grid-cols-1 gap-3 sm:grid-cols-2 sm:gap-4">
        <RouterLink
          v-for="post in posts"
          :key="post.id"
          class="block h-full rounded-2xl border bg-card p-5 transition hover:-translate-y-[3px] hover:border-hairline-strong hover:shadow-[var(--shadow)]"
          :to="`/blog/${post.slug}`"
        >
          <span class="text-[12.5px] font-semibold text-muted-foreground">{{ formatDate(post.published_at) }}</span>
          <h3 class="mt-2 line-clamp-2 text-[17px] font-bold">{{ getLocalizedText(post.title) }}</h3>
          <p class="mt-2 line-clamp-2 text-sm text-muted-foreground">{{ getLocalizedText(post.summary) }}</p>
          <span class="mt-3.5 inline-flex items-center gap-1.5 text-sm font-bold text-primary">{{ t('blog.readMore') }} <ChevronRight class="h-4 w-4" /></span>
        </RouterLink>
      </div>
    </section>

    <ProductQuickBuy
      v-if="quickBuyProduct"
      :product="quickBuyProduct"
      :visible="quickBuyVisible"
      @update:visible="quickBuyVisible = $event"
    />

    <AnnouncementModal
      v-if="activeAnnouncement"
      :announcement="activeAnnouncement"
      :visible="announcementVisible"
      @update:visible="announcementVisible = $event"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { Bell, ChevronLeft, ChevronRight, Newspaper, PackageOpen, Search, SearchX, X } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import { categoryAPI, postAPI, productAPI } from '../../api'
import { createCategoryMap, type PublicCategory } from '../../utils/category'
import { getImageUrl } from '../../utils/image'
import { useLocalized } from '../../composables/useProduct'
import { useProductList } from '../../composables/useProductList'
import { useProductListGroups, type ProductGroup } from '../../composables/useProductListGroups'
import { usePageSeo } from '../../composables/usePageSeo'
import { useAppStore } from '../../stores/app'
import VaultProductCard from './components/VaultProductCard.vue'
import VaultProductListItem from './components/VaultProductListItem.vue'
import VaultCategorySidebar from './components/VaultCategorySidebar.vue'
import VaultBannerHero from './components/VaultBannerHero.vue'
import BeginnerEntryCard from '../../components/BeginnerEntryCard.vue'
import CodexResetCard from '../../components/CodexResetCard.vue'
import ProductQuickBuy from '../../components/ProductQuickBuy.vue'
import AnnouncementModal from '../../components/AnnouncementModal.vue'
import { useAnnouncement, type HomeAnnouncement } from '../../composables/useAnnouncement'

const route = useRoute()
const { t } = useI18n()
const { getLocalizedText } = useLocalized()
const appStore = useAppStore()

const isListMode = computed(() => appStore.config?.template_mode === 'list')

// ==================== 快速购买 ====================
const quickBuyProduct = ref<any>(null)
const quickBuyVisible = ref(false)
const openQuickBuy = (product: any) => {
  quickBuyProduct.value = product
  quickBuyVisible.value = true
}

// ==================== 列表模式 ====================
const {
  loading: listLoading,
  products: listProducts,
  selectedCategory,
  searchQuery,
  currentPage: listCurrentPage,
  totalPages: listTotalPages,
  expandedParentIds,
  categoryGroups,
  categoryMap: listCategoryMap,
  selectCategory,
  toggleParentCategory,
  changePage: listChangePage,
  clearSearch,
  initialize: listInitialize,
  cleanup: listCleanup,
} = useProductList({ pageSize: 20, homeRouteName: 'home' })

const listProductGroups = useProductListGroups(listProducts, listCategoryMap)

const listPageWindow = computed(() => {
  const total = listTotalPages.value
  const cur = listCurrentPage.value
  const start = Math.max(1, cur - 2)
  const end = Math.min(total, start + 4)
  const realStart = Math.max(1, end - 4)
  const pages: number[] = []
  for (let p = realStart; p <= end; p++) pages.push(p)
  return pages
})

const resetFilters = () => {
  clearSearch()
  selectCategory(null)
}

// ==================== 卡片模式：按一级类目分区 ====================
const products = ref<any[]>([])
const productsLoading = ref(true)
const rawCategories = ref<PublicCategory[]>([])
const categoryMap = computed(() => createCategoryMap(rawCategories.value))
const productGroups = useProductListGroups(products, categoryMap)

// 大卡占 2 列 2 行，类目商品凑不满两行时旁边会留空，够多才放大首位（对齐 classic）
const LEAD_MIN_GROUP_SIZE = 7

const groupSlug = (group: ProductGroup) =>
  group.categoryId ? categoryMap.value.get(group.categoryId)?.slug || '' : ''

// ==================== 最新动态 ====================
const posts = ref<any[]>([])
const navBuiltin = computed(() => (appStore.config?.nav_config as { builtin?: Record<string, boolean> } | undefined)?.builtin)
const blogEnabled = computed(() => navBuiltin.value?.blog !== false)
const noticeEnabled = computed(() => navBuiltin.value?.notice !== false)
const latestVisible = computed(() => blogEnabled.value || noticeEnabled.value)
const showNewsPanel = computed(() => latestVisible.value && posts.value.length > 0)
const leadPost = computed(() => posts.value[0])
const postTypeIcon = (post: { type?: string }) => (post.type === 'notice' ? Bell : Newspaper)
const postTypeLabel = (post: { type?: string }) => (post.type === 'notice' ? t('nav.notice') : t('nav.blog'))
const formatDate = (value: string) => (value ? new Date(value).toLocaleDateString() : '')

// ==================== 公告弹窗（版本化可关闭，两种模式共用） ====================
const { shouldShow } = useAnnouncement()
const activeAnnouncement = ref<HomeAnnouncement | null>(null)
const announcementVisible = ref(false)
const showAnnouncementIfNeeded = () => {
  const announcement = appStore.config?.announcement as HomeAnnouncement | undefined
  if (announcement && shouldShow(announcement)) {
    activeAnnouncement.value = announcement
    announcementVisible.value = true
  }
}

const loadProducts = async () => {
  productsLoading.value = true
  try {
    const res = await productAPI.list({ page: 1, page_size: 48 })
    products.value = res.data.data || []
  } catch (err) {
    console.error('Failed to load products:', err)
  } finally {
    productsLoading.value = false
  }
}

const loadCategories = async () => {
  try {
    const res = await categoryAPI.list()
    rawCategories.value = res.data.data || []
  } catch (err) {
    console.error('Failed to load categories:', err)
  }
}

const loadPosts = async () => {
  if (!latestVisible.value) return
  try {
    const params: Record<string, unknown> = { page: 1, page_size: 4 }
    if (blogEnabled.value && !noticeEnabled.value) params.type = 'blog'
    if (!blogEnabled.value && noticeEnabled.value) params.type = 'notice'
    const res = await postAPI.list(params)
    posts.value = res.data.data || []
  } catch (err) {
    console.error('Failed to load posts:', err)
  }
}

// ==================== SEO ====================
const seoCategoryName = computed(() => {
  if (!selectedCategory.value) return ''
  const cat = listCategoryMap.value.get(selectedCategory.value)
  return cat ? getLocalizedText(cat.name) || cat.slug || '' : ''
})
usePageSeo({
  canonicalPath: () => route.path,
  title: () => {
    if (route.name === 'category-products') return seoCategoryName.value || t('nav.products')
    if (route.name === 'products') return t('nav.products')
    return undefined
  },
})

onMounted(async () => {
  await appStore.loadConfig()
  if (isListMode.value) {
    await Promise.all([listInitialize(), loadPosts()])
  } else {
    await Promise.all([loadProducts(), loadCategories(), loadPosts()])
  }
  showAnnouncementIfNeeded()
})

onUnmounted(() => listCleanup())
</script>
