<template>
  <!-- 新手模式第 2 步小卡片：出口 IP + 质量 + GPT/Claude/Grok 状态，信息从简 -->
  <div :class="variant === 'duck' ? 'ip-cards-duck' : 'ip-cards-vault'">
    <div class="rounded-3xl bg-[color:var(--soft)] p-4 text-center sm:p-5">
      <template v-if="loading && !ipInfo">
        <Loader2 class="mx-auto h-7 w-7 animate-spin text-[color:var(--accent)]" />
        <p class="mt-2 text-[15px] font-semibold text-muted-foreground">{{ t(`${prefix}.s2Checking`) }}</p>
      </template>
      <template v-else-if="ipInfo">
        <p class="text-[13px] font-semibold text-muted-foreground">{{ t(`${prefix}.s2YourIp`) }}</p>
        <p class="mt-1 break-all text-[20px] font-extrabold tabular-nums">{{ ipInfo.ip }}</p>
        <p class="mt-1.5 text-[15px]"><span class="text-muted-foreground">{{ t(`${prefix}.s2Region`) }}：</span><span class="font-bold">{{ regionName(ipInfo.country) }}</span></p>
        <p class="mt-3 flex flex-wrap items-center justify-center gap-1.5 text-[13px] font-semibold">
          <span class="rounded-full bg-card px-2.5 py-1 text-[color:var(--strong)]">
            {{ t(`${prefix}.s2Quality`) }}：{{ qualityLabel }}
          </span>
          <span v-if="qualityType" class="rounded-full bg-card px-2.5 py-1 text-muted-foreground">{{ qualityType }}</span>
          <span v-if="riskScore != null" class="rounded-full bg-card px-2.5 py-1 text-muted-foreground">{{ t(`${prefix}.s2Risk`, { n: riskScore }) }}</span>
        </p>
        <p class="mx-auto mt-3 flex max-w-[52ch] items-start justify-center gap-1.5 text-left text-[15px] leading-relaxed">
          <CheckCircle2 v-if="regionOk" class="mt-0.5 h-5 w-5 shrink-0 text-[color:var(--accent)]" />
          <Compass v-else class="mt-0.5 h-5 w-5 shrink-0 text-[color:var(--accent)]" />
          <span>{{ regionOk ? t(`${prefix}.s2Good`) : t(`${prefix}.s2Suggest`) }}</span>
        </p>
      </template>
      <p v-else class="mx-auto max-w-[52ch] text-[15px] leading-relaxed">{{ t(`${prefix}.s2Unknown`) }}</p>
    </div>

    <!-- 三家使用状态小卡片 -->
    <div class="mt-3 grid grid-cols-3 gap-2 sm:gap-3">
      <div v-for="svc in services" :key="svc.id" class="rounded-2xl border bg-card px-2 py-3 text-center sm:px-3">
        <p class="truncate text-[14px] font-extrabold sm:text-[15px]">{{ svc.name }}</p>
        <p
          class="mx-auto mt-1.5 inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-[12px] font-bold"
          :class="svc.status === 'ok' ? 'bg-[color:var(--soft)] text-[color:var(--strong)]' : 'bg-[color:var(--surface-2)] text-muted-foreground'"
        >
          <Loader2 v-if="svc.status === 'checking'" class="h-3 w-3 animate-spin" />
          <Check v-else-if="svc.status === 'ok'" class="h-3 w-3" />
          <Compass v-else class="h-3 w-3" />
          {{ svcLabel(svc.status) }}
        </p>
        <p class="mt-1 truncate text-[12px] text-muted-foreground">{{ svc.loc ? regionName(svc.loc) : '—' }}</p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Check, CheckCircle2, Compass, Loader2 } from 'lucide-vue-next'

const props = defineProps<{ prefix: string; variant: 'duck' | 'vault' }>()
const { t, locale } = useI18n()

type SvcStatus = 'checking' | 'ok' | 'careful' | 'switch' | 'down'
interface Svc { id: string; name: string; url: string; status: SvcStatus; loc: string }
interface Quality { score: number | null; type: string; trust: number | null }

const loading = ref(false)
const ipInfo = ref<{ ip: string; country: string } | null>(null)
const quality = ref<Quality | null>(null)
const services = ref<Svc[]>([
  { id: 'gpt', name: 'ChatGPT', url: 'https://chatgpt.com/cdn-cgi/trace', status: 'checking', loc: '' },
  { id: 'claude', name: 'Claude', url: 'https://claude.ai/cdn-cgi/trace', status: 'checking', loc: '' },
  { id: 'grok', name: 'Grok', url: 'https://grok.com/cdn-cgi/trace', status: 'checking', loc: '' },
])

