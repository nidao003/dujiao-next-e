<template>
  <!--
    额度重置独立页（/reset）：ChatGPT/Codex 概率详情 + Gemini 刷新说明 + 外部参考入口。
    classic=充鸭鸭鸭黄，vault=订订猫清新绿大圆角；数据拉不到只显示降级文案，不显示假数。
    来源呈现按道哥口径：醒目处只留更新时间，数据源归属只在页脚最小字号（条款合规底线）。
  -->
  <div class="mx-auto w-full max-w-[860px] px-3 py-5 sm:px-6 sm:py-10" :class="isVault ? '' : 'pt-28 sm:pt-28'">
    <div class="text-center">
      <span
        class="inline-flex items-center gap-1.5 rounded-full px-3.5 py-1.5 text-[13px] font-bold"
        :class="isVault ? 'bg-[#e3f2e8] text-[#1f5c40]' : 'bg-[#fff3c4] text-[#7a5b00]'"
      >
        <Radar class="h-4 w-4" aria-hidden="true" /> {{ t('resetPage.pageTitle') }}
      </span>
      <p class="mx-auto mt-3 max-w-[60ch] text-[15px] leading-relaxed text-muted-foreground">{{ t('resetPage.pageSubtitle') }}</p>
    </div>

    <!-- ChatGPT / Codex 详情 -->
    <section
      class="mt-7 border p-4 sm:p-7"
      :class="[
        isVault
          ? 'rounded-[28px] border-[#bcdcc9] bg-gradient-to-b from-[#eef7f0] to-white'
          : 'rounded-3xl border-[#ffe08a] bg-gradient-to-b from-[#fff8e1] to-white',
      ]"
      :aria-label="t('resetPage.codexTitle')"
    >
      <h2 class="text-[20px] font-extrabold leading-snug sm:text-[22px]" :class="isVault ? 'text-[#173d2a]' : 'text-[#3a2c00]'">
        {{ t('resetPage.codexTitle') }}
      </h2>
      <p class="mt-2 text-[14.5px] leading-relaxed" :class="isVault ? 'text-[#3d5c4b]' : 'text-[#6b5200]'">{{ t('resetPage.codexDesc') }}</p>

      <template v-if="forecast">
        <p v-if="forecast.commitmentPercent == null" class="mt-5 rounded-2xl bg-white/70 px-4 py-3 text-[14px] leading-relaxed" :class="isVault ? 'text-[#3d5c4b]' : 'text-[#6b5200]'">
          <span class="font-bold">{{ t('resetPage.signalTitle') }}：</span>{{ t('resetPage.signalNone') }}
        </p>

        <div class="mt-4 grid gap-3" :class="stats.length === 1 ? 'grid-cols-1' : 'grid-cols-2'">
          <div v-for="stat in stats" :key="stat.label" class="rounded-2xl bg-white/80 px-4 py-4 sm:px-5">
            <div class="text-[13px] font-bold" :class="isVault ? 'text-[#3d5c4b]' : 'text-[#6b5200]'">{{ stat.label }}</div>
            <div class="mt-1 flex items-baseline gap-1">
              <span class="text-[40px] font-extrabold leading-none tabular-nums sm:text-[48px]" :class="isVault ? 'text-[#173d2a]' : 'text-[#3a2c00]'">{{ stat.percent }}</span>
              <span class="text-base font-bold" :class="isVault ? 'text-[#2f7d5b]' : 'text-[#92600a]'">%</span>
            </div>
            <div class="mt-3 h-2 overflow-hidden rounded-full" :class="isVault ? 'bg-[#d8ecdf]' : 'bg-[#ffedb3]'" aria-hidden="true">
              <div class="h-full rounded-full transition-[width] duration-500" :class="isVault ? 'bg-[#2f7d5b]' : 'bg-[#f5b301]'" :style="{ width: `${stat.percent}%` }"></div>
            </div>
          </div>
        </div>

        <p v-if="forecast.commitmentPercent != null" class="mt-3 text-[13px] leading-relaxed" :class="isVault ? 'text-[#3d5c4b]' : 'text-[#6b5200]'">
          {{ t('resetPage.commitmentNote', { p24: forecast.prob24h, p48: forecast.prob48h }) }}
          <a v-if="forecast.signalUrl" :href="forecast.signalUrl" target="_blank" rel="noopener noreferrer" class="font-bold underline decoration-dotted underline-offset-2">{{ t('resetPage.signalSource') }}</a>
        </p>

        <div class="mt-4 flex flex-wrap gap-x-5 gap-y-1.5 text-[13.5px] leading-relaxed" :class="isVault ? 'text-[#3d5c4b]' : 'text-[#6b5200]'">
          <span v-if="lastResetText">{{ t('resetPage.lastResetFull', { date: lastResetText, days: forecast.ageDays?.toFixed(1) ?? '—' }) }}</span>
          <span v-if="forecast.confidence && forecast.commitmentPercent == null">{{ t('resetPage.confidence', { level: forecast.confidence }) }}</span>
          <span>{{ t('codexReset.updatedAt', { time: updatedText }) }}</span>
        </div>
      </template>
      <p v-else-if="loaded" class="mt-5 rounded-2xl bg-white/70 px-4 py-3 text-[14px] leading-relaxed" :class="isVault ? 'text-[#3d5c4b]' : 'text-[#6b5200]'">
        {{ t('resetPage.loadFail') }}
      </p>


      <!-- 重置日历：最近两个 UTC 月，已核实全局重置与存储重置动态分开标 -->
      <div v-if="calendar" class="mt-6 rounded-3xl bg-white/70 p-4 sm:p-5">
        <div class="flex flex-wrap items-baseline gap-x-3 gap-y-1">
          <h3 class="text-[17px] font-extrabold" :class="isVault ? 'text-[#173d2a]' : 'text-[#3a2c00]'">
            {{ t('resetPage.calendarTitle') }}
          </h3>
          <p class="text-[13px]" :class="isVault ? 'text-[#3d5c4b]' : 'text-[#6b5200]'">{{ t('resetPage.calendarDesc') }}</p>
        </div>

        <div class="mt-4 grid gap-5 md:grid-cols-2">
          <div v-for="month in calendar.months" :key="`${month.year}-${month.month}`">
            <div class="text-center text-[14px] font-extrabold tabular-nums" :class="isVault ? 'text-[#173d2a]' : 'text-[#3a2c00]'">
              {{ monthLabel(month.year, month.month) }}
            </div>
            <div class="mt-2 grid grid-cols-7 gap-1 text-center text-[11px] font-bold opacity-60" aria-hidden="true">
              <span v-for="weekday in weekdayLabels" :key="weekday">{{ weekday }}</span>
            </div>
            <div class="mt-1 grid grid-cols-7 gap-1">
              <span v-for="blank in month.leadingBlanks" :key="`blank-${blank}`" aria-hidden="true"></span>
              <span
                v-for="day in month.days"
                :key="day.date"
                class="flex aspect-square min-h-8 items-center justify-center rounded-lg border text-[12.5px] font-bold tabular-nums sm:min-h-9"
                :class="calendarDayClass(day.kind, day.future)"
                :title="calendarDayTitle(day)"
                :aria-label="calendarDayTitle(day)"
              >
                {{ day.day }}
              </span>
            </div>
          </div>
        </div>

        <div class="mt-4 flex flex-wrap gap-x-4 gap-y-2 text-[12.5px] font-bold" :class="isVault ? 'text-[#3d5c4b]' : 'text-[#6b5200]'">
          <span class="inline-flex items-center gap-1.5">
            <span class="h-3 w-3 rounded" :class="isVault ? 'bg-[#2f7d5b]' : 'bg-[#f5b301]'" aria-hidden="true"></span>
            {{ t('resetPage.calendarVerified') }}
          </span>
          <span class="inline-flex items-center gap-1.5">
            <span class="h-3 w-3 rounded bg-[#e07a3f]" aria-hidden="true"></span>
            {{ t('resetPage.calendarLast') }}
          </span>
          <span class="inline-flex items-center gap-1.5">
            <span class="h-3 w-3 rounded border border-dashed border-[#4a90c2]" aria-hidden="true"></span>
            {{ t('resetPage.calendarBanked') }}
          </span>
        </div>
        <p v-if="calendarStatsText" class="mt-3 text-[13px] font-bold" :class="isVault ? 'text-[#173d2a]' : 'text-[#3a2c00]'">
          {{ calendarStatsText }}
        </p>
        <p class="mt-1.5 text-[12.5px] leading-relaxed opacity-80" :class="isVault ? 'text-[#3d5c4b]' : 'text-[#6b5200]'">
          {{ t('resetPage.calendarNote') }}
        </p>
      </div>
      <p v-else-if="loaded" class="mt-5 rounded-2xl bg-white/70 px-4 py-3 text-[13.5px]" :class="isVault ? 'text-[#3d5c4b]' : 'text-[#6b5200]'">
        {{ t('resetPage.calendarLoadFail') }}
      </p>

      <!-- 数据源条款要求同屏注明来源：最小字号页脚归属，不醒目呈现 -->
      <p class="mt-1 text-[10px] leading-relaxed opacity-50" :class="isVault ? 'text-[#3d5c4b]' : 'text-[#6b5200]'">
        <a href="https://codex-reset.com" target="_blank" rel="noopener noreferrer" class="underline decoration-dotted underline-offset-2 hover:opacity-80">Data: codex-reset.com</a>
      </p>
    </section>

    <!-- Gemini 刷新说明（官方规则，无全局重置概率） -->
    <section class="mt-5 rounded-3xl border bg-card p-4 shadow-[var(--shadow-sm)] sm:p-7" :class="isVault ? 'rounded-[28px]' : ''" :aria-label="t('resetPage.geminiTitle')">
      <h2 class="flex items-center gap-2 text-[20px] font-extrabold leading-snug sm:text-[22px]">
        <Sparkles class="h-5 w-5 shrink-0" :class="isVault ? 'text-[#2f7d5b]' : 'text-[#f5b301]'" aria-hidden="true" />
        {{ t('resetPage.geminiTitle') }}
      </h2>
      <p class="mt-2 text-[14.5px] leading-relaxed text-muted-foreground">{{ t('resetPage.geminiDesc') }}</p>
      <ul class="mt-4 space-y-2.5">
        <li v-for="(point, idx) in geminiPoints" :key="idx" class="flex gap-2 text-[14.5px] leading-relaxed">
          <Check class="mt-0.5 h-4.5 w-4.5 shrink-0" :class="isVault ? 'text-[#2f7d5b]' : 'text-[#f5b301]'" aria-hidden="true" />
          <span>{{ point }}</span>
        </li>
      </ul>
      <div class="mt-6 border-t pt-5" :class="isVault ? 'border-[#d8ecdf]' : 'border-[#ffedb3]'">
        <h3 class="text-[16px] font-extrabold">{{ t('resetPage.agyTitle') }}</h3>
        <p class="mt-1.5 text-[14px] leading-relaxed text-muted-foreground">{{ t('resetPage.agyDesc') }}</p>
        <template v-if="agy">
          <div class="mt-3.5 flex flex-wrap gap-x-5 gap-y-1.5 text-[14px] leading-relaxed">
            <span class="font-bold">{{ t('resetPage.agyLast', { date: agyLastText, days: agy.ageDays.toFixed(1) }) }}</span>
            <span v-if="agy.total != null && agy.medianGapDays != null" class="text-muted-foreground">{{ t('resetPage.agyStats', { total: agy.total, median: agy.medianGapDays }) }}</span>
            <span v-if="agyUpdatedText" class="text-muted-foreground">{{ t('codexReset.updatedAt', { time: agyUpdatedText }) }}</span>
          </div>
        </template>
        <p v-else-if="loaded" class="mt-3 text-[14px] leading-relaxed text-muted-foreground">{{ t('resetPage.agyNone') }}</p>
        <!-- CC BY 4.0 署名：最小字号页脚，不醒目呈现 -->
        <p class="mt-2 text-[10px] leading-relaxed opacity-50">
          <a href="https://antigravityreset.online" target="_blank" rel="noopener noreferrer" class="underline decoration-dotted underline-offset-2 hover:opacity-80">Data: Antigravity Resets (CC BY 4.0)</a>
        </p>
      </div>
      <RouterLink
        to="/products"
        class="mt-5 inline-flex min-h-[48px] w-full items-center justify-center gap-2 rounded-2xl px-5 py-3 text-[15px] font-bold transition sm:w-auto"
        :class="isVault ? 'bg-[#2f7d5b] text-white hover:bg-[#256a4c]' : 'bg-[#ffc61a] text-[#3a2c00] hover:bg-[#f5b301]'"
      >
        {{ t('resetPage.geminiCta') }} <ArrowRight class="h-4 w-4" aria-hidden="true" />
      </RouterLink>
    </section>

    <!-- 外部参考入口（aihot：无公开 API 时只做外链，不抓取其数据） -->
    <section class="mt-5" :aria-label="t('resetPage.moreTitle')">
      <h2 class="text-[17px] font-extrabold">{{ t('resetPage.moreTitle') }}</h2>
      <div class="mt-3 grid gap-3 sm:grid-cols-3">
        <a
          v-for="item in externalLinks"
          :key="item.url"
          :href="item.url"
          target="_blank"
          rel="noopener noreferrer"
          class="group rounded-3xl border bg-card p-4 shadow-[var(--shadow-sm)] transition hover:shadow-md"
          :class="isVault ? 'rounded-[24px]' : ''"
        >
          <span class="flex items-start justify-between gap-2">
            <span class="text-[15px] font-extrabold leading-snug">{{ t(item.title) }}</span>
            <ExternalLink class="mt-0.5 h-4 w-4 shrink-0 opacity-50 transition group-hover:opacity-90" aria-hidden="true" />
          </span>
          <span class="mt-1.5 block text-[13px] leading-relaxed text-muted-foreground">{{ t(item.desc) }}</span>
          <span class="mt-2 block text-[11px] opacity-60">{{ t('resetPage.external') }}</span>
        </a>
      </div>
    </section>

  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ArrowRight, Check, ExternalLink, Radar, Sparkles } from 'lucide-vue-next'
