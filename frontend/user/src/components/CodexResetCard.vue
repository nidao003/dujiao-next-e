<template>
  <!--
    ChatGPT / Codex 额度重置概率小卡：数据来自 codex-reset.com 公开 API，前端直连 + 5 分钟缓存。
    失败/超时/数据过期整卡不渲染（不显示假数）；同屏注明并链接数据源（数据源使用条件）。
    classic=充鸭鸭鸭黄，vault=订订猫清新绿大圆角；compact 用于商品页购买区下方。
  -->
  <section
    v-if="forecast"
    class="group relative border transition hover:shadow-md"
    :class="[
      compact ? 'rounded-[20px] p-4 sm:p-5' : 'rounded-[24px] p-5 sm:p-6',
      isVault
        ? 'border-[#bcdcc9] bg-gradient-to-r from-[#eef7f0] via-[#f4faf5] to-[#fbfdfb]'
        : 'border-[#ffe08a] bg-gradient-to-r from-[#fff8e1] via-[#fffdf4] to-white',
    ]"
    :aria-label="t('codexReset.title')"
  >
    <!-- 整卡可点进独立重置页；卡内外部链接用 relative z-10 盖在拉伸链接之上 -->
    <RouterLink to="/reset" class="absolute inset-0 z-0 rounded-[inherit]" :aria-label="t('codexReset.viewDetail')" />
    <div class="flex flex-wrap items-start justify-between gap-x-4 gap-y-2">
      <div class="min-w-0">
        <h2
          class="flex items-center gap-2 font-extrabold leading-snug"
          :class="[compact ? 'text-[16px]' : 'text-[18px] sm:text-[20px]', isVault ? 'text-[#173d2a]' : 'text-[#3a2c00]']"
        >
          <span
            class="grid shrink-0 place-items-center rounded-xl"
            :class="[compact ? 'h-8 w-8' : 'h-9 w-9', isVault ? 'bg-[#2f7d5b] text-white' : 'bg-[#ffc61a] text-[#3a2c00]']"
            aria-hidden="true"
          >
            <Radar :class="compact ? 'h-4.5 w-4.5' : 'h-5 w-5'" />
          </span>
          {{ t('codexReset.title') }}
        </h2>
      </div>

    </div>

    <div class="mt-4 grid gap-3" :class="stats.length === 1 ? 'grid-cols-1' : 'grid-cols-2'">
      <div v-for="stat in stats" :key="stat.label" class="rounded-2xl bg-white/75 px-4 py-3">
        <div class="text-[12.5px] font-bold" :class="isVault ? 'text-[#3d5c4b]' : 'text-[#6b5200]'">{{ stat.label }}</div>
        <div class="mt-0.5 flex items-baseline gap-1">
          <span class="text-[30px] font-extrabold leading-none tabular-nums sm:text-[34px]" :class="isVault ? 'text-[#173d2a]' : 'text-[#3a2c00]'">{{ stat.percent }}</span>
          <span class="text-sm font-bold" :class="isVault ? 'text-[#2f7d5b]' : 'text-[#92600a]'">%</span>
        </div>
        <div class="mt-2 h-1.5 overflow-hidden rounded-full" :class="isVault ? 'bg-[#d8ecdf]' : 'bg-[#ffedb3]'" aria-hidden="true">
          <div
            class="h-full rounded-full transition-[width] duration-500"
            :class="isVault ? 'bg-[#2f7d5b]' : 'bg-[#f5b301]'"
            :style="{ width: `${stat.percent}%` }"
          ></div>
        </div>
      </div>
    </div>

    <p v-if="forecast.commitmentPercent != null" class="mt-2.5 text-[12px] leading-relaxed opacity-75" :class="isVault ? 'text-[#3d5c4b]' : 'text-[#6b5200]'">
      {{ t('codexReset.cadenceRef', { p24: forecast.prob24h, p48: forecast.prob48h }) }}
    </p>

    <p class="mt-3 flex items-center gap-2 text-[12.5px] leading-relaxed" :class="isVault ? 'text-[#3d5c4b]' : 'text-[#6b5200]'">
      <span>{{ t('codexReset.updatedAt', { time: updatedText }) }}</span>
      <span class="ml-auto inline-flex items-center gap-0.5 font-bold">
        {{ t('codexReset.viewDetail') }}
        <ArrowRight class="h-3.5 w-3.5 transition-transform group-hover:translate-x-0.5" aria-hidden="true" />
      </span>
    </p>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ArrowRight, Radar } from 'lucide-vue-next'
import { codexResetDisplayStats, fetchCodexResetForecast, type CodexResetForecast } from '../utils/codexReset'

const props = withDefaults(defineProps<{ variant?: 'classic' | 'vault'; compact?: boolean }>(), {
  variant: 'classic',
  compact: false,
})
const { t, locale } = useI18n()

const isVault = computed(() => props.variant === 'vault')
const forecast = ref<CodexResetForecast | null>(null)

const stats = computed(() => {
  if (!forecast.value) return []
  return codexResetDisplayStats(forecast.value).map((stat) => ({
    percent: stat.percent,
    label:
      stat.kind === 'commitment'
        ? signalWindowText.value
          ? t('codexReset.commitmentBy', { time: signalWindowText.value })
          : t('codexReset.commitmentChance')
        : t(`codexReset.${stat.kind}`),
  }))
})

const signalWindowText = computed(() =>
  formatDate(forecast.value?.signalWindowEndAt ?? null, { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' }),
)

const formatDate = (iso: string | null, options: Intl.DateTimeFormatOptions): string => {
  if (!iso) return ''
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return ''
  return new Intl.DateTimeFormat(locale.value, options).format(date)
}

const updatedText = computed(() =>
  formatDate(forecast.value?.updatedAt ?? null, { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' }),
)

onMounted(async () => {
  forecast.value = await fetchCodexResetForecast()
})
</script>