const OK_REGIONS = new Set(['US', 'JP', 'SG', 'TW', 'KR', 'GB', 'DE', 'FR', 'CA', 'AU', 'NL', 'ES', 'IT', 'CH', 'SE', 'NO', 'DK', 'FI', 'IE', 'NZ', 'IN', 'BR', 'MX', 'PL', 'AT', 'BE', 'PT', 'CZ'])
const regionOk = computed(() => !!ipInfo.value && OK_REGIONS.has(ipInfo.value.country.toUpperCase()))
const riskScore = computed(() => quality.value?.score ?? null)
const qualityType = computed(() => (quality.value?.type ? t(`${props.prefix}.${quality.value.type}`) : ''))
const qualityLabel = computed(() => {
  const trust = quality.value?.trust
  if (trust == null) return t(`${props.prefix}.s2QualityUnknown`)
  if (trust >= 70) return t(`${props.prefix}.s2Clean`)
  if (trust >= 50) return t(`${props.prefix}.s2Fair`)
  return t(`${props.prefix}.s2Switch`)
})

const regionName = (code: string) => {
  if (!code) return '—'
  try {
    return new Intl.DisplayNames([locale.value], { type: 'region' }).of(code.toUpperCase()) || code
  } catch {
    return code
  }
}
const svcLabel = (s: SvcStatus) => t(`${props.prefix}.${{ checking: 's2SvcChecking', ok: 's2SvcOk', careful: 's2SvcCareful', switch: 's2SvcSwitch', down: 's2SvcDown' }[s]}`)

const fetchT = async (url: string, ms = 8000) => {
  const ctl = new AbortController()
  const timer = setTimeout(() => ctl.abort(), ms)
  try {
    return await fetch(url, { cache: 'no-store', signal: ctl.signal })
  } finally {
    clearTimeout(timer)
  }
}

// 复用站内 /ip-check/api/quality（与完整检测页同一口径的简化信任分）
const fetchQuality = async (ip: string): Promise<Quality | null> => {
  try {
    const res = await fetchT(`/ip-check/api/quality?ip=${encodeURIComponent(ip)}`, 12000)
    const j = await res.json()
    if (!j?.ok) return null
    const risk = j.risk || {}
    const a = j.ipapi || {}
    const score = typeof risk.risk_score === 'number' ? risk.risk_score : null
    const tor = risk.is_tor === true
    const dc = risk.is_datacenter === true || a.hosting === true
    const vp = risk.is_vpn === true || risk.is_proxy === true || a.proxy === true
    const mobile = risk.is_mobile === true || a.mobile === true
    let trust = 100
    if (score != null && score > 0) trust -= Math.round(score * 0.5)
    if (tor) trust -= 35
    if (dc) trust -= 25
    if (vp) trust -= 18
    const type = tor ? 's2TypeTor' : dc ? 's2TypeDatacenter' : risk.is_vpn ? 's2TypeVpn' : vp ? 's2TypeProxy' : mobile ? 's2TypeMobile' : 's2TypeResidential'
    return { score, type, trust: Math.max(0, Math.min(100, trust)) }
  } catch {
    return null
  }
}

const probeSvc = async (svc: Svc) => {
  svc.status = 'checking'
  svc.loc = ''
  try {
    const res = await fetchT(svc.url)
    const text = await res.text()
    const m: Record<string, string> = {}
    text.split('\n').forEach((l) => {
      const i = l.indexOf('=')
      if (i > 0) m[l.slice(0, i)] = l.slice(i + 1).trim()
    })
    if (!m.ip) throw new Error('no ip')
    svc.loc = m.loc || ''
    const q = await fetchQuality(m.ip)
    const trust = q?.trust
    if (!OK_REGIONS.has((m.loc || '').toUpperCase())) svc.status = 'switch'
    else if (trust == null) svc.status = 'ok'
    else svc.status = trust >= 70 ? 'ok' : trust >= 50 ? 'careful' : 'switch'
  } catch {
    svc.status = 'down'
  }
}

const check = async () => {
  loading.value = true
  quality.value = null
  void Promise.all(services.value.map(probeSvc))
  try {
    const res = await fetchT('/ip-check/api/me')
    if (!res.ok) throw new Error(String(res.status))
    const data = await res.json()
    ipInfo.value = data.ip ? { ip: String(data.ip), country: String(data.country || '') } : null
    if (ipInfo.value) quality.value = await fetchQuality(ipInfo.value.ip)
  } catch {
    ipInfo.value = null
  } finally {
    loading.value = false
  }
}

defineExpose({ check })
onMounted(() => { void check() })
</script>

<style scoped>
.ip-cards-duck {
  --accent: #e8930c;
  --strong: #92600a;
  --soft: #fff6dd;
  --surface-2: #fffaf0;
}
.ip-cards-vault {
  --accent: #2f7d5b;
  --strong: #256a4c;
  --soft: #e9f4ee;
  --surface-2: #f4f7f5;
}
</style>
