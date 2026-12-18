<template>
  <RouterLink :to="`/products/${product.slug}`" class="group flex h-full flex-col gap-2.5 rounded-2xl border bg-card p-3 text-left transition hover:-translate-y-[3px] hover:border-hairline-strong hover:shadow-[var(--shadow)]" :class="{ 'opacity-[0.74]': soldOut }">
    <div class="flex flex-col items-stretch gap-[11px]">
      <span
        class="relative grid h-[104px] sm:h-[124px] w-full flex-none place-items-center overflow-hidden rounded-[20px] will-change-transform after:absolute after:inset-0 after:bg-[radial-gradient(130%_80%_at_78%_14%,rgba(255,255,255,0.26),transparent_56%)]"
        :class="coverClass"
      >
        <img v-if="coverImage" :src="coverImage" :alt="title" loading="lazy" class="absolute inset-0 h-full w-full object-contain" @error="imageErrored = true" />
        <Package v-else class="relative z-[1] h-[58px] w-[58px] text-white" />
        <PawPrint class="absolute -bottom-2 -right-2 z-[1] h-12 w-12 rotate-[-14deg] text-white/25" aria-hidden="true" />
      </span>
      <div class="flex min-w-0 flex-col gap-0.5 px-1">
        <span v-if="categoryName" class="truncate text-[11px] font-bold uppercase tracking-wide text-[color:var(--teal-strong)]">{{ categoryName }}</span>
        <h3 class="line-clamp-2 min-h-[2.5em] text-base font-extrabold leading-[1.28] text-foreground sm:text-[17px]">{{ title }}</h3>
      </div>
    </div>

    <!-- 属性徽章：交付方式 · 购买类型 · 库存 -->
    <div class="mx-1 flex flex-wrap items-center gap-1.5">
      <span v-for="(tag, i) in (product.tags || []).slice(0, 2)" :key="'tag' + i" class="inline-flex max-w-full items-center truncate rounded-full bg-[#ffb59e] px-2 py-[3px] text-[11.5px] font-bold text-[#173a37]">{{ tag }}</span>
      <span class="inline-flex items-center gap-1 rounded-full bg-[color:var(--teal-soft)] px-2 py-[3px] text-[11.5px] font-bold text-[color:var(--teal-strong)]">
        <component :is="product.fulfillment_type === 'auto' ? Zap : Pencil" class="h-3 w-3" />
        {{ getFulfillmentTypeLabel(product.fulfillment_type) }}
      </span>
      <span class="inline-flex items-center gap-1 rounded-full px-2 py-[3px] text-[11.5px] font-bold" :class="product.purchase_type === 'guest' ? 'bg-[color:var(--gold-soft)] text-[color:var(--gold-strong)]' : 'bg-[color:var(--teal-soft)] text-[color:var(--teal-strong)]'">
        <component :is="product.purchase_type === 'guest' ? UserPlus : Lock" class="h-3 w-3" />
        {{ getPurchaseTypeLabel(product.purchase_type) }}
      </span>
      <span class="inline-flex items-center gap-1 rounded-full px-2 py-[3px] text-[11.5px] font-bold" :class="stockPill.tone">
        <component :is="stockPill.icon" class="h-3 w-3" />
        {{ stockPill.label }}
      </span>
    </div>

    <div class="mt-auto flex items-end justify-between gap-2 px-1">
      <div class="flex min-w-0 flex-col gap-1">
        <div class="flex flex-nowrap items-baseline gap-x-1.5 whitespace-nowrap">
          <template v-if="exclusivePrice !== null">
            <span class="text-[19px] font-extrabold leading-none tabular-nums whitespace-nowrap sm:text-[22px] text-[color:var(--gold-strong)]">{{ formatPrice(exclusivePrice, siteCurrency) }}</span>
            <span class="whitespace-nowrap text-[13px] font-semibold text-muted-foreground line-through sm:text-sm">{{ formatPrice(product.price_amount, siteCurrency) }}</span>
          </template>
          <template v-else-if="promo">
            <span class="text-[19px] font-extrabold leading-none tabular-nums whitespace-nowrap sm:text-[22px] text-primary">{{ formatPrice(getPromotionPriceAmount(product), siteCurrency) }}</span>
            <span class="whitespace-nowrap text-[13px] font-semibold text-muted-foreground line-through sm:text-sm">{{ formatPrice(product.price_amount, siteCurrency) }}</span>
          </template>
          <span v-else class="text-[19px] font-extrabold leading-none tabular-nums whitespace-nowrap sm:text-[22px] text-foreground">{{ formatPrice(product.price_amount, siteCurrency) }}</span>
        </div>
        <span v-if="priceSignal" class="inline-flex w-fit items-center rounded-full px-2 py-[3px] text-[11.5px] font-bold" :class="priceSignal.tone">{{ priceSignal.label }}</span>
      </div>
      <span v-if="soldOut" class="inline-flex flex-none items-center rounded-full border-2 border-hairline-strong px-3.5 py-1.5 text-[13px] font-bold text-foreground" aria-disabled="true">{{ t('products.stockStatus.outOfStock') }}</span>
      <button
        v-else
        type="button"
        class="inline-flex flex-none items-center gap-1.5 whitespace-nowrap rounded-full bg-[color:var(--teal)] px-3.5 py-2 text-[13px] font-bold text-[color:var(--on-teal)] shadow-sm transition hover:bg-[color:var(--teal-strong)] active:scale-[0.98] sm:px-4"
        :aria-label="t('products.quickBuyAria')"
        @click.prevent.stop="$emit('quickBuy', product)"
      >
        <Zap class="h-3.5 w-3.5" />
        {{ t('products.quickBuy') }}
      </button>
    </div>
  </RouterLink>
