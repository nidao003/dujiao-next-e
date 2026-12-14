<script setup lang="ts">
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'

defineProps<{ label: string; hide?: boolean }>()
</script>

<template>
  <Tooltip>
    <TooltipTrigger as-child :aria-label="label">
      <slot />
    </TooltipTrigger>
    <!-- 下拉菜单展开时仍需监听鼠标移出，确保下次悬浮能再次提示。 -->
    <TooltipContent v-if="!hide" side="bottom" :side-offset="8">{{ label }}</TooltipContent>
  </Tooltip>
</template>
