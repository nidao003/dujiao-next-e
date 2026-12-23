<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useDebounceFn } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import {
  AFFILIATE_PROFILE_STATUS_ACTIVE,
  AFFILIATE_PROFILE_STATUS_DISABLED,
  AFFILIATE_PROFILE_TYPE_AGENT,
  AFFILIATE_PROFILE_TYPE_STANDARD,
} from '@/constants/affiliate'
import IdCell from '@/components/IdCell.vue'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Input } from '@/components/ui/input'
import { toggleArrayMember } from '@/lib/utils'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import TableSkeleton from '@/components/TableSkeleton.vue'
import ListPagination from '@/components/ListPagination.vue'
import { useListRefresh, type ListFetchOptions } from '@/composables/useListRefresh'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { formatDate } from '@/utils/format'
import { confirmAction } from '@/utils/confirm'
import { notifyError, notifySuccess } from '@/utils/notify'
import { adminUrl } from '@/utils/adminBase'

const { t } = useI18n()
const loading = ref(true)
const { refreshing, refreshList } = useListRefresh()
const operatingProfileID = ref<number | null>(null)
const rows = ref<any[]>([])
const selectedIds = ref<number[]>([])
const pagination = ref({
  page: 1,
  page_size: 20,
  total: 0,
  total_page: 1,
})

const agentForm = reactive({ email: '', userId: '', share: '50', remark: '' })
const openingAgent = ref(false)
const openAgent = async () => {
  openingAgent.value = true
  try {
    await adminAPI.openAffiliateAgent({
      email: agentForm.email.trim() || undefined,
      user_id: agentForm.userId.trim() ? Number(agentForm.userId) : undefined,
      profit_share_percent: Number(agentForm.share) || 50,
      remark: agentForm.remark.trim() || undefined,
    })
    notifySuccess(t('admin.affiliatesUsers.agent.openSuccess'))
    agentForm.email = ''
    agentForm.userId = ''
    agentForm.remark = ''
    await fetchRows(1)
  } catch (err: any) {
    notifyError(err?.message || t('admin.affiliatesUsers.agent.openFailed'))
  } finally {
    openingAgent.value = false
  }
}
const editAgentShare = async (row: Record<string, unknown>) => {
  const profileID = resolveProfileID(row)
  const current = String((row?.profile as Record<string, unknown>)?.profit_share_percent || '50')
  const value = window.prompt(t('admin.affiliatesUsers.agent.sharePrompt'), current)
  if (value === null) return
  try {
    await adminAPI.updateAffiliateAgent(profileID, { profit_share_percent: Number(value) })
    notifySuccess(t('admin.affiliatesUsers.agent.updateSuccess'))
    await reloadCurrentPage()
  } catch (err: any) {
    notifyError(err?.message || t('admin.affiliatesUsers.agent.openFailed'))
  }
}

const filters = reactive({
  keyword: '',
  code: '',
  status: '__all__',
  profileType: '__all__',
})

const normalizeFilterValue = (value: string) => (value === '__all__' ? '' : value)
const userDetailLink = (userId: number) => adminUrl(`/users/${userId}`)

const parseNumber = (value: unknown, fallback = 0) => {
  const parsed = Number(value)
  return Number.isFinite(parsed) ? parsed : fallback
}

const pickStatAmount = (stats: Record<string, unknown> | undefined, camelKey: string, snakeKey: string) => {
  const value = stats?.[snakeKey] ?? stats?.[camelKey]
  if (value === null || value === undefined || value === '') {
    return '0.00'
  }
  return String(value)
}

const pickStatNumber = (stats: Record<string, unknown> | undefined, camelKey: string, snakeKey: string) => {
  return parseNumber(stats?.[snakeKey] ?? stats?.[camelKey], 0)
}

const conversionRateText = (stats: Record<string, unknown> | undefined) => {
  const value = pickStatNumber(stats, 'ConversionRate', 'conversion_rate')
  return `${value.toFixed(2)}%`
}

const fetchRows = async (page = 1, options: ListFetchOptions = {}) => {
  if (!options.preserveRows) loading.value = true
  try {
    const response = await adminAPI.getAffiliateUsers({
      page,
      page_size: pagination.value.page_size,
      keyword: filters.keyword || undefined,
      code: filters.code || undefined,
      status: normalizeFilterValue(filters.status) || undefined,
      profile_type: normalizeFilterValue(filters.profileType) || undefined,
    })
    rows.value = (response.data.data as any[]) || []
    const currentIDs = new Set(
      rows.value
        .map((item) => resolveProfileID(item))
        .filter((id) => id > 0),
    )
    selectedIds.value = selectedIds.value.filter((id) => currentIDs.has(id))
    pagination.value = response.data.pagination || pagination.value
  } catch {
    if (!options.preserveRows) {
      rows.value = []
      selectedIds.value = []
    }
  } finally {
    if (!options.preserveRows) loading.value = false
  }
}

