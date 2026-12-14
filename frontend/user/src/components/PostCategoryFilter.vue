<template>
  <div v-if="categories.length > 0" class="flex flex-wrap gap-2" role="group" :aria-label="t('blog.allCategories')">
    <button
      type="button"
      class="rounded-full px-4 py-1.5 text-sm font-medium transition-colors"
      :class="selectedCategoryId === null
        ? 'bg-primary text-primary-foreground'
        : 'bg-card text-muted-foreground hover:text-foreground'"
      :aria-pressed="selectedCategoryId === null"
      @click="emit('select', null)"
    >
      {{ t('blog.allCategories') }}
    </button>
    <button
      v-for="category in categories"
      :key="category.id"
      type="button"
      class="rounded-full px-4 py-1.5 text-sm font-medium transition-colors"
      :class="selectedCategoryId === category.id
        ? 'bg-primary text-primary-foreground'
        : 'bg-card text-muted-foreground hover:text-foreground'"
      :aria-pressed="selectedCategoryId === category.id"
      @click="emit('select', category.id)"
    >
      {{ categoryName(category) }}
    </button>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { useAppStore } from '../stores/app'

defineProps<{
  categories: any[]
  selectedCategoryId: number | null
}>()

const emit = defineEmits<{
  (e: 'select', categoryId: number | null): void
}>()

const { t } = useI18n()
const appStore = useAppStore()

// 分类名是多语言 JSON，按当前语言显示，缺失回退简体中文
const categoryName = (category: any) => {
  const name = category?.name
  if (!name) return category?.slug || ''
  if (typeof name === 'string') return name
  return name[appStore.locale] || name['zh-CN'] || name['en-US'] || category.slug || ''
}
</script>
