<template>
  <div class="atelier-scope">
    <!-- 顶部柔和极光氛围光晕 -->
    <div class="prism-aurora" aria-hidden="true"></div>

    <!-- 主内容区域 -->
    <main class="relative z-10 flex-1">
      <slot />
    </main>

    <!-- 精密科技三栏页脚 -->
    <footer class="relative z-10 border-t bg-card/85 text-muted-foreground backdrop-blur-md">
      <div class="mx-auto w-full max-w-[1240px] px-4 py-12 sm:px-6">
        <div
          class="grid grid-cols-1 gap-9 border-b pb-9 md:gap-10"
          :class="hasContact ? 'md:grid-cols-[1.6fr_1fr_1.2fr]' : 'md:grid-cols-[1.6fr_1fr]'"
        >
          <!-- 品牌简介 -->
          <div>
            <RouterLink to="/" class="inline-flex items-center gap-2.5 text-[15px] font-bold tracking-[-0.025em] text-foreground">
              <img
                v-if="brandLogo"
                :src="brandLogo"
                :alt="brandSiteName"
                class="h-6 max-w-[150px] object-contain"
              />
              <span
                v-else
                class="grid h-6 w-6 place-items-center rounded-[7px] bg-gradient-to-br from-indigo-500 to-cyan-400 text-[12px] font-extrabold text-white"
              >
                {{ brandInitial }}
              </span>
              <span>{{ brandSiteName }}</span>
            </RouterLink>
            <p class="mt-3 max-w-[38ch] text-[13.5px] leading-relaxed text-muted-foreground">
              {{ brandDescription || t('footer.description') }}
            </p>
          </div>

          <!-- 快速导航 -->
          <div>
            <h4 class="mb-3.5 font-mono text-[11px] font-semibold tracking-[0.08em] text-muted-foreground uppercase">
              {{ t('footer.quickLinks') }}
            </h4>
            <ul class="grid grid-cols-2 gap-x-4 gap-y-2.5 text-[13.5px]">
              <li v-for="item in quickLinks" :key="item.path">
                <RouterLink :to="item.path" class="transition-colors hover:text-foreground">
                  {{ t(item.label) }}
                </RouterLink>
              </li>
              <li v-if="!userAuthStore.isAuthenticated">
                <RouterLink to="/guest/orders" class="transition-colors hover:text-foreground">
                  {{ t('navbar.guestOrders') }}
                </RouterLink>
              </li>
            </ul>
          </div>

          <!-- 联系入口 -->
          <div v-if="hasContact">
            <h4 class="mb-3.5 font-mono text-[11px] font-semibold tracking-[0.08em] text-muted-foreground uppercase">
              {{ t('footer.contact') }}
            </h4>
            <div class="flex flex-wrap gap-2">
              <a
                v-if="contact?.telegram"
                :href="contact.telegram"
                target="_blank"
                rel="noopener noreferrer"
                class="inline-flex h-8.5 items-center gap-2 rounded-[10px] border bg-background px-3 text-[12.5px] font-medium text-foreground/85 transition-colors hover:border-primary/40 hover:bg-secondary hover:text-foreground"
              >
                <Send class="h-3.5 w-3.5 text-primary" />
                <span>Telegram</span>
              </a>
              <a
                v-if="contact?.whatsapp"
                :href="contact.whatsapp"
                target="_blank"
                rel="noopener noreferrer"
                class="inline-flex h-8.5 items-center gap-2 rounded-[10px] border bg-background px-3 text-[12.5px] font-medium text-foreground/85 transition-colors hover:border-primary/40 hover:bg-secondary hover:text-foreground"
              >
                <MessageCircle class="h-3.5 w-3.5 text-primary" />
                <span>WhatsApp</span>
              </a>
              <a
                v-if="contact?.email"
                :href="`mailto:${contact.email}`"
                class="inline-flex h-8.5 items-center gap-2 rounded-[10px] border bg-background px-3 text-[12.5px] font-medium text-foreground/85 transition-colors hover:border-primary/40 hover:bg-secondary hover:text-foreground"
              >
                <Mail class="h-3.5 w-3.5 text-primary" />
                <span>{{ t('footer.email') }}</span>
              </a>
              <a
                v-if="contact?.support_url"
                :href="contact.support_url"
                :target="contact.support_url.startsWith('https://') ? '_blank' : undefined"
                rel="noopener noreferrer"
                class="inline-flex h-8.5 items-center gap-2 rounded-[10px] border bg-background px-3 text-[12.5px] font-medium text-foreground/85 transition-colors hover:border-primary/40 hover:bg-secondary hover:text-foreground"
              >
                <Headphones class="h-3.5 w-3.5 text-primary" />
                <span>{{ t('footer.supportUrl') }}</span>
              </a>
            </div>
          </div>
        </div>

        <!-- 底部版权与条款 -->
        <div class="flex flex-col items-center justify-between gap-3 pt-6 text-xs text-muted-foreground sm:flex-row">
          <div class="flex flex-wrap items-center justify-center gap-x-3 gap-y-1 sm:justify-start">
            <span>&copy; {{ currentYear }} {{ brandSiteName }}. {{ t('footer.rights') }}</span>
            <a
              href="https://github.com/dujiao-next"
              target="_blank"
              rel="noopener noreferrer"
              aria-label="Dujiao-Next on GitHub"
              class="inline-flex items-center gap-1 transition-colors hover:text-foreground"
            >
              <Github class="h-3.5 w-3.5" />
              <span>Dujiao-Next</span>
            </a>
          </div>

          <div class="flex flex-wrap items-center justify-center gap-x-4 gap-y-1 sm:justify-end">
            <RouterLink to="/privacy" class="transition-colors hover:text-foreground">
              {{ t('footer.privacy') || 'Privacy Policy' }}
            </RouterLink>
            <RouterLink to="/terms" class="transition-colors hover:text-foreground">
              {{ t('footer.terms') || 'Terms of Service' }}
            </RouterLink>
            <a
              v-for="link in footerLinks"
              :key="link.name"
              :href="link.url || 'javascript:void(0)'"
              :target="link.url ? '_blank' : undefined"
              rel="noopener noreferrer"
              class="transition-colors hover:text-foreground"
            >
              {{ link.name }}
            </a>
          </div>
        </div>
      </div>
    </footer>

    <BackToTop />
  </div>
</template>

<script setup lang="ts">
import { onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { Github, Headphones, Mail, MessageCircle, Send } from 'lucide-vue-next'
import BackToTop from '../../../components/BackToTop.vue'
import { useUserAuthStore } from '../../../stores/userAuth'
import { useFooterConfig } from '../../../composables/useFooterConfig'
import '../styles/atelier.css'

const { t } = useI18n()
const userAuthStore = useUserAuthStore()
const {
  currentYear,
  brandSiteName,
  brandInitial,
  brandLogo,
  brandDescription,
  contact,
  hasContact,
  quickLinks,
  footerLinks,
} = useFooterConfig({ includeNotice: true })

onMounted(() => document.body.classList.add('atelier-tokens'))
onUnmounted(() => document.body.classList.remove('atelier-tokens'))
</script>