const handleSearch = () => {
  fetchRows(1, { preserveRows: true })
}
const debouncedSearch = useDebounceFn(handleSearch, 300)

const reloadCurrentPage = () => fetchRows(pagination.value.page, { preserveRows: true })

const refreshCurrentPage = () => {
  refreshList(reloadCurrentPage)
}

const changePage = (page: number) => {
  if (page < 1 || page > pagination.value.total_page) return
  fetchRows(page)
}

const pageSizeOptions = [10, 20, 50, 100]

const changePageSize = (size: number) => {
  if (size === pagination.value.page_size) return
  pagination.value.page_size = size
  fetchRows(1)
}

const statusLabel = (status?: string) => {
  if (status === AFFILIATE_PROFILE_STATUS_ACTIVE) return t('admin.affiliatesUsers.status.active')
  if (status === AFFILIATE_PROFILE_STATUS_DISABLED) return t('admin.affiliatesUsers.status.disabled')
  return status || '-'
}

const statusClass = (status?: string) => {
  if (status === AFFILIATE_PROFILE_STATUS_ACTIVE) return 'border-emerald-200 bg-emerald-50 text-emerald-700'
  if (status === AFFILIATE_PROFILE_STATUS_DISABLED) return 'border-zinc-200 bg-zinc-50 text-zinc-700'
  return 'border-border bg-muted/30 text-muted-foreground'
}

const resolveProfileID = (row: Record<string, unknown>) => Number((row?.profile as Record<string, unknown>)?.id || row?.id || 0)
const resolveUserID = (row: Record<string, unknown>) => Number((row?.profile as Record<string, unknown>)?.user_id || row?.user_id || 0)
const resolveProfileStatus = (row: Record<string, unknown>) => String((row?.profile as Record<string, unknown>)?.status || row?.status || '').trim()
const canToggleStatus = (row: Record<string, unknown>) => resolveProfileID(row) > 0
const allSelected = computed(() => {
  if (rows.value.length === 0) return false
  return rows.value.every((item) => {
    const id = resolveProfileID(item)
    return id > 0 && selectedIds.value.includes(id)
  })
})

const toggleSelectAll = () => {
  if (allSelected.value) {
    selectedIds.value = []
    return
  }
  selectedIds.value = rows.value
    .map((item) => resolveProfileID(item))
    .filter((id) => id > 0)
}

const toggleAffiliateUserSelected = (id: number, v: boolean | 'indeterminate') => {
  toggleArrayMember(selectedIds, id, v)
}

const toggleProfileStatus = async (row: Record<string, unknown>) => {
  const profileID = resolveProfileID(row)
  if (profileID <= 0) return
  const currentStatus = resolveProfileStatus(row)
  const isActive = currentStatus === AFFILIATE_PROFILE_STATUS_ACTIVE
  const nextStatus = isActive ? AFFILIATE_PROFILE_STATUS_DISABLED : AFFILIATE_PROFILE_STATUS_ACTIVE

  const confirmed = await confirmAction({
    description: isActive
      ? t('admin.affiliatesUsers.actions.disableConfirm', { id: profileID })
      : t('admin.affiliatesUsers.actions.enableConfirm', { id: profileID }),
  })
  if (!confirmed) return

  operatingProfileID.value = profileID
  try {
    await adminAPI.updateAffiliateUserStatus(profileID, { status: nextStatus })
    notifySuccess(
      isActive
        ? t('admin.affiliatesUsers.actions.disableSuccess')
        : t('admin.affiliatesUsers.actions.enableSuccess'),
    )
    await reloadCurrentPage()
  } catch (err: any) {
    notifyError(
      err?.message
      || (isActive
        ? t('admin.affiliatesUsers.actions.disableFailed')
        : t('admin.affiliatesUsers.actions.enableFailed')),
    )
  } finally {
    operatingProfileID.value = null
  }
}

