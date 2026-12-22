<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useDebounceFn } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import { Input } from '@/components/ui/input'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import TableSkeleton from '@/components/TableSkeleton.vue'
import ListPagination from '@/components/ListPagination.vue'
import { useListRefresh, type ListFetchOptions } from '@/composables/useListRefresh'
import { formatDate, formatMoney } from '@/utils/format'

const { t } = useI18n()
const loading = ref(true)
const { refreshing, refreshList } = useListRefresh()
const rows = ref<any[]>([])
const pagination = ref({ page: 1, page_size: 20, total: 0, total_page: 1 })
const filters = reactive({ keyword: '' })

const num = (v: unknown) => Number(v || 0)
const agentName = (row: any) =>
  row?.profile?.agent_remark || row?.profile?.user?.display_name || row?.profile?.user?.email || '-'

const fetchRows = async (page = pagination.value.page, options?: ListFetchOptions) => {
  const run = async () => {
    const res: any = await adminAPI.getAffiliateAgents({
      page, page_size: pagination.value.page_size, keyword: filters.keyword.trim() || undefined,
    })
    rows.value = res?.data?.data || res?.data || []
    const pg = res?.data?.pagination || res?.pagination || {}
    pagination.value = {
      page: pg.page || page, page_size: pg.page_size || pagination.value.page_size,
      total: pg.total || 0, total_page: pg.total_page || 1,
    }
  }
  if (options?.preserveRows) await refreshList(run)
  else { loading.value = true; try { await run() } finally { loading.value = false } }
}
const debounced = useDebounceFn(() => fetchRows(1), 300)
onMounted(() => fetchRows(1))
</script>

<template>
  <div class="space-y-4 p-4">
    <div class="flex items-center justify-between gap-3">
      <h1 class="text-xl font-semibold">{{ t('admin.affiliatesAgents.title') }}</h1>
      <Input v-model="filters.keyword" class="max-w-xs" :placeholder="t('admin.affiliatesAgents.searchPlaceholder')" @input="debounced" />
    </div>
    <TableSkeleton v-if="loading" />
    <div v-else class="overflow-x-auto rounded-lg border" :class="{ 'opacity-60': refreshing }">
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>{{ t('admin.affiliatesAgents.agent') }}</TableHead>
            <TableHead>{{ t('admin.affiliatesAgents.links') }}</TableHead>
            <TableHead>{{ t('admin.affiliatesAgents.clicks') }}</TableHead>
            <TableHead>{{ t('admin.affiliatesAgents.registers') }}</TableHead>
            <TableHead>{{ t('admin.affiliatesAgents.orders') }}</TableHead>
            <TableHead>{{ t('admin.affiliatesAgents.saleAmount') }}</TableHead>
            <TableHead>{{ t('admin.affiliatesAgents.conversion') }}</TableHead>
            <TableHead>{{ t('admin.affiliatesAgents.sharePercent') }}</TableHead>
            <TableHead>{{ t('admin.affiliatesAgents.shareAmount') }}</TableHead>
            <TableHead>{{ t('admin.affiliatesAgents.pending') }}</TableHead>
            <TableHead>{{ t('admin.affiliatesAgents.available') }}</TableHead>
            <TableHead>{{ t('admin.affiliatesAgents.withdrawn') }}</TableHead>
            <TableHead>{{ t('admin.affiliatesAgents.status') }}</TableHead>
            <TableHead>{{ t('admin.affiliatesAgents.createdAt') }}</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow v-for="row in rows" :key="row.profile?.id">
            <TableCell>
              <div class="font-medium">{{ agentName(row) }}</div>
              <div class="text-xs text-muted-foreground">{{ row.profile?.user?.email }} · {{ row.profile?.code }}</div>
            </TableCell>
            <TableCell>{{ num(row.link_count) }}</TableCell>
            <TableCell>{{ num(row.click_count) }}</TableCell>
            <TableCell>{{ num(row.register_count) }}</TableCell>
            <TableCell>{{ num(row.order_count) }}</TableCell>
            <TableCell>{{ formatMoney(num(row.sale_amount)) }}</TableCell>
            <TableCell>{{ num(row.conversion_rate).toFixed(2) }}%</TableCell>
            <TableCell>{{ num(row.profile?.profit_share_percent) }}%</TableCell>
            <TableCell class="font-semibold">{{ formatMoney(num(row.share_amount)) }}</TableCell>
            <TableCell>{{ formatMoney(num(row.pending_commission)) }}</TableCell>
            <TableCell>{{ formatMoney(num(row.available_commission)) }}</TableCell>
            <TableCell>{{ formatMoney(num(row.withdrawn_commission)) }}</TableCell>
            <TableCell>{{ row.profile?.status }}</TableCell>
            <TableCell>{{ formatDate(row.profile?.created_at) }}</TableCell>
          </TableRow>
          <TableRow v-if="rows.length === 0">
            <TableCell colspan="14" class="text-center text-muted-foreground">{{ t('admin.affiliatesAgents.empty') }}</TableCell>
          </TableRow>
        </TableBody>
      </Table>
    </div>
    <ListPagination :page="pagination.page" :total-page="pagination.total_page" :total="pagination.total" :page-size="pagination.page_size" @change-page="(p: number) => fetchRows(p)" @change-page-size="(sz: number) => { pagination.page_size = sz; fetchRows(1) }" />
  </div>
</template>
