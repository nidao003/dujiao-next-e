<template>
  <!-- 列表行（对齐 classic 列表行结构）：图 / 标题+一行状态 / 价格 / 购物车图标，不堆徽标 -->
  <RouterLink
    :to="`/products/${product.slug}`"
    class="group flex items-center gap-3 rounded-2xl border bg-card p-2.5 transition hover:border-hairline-strong hover:shadow-[var(--shadow-sm)] sm:gap-3.5 sm:p-3"
    :class="{ 'opacity-60': soldOut }"
  >
    <span
      class="relative grid h-14 w-14 flex-none place-items-center overflow-hidden rounded-[18px] sm:h-16 sm:w-16"
      :class="coverClass"
    >
      <img v-if="coverImage" :src="coverImage" :alt="title" loading="lazy" class="absolute inset-0 h-full w-full object-cover" @error="imageErrored = true" />
      <Package v-else class="relative z-[1] h-6 w-6 text-white" />
      <span v-if="soldOut" class="absolute inset-0 grid place-items-center bg-black/55 text-[10px] font-bold text-white">{{ t('products.stockStatus.outOfStock') }}</span>
    </span>

    <div class="flex min-w-0 flex-1 flex-col gap-1">
      <h3 class="line-clamp-2 text-sm font-bold leading-snug text-foreground">{{ title }}</h3>
      <!-- 一行状态：⚡自动交付 + 至多一个小字（促销标记 > 首个 tag > 库存紧张） -->
      <div class="flex min-w-0 items-center gap-x-2 text-xs text-muted-foreground">
        <span class="inline-flex shrink-0 items-center gap-1">
          <Zap v-if="product.fulfillment_type === 'auto'" class="h-3 w-3 fill-current text-[color:var(--teal)]" aria-hidden="true" />
          <Clock v-else class="h-3 w-3 text-[color:var(--gold-strong)]" aria-hidden="true" />
          {{ getFulfillmentTypeLabel(product.fulfillment_type) }}
        </span>
        <span v-if="flagLabel" class="shrink-0 rounded-md bg-[color:var(--red-soft)] px-1.5 font-semibold leading-5 text-[color:var(--ink)]">{{ flagLabel }}</span>
        <span v-else-if="hasCappedStockCount(product)" class="shrink-0 font-semibold text-[color:var(--gold-strong)]">{{ getStockStatusLabel(product) }}</span>
        <span v-else-if="firstTag" class="min-w-0 truncate rounded-md bg-secondary px-1.5 leading-5">{{ firstTag }}</span>
        <span v-else-if="product.stock_status === 'low_stock'" class="shrink-0 font-semibold text-[color:var(--gold-strong)]">{{ getStockStatusLabel(product) }}</span>
      </div>
    </div>

    <!-- 价格与购买分列、互不遮挡：原价小字在上，金额+币种小字在下 -->
    <div class="flex flex-none items-center gap-2 sm:gap-3">
      <div class="flex flex-col items-end tabular-nums">
        <span v-if="price.discounted" class="text-[11px] leading-tight text-muted-foreground line-through">{{ formatPrice(product.price_amount, siteCurrency) }}</span>
        <span class="flex items-baseline gap-1 whitespace-nowrap" :class="price.tone">
          <b class="text-base font-extrabold leading-tight tracking-tight sm:text-lg">{{ formatPrice(price.amount, '') }}</b>
          <span v-if="siteCurrency" class="text-[11px] font-semibold text-muted-foreground">{{ siteCurrency }}</span>
        </span>
      </div>
      <button
        type="button"
        class="grid h-9 w-9 flex-none place-items-center rounded-full bg-[color:var(--teal-soft)] text-[color:var(--teal-strong)] transition hover:bg-[color:var(--teal)] hover:text-[color:var(--on-teal)] disabled:pointer-events-none disabled:opacity-40"
        :aria-label="t('products.quickBuyAria')"
        :disabled="soldOut"
        @click.prevent.stop="$emit('quickBuy', product)"
      >
        <ShoppingCart class="h-4 w-4" />
      </button>
    </div>
  </RouterLink>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Clock, Package, ShoppingCart, Zap } from 'lucide-vue-next'
import { getFirstImageUrl, getImageUrl } from '../../../utils/image'
import { useLocalized, useProductLabels } from '../../../composables/useProduct'

const props = withDefaults(defineProps<{ product: any; index?: number }>(), { index: 0 })

defineEmits<{ quickBuy: [product: any] }>()

const { t } = useI18n()
const { getLocalizedText, siteCurrency, formatPrice } = useLocalized()
const {
  getStockStatusLabel, hasCappedStockCount, getFulfillmentTypeLabel,
  isSoldOut, hasPromotionPrice, getPromotionPriceAmount, hasWholesalePrices, hasPromotionRules, getCardExclusivePrice,
} = useProductLabels()

// 封面浅白底与商品图同色，contain 不露渐变竖条
const coverClass = computed(() => 'bg-[#fafaf7]')

const title = computed(() => getLocalizedText(props.product?.title))
const soldOut = computed(() => isSoldOut(props.product))
const exclusivePrice = computed(() => getCardExclusivePrice(props.product))
const firstTag = computed(() => {
  const tags = Array.isArray(props.product?.tags) ? props.product.tags : []
  const label = getFulfillmentTypeLabel(props.product?.fulfillment_type)
  const tag = tags.find((x: any) => typeof x === 'string' && x.trim() && x.trim() !== label && !['自动交付','自動交付','人工交付','Auto delivery','Manual delivery'].includes(x.trim()))
  return typeof tag === 'string' ? tag.trim() : ''
})

const imageErrored = ref(false)
const coverImage = computed(() => {
  if (imageErrored.value) return ''
  const primary = getFirstImageUrl(props.product?.images)
  if (primary) return primary
  const icon = props.product?.category?.icon
  return icon ? getImageUrl(icon) : ''
})

const price = computed(() => {
  const p = props.product
  if (exclusivePrice.value !== null) {
    return { amount: exclusivePrice.value, discounted: true, tone: 'text-[color:var(--gold-strong)]' }
  }
  if (hasPromotionPrice(p)) {
    return { amount: getPromotionPriceAmount(p), discounted: true, tone: 'text-primary' }
  }
  return { amount: p.price_amount, discounted: false, tone: soldOut.value ? 'text-muted-foreground' : 'text-foreground' }
})

// 价签标记择一（对齐 classic 优先级）
const flagLabel = computed<string>(() => {
  const p = props.product
  if (soldOut.value) return ''
  if (exclusivePrice.value !== null) return t('products.memberPriceTag')
  if (hasPromotionPrice(p)) return t('products.promotionTag')
  if (hasWholesalePrices(p)) return t('products.wholesaleTag')
  if (hasPromotionRules(p)) return t('products.promotionBadge')
  return ''
})
</script>
