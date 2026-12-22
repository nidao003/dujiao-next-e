<template>
  <div class="grid gap-2.5">
    <div
      v-for="(line, index) in displayLines"
      :key="index"
      class="flex flex-col items-stretch gap-3 rounded-2xl border border-primary/25 bg-primary/5 px-4 py-3.5 sm:flex-row sm:items-center"
    >
      <div
        class="min-w-0 flex-1 select-all break-all font-mono font-extrabold tracking-wide text-foreground"
        :class="line.length > 64 ? 'text-base leading-relaxed' : 'text-center text-[22px] leading-snug'"
      >{{ line }}</div>
      <Button
        type="button"
        size="sm"
        class="shrink-0 self-center rounded-full sm:self-auto"
        :variant="copiedIndex === index ? 'default' : 'outline'"
        :aria-label="t('orderDetail.fulfillmentCopy')"
        @click="copyLine(line, index)"
      >
        <Check v-if="copiedIndex === index" class="h-4 w-4" :stroke-width="2" />
        <Copy v-else class="h-4 w-4" :stroke-width="2" />
        {{ copiedIndex === index ? t('orderDetail.fulfillmentCopied') : t('orderDetail.fulfillmentCopy') }}
      </Button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Check, Copy } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import { copyText } from '../utils/clipboard'

/**
 * 交付内容（CDK/兑换码）大字块：每行独立成卡、大字加粗、与订单信息和使用说明分开。
 * 每行自带一键复制，只复制该行本身（trim 后与显示一致），不带标签/说明，避免复制出错。
 * lines 为结构化交付行时优先用 lines，否则把 payload 按行拆分。
 */
const props = defineProps<{
  lines?: string[]
  payload?: string
}>()

const { t } = useI18n()

const displayLines = computed(() => {
  const source = props.lines && props.lines.length > 0
    ? props.lines
    : String(props.payload || '').split(/\r?\n/)
  return source.map((line) => String(line).trim()).filter(Boolean)
})

const copiedIndex = ref(-1)
let copiedTimer: ReturnType<typeof setTimeout> | null = null

const copyLine = async (line: string, index: number) => {
  try {
    await copyText(line)
    copiedIndex.value = index
    if (copiedTimer) clearTimeout(copiedTimer)
    copiedTimer = setTimeout(() => { copiedIndex.value = -1 }, 1500)
  } catch {
    copiedIndex.value = -1
  }
}

onBeforeUnmount(() => {
  if (copiedTimer) clearTimeout(copiedTimer)
})
</script>
