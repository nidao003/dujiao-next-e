<template>
  <!-- 新手模式（classic / 充鸭鸭）：一页向导，用户始终停留本页，外部/站内操作链接全部新页面打开 -->
  <div class="duck-beginner mx-auto w-full max-w-[760px] px-3 py-5 pt-28 sm:px-6 sm:py-10 sm:pt-28">
    <!-- 头部 -->
    <div class="text-center">
      <span class="inline-flex items-center gap-1.5 rounded-full bg-[color:var(--duck-soft)] px-3.5 py-1.5 text-[13px] font-bold text-[color:var(--duck-strong)]">
        <Sprout class="h-4 w-4" /> {{ t('beginner.title') }}
      </span>
      <p class="mx-auto mt-3 max-w-[56ch] text-[15px] leading-relaxed text-muted-foreground">{{ t('beginner.subtitle') }}</p>
    </div>

    <!-- 步进进度条：已完成的步可点回 -->
    <div v-if="step <= 5" class="mt-7">
      <div class="flex items-center gap-1.5" role="progressbar" :aria-valuenow="step" aria-valuemin="1" aria-valuemax="5">
        <button
          v-for="n in 5"
          :key="n"
          type="button"
          class="h-2.5 flex-1 rounded-full transition-colors"
          :class="n <= step ? 'bg-[color:var(--duck)]' : 'bg-[color:var(--border)]'"
          :disabled="n >= step"
          :aria-label="t('beginner.stepLabel', { n })"
          @click="goTo(n)"
        ></button>
      </div>
      <p class="mt-2 text-center text-[13px] font-semibold text-muted-foreground">{{ t('beginner.stepLabel', { n: step }) }}</p>
    </div>

    <div class="mt-5 rounded-3xl border bg-card p-4 shadow-[var(--shadow-sm)] sm:p-8">
      <!-- 第 1 步：有没有 VPN -->
      <section v-if="step === 1">
        <h2 class="text-[20px] font-extrabold leading-snug sm:text-[22px]">{{ t('beginner.s1Title') }}</h2>
        <p class="mt-2 text-[15px] leading-relaxed text-muted-foreground">{{ t('beginner.s1Desc') }}</p>

        <div v-if="!showVpnList" class="mt-6 grid gap-3 sm:grid-cols-2">
          <button type="button" class="min-h-[60px] rounded-2xl bg-[color:var(--duck)] px-5 py-4 text-[16px] font-bold text-[color:var(--duck-ink)] transition hover:bg-[color:var(--duck-strong)]" @click="hasVpn">
            {{ t('beginner.s1Has') }}
          </button>
          <button type="button" class="min-h-[60px] rounded-2xl border-2 border-[color:var(--duck)] bg-card px-5 py-4 text-[16px] font-bold text-[color:var(--duck-strong)] transition hover:bg-[color:var(--duck-soft)]" @click="showVpnList = true">
            {{ t('beginner.s1No') }}
          </button>
        </div>

        <template v-else>
          <p class="mt-5 text-[15px] font-semibold">{{ t('beginner.s1Pick') }}</p>
          <div class="mt-4 space-y-3">
            <article
              v-for="(vpn, idx) in vpns"
              :key="vpn.name"
              class="rounded-3xl border-2 p-4 sm:p-5 transition-colors"
              :class="idx === 0 ? 'border-[color:var(--duck)] bg-[color:var(--duck-soft)]' : 'border-[color:var(--border)] bg-card'"
            >
              <div class="flex flex-wrap items-center gap-2">
                <span class="grid h-7 w-7 shrink-0 place-items-center rounded-full bg-[color:var(--duck)] text-[14px] font-extrabold text-[color:var(--duck-ink)]">{{ idx + 1 }}</span>
                <h3 class="text-[18px] font-extrabold">{{ vpn.name }}</h3>
                <span class="rounded-full bg-[color:var(--duck-soft)] px-2.5 py-0.5 text-[12px] font-bold text-[color:var(--duck-strong)]">{{ t(vpn.badge) }}</span>
              </div>
              <p class="mt-2.5 text-[15px] font-bold text-[color:var(--duck-strong)]">{{ t(vpn.price) }}</p>
              <p class="mt-1.5 flex gap-1.5 text-[14px] leading-relaxed text-muted-foreground">
                <Check class="mt-0.5 h-4 w-4 shrink-0 text-[color:var(--duck)]" /><span>{{ t(vpn.pros) }}</span>
              </p>
              <p class="mt-1 flex gap-1.5 text-[14px] leading-relaxed text-muted-foreground">
                <Info class="mt-0.5 h-4 w-4 shrink-0" /><span>{{ t(vpn.cons) }}</span>
              </p>
              <a
                :href="vpn.url"
                target="_blank"
                rel="noopener noreferrer"
                class="mt-4 inline-flex min-h-[48px] w-full items-center justify-center gap-2 text-center leading-snug rounded-2xl px-5 py-3 text-[15px] font-bold transition sm:w-auto"
                :class="idx === 0 ? 'bg-[color:var(--duck)] text-[color:var(--duck-ink)] hover:bg-[color:var(--duck-hover)]' : 'border-2 border-[color:var(--duck)] text-[color:var(--duck-strong)] hover:bg-[color:var(--duck-soft)]'"
              >
                {{ t('beginner.openSite') }} <ExternalLink class="h-4 w-4" />
              </a>
            </article>
          </div>

          <article class="mt-3 rounded-3xl border-2 border-dashed border-[color:var(--duck)] bg-card p-4 sm:p-5">
            <div class="flex flex-wrap items-center gap-2">
              <Home class="h-6 w-6 shrink-0 text-[color:var(--duck)]" />
              <h3 class="text-[18px] font-extrabold">{{ t('beginner.homeTitle') }}</h3>
              <span class="rounded-full bg-[color:var(--duck-soft)] px-2.5 py-0.5 text-[12px] font-bold text-[color:var(--duck-strong)]">{{ t('beginner.homeBadge') }}</span>
            </div>
            <p class="mt-2.5 text-[15px] font-bold text-[color:var(--duck-strong)]">{{ t('beginner.homePrice') }}</p>
            <p class="mt-1.5 flex gap-1.5 text-[14px] leading-relaxed text-muted-foreground">
              <Check class="mt-0.5 h-4 w-4 shrink-0 text-[color:var(--duck)]" /><span>{{ t('beginner.homePros') }}</span>
            </p>
            <p class="mt-1 flex gap-1.5 text-[14px] leading-relaxed text-muted-foreground">
              <Info class="mt-0.5 h-4 w-4 shrink-0" /><span>{{ t('beginner.homeCons') }}</span>
            </p>
            <p class="mt-3 flex gap-1.5 rounded-2xl bg-[color:var(--duck-soft)] px-3.5 py-3 text-[14px] font-semibold leading-relaxed text-[color:var(--duck-strong)]">
              <Info class="mt-0.5 h-4 w-4 shrink-0" /><span>{{ t('beginner.homeWarn') }}</span>
            </p>
            <a href="https://sufe.us/register?code=nTTVDxLI" target="_blank" rel="noopener noreferrer" class="mt-4 inline-flex min-h-[48px] w-full items-center justify-center gap-2 text-center leading-snug rounded-2xl border-2 border-[color:var(--duck)] px-5 py-3 text-[15px] font-bold text-[color:var(--duck-strong)] transition hover:bg-[color:var(--duck-soft)] sm:w-auto">
              {{ t('beginner.openSite') }} <ExternalLink class="h-4 w-4" />
            </a>
          </article>


          <article class="mt-3 rounded-3xl border-2 border-[color:var(--duck)] bg-[color:var(--duck-soft)] p-4 sm:p-5">
            <div class="flex flex-wrap items-center gap-2">
              <MessageSquareText class="h-6 w-6 shrink-0 text-[color:var(--duck-strong)]" />
              <h3 class="text-[18px] font-extrabold">{{ t('beginner.supportTitle') }}</h3>
            </div>
            <p class="mt-1.5 text-[14px] leading-relaxed text-muted-foreground">{{ t('beginner.supportDesc') }}</p>
            <div class="mt-4 flex flex-col gap-3 sm:flex-row sm:flex-wrap">
              <a href="https://t.me/NIDAO003" target="_blank" rel="noopener noreferrer" class="inline-flex min-h-[48px] w-full items-center justify-center gap-2 text-center leading-snug rounded-2xl bg-[color:var(--duck)] px-5 py-3 text-[15px] font-bold text-[color:var(--duck-ink)] transition hover:bg-[color:var(--duck-hover)] sm:w-auto">
                {{ t('beginner.supportTg') }} <ExternalLink class="h-4 w-4" />
              </a>
              <a href="mailto:support@tyforge.com" class="inline-flex min-h-[48px] w-full items-center justify-center gap-2 text-center leading-snug rounded-2xl border-2 border-[color:var(--duck)] bg-card px-5 py-3 text-[15px] font-bold text-[color:var(--duck-strong)] transition hover:bg-[color:var(--duck-soft)] sm:w-auto">
                support@tyforge.com
              </a>
            </div>
          </article>
          <p class="mt-4 text-[13px] leading-relaxed text-muted-foreground">{{ t('beginner.s1Note') }}</p>
          <label class="mt-5 flex min-h-[56px] cursor-pointer items-center gap-3 rounded-2xl border bg-[color:var(--surface-2)] px-4 py-3">
            <input v-model="vpnDone" type="checkbox" class="h-6 w-6 shrink-0 accent-[#e8930c]" />
            <span class="min-w-0 text-[15px] font-semibold leading-relaxed">{{ t('beginner.s1Check') }}</span>
          </label>
        </template>
      </section>

      <!-- 第 2 步：检测当前环境 -->
      <section v-else-if="step === 2">
        <h2 class="text-[20px] font-extrabold leading-snug sm:text-[22px]">{{ t('beginner.s2Title') }}</h2>
        <p class="mt-2 text-[15px] leading-relaxed text-muted-foreground">{{ t('beginner.s2Desc') }}</p>

        <div class="mt-6 rounded-3xl bg-[color:var(--duck-soft)] p-4 text-center sm:p-5">
          <template v-if="ipLoading">
            <Loader2 class="mx-auto h-7 w-7 animate-spin text-[color:var(--duck)]" />
            <p class="mt-2 text-[15px] font-semibold text-muted-foreground">{{ t('beginner.s2Checking') }}</p>
          </template>
          <template v-else-if="ipInfo">
            <p class="text-[13px] font-semibold text-muted-foreground">{{ t('beginner.s2YourIp') }}</p>
            <p class="mt-1 break-all text-[20px] font-extrabold tabular-nums">{{ ipInfo.ip }}</p>
            <p class="mt-2 text-[15px]"><span class="text-muted-foreground">{{ t('beginner.s2Region') }}：</span><span class="font-bold">{{ regionName }}</span></p>
            <p class="mx-auto mt-3 flex max-w-[52ch] items-start justify-center gap-1.5 text-left text-[15px] leading-relaxed">
              <CheckCircle2 v-if="regionOk" class="mt-0.5 h-5 w-5 shrink-0 text-[color:var(--duck)]" />
              <Compass v-else class="mt-0.5 h-5 w-5 shrink-0 text-[color:var(--duck)]" />
              <span>{{ regionOk ? t('beginner.s2Good') : t('beginner.s2Suggest') }}</span>
            </p>
          </template>
          <p v-else class="mx-auto max-w-[52ch] text-[15px] leading-relaxed">{{ t('beginner.s2Unknown') }}</p>
        </div>

        <div class="mt-4 flex flex-col gap-3 sm:flex-row sm:flex-wrap">
          <button type="button" class="inline-flex min-h-[48px] w-full items-center justify-center gap-2 text-center leading-snug rounded-2xl border-2 border-[color:var(--duck)] px-5 py-3 text-[15px] font-bold text-[color:var(--duck-strong)] transition hover:bg-[color:var(--duck-soft)] sm:w-auto" @click="checkIp">
            <RefreshCw class="h-4 w-4" /> {{ t('beginner.s2Recheck') }}
          </button>
          <a href="/ip-check" target="_blank" rel="noopener noreferrer" class="inline-flex min-h-[48px] w-full items-center justify-center gap-2 text-center leading-snug rounded-2xl border px-5 py-3 text-[15px] font-bold transition hover:bg-[color:var(--surface-2)] sm:w-auto">
            {{ t('beginner.s2Full') }} <ExternalLink class="h-4 w-4" />
          </a>
        </div>
        <a href="https://sufe.us/register?code=nTTVDxLI" target="_blank" rel="noopener noreferrer" class="mt-4 flex items-start gap-3 rounded-3xl border-2 border-dashed border-[color:var(--duck)] p-4 transition hover:bg-[color:var(--duck-soft)]">
          <Home class="mt-0.5 h-6 w-6 shrink-0 text-[color:var(--duck)]" />
          <span class="min-w-0">
            <span class="block text-[15px] font-extrabold">{{ t('beginner.homeTitle') }} <ExternalLink class="inline h-4 w-4" /></span>
            <span class="mt-0.5 block text-[13px] leading-relaxed text-muted-foreground">{{ t('beginner.homePrice') }}</span>
            <span class="mt-1 block text-[13px] font-semibold leading-relaxed text-[color:var(--duck-strong)]">{{ t('beginner.homeWarnShort') }}</span>
          </span>
        </a>

        <a href="https://t.me/NIDAO003" target="_blank" rel="noopener noreferrer" class="mt-3 flex min-h-[48px] items-center gap-2.5 rounded-2xl border-2 border-[color:var(--duck)] bg-[color:var(--duck-soft)] px-4 py-2.5 text-[14px] font-bold text-[color:var(--duck-strong)] transition hover:bg-card">
          <MessageSquareText class="h-5 w-5 shrink-0" />
          <span class="min-w-0">{{ t('beginner.supportShort') }}</span>
          <ExternalLink class="ml-auto h-4 w-4 shrink-0" />
        </a>
      </section>

      <!-- 第 3 步：账号二选一 -->
      <section v-else-if="step === 3">
        <h2 class="text-[20px] font-extrabold leading-snug sm:text-[22px]">{{ t('beginner.s3Title') }}</h2>
        <p class="mt-2 text-[15px] leading-relaxed text-muted-foreground">{{ t('beginner.s3Desc') }}</p>

        <div class="mt-6 space-y-3">
          <div
            class="rounded-3xl border-2 p-4 sm:p-5 transition-colors"
            :class="accountChoice === 'self' ? 'border-[color:var(--duck)] bg-[color:var(--duck-soft)]' : 'border-[color:var(--border)]'"
          >
            <button type="button" class="flex w-full items-start gap-3 text-left" @click="accountChoice = 'self'">
              <span class="mt-0.5 grid h-6 w-6 shrink-0 place-items-center rounded-full border-2" :class="accountChoice === 'self' ? 'border-[color:var(--duck)] bg-[color:var(--duck)] text-[color:var(--duck-ink)]' : 'border-[color:var(--border-strong)] text-transparent'"><Check class="h-4 w-4" /></span>
              <span>
                <span class="block text-[17px] font-extrabold">{{ t('beginner.s3B') }}</span>
                <span class="mt-0.5 block text-[14px] text-muted-foreground">{{ t('beginner.s3BDesc') }}</span>
              </span>
            </button>
            <template v-if="accountChoice === 'self'">
              <ol class="mt-4 space-y-2 text-[15px] leading-relaxed">
                <li v-for="n in 3" :key="n" class="flex gap-2.5">
                  <span class="grid h-6 w-6 shrink-0 place-items-center rounded-full bg-[color:var(--duck)] text-[13px] font-extrabold text-[color:var(--duck-ink)]">{{ n }}</span>
                  <span>{{ t(`beginner.s3B${n}`) }}</span>
                </li>
              </ol>
              <div class="mt-4 flex flex-col gap-3 sm:flex-row sm:flex-wrap">
                <a href="https://chatgpt.com" target="_blank" rel="noopener noreferrer" class="inline-flex min-h-[52px] w-full items-center justify-center gap-2 text-center leading-snug rounded-2xl bg-[color:var(--duck)] px-5 py-3 text-[15px] font-bold text-[color:var(--duck-ink)] transition hover:bg-[color:var(--duck-hover)] sm:w-auto">
                  {{ t('beginner.s3OpenChatgpt') }} <ExternalLink class="h-4 w-4" />
                </a>
                <a href="/sms" target="_blank" rel="noopener noreferrer" class="inline-flex min-h-[52px] w-full items-center justify-center gap-2 text-center leading-snug rounded-2xl border-2 border-[color:var(--duck)] bg-card px-5 py-3 text-[15px] font-bold text-[color:var(--duck-strong)] transition hover:bg-[color:var(--duck-soft)] sm:w-auto">
                  {{ t('beginner.s3Sms') }} <ExternalLink class="h-4 w-4" />
                </a>
              </div>
            </template>
          </div>

          <div
            class="rounded-3xl border-2 p-4 sm:p-5 transition-colors"
            :class="accountChoice === 'ready' ? 'border-[color:var(--duck)] bg-[color:var(--duck-soft)]' : 'border-[color:var(--border)]'"
          >
            <button type="button" class="flex w-full items-start gap-3 text-left" @click="accountChoice = 'ready'">
              <span class="mt-0.5 grid h-6 w-6 shrink-0 place-items-center rounded-full border-2" :class="accountChoice === 'ready' ? 'border-[color:var(--duck)] bg-[color:var(--duck)] text-[color:var(--duck-ink)]' : 'border-[color:var(--border-strong)] text-transparent'"><Check class="h-4 w-4" /></span>
              <span>
                <span class="block text-[17px] font-extrabold">{{ t('beginner.s3A') }}</span>
                <span class="mt-0.5 block text-[14px] text-muted-foreground">{{ t('beginner.s3ADesc') }}</span>
              </span>
            </button>
            <template v-if="accountChoice === 'ready'">
              <p class="mt-4 rounded-2xl bg-card px-4 py-3 text-[14px] leading-relaxed text-muted-foreground">{{ t('beginner.s3APlaceholder') }}</p>
              <a :href="plusUrl" target="_blank" rel="noopener noreferrer" class="mt-3 inline-flex min-h-[48px] w-full items-center justify-center gap-2 text-center leading-snug rounded-2xl border-2 border-[color:var(--duck)] px-5 py-3 text-[15px] font-bold text-[color:var(--duck-strong)] transition hover:bg-card sm:w-auto">
                {{ t('beginner.s3APlus') }} <ExternalLink class="h-4 w-4" />
              </a>
            </template>
          </div>
        </div>
      </section>

      <!-- 第 4 步：登录指引 -->
      <section v-else-if="step === 4">
        <h2 class="text-[20px] font-extrabold leading-snug sm:text-[22px]">{{ t('beginner.s4Title') }}</h2>
        <p class="mt-2 text-[15px] leading-relaxed text-muted-foreground">{{ t('beginner.s4Desc') }}</p>
        <a href="https://chatgpt.com" target="_blank" rel="noopener noreferrer" class="mt-6 inline-flex min-h-[60px] w-full items-center justify-center gap-2 text-center leading-snug rounded-2xl bg-[color:var(--duck)] px-6 py-4 text-[16px] font-bold text-[color:var(--duck-ink)] transition hover:bg-[color:var(--duck-hover)]">
          {{ t('beginner.s4Open') }} <ExternalLink class="h-5 w-5" />
        </a>
        <label class="mt-4 flex min-h-[56px] cursor-pointer items-center gap-3 rounded-2xl border bg-[color:var(--surface-2)] px-4 py-3">
          <input v-model="loginDone" type="checkbox" class="h-6 w-6 shrink-0 accent-[#e8930c]" />
          <span class="min-w-0 text-[15px] font-semibold leading-relaxed">{{ t('beginner.s4Check') }}</span>
        </label>
      </section>

      <!-- 第 5 步：订阅开通 -->
      <section v-else-if="step === 5">
        <h2 class="text-[20px] font-extrabold leading-snug sm:text-[22px]">{{ t('beginner.s5Title') }}</h2>
        <p class="mt-2 text-[15px] leading-relaxed text-muted-foreground">{{ t('beginner.s5Desc') }}</p>

        <a :href="plusUrl" target="_blank" rel="noopener noreferrer" class="mt-6 flex min-h-[60px] w-full items-center justify-center gap-2 text-center leading-snug rounded-2xl bg-[color:var(--duck)] px-6 py-4 text-center text-[16px] font-bold text-[color:var(--duck-ink)] transition hover:bg-[color:var(--duck-hover)]">
          {{ t('beginner.s5Buy') }} <ExternalLink class="h-5 w-5 shrink-0" />
        </a>
        <p class="mt-2 text-[13px] leading-relaxed text-muted-foreground">{{ t('beginner.s5BuyDesc') }}</p>

        <a href="/redeem" target="_blank" rel="noopener noreferrer" class="mt-5 flex min-h-[60px] w-full items-center justify-center gap-2 text-center leading-snug rounded-2xl border-2 border-[color:var(--duck)] px-6 py-4 text-center text-[16px] font-bold text-[color:var(--duck-strong)] transition hover:bg-[color:var(--duck-soft)]">
          {{ t('beginner.s5Redeem') }} <ExternalLink class="h-5 w-5 shrink-0" />
        </a>
        <p class="mt-2 text-[13px] leading-relaxed text-muted-foreground">{{ t('beginner.s5RedeemDesc') }}</p>

        <label class="mt-5 flex min-h-[56px] cursor-pointer items-center gap-3 rounded-2xl border bg-[color:var(--surface-2)] px-4 py-3">
          <input v-model="plusDone" type="checkbox" class="h-6 w-6 shrink-0 accent-[#e8930c]" />
          <span class="min-w-0 text-[15px] font-semibold leading-relaxed">{{ t('beginner.s5Check') }}</span>
        </label>
      </section>

      <!-- 祝贺页 -->
      <section v-else class="text-center">
        <img v-if="brandLogo" :src="brandLogo" alt="" class="mx-auto h-28 w-28 rounded-full object-cover shadow-[var(--shadow)]" />
        <PartyPopper v-else class="mx-auto h-16 w-16 text-[color:var(--duck)]" />
        <h2 class="mt-5 text-[26px] font-extrabold leading-snug">{{ t('beginner.doneTitle') }}</h2>
        <p class="mx-auto mt-2 max-w-[52ch] text-[15px] leading-relaxed text-muted-foreground">{{ t('beginner.doneDesc') }}</p>
        <div class="mt-7 grid grid-cols-2 gap-3">
          <a href="/redeem" target="_blank" rel="noopener noreferrer" class="inline-flex min-h-[56px] items-center justify-center gap-1.5 text-center leading-snug rounded-2xl px-3 sm:gap-2 sm:px-4 bg-[color:var(--duck)] px-4 py-3 text-[15px] font-bold text-[color:var(--duck-ink)] transition hover:bg-[color:var(--duck-hover)]">
            <TicketCheck class="h-5 w-5" /> {{ t('beginner.doneRedeem') }}
          </a>
          <a href="/sms" target="_blank" rel="noopener noreferrer" class="inline-flex min-h-[56px] items-center justify-center gap-1.5 text-center leading-snug rounded-2xl px-3 sm:gap-2 sm:px-4 border-2 border-[color:var(--duck)] px-4 py-3 text-[15px] font-bold text-[color:var(--duck-strong)] transition hover:bg-[color:var(--duck-soft)]">
            <MessageSquareText class="h-5 w-5" /> {{ t('beginner.doneSms') }}
          </a>
          <a href="/ip-check" target="_blank" rel="noopener noreferrer" class="inline-flex min-h-[56px] items-center justify-center gap-1.5 text-center leading-snug rounded-2xl px-3 sm:gap-2 sm:px-4 border-2 border-[color:var(--duck)] px-4 py-3 text-[15px] font-bold text-[color:var(--duck-strong)] transition hover:bg-[color:var(--duck-soft)]">
            <Globe class="h-5 w-5" /> {{ t('beginner.doneIp') }}
          </a>
          <a href="/blog" target="_blank" rel="noopener noreferrer" class="inline-flex min-h-[56px] items-center justify-center gap-1.5 text-center leading-snug rounded-2xl px-3 sm:gap-2 sm:px-4 border-2 border-[color:var(--duck)] px-4 py-3 text-[15px] font-bold text-[color:var(--duck-strong)] transition hover:bg-[color:var(--duck-soft)]">
            <Newspaper class="h-5 w-5" /> {{ t('beginner.doneBlog') }}
          </a>
        </div>
        <a href="/" target="_blank" rel="noopener noreferrer" class="mt-5 inline-block text-[15px] font-bold text-[color:var(--duck-strong)] underline-offset-4 hover:underline">
          {{ t('beginner.doneHome') }}
        </a>
      </section>

      <!-- 底部导航：返回 / 继续 -->
      <div v-if="step <= 5" class="mt-8 flex items-center gap-3">
        <button
          v-if="step > 1"
          type="button"
          class="inline-flex min-h-[56px] items-center justify-center gap-1.5 shrink-0 rounded-2xl border px-4 py-3.5 sm:px-6 text-[15px] font-bold transition hover:bg-[color:var(--surface-2)]"
          @click="goTo(step - 1)"
        >
          <ChevronLeft class="h-5 w-5" /> {{ t('beginner.back') }}
        </button>
        <button
          v-if="step > 1 || showVpnList"
          type="button"
          class="inline-flex min-h-[56px] flex-1 items-center justify-center gap-1.5 rounded-2xl bg-[color:var(--duck)] px-4 py-3.5 text-[16px] sm:px-6 font-bold text-[color:var(--duck-ink)] transition enabled:hover:bg-[color:var(--duck-hover)] disabled:cursor-not-allowed disabled:opacity-40"
          :disabled="!canNext"
          @click="next"
        >
          {{ step === 5 ? t('beginner.s5Finish') : t('beginner.next') }}
          <ChevronRight v-if="step < 5" class="h-5 w-5" />
        </button>
      </div>
    </div>

    <div class="mt-4 text-center">
      <button type="button" class="inline-flex items-center gap-1.5 text-[13px] font-semibold text-muted-foreground transition hover:text-foreground" @click="restart">
        <RotateCcw class="h-3.5 w-3.5" /> {{ t('beginner.restart') }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  Check, CheckCircle2, ChevronLeft, ChevronRight, Compass, ExternalLink, Globe,
  Home, Info, Loader2, MessageSquareText, Newspaper, PartyPopper, RefreshCw, RotateCcw,
  Sprout, TicketCheck,
} from 'lucide-vue-next'
import { useAppStore } from '../stores/app'
import { getImageUrl } from '../utils/image'