const batchUpdateStatus = async (status: string) => {
  if (selectedIds.value.length === 0) return
  const isEnable = status === AFFILIATE_PROFILE_STATUS_ACTIVE
  const confirmed = await confirmAction({
    description: t('admin.affiliatesUsers.batch.confirm', { count: selectedIds.value.length }),
  })
  if (!confirmed) return

  try {
    await adminAPI.batchUpdateAffiliateUserStatus({
      profile_ids: selectedIds.value,
      status,
    })
    notifySuccess(
      isEnable
        ? t('admin.affiliatesUsers.batch.enableSuccess', { count: selectedIds.value.length })
        : t('admin.affiliatesUsers.batch.disableSuccess', { count: selectedIds.value.length }),
    )
    selectedIds.value = []
    await reloadCurrentPage()
  } catch (err: any) {
    notifyError(
      err?.message
      || (isEnable
        ? t('admin.affiliatesUsers.batch.enableFailed')
        : t('admin.affiliatesUsers.batch.disableFailed')),
    )
  }
}

onMounted(() => {
  fetchRows()
})
</script>

<template>
  <div class="space-y-6">
    <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
      <h1 class="text-2xl font-semibold">{{ t('admin.affiliatesUsers.title') }}</h1>
    </div>

    <div class="rounded-xl border border-border bg-card p-4 shadow-sm">
      <div class="mb-3 font-medium">{{ t('admin.affiliatesUsers.agent.title') }}</div>
      <form class="flex flex-wrap items-center gap-3" @submit.prevent="openAgent">
        <div class="w-full md:w-56"><Input v-model="agentForm.email" :placeholder="t('admin.affiliatesUsers.agent.email')" /></div>
        <div class="w-full md:w-32"><Input v-model="agentForm.userId" :placeholder="t('admin.affiliatesUsers.agent.userId')" /></div>
        <div class="w-full md:w-32"><Input v-model="agentForm.share" :placeholder="t('admin.affiliatesUsers.agent.share')" /></div>
        <div class="w-full md:w-48"><Input v-model="agentForm.remark" :placeholder="t('admin.affiliatesUsers.agent.remark')" /></div>
        <Button type="submit" size="sm" :disabled="openingAgent">{{ t('admin.affiliatesUsers.agent.open') }}</Button>
      </form>
    </div>

    <div class="rounded-xl border border-border bg-card p-4 shadow-sm">
      <div class="flex flex-wrap items-center gap-3">
        <div class="w-full md:w-56">
          <Input v-model="filters.keyword" :placeholder="t('admin.affiliatesUsers.filters.keyword')" @update:modelValue="debouncedSearch" />
        </div>
        <div class="w-full md:w-44">
          <Input v-model="filters.code" :placeholder="t('admin.affiliatesUsers.filters.code')" @update:modelValue="debouncedSearch" />
        </div>
        <div class="w-full md:w-44">
          <Select v-model="filters.status" @update:modelValue="handleSearch">
            <SelectTrigger class="h-9 w-full">
              <SelectValue :placeholder="t('admin.affiliatesUsers.filters.statusAll')" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="__all__">{{ t('admin.affiliatesUsers.filters.statusAll') }}</SelectItem>
              <SelectItem :value="AFFILIATE_PROFILE_STATUS_ACTIVE">{{ t('admin.affiliatesUsers.status.active') }}</SelectItem>
              <SelectItem :value="AFFILIATE_PROFILE_STATUS_DISABLED">{{ t('admin.affiliatesUsers.status.disabled') }}</SelectItem>
            </SelectContent>
          </Select>
        </div>
        <div class="w-full md:w-44">
          <Select v-model="filters.profileType" @update:modelValue="handleSearch">
            <SelectTrigger class="h-9 w-full">
              <SelectValue :placeholder="t('admin.affiliatesAgents.typeAll')" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="__all__">{{ t('admin.affiliatesAgents.typeAll') }}</SelectItem>
              <SelectItem :value="AFFILIATE_PROFILE_TYPE_STANDARD">{{ t('admin.affiliatesAgents.typeStandard') }}</SelectItem>
              <SelectItem :value="AFFILIATE_PROFILE_TYPE_AGENT">{{ t('admin.affiliatesAgents.typeAgent') }}</SelectItem>
            </SelectContent>
          </Select>
        </div>
        <div class="flex-1"></div>
        <template v-if="selectedIds.length > 0">
          <Button
            size="sm"
            variant="outline"
            class="border-emerald-200 text-emerald-700 hover:bg-emerald-50"
            @click="batchUpdateStatus(AFFILIATE_PROFILE_STATUS_ACTIVE)"
          >
            {{ t('admin.affiliatesUsers.batch.enable') }}
          </Button>
          <Button
            size="sm"
            variant="outline"
            class="border-destructive/40 text-destructive hover:bg-destructive/10"
            @click="batchUpdateStatus(AFFILIATE_PROFILE_STATUS_DISABLED)"
          >
            {{ t('admin.affiliatesUsers.batch.disable') }}
          </Button>
        </template>
        <Button size="sm" variant="outline" :disabled="refreshing" @click="refreshCurrentPage">{{ t('admin.common.refresh') }}</Button>
      </div>
    </div>

    <div class="rounded-xl border border-border bg-card overflow-x-auto">
      <Table class="min-w-[1420px]">
        <TableHeader class="border-b border-border bg-muted/40 text-xs uppercase text-muted-foreground">
          <TableRow>
            <TableHead class="px-6 py-3">
              <Checkbox :model-value="allSelected" @update:model-value="toggleSelectAll" />
            </TableHead>
            <TableHead class="px-6 py-3">{{ t('admin.affiliatesUsers.table.id') }}</TableHead>
            <TableHead class="min-w-[160px] px-6 py-3">{{ t('admin.affiliatesUsers.table.user') }}</TableHead>
            <TableHead class="min-w-[140px] px-6 py-3">{{ t('admin.affiliatesUsers.table.code') }}</TableHead>
            <TableHead class="min-w-[120px] px-6 py-3">{{ t('admin.affiliatesUsers.table.type') }}</TableHead>
            <TableHead class="px-6 py-3">{{ t('admin.affiliatesAgents.links') }}</TableHead>
            <TableHead class="px-6 py-3">{{ t('admin.affiliatesAgents.registers') }}</TableHead>
            <TableHead class="px-6 py-3">{{ t('admin.affiliatesAgents.saleAmount') }}</TableHead>
            <TableHead class="px-6 py-3">{{ t('admin.affiliatesAgents.shareAmount') }}</TableHead>
            <TableHead class="px-6 py-3">{{ t('admin.affiliatesUsers.table.clicks') }}</TableHead>
            <TableHead class="px-6 py-3">{{ t('admin.affiliatesUsers.table.validOrders') }}</TableHead>
            <TableHead class="px-6 py-3">{{ t('admin.affiliatesUsers.table.conversionRate') }}</TableHead>
            <TableHead class="px-6 py-3">{{ t('admin.affiliatesUsers.table.pending') }}</TableHead>
            <TableHead class="px-6 py-3">{{ t('admin.affiliatesUsers.table.available') }}</TableHead>
            <TableHead class="px-6 py-3">{{ t('admin.affiliatesUsers.table.withdrawn') }}</TableHead>
            <TableHead class="min-w-[90px] px-6 py-3">{{ t('admin.affiliatesUsers.table.status') }}</TableHead>
            <TableHead class="min-w-[140px] px-6 py-3">{{ t('admin.affiliatesUsers.table.createdAt') }}</TableHead>
            <TableHead class="min-w-[140px] px-6 py-3 text-right">{{ t('admin.affiliatesUsers.table.action') }}</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody class="divide-y divide-border">
          <TableRow v-if="loading">
            <TableCell :colspan="18" class="p-0">
              <TableSkeleton :columns="18" :rows="5" />
            </TableCell>
          </TableRow>
          <TableRow v-else-if="rows.length === 0">
            <TableCell colspan="18" class="px-6 py-8 text-center text-muted-foreground">{{ t('admin.affiliatesUsers.empty') }}</TableCell>
          </TableRow>
          <TableRow v-for="item in rows" :key="item?.profile?.id || item?.id" class="hover:bg-muted/30">
            <TableCell class="px-6 py-4">
              <Checkbox
                :model-value="selectedIds.includes(resolveProfileID(item))"
                :disabled="resolveProfileID(item) <= 0"
                @update:model-value="(v) => toggleAffiliateUserSelected(resolveProfileID(item), v)"
              />
            </TableCell>
            <TableCell class="px-6 py-4">
              <IdCell :value="item?.profile?.id || item?.id" />
            </TableCell>
            <TableCell class="min-w-[160px] px-6 py-4 text-xs text-muted-foreground">
              <div>
                <a
                  v-if="resolveUserID(item) > 0"
                  :href="userDetailLink(resolveUserID(item))"
                  target="_blank"
                  rel="noopener"
                  class="font-mono text-primary underline-offset-4 hover:underline"
                >
                  #{{ resolveUserID(item) }}
                </a>
                <span v-else class="text-foreground">-</span>
              </div>
              <div v-if="item?.profile?.user?.display_name" class="mt-0.5 break-words text-foreground">{{ item.profile.user.display_name }}</div>
              <div v-if="item?.profile?.user?.email" class="mt-0.5 break-all">{{ item.profile.user.email }}</div>
            </TableCell>
            <TableCell class="min-w-[140px] px-6 py-4">
              <span class="break-all rounded-md border border-border bg-muted/30 px-2 py-1 font-mono text-xs text-foreground">
                {{ item?.profile?.code || item?.profile?.affiliate_code || '-' }}
              </span>
            </TableCell>
            <TableCell class="min-w-[120px] px-6 py-4 text-xs">
              <template v-if="item?.profile?.profile_type === AFFILIATE_PROFILE_TYPE_AGENT">
                <span class="inline-flex whitespace-nowrap rounded-full border border-violet-200 bg-violet-50 px-2.5 py-1 text-violet-700">{{ t('admin.affiliatesUsers.agent.badge') }} {{ parseNumber(item.profile.profit_share_percent) }}%</span>
                <Button size="sm" variant="outline" class="ml-2" @click="editAgentShare(item)">{{ t('admin.affiliatesUsers.agent.editShare') }}</Button>
              </template>
              <span v-else class="text-muted-foreground">{{ t('admin.affiliatesUsers.agent.standard') }}</span>
            </TableCell>
            <TableCell class="px-6 py-4 font-mono text-xs text-foreground">{{ item?.profile?.profile_type === AFFILIATE_PROFILE_TYPE_AGENT ? parseNumber(item?.link_count) : '-' }}</TableCell>
            <TableCell class="px-6 py-4 font-mono text-xs text-foreground">{{ item?.profile?.profile_type === AFFILIATE_PROFILE_TYPE_AGENT ? parseNumber(item?.register_count) : '-' }}</TableCell>
            <TableCell class="px-6 py-4 font-mono text-xs text-foreground">{{ item?.profile?.profile_type === AFFILIATE_PROFILE_TYPE_AGENT ? parseNumber(item?.sale_amount).toFixed(2) : '-' }}</TableCell>
            <TableCell class="px-6 py-4 font-mono text-xs font-semibold text-foreground">{{ item?.profile?.profile_type === AFFILIATE_PROFILE_TYPE_AGENT ? parseNumber(item?.share_amount).toFixed(2) : '-' }}</TableCell>
            <TableCell class="px-6 py-4 font-mono text-xs text-foreground">{{ pickStatNumber(item?.stats, 'ClickCount', 'click_count') }}</TableCell>
            <TableCell class="px-6 py-4 font-mono text-xs text-foreground">{{ pickStatNumber(item?.stats, 'ValidOrderCount', 'valid_order_count') }}</TableCell>
            <TableCell class="px-6 py-4 font-mono text-xs text-foreground">{{ conversionRateText(item?.stats) }}</TableCell>
            <TableCell class="px-6 py-4 font-mono text-xs text-foreground">{{ pickStatAmount(item?.stats, 'PendingCommission', 'pending_commission') }}</TableCell>
            <TableCell class="px-6 py-4 font-mono text-xs text-foreground">{{ pickStatAmount(item?.stats, 'AvailableCommission', 'available_commission') }}</TableCell>
            <TableCell class="px-6 py-4 font-mono text-xs text-foreground">{{ pickStatAmount(item?.stats, 'WithdrawnCommission', 'withdrawn_commission') }}</TableCell>
            <TableCell class="min-w-[90px] px-6 py-4 text-xs">
              <span class="inline-flex rounded-full border px-2.5 py-1 text-xs" :class="statusClass(item?.profile?.status || item?.status)">
                {{ statusLabel(item?.profile?.status || item?.status) }}
              </span>
            </TableCell>
            <TableCell class="min-w-[140px] px-6 py-4 text-xs text-muted-foreground">{{ formatDate(item?.profile?.created_at || item?.created_at) }}</TableCell>
            <TableCell class="min-w-[140px] px-6 py-4 text-right">
              <Button
                size="sm"
                variant="outline"
                :disabled="!canToggleStatus(item) || operatingProfileID === resolveProfileID(item)"
                @click="toggleProfileStatus(item)"
              >
                {{
                  resolveProfileStatus(item) === AFFILIATE_PROFILE_STATUS_ACTIVE
                    ? t('admin.affiliatesUsers.actions.disable')
                    : t('admin.affiliatesUsers.actions.enable')
                }}
              </Button>
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>

      <ListPagination
        :page="pagination.page"
        :total-page="pagination.total_page"
        :total="pagination.total"
        :page-size="pagination.page_size"
        :page-size-options="pageSizeOptions"
        @change-page="changePage"
        @change-page-size="changePageSize"
      />
    </div>
  </div>
</template>
