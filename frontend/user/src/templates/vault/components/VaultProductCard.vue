<template>
  <!-- 极简商品卡（对齐 classic ProductCard 结构，vault 蜜桃奶油+深青配色）：
       封面 / 标题（2 行）/ 一行状态 / 价格 + 购物车图标。lead 为类目首位大卡。 -->
  <RouterLink
    :to="`/products/${product.slug}`"
    class="group flex h-full flex-col rounded-2xl border bg-card p-1.5 text-left transition hover:-translate-y-[3px] hover:border-hairline-strong hover:shadow-[var(--shadow)]"
    :class="[lead && 'col-span-2 max-md:flex-row md:row-span-2 md:p-2', soldOut && 'opacity-60']"
  >
    <span
      class="relative grid shrink-0 place-items-center overflow-hidden rounded-[20px] will-change-transform after:absolute after:inset-0 after:bg-[radial-gradient(130%_80%_at_78%_14%,rgba(255,255,255,0.26),transparent_56%)]"
      :class="[coverClass, lead ? 'max-md:aspect-square max-md:w-[42%] md:min-h-32 md:flex-1' : 'aspect-[16/10]']"
    >
      <img v-if="coverImage" :src="coverImage" :alt="title" loading="lazy" class="absolute inset-0 h-full w-full object-contain" @error="imageErrored = true" />
      <Package v-else class="relative z-[1] text-white" :class="lead ? 'h-20 w-20' : 'h-12 w-12'" />
      <PawPrint class="absolute -bottom-2 -right-2 z-[1] h-12 w-12 rotate-[-14deg] text-white/25" aria-hidden="true" />
      <!-- 封面左上角只放一个最重要的标记：售罄 > 会员价 > 促销 > 批发 > 活动 -->
      <span v-if="flag" class="absolute left-2 top-2 z-[2] rounded-full px-2 text-[11px] font-bold leading-[22px]" :class="flag.tone">{{ flag.label }}</span>
    </span>

    <div class="flex min-w-0 flex-1 flex-col px-2.5 pb-2 pt-3" :class="lead && 'md:flex-none md:px-3.5 md:pb-3 md:pt-4'">
      <h3 class="line-clamp-2 text-sm font-bold leading-snug text-foreground" :class="lead && 'max-md:text-base md:line-clamp-1 md:text-xl md:tracking-tight'">
        {{ title }}
      </h3>
      <p v-if="lead && description" class="mt-1 hidden truncate text-[13px] text-muted-foreground md:block">{{ description }}</p>

      <!-- 一行状态：⚡自动交付 + 至多一个小字标签（首个 tag / 库存紧张），不再堆徽标 -->
      <div class="mt-1.5 flex min-w-0 items-center gap-x-2 text-xs text-muted-foreground">
        <span class="inline-flex shrink-0 items-center gap-1">
          <Zap v-if="product.fulfillment_type === 'auto'" class="h-3 w-3 fill-current text-[color:var(--teal)]" aria-hidden="true" />
          <Clock v-else class="h-3 w-3 text-[color:var(--gold-strong)]" aria-hidden="true" />
          {{ getFulfillmentTypeLabel(product.fulfillment_type) }}
        </span>
        <span v-if="firstTag" class="min-w-0 truncate rounded-md bg-[color:var(--red-soft)] px-1.5 leading-5 text-[color:var(--ink)]">{{ firstTag }}</span>
        <span v-else-if="product.stock_status === 'low_stock'" class="shrink-0 font-semibold text-[color:var(--gold-strong)]">{{ getStockStatusLabel(product) }}</span>
      </div>

      <!-- 价格与购买分列两端、互不遮挡：金额与币种分开排，币种小字跟随 -->
      <div class="mt-auto flex items-end justify-between gap-2 pt-3">
        <div class="flex min-w-0 flex-col tabular-nums">
          <span
            v-if="price.discounted"
            class="truncate text-[11px] leading-tight text-muted-foreground line-through"
            :aria-label="t('products.originalPriceAria', { price: formatPrice(product.price_amount, siteCurrency) })"
          >{{ formatPrice(product.price_amount, siteCurrency) }}</span>
          <span class="flex items-baseline gap-1 whitespace-nowrap" :class="price.tone" :aria-label="price.aria">
            <b class="text-[19px] font-extrabold leading-tight tracking-tight" :class="lead && 'md:text-[28px]'">{{ formatPrice(price.amount, '') }}</b>
            <span v-if="siteCurrency" class="text-[11px] font-semibold text-muted-foreground" :class="lead && 'md:text-[13px]'">{{ siteCurrency }}</span>
          </span>
        </div>
        <button
          v-if="lead"
          type="button"
          class="h-8 shrink-0 whitespace-nowrap rounded-full bg-[color:var(--teal)] px-3 text-[13px] font-bold text-[color:var(--on-teal)] transition hover:bg-[color:var(--teal-strong)] disabled:opacity-40 md:h-10 md:px-5 md:text-sm"
          :disabled="soldOut"
          @click.prevent.stop="$emit('quickBuy', product)"
        >
          {{ soldOut ? t('products.stockStatus.outOfStock') : t('quickBuy.buyNow') }}
        </button>
        <button
          v-else
          type="button"
          class="grid h-9 w-9 shrink-0 place-items-center rounded-full bg-[color:var(--teal-soft)] text-[color:var(--teal-strong)] transition hover:bg-[color:var(--teal)] hover:text-[color:var(--on-teal)] disabled:pointer-events-none disabled:opacity-40"
          :aria-label="t('products.quickBuyAria')"
          :disabled="soldOut"
          @click.prevent.stop="$emit('quickBuy', product)"
        >
          <ShoppingCart class="h-4 w-4" />
        </button>
      </div>
    </div>
  </RouterLink>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Clock, Package, PawPrint, ShoppingCart, Zap } from 'lucide-vue-next'
