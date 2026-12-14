<script setup lang="ts">
import { computed } from 'vue'
import { TooltipProvider } from '@/components/ui/tooltip'
import { useAppStore } from '../stores/app'
import { getActiveTemplate, type StorefrontTemplate } from '../templates/registry'

const appStore = useAppStore()

// 匹配店面首页的内容容器，导航样式只控制容器内的排版。
const widths: Record<StorefrontTemplate, string> = {
  classic: 'container',
  vault: 'max-w-[1180px] sm:px-6',
  atelier: 'max-w-[1240px] sm:px-6',
}
const containerClass = computed(() => widths[getActiveTemplate()])
</script>

<template>
  <div
    class="mx-auto w-full px-4"
    :class="containerClass"
    :data-navbar-alignment="appStore.config?.navbar_alignment || 'center'"
  >
    <TooltipProvider :delay-duration="180" disable-hoverable-content ignore-non-keyboard-focus>
      <slot />
    </TooltipProvider>
  </div>
</template>

<style scoped>
/* 桌面菜单按整条导航居中。两侧最少保留品牌和操作按钮所需的空间，菜单过长时可横向滚动。 */
[data-navbar-alignment] {
  --navbar-brand: minmax(max-content, 1fr);
  --navbar-actions: minmax(max-content, 1fr);
  --navbar-columns: var(--navbar-brand) minmax(0, max-content) var(--navbar-actions);
}

[data-navbar-alignment='left'] {
  --navbar-brand: max-content;
}

[data-navbar-alignment='right'] {
  --navbar-actions: max-content;
}
</style>
