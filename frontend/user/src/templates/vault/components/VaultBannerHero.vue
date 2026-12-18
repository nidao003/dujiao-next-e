<template>
  <section v-if="showHeroSection" class="mx-auto w-full max-w-[1180px] px-4 pt-4 sm:px-6">
    <div
      class="vault-hero relative overflow-hidden rounded-2xl shadow-[var(--shadow)]"
      @touchstart="onBannerTouchStart"
      @touchend="onBannerTouchEnd"
    >
      <!-- 无文字品牌背景：纯 CSS 渐变 + 几何图形，文案只保留 HTML 一层 -->
      <div class="vault-hero-grid" aria-hidden="true"></div>
      <div class="vault-hero-mark" aria-hidden="true"><span></span><span></span><i></i></div>

      <!-- Loading skeleton -->
      <div v-if="bannerLoading" class="relative flex min-h-[168px] flex-col justify-end gap-3 p-5 sm:min-h-[196px] sm:p-7 md:min-h-[216px] md:p-8">
        <div class="h-6 w-24 animate-pulse rounded-full bg-white/30"></div>
        <div class="h-8 w-3/4 max-w-[520px] animate-pulse rounded-lg bg-white/30"></div>
        <div class="h-4 w-1/2 max-w-[360px] animate-pulse rounded bg-white/25"></div>
      </div>

      <!-- Content -->
      <div v-else class="relative flex min-h-[168px] flex-col justify-between gap-3 p-5 sm:min-h-[196px] sm:p-7 md:min-h-[216px] md:p-8">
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
            <Zap class="h-3.5 w-3.5" /> {{ t('vault.hero.badge') }}
          </span>
          <h2 class="max-w-[18ch] text-[26px] font-extrabold leading-[1.15] text-white sm:text-[32px] md:text-[36px]">{{ heroTitle }}</h2>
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
import { ArrowRight, ChevronLeft, ChevronRight, Zap } from 'lucide-vue-next'
import { useBannerCarousel } from '../../../composables/useBannerCarousel'

const { t } = useI18n()

const {
  banners,
  bannerLoading,
  currentBannerIndex,
  bannerCount,
  showHeroSection,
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
.vault-hero {
  background:
    radial-gradient(560px 300px at 88% -10%, rgba(20, 184, 166, 0.38), transparent 62%),
    radial-gradient(520px 320px at 72% 118%, rgba(124, 58, 237, 0.42), transparent 64%),
    linear-gradient(112deg, #070b18 0%, #0b1226 52%, #131a38 100%);
}
.vault-hero-grid {
  position: absolute;
  inset: 0;
  background:
    repeating-linear-gradient(115deg, rgba(148, 163, 255, 0.09) 0 1px, transparent 1px 26px),
    linear-gradient(90deg, rgba(7, 11, 24, 0.55), transparent 58%);
  mask-image: linear-gradient(90deg, transparent 30%, black 78%);
  -webkit-mask-image: linear-gradient(90deg, transparent 30%, black 78%);
}
.vault-hero-mark {
  position: absolute;
  right: clamp(18px, 7vw, 96px);
  top: 50%;
  width: clamp(120px, 17vw, 196px);
  aspect-ratio: 1.35;
  transform: translateY(-50%);
  opacity: 0.95;
}
.vault-hero-mark span {
  position: absolute;
  left: 50%;
  width: 78%;
  height: 52%;
  transform: translateX(-50%) rotate(45deg) skew(-18deg, -18deg);
  border-radius: 14px;
}
.vault-hero-mark span:first-child { top: 0; background: linear-gradient(135deg, #2dd4bf, #0d9488); }
.vault-hero-mark span:last-of-type { bottom: 0; background: linear-gradient(135deg, #a78bfa, #6d28d9); }
.vault-hero-mark i {
  position: absolute;
  left: 50%;
  top: 50%;
  width: 17px;
  height: 17px;
  border-radius: 999px;
  background: #070b18;
  transform: translate(-50%, -50%);
}
@media (max-width: 640px) {
  .vault-hero-mark { right: -34px; opacity: 0.38; }
}
</style>
