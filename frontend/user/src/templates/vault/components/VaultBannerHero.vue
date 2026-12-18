<template>
  <!-- embedded：放进首页双栏网格时去掉外层容器约束并撑满栏高（对齐 classic hero 8/12 栏） -->
  <section :class="embedded ? 'h-full min-w-0' : 'mx-auto w-full max-w-[1180px] px-4 pt-4 sm:px-6'">
    <div
      class="vault-hero relative overflow-hidden rounded-3xl shadow-[var(--shadow)]"
      :class="embedded && 'vault-hero--embedded h-full'"
      @touchstart="onBannerTouchStart"
      @touchend="onBannerTouchEnd"
    >
      <!-- banner 主题图：真起司猫茉莉花环（后台 banner image）；移动端淡化退为背景，避免猫脸压字 -->
      <img v-if="heroImage" :src="heroImage" alt="" aria-hidden="true" class="absolute inset-0 h-full w-full object-cover object-right opacity-35 sm:opacity-100" />
      <!-- 左侧深绿渐变罩：文字区始终压在深色上，猫图再大也不遮字 -->
      <div aria-hidden="true" class="vault-hero-shade pointer-events-none absolute inset-0"></div>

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

        <!-- 文字区限宽：桌面只占左 56%，标题在猫脸前换行；移动端猫图已淡化，文字可放宽 -->
        <div class="mt-auto max-w-[88%] space-y-2.5 sm:max-w-[56%]">
          <span class="inline-flex items-center gap-1.5 rounded-full border border-white/25 bg-black/45 px-3 py-1 text-[12px] font-bold uppercase tracking-[0.04em] text-white backdrop-blur-sm">
            <PawPrint class="h-3.5 w-3.5" /> {{ t('vault.hero.badge') }}
          </span>
          <h1 class="text-[24px] font-extrabold leading-[1.18] text-white [text-shadow:0_1px_12px_rgba(18,64,42,0.45)] sm:text-[30px] md:text-[34px]">{{ heroTitle }}</h1>
          <p class="line-clamp-2 max-w-[46ch] text-sm leading-relaxed text-white/90 [text-shadow:0_1px_8px_rgba(18,64,42,0.5)] sm:text-[15px]">{{ heroSubtitle }}</p>

          <div class="flex flex-wrap items-center gap-3 pt-1.5">
            <button
              type="button"
              class="inline-flex min-h-[40px] items-center gap-2 rounded-full bg-white px-5 py-2.5 text-sm font-bold text-[color:var(--ink)] transition hover:scale-[1.03]"
              @click="goToHeroLink"
            >
              {{ t('home.hero.cta') }}
              <ArrowRight class="h-4 w-4" />
            </button>
            <a href="/redeem" class="inline-flex min-h-[40px] items-center gap-2 rounded-full border border-white/45 bg-black/30 px-5 py-2.5 text-sm font-bold text-white backdrop-blur-sm transition hover:bg-black/45">
              {{ t('vault.redeemNow') }}
            </a>
            <RouterLink to="/beginner" class="inline-flex min-h-[40px] items-center gap-2 rounded-full bg-[#fff3c4] px-5 py-2.5 text-sm font-bold text-[color:var(--ink)] transition hover:scale-[1.03]">
              <Sprout class="h-4 w-4" />
              {{ t('vault.beginnerEntry') }}
            </RouterLink>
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
import { ArrowRight, ChevronLeft, ChevronRight, PawPrint, Sprout } from 'lucide-vue-next'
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
/* 文字罩：左深右透，桌面在猫脸前收尾；移动端整幅压暗保可读 */
.vault-hero-shade {
  background: linear-gradient(94deg, rgba(20, 70, 46, 0.94) 0%, rgba(20, 70, 46, 0.82) 52%, rgba(20, 70, 46, 0.38) 82%, rgba(20, 70, 46, 0.12) 100%);
}
@media (min-width: 640px) {
  .vault-hero-shade {
    background: linear-gradient(94deg, rgba(20, 70, 46, 0.9) 0%, rgba(20, 70, 46, 0.78) 44%, rgba(20, 70, 46, 0.28) 64%, transparent 78%);
  }
}
</style>
