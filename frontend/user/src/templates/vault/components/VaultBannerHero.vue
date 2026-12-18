<template>
  <!-- embedded：放进首页双栏网格时去掉外层容器约束并撑满栏高（对齐 classic hero 8/12 栏） -->
  <section :class="embedded ? 'h-full min-w-0' : 'mx-auto w-full max-w-[1180px] px-4 pt-4 sm:px-6'">
    <div
      class="vault-hero relative overflow-hidden rounded-3xl shadow-[var(--shadow)]"
      :class="embedded && 'vault-hero--embedded h-full'"
      @touchstart="onBannerTouchStart"
      @touchend="onBannerTouchEnd"
    >
      <!-- banner 主题图：真起司猫茉莉花环（后台 banner image） -->
      <img v-if="heroImage" :src="heroImage" alt="" aria-hidden="true" class="absolute inset-0 h-full w-full object-cover object-right" />

      <!-- Loading skeleton -->
      <div v-if="bannerLoading" class="relative flex h-full min-h-[168px] flex-col justify-end gap-3 p-5 sm:min-h-[196px] sm:p-7 md:min-h-[216px] md:p-8">
        <div class="h-6 w-24 animate-pulse rounded-full bg-white/30"></div>
        <div class="h-8 w-3/4 max-w-[520px] animate-pulse rounded-lg bg-white/30"></div>
        <div class="h-4 w-1/2 max-w-[360px] animate-pulse rounded bg-white/25"></div>
      </div>

      <!-- Content -->
      <div v-else class="relative flex h-full min-h-[168px] flex-col justify-between gap-3 p-5 sm:min-h-[196px] sm:p-7 md:min-h-[216px] md:p-8">
        <div v-if="bannerCount > 1" class="flex items-center justify-end gap-2">
          <button
            type="button"
            class="grid h-9 w-9 place-items-center rounded-full border border-white/30 bg-black/25 text-white transition hover:bg-black/45"
            :aria-label="t('common.previousBanner')"
            @click="handlePrevHeroBanner"
          >
            <ChevronLeft class="h-4 w-4" />
          </button>
          <button
            type="button"
            class="grid h-9 w-9 place-items-center rounded-full border border-white/30 bg-black/25 text-white transition hover:bg-black/45"
            :aria-label="t('common.nextBanner')"
            @click="handleNextHeroBanner"
          >
            <ChevronRight class="h-4 w-4" />
          </button>
        </div>

        <div class="mt-auto max-w-[640px] space-y-2.5">
          <span class="inline-flex items-center gap-1.5 rounded-full border border-white/25 bg-black/45 px-3 py-1 text-[12px] font-bold uppercase tracking-[0.04em] text-white backdrop-blur-sm">
            <PawPrint class="h-3.5 w-3.5" /> {{ t('vault.hero.badge') }}
          </span>
          <h1 class="max-w-[18ch] text-[26px] font-extrabold leading-[1.15] text-white sm:text-[32px] md:text-[36px]">{{ heroTitle }}</h1>
          <p class="line-clamp-2 max-w-[52ch] text-sm leading-relaxed text-white/80 sm:text-[15px]">{{ heroSubtitle }}</p>

          <div class="flex flex-wrap items-center gap-3 pt-1.5">
            <button
              type="button"
              class="inline-flex min-h-[40px] items-center gap-2 rounded-full bg-white px-5 py-2.5 text-sm font-bold text-[color:var(--ink)] transition hover:scale-[1.03]"
              @click="goToHeroLink"
            >
              {{ t('home.hero.cta') }}
              <ArrowRight class="h-4 w-4" />
            </button>
            <a href="/redeem" class="inline-flex min-h-[40px] items-center gap-2 rounded-full border border-white/35 bg-white/10 px-5 py-2.5 text-sm font-bold text-white backdrop-blur-sm transition hover:bg-white/20">
              {{ t('vault.redeemNow') }}
            </a>
          </div>
        </div>

        <div v-if="bannerCount > 1" class="flex items-center gap-2">
          <button
            v-for="(_, idx) in banners"
            :key="`vault-banner-dot-${idx}`"
            type="button"
            class="h-2 rounded-full transition-all"
            :class="idx === currentBannerIndex ? 'w-6 bg-white' : 'w-2 bg-white/45 hover:bg-white/70'"
            :aria-label="t('common.switchBanner', { n: idx + 1 })"
            @click="selectHeroBanner(idx)"
          ></button>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { ArrowRight, ChevronLeft, ChevronRight, PawPrint } from 'lucide-vue-next'
import { useBannerCarousel } from '../../../composables/useBannerCarousel'

withDefaults(defineProps<{ embedded?: boolean }>(), { embedded: false })

const { t } = useI18n()

const {
  banners,
  bannerLoading,
  currentBannerIndex,
  bannerCount,
  heroImage,
  heroTitle,
  heroSubtitle,
  loadBanners,
  handleNextHeroBanner,
  handlePrevHeroBanner,
  selectHeroBanner,
  goToHeroLink,
  onBannerTouchStart,
  onBannerTouchEnd,
  stopHeroAutoPlay,
} = useBannerCarousel()

onMounted(() => { void loadBanners() })
onUnmounted(() => stopHeroAutoPlay())
</script>

<style scoped>
/* 深绿 → 清新绿 → 银灰光晕（银灰虎斑起司猫）；左侧压暗保文案对比度 */
.vault-hero {
  background:
    radial-gradient(480px 280px at 86% 8%, rgba(220, 238, 228, 0.5), transparent 62%),
    radial-gradient(520px 320px at 78% 122%, rgba(215, 222, 226, 0.35), transparent 66%),
    linear-gradient(112deg, #25684b 0%, #2f7d5b 58%, #5da883 118%);
}
</style>
