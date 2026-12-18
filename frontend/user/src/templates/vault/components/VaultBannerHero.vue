<template>
  <!-- embedded：放进首页双栏网格时去掉外层容器约束并撑满栏高（对齐 classic hero 8/12 栏） -->
  <section :class="embedded ? 'h-full min-w-0' : 'mx-auto w-full max-w-[1180px] px-4 pt-4 sm:px-6'">
    <div
      class="vault-hero relative overflow-hidden rounded-3xl shadow-[var(--shadow)]"
      :class="embedded && 'vault-hero--embedded h-full'"
      @touchstart="onBannerTouchStart"
      @touchend="onBannerTouchEnd"
    >
      <!-- 订订猫装饰：纯 SVG 猫脸 + 爪印，不依赖图片文件 -->
      <svg class="vault-hero-paws" viewBox="0 0 1180 260" preserveAspectRatio="xMidYMid slice" aria-hidden="true">
        <defs>
          <g id="vault-paw">
            <ellipse cx="0" cy="10" rx="13" ry="10" />
            <ellipse cx="-16" cy="-4" rx="6" ry="8" transform="rotate(-18 -16 -4)" />
            <ellipse cx="-6" cy="-12" rx="6" ry="8.5" transform="rotate(-6 -6 -12)" />
            <ellipse cx="6" cy="-12" rx="6" ry="8.5" transform="rotate(6 6 -12)" />
            <ellipse cx="16" cy="-4" rx="6" ry="8" transform="rotate(18 16 -4)" />
          </g>
        </defs>
        <use href="#vault-paw" transform="translate(560 52) rotate(-14) scale(0.9)" />
        <use href="#vault-paw" transform="translate(648 196) rotate(12) scale(0.7)" />
        <use href="#vault-paw" transform="translate(1086 222) rotate(-10) scale(1.15)" />
        <use href="#vault-paw" transform="translate(452 224) rotate(16) scale(0.6)" />
      </svg>
      <svg class="vault-hero-cat" viewBox="0 0 220 200" aria-hidden="true">
        <circle cx="110" cy="104" r="88" class="vault-cat-moon" />
        <path d="M52 78 L40 22 L92 48 Z" class="vault-cat-fur" />
        <path d="M168 78 L180 22 L128 48 Z" class="vault-cat-fur" />
        <path d="M56 66 L50 36 L80 52 Z" class="vault-cat-ear" />
        <path d="M164 66 L170 36 L140 52 Z" class="vault-cat-ear" />
        <ellipse cx="110" cy="112" rx="72" ry="62" class="vault-cat-fur" />
        <path d="M66 108 q10 10 20 0" class="vault-cat-line" />
        <path d="M134 108 q10 10 20 0" class="vault-cat-line" />
        <path d="M104 126 h12 l-6 7 Z" class="vault-cat-nose" />
        <path d="M110 133 q0 8 -10 8 M110 133 q0 8 10 8" class="vault-cat-line" />
        <path d="M34 122 l30 4 M36 140 l28 -4 M186 122 l-30 4 M184 140 l-28 -4" class="vault-cat-whisker" />
        <path d="M88 62 q4 16 0 30 M110 58 q0 18 0 32 M132 62 q-4 16 0 30 M48 96 q16 6 28 4 M172 96 q-16 6 -28 4" class="vault-cat-stripe" />
        <circle cx="76" cy="108" r="7" class="vault-cat-eye" /><circle cx="144" cy="108" r="7" class="vault-cat-eye" />
        <circle cx="62" cy="130" r="9" class="vault-cat-blush" />
        <circle cx="158" cy="130" r="9" class="vault-cat-blush" />
      </svg>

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
.vault-hero-paws {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  fill: #fafaf7;
  opacity: 0.16;
  pointer-events: none;
}
.vault-hero-cat {
  position: absolute;
  right: clamp(10px, 5vw, 72px);
  top: 50%;
  width: clamp(132px, 19vw, 212px);
  transform: translateY(-50%) rotate(3deg);
  pointer-events: none;
}
.vault-cat-moon { fill: #dceee4; opacity: 0.92; }
.vault-cat-fur { fill: #fafaf7; }
.vault-cat-ear { fill: #e8b7c3; }
.vault-cat-nose { fill: #e58aa5; }
.vault-cat-blush { fill: #dceee4; opacity: 0.55; }
.vault-cat-line {
  fill: none;
  stroke: #33413b;
  stroke-width: 5;
  stroke-linecap: round;
}
.vault-cat-stripe { fill:none; stroke:#7d8b92; stroke-width:6; stroke-linecap:round; }
.vault-cat-eye { fill:#2f7d5b; }
.vault-cat-whisker {
  stroke: #33413b;
  stroke-width: 3.5;
  stroke-linecap: round;
  opacity: 0.85;
}
.vault-hero--embedded .vault-hero-cat { width: clamp(120px, 15vw, 184px); }
@media (max-width: 640px) {
  .vault-hero-cat { right: -64px; opacity: 0.16; }
  .vault-hero-paws { opacity: 0.1; }
}
</style>