import {
  codexResetDisplayStats,
  fetchAntigravityReset,
  fetchCodexResetCalendar,
  fetchCodexResetForecast,
  type AntigravityReset,
  type CodexResetCalendar,
  type CodexResetCalendarDay,
  type CodexResetCalendarDayKind,
  type CodexResetForecast,
} from '../utils/codexReset'

const props = withDefaults(defineProps<{ variant?: 'classic' | 'vault' }>(), { variant: 'classic' })
const { t, tm, rt, locale } = useI18n()

const isVault = computed(() => props.variant === 'vault')
const forecast = ref<CodexResetForecast | null>(null)
const loaded = ref(false)
const agy = ref<AntigravityReset | null>(null)
const calendar = ref<CodexResetCalendar | null>(null)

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

const geminiPoints = computed<string[]>(() => {
  const points = tm('resetPage.geminiPoints')
  return Array.isArray(points) ? points.map((p) => (typeof p === 'string' ? p : rt(p as never))).filter(Boolean) : []
})

const externalLinks = [
  { url: 'https://aihot.news/codex-reset', title: 'resetPage.aihotReset', desc: 'resetPage.aihotResetDesc' },
  { url: 'https://aihot.news/leaderboard', title: 'resetPage.aihotBoard', desc: 'resetPage.aihotBoardDesc' },
  { url: 'https://aihot.news/free-tokens', title: 'resetPage.aihotFree', desc: 'resetPage.aihotFreeDesc' },
]