</template>

<script setup lang="ts">
import { computed, ref, type Component } from 'vue'
import { useI18n } from 'vue-i18n'
import { AlarmClock, Lock, Package, PawPrint, Pencil, UserPlus, XCircle, Zap } from 'lucide-vue-next'
import { getFirstImageUrl, getImageUrl } from '../../../utils/image'
import { useLocalized, useProductLabels } from '../../../composables/useProduct'

const props = withDefaults(defineProps<{ product: any; index?: number }>(), { index: 0 })

defineEmits<{ quickBuy: [product: any] }>()

const { t } = useI18n()
const { getLocalizedText, siteCurrency, formatPrice } = useLocalized()
const {
  getStockStatusLabel, getPurchaseTypeLabel, getFulfillmentTypeLabel,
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
const categoryName = computed(() => getLocalizedText(props.product?.category?.name))
const soldOut = computed(() => isSoldOut(props.product))
const promo = computed(() => hasPromotionPrice(props.product))
const exclusivePrice = computed(() => getCardExclusivePrice(props.product))

const imageErrored = ref(false)
const coverImage = computed(() => {
  if (imageErrored.value) return ''
  const primary = getFirstImageUrl(props.product?.images)
  if (primary) return primary
  const icon = props.product?.category?.icon
  return icon ? getImageUrl(icon) : ''
})

const stockPill = computed<{ tone: string; icon: Component; label: string }>(() => {
  if (soldOut.value) {
    return { tone: 'bg-secondary text-muted-foreground', icon: XCircle, label: t('products.stockStatus.outOfStock') }
  }
  if (props.product?.stock_status === 'low_stock') {
    return { tone: 'bg-[color:var(--gold-soft)] text-[color:var(--gold-strong)]', icon: AlarmClock, label: getStockStatusLabel(props.product) }
  }
  return { tone: 'bg-[color:var(--teal-soft)] text-[color:var(--teal-strong)]', icon: Zap, label: getStockStatusLabel(props.product) }
})

// 价签徽章：促销 / 批发 / 活动（择一，对齐 classic 优先级）
const priceSignal = computed<{ tone: string; label: string } | null>(() => {
  if (exclusivePrice.value !== null) return { tone: 'bg-[color:var(--gold-soft)] text-[color:var(--gold-strong)]', label: t('products.memberPriceTag') }
  if (promo.value) return { tone: 'bg-primary/10 text-primary', label: t('products.promotionTag') }
  if (hasWholesalePrices(props.product)) return { tone: 'bg-[color:var(--teal-soft)] text-[color:var(--teal-strong)]', label: t('products.wholesaleTag') }
  if (hasPromotionRules(props.product)) return { tone: 'bg-[color:var(--gold-soft)] text-[color:var(--gold-strong)]', label: t('products.promotionBadge') }
  return null
})
</script>
