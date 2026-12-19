<template>
  <!--
    新手引导入口卡：放在 hero 正下方、商品区之前，整宽一条。
    第一性原理：第一次来的人先要回答「我不会，从哪开始」，不是先看商品；
    所以文案用问题自识别 + 五步路径 + 大 CTA，老用户可关闭、走完自动隐藏。
  -->
  <div v-if="visible" class="relative">
    <router-link
      to="/beginner"
      class="group flex flex-col gap-3.5 rounded-[24px] border p-5 pr-6 transition focus-visible:outline-2 focus-visible:outline-offset-2 sm:p-6 sm:pr-12 md:flex-row md:items-center md:gap-6"
      :class="isVault
        ? 'border-[#bcdcc9] bg-gradient-to-r from-[#e4f2e9] via-[#eef7f0] to-[#f7fbf7] hover:border-[#93c7a9] focus-visible:outline-[#2f7d5b]'
        : 'border-[#ffd94d] bg-gradient-to-r from-[#fff3cf] via-[#fff8e1] to-[#fffdf4] hover:border-[#f5b301] focus-visible:outline-[#92600a]'"
    >
      <span
        class="hidden h-14 w-14 shrink-0 place-items-center rounded-2xl sm:grid"
        :class="isVault ? 'bg-[#2f7d5b] text-white' : 'bg-[#ffc61a] text-[#3a2c00]'"
        aria-hidden="true"
      >
        <Sprout class="h-7 w-7" />
      </span>

      <span class="min-w-0 flex-1">
        <span
          class="flex items-center gap-2 text-[18px] font-extrabold leading-snug sm:text-[21px]"
          :class="isVault ? 'text-[#173d2a]' : 'text-[#3a2c00]'"
        >
          <Sprout class="h-5 w-5 shrink-0 sm:hidden" aria-hidden="true" />
          {{ continuing ? t(`${ns}.entryContinueTitle`) : t(`${ns}.entryTitle`) }}
        </span>
        <span
          class="mt-1 block text-sm leading-relaxed sm:text-[15px]"
          :class="isVault ? 'text-[#3d5c4b]' : 'text-[#6b5200]'"
        >
          {{ continuing ? t(`${ns}.entryContinueDesc`, { n: savedStep }) : t(`${ns}.entryDesc`) }}
        </span>
        <!-- 五步路径：一眼看清要走什么、走到哪，不用点进去才知道 -->
        <span class="mt-3 flex flex-wrap items-center gap-1 sm:gap-1.5" aria-hidden="true">
          <template v-for="n in 5" :key="n">
            <span
              class="inline-flex items-center gap-1.5 rounded-full px-2 py-1 text-[12px] sm:px-2.5 sm:text-[12.5px] font-bold"
              :class="chipClass(n)"
            >
              <span
                class="grid h-4 w-4 place-items-center rounded-full text-[10px] font-extrabold"
                :class="chipDotClass(n)"
              >{{ n }}</span>
              {{ t(`${ns}.entryStep${n}`) }}
            </span>
            <ChevronRight v-if="n < 5" class="hidden h-3.5 w-3.5 shrink-0 opacity-40 sm:block" />
          </template>
        </span>
      </span>

      <span
        class="inline-flex min-h-[52px] w-full shrink-0 items-center justify-center gap-2 rounded-full px-7 text-[16px] font-extrabold shadow-sm transition group-hover:shadow md:w-auto"
        :class="isVault
          ? 'bg-[#2f7d5b] text-white group-hover:bg-[#25684b]'
          : 'bg-[#ffc61a] text-[#3a2c00] group-hover:bg-[#f5b301]'"
      >
        {{ continuing ? t(`${ns}.entryContinueCta`, { n: savedStep }) : t(`${ns}.entryCta`) }}
        <ArrowRight class="h-5 w-5 transition-transform group-hover:translate-x-0.5" aria-hidden="true" />
      </span>
    </router-link>

    <!-- 老用户出口：关掉后不再出现，不弹窗、不 sticky 打扰 -->
    <button
      type="button"
      class="absolute right-2.5 top-2.5 grid h-8 w-8 place-items-center rounded-full opacity-50 transition hover:bg-black/5 hover:opacity-90 focus-visible:outline-2"
      :class="isVault ? 'text-[#3d5c4b] focus-visible:outline-[#2f7d5b]' : 'text-[#6b5200] focus-visible:outline-[#92600a]'"
      :aria-label="t(`${ns}.entryDismiss`)"
      @click="dismiss"
    >
      <X class="h-4 w-4" aria-hidden="true" />
    </button>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ArrowRight, ChevronRight, Sprout, X } from 'lucide-vue-next'

const props = withDefaults(defineProps<{ variant?: 'classic' | 'vault' }>(), { variant: 'classic' })
const { t } = useI18n()

const isVault = computed(() => props.variant === 'vault')
// 两站文案与进度各自隔离：classic 用 beginner.*，vault 用 vault.beginner.*
const ns = computed(() => (isVault.value ? 'vault.beginner' : 'beginner'))
const storageKey = computed(() => (isVault.value ? 'dingdingcat-beginner-v1' : 'chongyaya-beginner-v1'))

const readSavedStep = (): number => {
  try {
    const raw = localStorage.getItem(storageKey.value)
    if (raw) {
      const step = Number((JSON.parse(raw) as { step?: unknown }).step)
      if (Number.isFinite(step)) return Math.min(6, Math.max(1, step))
    }
  } catch { /* 本地进度损坏时按新用户处理 */ }
  return 1
}
const readDismissed = (): boolean => {
  try {
    return localStorage.getItem(`${storageKey.value}-entry-dismissed`) === '1'
  } catch {
    return false
  }
}

const savedStep = ref(readSavedStep())
const dismissed = ref(readDismissed())
// 走完五步（step=6）或主动关闭后，入口不再占首屏
const visible = computed(() => !dismissed.value && savedStep.value < 6)
const continuing = computed(() => savedStep.value > 1)

const dismiss = () => {
  dismissed.value = true
  try {
    localStorage.setItem(`${storageKey.value}-entry-dismissed`, '1')
  } catch { /* localStorage 不可用时仅本次隐藏 */ }
}

const chipClass = (n: number) => {
  const done = continuing.value && n < savedStep.value
  if (isVault.value) return done ? 'bg-[#2f7d5b] text-white' : 'bg-white/80 text-[#25684b]'
  return done ? 'bg-[#3a2c00] text-[#ffc61a]' : 'bg-white/75 text-[#6b5200]'
}
const chipDotClass = (n: number) => {
  const done = continuing.value && n < savedStep.value
  if (isVault.value) return done ? 'bg-white text-[#2f7d5b]' : 'bg-[#cfe8d8] text-[#25684b]'
  return done ? 'bg-[#ffc61a] text-[#3a2c00]' : 'bg-[#ffe9a8] text-[#6b5200]'
}
</script>