const formatDate = (iso: string | null, options: Intl.DateTimeFormatOptions): string => {
  if (!iso) return ''
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return ''
  return new Intl.DateTimeFormat(locale.value, options).format(date)
}

const lastResetText = computed(() =>
  formatDate(forecast.value?.lastResetAt ?? null, { month: 'short', day: 'numeric' }),
)
const updatedText = computed(() =>
  formatDate(forecast.value?.updatedAt ?? null, { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' }),
)
const signalWindowText = computed(() =>
  formatDate(forecast.value?.signalWindowEndAt ?? null, { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' }),
)

const agyLastText = computed(() =>
  formatDate(agy.value?.lastAt ?? null, { month: 'short', day: 'numeric' }),
)
const agyUpdatedText = computed(() =>
  formatDate(agy.value?.updatedAt ?? null, { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' }),
)

const weekdayLabels = computed(() => {
  const formatter = new Intl.DateTimeFormat(locale.value, { weekday: 'short', timeZone: 'UTC' })
  // 2026-12-20 是周日，用它生成周日到周六的本地化表头。
  return Array.from({ length: 7 }, (_, i) => formatter.format(new Date(Date.UTC(2026, 11, 20 + i))))
})

const monthLabel = (year: number, month: number): string =>
  new Intl.DateTimeFormat(locale.value, { year: 'numeric', month: 'long', timeZone: 'UTC' })
    .format(new Date(Date.UTC(year, month - 1, 1)))

const calendarDayClass = (kind: CodexResetCalendarDayKind, future: boolean): string => {
  const futureClass = future ? ' opacity-45' : ''
  if (kind === 'last') return `border-[#e07a3f] bg-[#e07a3f] text-white${futureClass}`
  if (kind === 'reset') {
    return isVault.value
      ? `border-[#2f7d5b] bg-[#2f7d5b] text-white${futureClass}`
      : `border-[#f5b301] bg-[#f5b301] text-[#3a2c00]${futureClass}`
  }
  if (kind === 'banked') return `border-dashed border-[#4a90c2] bg-white/60 text-[#2f6f9f]${futureClass}`
  return isVault.value
    ? `border-[#d8ecdf] bg-white/45 text-[#3d5c4b]${futureClass}`
    : `border-[#ffedb3] bg-white/45 text-[#6b5200]${futureClass}`
}

const calendarDayTitle = (day: CodexResetCalendarDay): string => {
  const label = day.kind === 'last'
    ? t('resetPage.calendarLast')
    : day.kind === 'reset'
      ? t('resetPage.calendarVerified')
      : day.kind === 'banked'
        ? t('resetPage.calendarBanked')
        : ''
  return label ? `${day.date} · ${label}` : day.date
}

const calendarStatsText = computed(() => {
  const c = calendar.value
  if (!c || c.medianGapDays == null || c.recentMedianGapDays == null || !c.trackedSince) return ''
  const since = new Intl.DateTimeFormat(locale.value, { year: 'numeric', month: 'short', timeZone: 'UTC' })
    .format(new Date(`${c.trackedSince}T00:00:00Z`))
  return t('resetPage.calendarStats', {
    median: c.medianGapDays.toFixed(1),
    recent: c.recentMedianGapDays.toFixed(1),
    since,
  })
})

onMounted(async () => {
  const [f, a, c] = await Promise.all([fetchCodexResetForecast(), fetchAntigravityReset(), fetchCodexResetCalendar()])
  forecast.value = f
  agy.value = a
  calendar.value = c
  loaded.value = true
})
</script>