import { usePageSeo } from '../composables/usePageSeo'

const { t, locale } = useI18n()
usePageSeo({ title: () => t('beginner.title'), description: () => t('beginner.subtitle'), canonicalPath: () => '/beginner' })
const appStore = useAppStore()

// Plus 商品页（站内新页面打开，向导页保持不动）
const plusUrl = '/products/chatgpt-plus-ph-cdk'

// 三家 VPN：按新手友好程度排序 iKuuu > 三元店 > Kitty，链接含推荐码（页面已明示）
const vpns = [
  { name: 'iKuuu', badge: 'beginner.vpn1Badge', price: 'beginner.vpn1Price', pros: 'beginner.vpn1Pros', cons: 'beginner.vpn1Cons', url: 'https://ikuuu.top/auth/register?code=aJ2K' },
  { name: '三元店', badge: 'beginner.vpn2Badge', price: 'beginner.vpn2Price', pros: 'beginner.vpn2Pros', cons: 'beginner.vpn2Cons', url: 'https://sanyuandian.net/#/register?code=75C84355' },
  { name: 'Kitty', badge: 'beginner.vpn3Badge', price: 'beginner.vpn3Price', pros: 'beginner.vpn3Pros', cons: 'beginner.vpn3Cons', url: 'https://kitty.fo/register?invite=29QKJD3H' },
]

