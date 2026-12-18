<template>
  <div class="rounded-2xl border bg-card p-7 shadow-sm">
    <PanelHeading :title="t('personalCenter.apiPanel.title')" :description="t('personalCenter.apiPanel.subtitle')" :icon="Key">
      <template #actions>
        <Badge variant="accent" size="sm">{{ t('personalCenter.tabs.api') }}</Badge>
      </template>
    </PanelHeading>
    <Alert class="mt-5">
      <AlertDescription>
        <span class="font-bold">{{ t('personalCenter.apiPanel.closedTitle') }}</span>
        <span class="mt-1 block">{{ t('personalCenter.apiPanel.closedDesc') }}</span>
      </AlertDescription>
    </Alert>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { Key } from 'lucide-vue-next'
import PanelHeading from '../../components/shared/PanelHeading.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'

const { t } = useI18n()
</script>
