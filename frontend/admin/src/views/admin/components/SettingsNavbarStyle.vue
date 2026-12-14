<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { AlignCenter, AlignLeft, AlignRight, Check } from 'lucide-vue-next'
import { Label } from '@/components/ui/label'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import { Switch } from '@/components/ui/switch'
import { navbarAlignments, storefrontTemplates, type NavbarAlignment, type StorefrontTemplate } from '@/utils/storefrontTemplates'

const { t } = useI18n()
const props = defineProps<{ storefrontTemplate: StorefrontTemplate }>()
const navbarTemplate = defineModel<StorefrontTemplate | ''>({ required: true })
const alignment = defineModel<NavbarAlignment>('alignment', { required: true })
const activeStyle = computed(() => navbarTemplate.value || props.storefrontTemplate)
const alignmentIcons = { left: AlignLeft, center: AlignCenter, right: AlignRight }
const menuOffset = computed(() => ({ left: -7, center: 0, right: 7 })[alignment.value])
</script>

<template>
  <section class="rounded-xl border border-border bg-card" aria-labelledby="navbar-style-title">
    <div class="flex flex-col gap-3 border-b border-border bg-muted/40 px-6 py-4 sm:flex-row sm:items-center sm:justify-between">
      <div>
        <h2 id="navbar-style-title" class="text-lg font-semibold">{{ t('admin.settings.template.navbarTitle') }}</h2>
        <p id="navbar-style-hint" class="mt-1 text-xs text-muted-foreground">{{ t('admin.settings.template.navbarSubtitle') }}</p>
      </div>
      <div class="flex shrink-0 items-center justify-between gap-3">
        <Label for="navbar-follow-storefront">{{ t('admin.settings.template.navbarFollow') }}</Label>
        <Switch
          id="navbar-follow-storefront"
          :model-value="navbarTemplate === ''"
          @update:model-value="navbarTemplate = $event ? '' : storefrontTemplate"
        />
      </div>
    </div>
    <RadioGroup
      :model-value="activeStyle"
      aria-labelledby="navbar-style-title"
      aria-describedby="navbar-style-hint"
      class="grid grid-cols-1 gap-4 p-6 sm:grid-cols-3"
    >
      <Label
        v-for="style in storefrontTemplates"
        :key="style"
        :for="`navbar-style-${style}`"
        class="relative flex min-w-0 cursor-pointer flex-col items-center gap-2 rounded-xl border-2 px-3 py-4 transition-colors has-focus-visible:outline-2 has-focus-visible:outline-offset-2 has-focus-visible:outline-ring"
        :class="activeStyle === style
          ? 'border-primary bg-primary/5 text-primary ring-1 ring-primary/20'
          : 'border-border hover:border-muted-foreground/30'"
      >
        <!-- 点击跟随状态下已选中的样式，也要将该样式固定下来。 -->
        <RadioGroupItem
          :id="`navbar-style-${style}`"
          :value="style"
          class="sr-only"
          @click="navbarTemplate = style"
        />
        <svg viewBox="0 0 180 44" class="h-12 w-[calc(100%-2.5rem)] max-w-48" aria-hidden="true" fill="currentColor">
          <g v-if="style === 'classic'">
            <rect x="1" y="7" width="178" height="30" rx="6" fill="hsl(var(--card))" stroke="currentColor" stroke-opacity=".2" />
            <rect x="11" y="19" width="28" height="6" rx="2" />
            <g :transform="`translate(${menuOffset})`">
              <rect x="53" y="14" width="29" height="16" rx="4" fill-opacity=".1" />
              <path d="M61 22h13m14 0h14m9 0h14" stroke="currentColor" stroke-width="3" stroke-linecap="round" opacity=".6" />
            </g>
            <circle cx="144" cy="22" r="4" opacity=".4" />
            <rect x="155" y="16" width="14" height="12" rx="3" />
          </g>
          <g v-else-if="style === 'vault'">
            <rect x="1" y="7" width="178" height="30" rx="6" fill="#0f172a" stroke="#818cf8" stroke-opacity=".5" />
            <rect x="11" y="19" width="24" height="6" rx="3" fill="#fff" />
            <g :transform="`translate(${menuOffset})`">
              <rect x="47" y="14" width="29" height="16" rx="8" fill="#818cf8" fill-opacity=".3" />
              <path d="M55 22h13m15 0h12" stroke-linecap="round" stroke-width="3" stroke="#c7d2fe" />
            </g>
            <g fill="#475569">
              <circle cx="114" cy="22" r="6" />
              <circle cx="131" cy="22" r="6" />
            </g>
            <rect x="143" y="14" width="26" height="16" rx="8" fill="#818cf8" />
          </g>
          <g v-else>
            <defs>
              <linearGradient id="navbar-atelier-gradient">
                <stop stop-color="#6366f1" />
                <stop offset="1" stop-color="#22d3ee" />
              </linearGradient>
            </defs>
            <rect x="1" y="1" width="178" height="42" rx="8" fill="url(#navbar-atelier-gradient)" opacity=".18" />
            <rect x="9" y="9" width="162" height="26" rx="13" fill="hsl(var(--card))" fill-opacity=".9" stroke="currentColor" stroke-opacity=".1" />
            <rect x="17" y="16" width="12" height="12" rx="4" fill="url(#navbar-atelier-gradient)" />
            <g stroke="currentColor" stroke-width="3" stroke-linecap="round" opacity=".6">
              <path d="M36 22h18" />
              <path :transform="`translate(${menuOffset})`" d="M68 22h11m9 0h11" />
            </g>
            <rect x="112" y="16" width="28" height="12" rx="6" fill-opacity=".1" />
            <circle cx="155" cy="22" r="6" />
          </g>
        </svg>
        <span class="font-semibold">{{ t(`admin.settings.template.${style}Mode`) }}</span>
        <span
          v-if="activeStyle === style"
          class="absolute right-3 top-3 grid size-5 place-items-center rounded-full bg-primary text-primary-foreground"
          aria-hidden="true"
        >
          <Check class="size-3.5" :stroke-width="3" />
        </span>
      </Label>
    </RadioGroup>
    <div class="mx-6 flex flex-col gap-3 border-t py-5 md:flex-row md:items-center md:justify-between">
      <div>
        <h3 id="navbar-alignment-title" class="text-sm font-medium">{{ t('admin.settings.template.navbarAlignment.title') }}</h3>
        <p id="navbar-alignment-hint" class="mt-1 text-xs text-muted-foreground">{{ t('admin.settings.template.navbarAlignment.hint') }}</p>
      </div>
      <RadioGroup
        v-model="alignment"
        aria-labelledby="navbar-alignment-title"
        aria-describedby="navbar-alignment-hint"
        class="grid shrink-0 grid-cols-3 gap-1 rounded-lg bg-muted p-1"
      >
        <Label
          v-for="option in navbarAlignments"
          :key="option"
          :for="`navbar-alignment-${option}`"
          class="flex min-h-9 cursor-pointer items-center justify-center gap-1.5 rounded-md px-2 text-sm transition-colors has-focus-visible:outline-2 has-focus-visible:outline-offset-2 has-focus-visible:outline-ring max-[400px]:flex-col max-[400px]:gap-1 max-[400px]:py-2 sm:px-4"
          :class="alignment === option ? 'bg-background text-foreground shadow-sm' : 'text-muted-foreground hover:text-foreground'"
        >
          <RadioGroupItem :id="`navbar-alignment-${option}`" :value="option" class="sr-only" />
          <component :is="alignmentIcons[option]" class="size-4 shrink-0" aria-hidden="true" />
          {{ t(`admin.settings.template.navbarAlignment.${option}`) }}
        </Label>
      </RadioGroup>
    </div>
  </section>
</template>