const brandLogo = computed(() => {
  const raw = String(appStore.config?.brand?.site_logo || '').trim()
  return raw ? getImageUrl(raw) : ''
})

// 进度持久化：中途关掉页面回来能接着走
const STORAGE_KEY = 'chongyaya-beginner-v1'
interface BeginnerState {
  step: number
  showVpnList: boolean
  vpnDone: boolean
  accountChoice: '' | 'ready' | 'self'
  loginDone: boolean
  plusDone: boolean
}
const defaults: BeginnerState = { step: 1, showVpnList: false, vpnDone: false, accountChoice: 'self', loginDone: false, plusDone: false }
const loadState = (): BeginnerState => {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    if (raw) return { ...defaults, ...(JSON.parse(raw) as Partial<BeginnerState>) }
  } catch { /* 忽略损坏的本地进度 */ }
  return { ...defaults }
}
const saved = loadState()
const step = ref(Math.min(6, Math.max(1, saved.step)))
const showVpnList = ref(saved.showVpnList)
const vpnDone = ref(saved.vpnDone)
// 默认推荐自己注册：无已存选择时默认 B 自注册，成品号不默认
const accountChoice = ref<BeginnerState['accountChoice']>(saved.accountChoice || 'self')
const loginDone = ref(saved.loginDone)
const plusDone = ref(saved.plusDone)