import { getFirstImageUrl, getImageUrl } from '../../../utils/image'
import { useLocalized, useProductLabels } from '../../../composables/useProduct'

const props = withDefaults(defineProps<{
  product: any
  index?: number
  /** 类目首位的大卡：占 2 列 2 行，带描述和购买按钮 */
  lead?: boolean
}>(), { index: 0, lead: false })

defineEmits<{ quickBuy: [product: any] }>()

const { t } = useI18n()
const { getLocalizedText, siteCurrency, formatPrice } = useLocalized()
const {
  getStockStatusLabel, getFulfillmentTypeLabel,
  isSoldOut, hasPromotionPrice, getPromotionPriceAmount, hasWholesalePrices, hasPromotionRules, getCardExclusivePrice,
} = useProductLabels()

// 封面渐变：蜜桃 / 深青 / 蜜桃红 / 杏色 / 深青墨，轮换不撞色
const covers = [
  'bg-[linear-gradient(135deg,#ffb59e,var(--red))]',
  'bg-[linear-gradient(135deg,#1b7f7a,var(--teal))]',
  'bg-[linear-gradient(135deg,#f08a80,var(--plum))]',
  'bg-[linear-gradient(135deg,#ffc9a3,var(--gold))]',
  'bg-[linear-gradient(135deg,#33514f,var(--teal-strong))]',
]
const coverClass = computed(() => covers[(props.index ?? 0) % covers.length])

const title = computed(() => getLocalizedText(props.product?.title))
const description = computed(() => getLocalizedText(props.product?.description))
const soldOut = computed(() => isSoldOut(props.product))
const exclusivePrice = computed(() => getCardExclusivePrice(props.product))
const firstTag = computed(() => {
  const tag = (props.product?.tags || [])[0]
  return typeof tag === 'string' && tag.trim() ? tag.trim() : ''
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
    return { amount: exclusivePrice.value, discounted: true, tone: 'text-[color:var(--gold-strong)]', aria: undefined }
  }
  if (hasPromotionPrice(p)) {
    const amount = getPromotionPriceAmount(p)
    return { amount, discounted: true, tone: 'text-primary', aria: t('products.promotionPriceAria', { price: formatPrice(amount, siteCurrency.value) }) }
  }
  return {
    amount: p.price_amount,
    discounted: false,
    tone: soldOut.value ? 'text-muted-foreground' : 'text-foreground',
    aria: t('products.priceAria', { price: formatPrice(p.price_amount, siteCurrency.value) }),
  }
})

// 封面标记择一（对齐 classic 优先级），不再与状态行重复堆叠
const flag = computed<{ label: string; tone: string } | null>(() => {
  const p = props.product
  if (soldOut.value) return { label: t('products.stockStatus.outOfStock'), tone: 'bg-[color:var(--ink)] text-[color:var(--bg)]' }
  if (exclusivePrice.value !== null) return { label: t('products.memberPriceTag'), tone: 'bg-[color:var(--gold)] text-[color:var(--ink)]' }
  if (hasPromotionPrice(p)) return { label: t('products.promotionTag'), tone: 'bg-[color:var(--red-strong)] text-white' }
  if (hasWholesalePrices(p)) return { label: t('products.wholesaleTag'), tone: 'bg-[color:var(--teal)] text-[color:var(--on-teal)]' }
  if (hasPromotionRules(p)) return { label: t('products.promotionBadge'), tone: 'bg-[color:var(--gold)] text-[color:var(--ink)]' }
  return null
})
</script>
