<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { AFFILIATE_PROFILE_TYPE_AGENT } from '@/constants/affiliate'

const props = defineProps<{
  profileType?: string
  profitSharePercent?: number | string
}>()

const { t } = useI18n()
const percentText = computed(() => {
  const value = Number(props.profitSharePercent || 0)
  return Number.isFinite(value) ? String(value) : '0'
})
</script>

<template>
  <span
    v-if="profileType === AFFILIATE_PROFILE_TYPE_AGENT"
    class="inline-flex whitespace-nowrap rounded-full border border-violet-200 bg-violet-50 px-2.5 py-1 text-xs text-violet-700"
  >
    {{ t('admin.affiliatesAgents.typeAgent') }} {{ percentText }}%
  </span>
  <span v-else class="whitespace-nowrap text-xs text-muted-foreground">{{ t('admin.affiliatesAgents.typeStandard') }}</span>
</template>