watch([step, showVpnList, vpnDone, accountChoice, loginDone, plusDone], () => {
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify({
      step: step.value, showVpnList: showVpnList.value, vpnDone: vpnDone.value,
      accountChoice: accountChoice.value, loginDone: loginDone.value, plusDone: plusDone.value,
    } satisfies BeginnerState))
  } catch { /* localStorage 不可用时忽略 */ }
})

const canNext = computed(() => {
  switch (step.value) {
    case 1: return vpnDone.value
    case 2: return true
    case 3: return accountChoice.value !== ''
    case 4: return loginDone.value
    case 5: return plusDone.value
    default: return false
  }
})

const goTo = (n: number) => {
  step.value = Math.min(6, Math.max(1, n))
  window.scrollTo({ top: 0, behavior: 'smooth' })
}
const next = () => { if (canNext.value) goTo(step.value + 1) }
const hasVpn = () => { vpnDone.value = true; goTo(2) }
const restart = () => {
  showVpnList.value = false
  vpnDone.value = false
  accountChoice.value = 'self'
  loginDone.value = false
  plusDone.value = false
  goTo(1)
}

// 第 2 步：复用站内 ip-check 接口（ya-proxy），只做通俗提示、不拦截
interface IpInfo { ip: string; country: string }
const ipInfo = ref<IpInfo | null>(null)
const ipLoading = ref(false)
// ChatGPT 常用可用地区（提示口径，不作承诺；不在名单只建议换美/日/新节点）
const OK_REGIONS = new Set(['US', 'JP', 'SG', 'TW', 'KR', 'GB', 'DE', 'FR', 'CA', 'AU', 'NL', 'ES', 'IT', 'CH', 'SE', 'NO', 'DK', 'FI', 'IE', 'NZ', 'IN', 'BR', 'MX', 'PL', 'AT', 'BE', 'PT', 'CZ'])
const regionOk = computed(() => !!ipInfo.value && OK_REGIONS.has(ipInfo.value.country.toUpperCase()))
const regionName = computed(() => {
  if (!ipInfo.value?.country) return '—'
  try {
    return new Intl.DisplayNames([locale.value], { type: 'region' }).of(ipInfo.value.country.toUpperCase()) || ipInfo.value.country
  } catch {
    return ipInfo.value.country
  }
})
const checkIp = async () => {
  ipLoading.value = true
  try {
    const res = await fetch('/ip-check/api/me', { cache: 'no-store' })
    if (!res.ok) throw new Error(String(res.status))
    const data = (await res.json()) as Partial<IpInfo>
    ipInfo.value = data.ip ? { ip: String(data.ip), country: String(data.country || '') } : null
  } catch {
    ipInfo.value = null
  } finally {
    ipLoading.value = false
  }
}

onMounted(() => { void checkIp() })
watch(step, (n) => { if (n === 2) void checkIp() })
</script>

<style scoped>
/* 充鸭鸭鸭黄配色（温暖黄 + 深棕字），只作用于本页，不影响 classic 其他页面 */
.duck-beginner {
  --duck: #ffc61a;
  --duck-hover: #f5b301;
  --duck-strong: #92600a;
  --duck-soft: #fff6dd;
  --duck-ink: #3a2c00;
  --surface-2: #fffaf0;
  --border-strong: #e8d9b0;
  --shadow-sm: 0 2px 10px -3px rgba(146, 96, 10, 0.18);
  --shadow: 0 10px 28px -14px rgba(146, 96, 10, 0.35);
}
</style>
