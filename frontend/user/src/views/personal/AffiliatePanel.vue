<template>
  <div v-if="appStore.isResellerTenant" class="rounded-2xl border bg-card p-7 shadow-sm">
    <PanelHeading :title="t('personalCenter.affiliate.title')" :description="t('personalCenter.affiliate.subtitle')" :icon="Megaphone" />
    <Alert class="mt-5" :class="pageAlertToneClass('warning')">
      <AlertDescription>{{ t('personalCenter.affiliate.resellerUnavailable') }}</AlertDescription>
    </Alert>
  </div>
  <div v-else class="space-y-6">
    <div v-if="agentOnly && !loading && !isAgent" class="rounded-2xl border bg-card p-7 shadow-sm">
      <PanelHeading :title="t('personalCenter.affiliate.agent.title')" :description="t('personalCenter.affiliate.agentUnavailable')" :icon="Megaphone" />
    </div>
    <div v-if="!agentOnly" class="rounded-2xl border bg-card p-7 shadow-sm">
      <PanelHeading :title="t('personalCenter.affiliate.title')" :description="t('personalCenter.affiliate.subtitle')" :icon="Megaphone">
        <template #actions>
          <Badge variant="accent" size="sm">{{ t('personalCenter.tabs.affiliate') }}</Badge>
        </template>
      </PanelHeading>

      <Alert v-if="panelAlert" class="mb-5" :variant="pageAlertVariant(panelAlert.level)" :class="pageAlertToneClass(panelAlert.level)">
        <AlertDescription>{{ panelAlert.message }}</AlertDescription>
      </Alert>

      <div v-if="loading" class="space-y-3">
        <div v-for="idx in 3" :key="idx" class="h-16 animate-pulse rounded-xl border bg-muted"></div>
      </div>

      <template v-else-if="dashboard?.opened">
        <Alert v-if="dashboard.status === 'disabled'" class="mb-5" :class="pageAlertToneClass('warning')">
          <AlertDescription>{{ t('personalCenter.affiliate.disabledNotice') }}</AlertDescription>
        </Alert>
        <div class="grid grid-cols-1 gap-4 md:grid-cols-3">
          <div class="rounded-xl border p-4 md:col-span-2">
            <div class="text-xs text-muted-foreground">{{ isAgent ? t('personalCenter.affiliate.defaultAffiliateCode') : t('personalCenter.affiliate.affiliateCode') }}</div>
            <div class="mt-2 flex flex-wrap items-center gap-2">
              <span class="rounded-lg border border-border bg-muted/30 px-2 py-1 font-mono text-sm text-foreground">{{ dashboard?.affiliate_code || '-' }}</span>
              <Button type="button" variant="outline" size="sm" @click="copyPromotionUrl">
                {{ t('personalCenter.affiliate.copyPromotionUrl') }}
              </Button>
            </div>
            <div class="mt-3 text-xs text-muted-foreground break-all">{{ promotionUrl }}</div>
            <RouterLink v-if="isAgent" to="/me/agent" class="mt-3 inline-flex text-sm font-bold text-primary hover:underline">{{ t('personalCenter.affiliate.agentLinksGuide') }} →</RouterLink>
          </div>
          <div class="rounded-xl border p-4">
            <div class="text-xs text-muted-foreground">{{ t('personalCenter.affiliate.conversionRate') }}</div>
            <div class="mt-2 text-lg font-bold text-foreground">{{ conversionRateText }}</div>
            <div class="mt-2 text-xs text-muted-foreground">
              {{ t('personalCenter.affiliate.conversionDetail', { clicks: dashboard?.click_count || 0, orders: dashboard?.valid_order_count || 0 }) }}
            </div>
          </div>
          <div class="rounded-xl border p-4">
            <div class="text-xs text-muted-foreground">{{ t('personalCenter.affiliate.pendingCommission') }}</div>
            <div class="mt-2 text-lg font-bold text-foreground">{{ dashboard?.pending_commission || '0.00' }}</div>
          </div>
          <div class="rounded-xl border p-4">
            <div class="text-xs text-muted-foreground">{{ t('personalCenter.affiliate.availableCommission') }}</div>
            <div class="mt-2 text-lg font-bold text-foreground">{{ dashboard?.available_commission || '0.00' }}</div>
          </div>
          <div class="rounded-xl border p-4">
            <div class="text-xs text-muted-foreground">{{ t('personalCenter.affiliate.withdrawnCommission') }}</div>
            <div class="mt-2 text-lg font-bold text-foreground">{{ dashboard?.withdrawn_commission || '0.00' }}</div>
          </div>
        </div>
      </template>

      <div v-else class="rounded-xl border border-dashed p-5">
        <p class="text-sm text-muted-foreground">{{ t('personalCenter.affiliate.notOpened') }}</p>
        <Button type="button" :disabled="opening" class="mt-4 font-bold" @click="openAffiliate">
          {{ opening ? t('personalCenter.affiliate.opening') : t('personalCenter.affiliate.openButton') }}
        </Button>
      </div>
    </div>


    <template v-if="isAgent && agentDashboard">
      <div id="agent-center" class="rounded-2xl border bg-card p-7 shadow-sm">
        <h3 class="text-lg font-bold text-foreground">{{ t('personalCenter.affiliate.agent.title') }}</h3>
        <p class="mt-1 text-sm text-muted-foreground">{{ t('personalCenter.affiliate.agent.subtitle', { percent: agentDashboard.profit_share_percent }) }}</p>
        <div class="mt-5 grid grid-cols-1 gap-4 md:grid-cols-3">
          <div v-for="period in agentPeriods" :key="period.key" class="rounded-xl border p-4">
            <div class="text-xs text-muted-foreground">{{ period.label }}</div>
            <div class="mt-2 space-y-1 text-sm text-foreground">
              <div class="flex justify-between"><span>{{ t('personalCenter.affiliate.agent.orders') }}</span><b>{{ period.stats.order_count }}</b></div>
              <div class="flex justify-between"><span>{{ t('personalCenter.affiliate.agent.sale') }}</span><span class="tabular-nums">{{ period.stats.sale_amount }}</span></div>
              <div class="flex justify-between"><span>{{ t('personalCenter.affiliate.agent.cost') }}</span><span class="tabular-nums">{{ period.stats.cost_amount }}</span></div>
              <div class="flex justify-between"><span>{{ t('personalCenter.affiliate.agent.profit') }}</span><span class="tabular-nums">{{ period.stats.profit_amount }}</span></div>
              <div class="flex justify-between font-bold"><span>{{ t('personalCenter.affiliate.agent.share') }}</span><span class="tabular-nums">{{ period.stats.share_amount }}</span></div>
            </div>
          </div>
        </div>
      </div>

      <div id="agent-links" class="rounded-2xl border bg-card p-7 shadow-sm">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <h3 class="text-lg font-bold text-foreground">{{ t('personalCenter.affiliate.agent.linksTitle') }}</h3>
          <span class="text-sm text-muted-foreground">{{ t('personalCenter.affiliate.agent.linkCount', { n: agentLinksTotal }) }}</span>
        </div>
        <form class="mt-4 flex flex-wrap gap-3" @submit.prevent="handleCreateLink">
          <Input v-model="newLinkName" type="text" class="h-11 w-full md:w-56" :placeholder="t('personalCenter.affiliate.agent.linkNamePlaceholder')" />
          <Input v-model="newLinkCode" type="text" class="h-11 w-full md:w-56" :placeholder="t('personalCenter.affiliate.agent.linkCodePlaceholder')" />
          <Button type="submit" :disabled="creatingLink" class="h-11 px-5 font-bold">{{ t('personalCenter.affiliate.agent.createLink') }}</Button>
        </form>
        <div class="mt-3 flex flex-wrap gap-3">
          <Input v-model="linkKeyword" type="text" class="h-10 w-full md:w-64" :placeholder="t('personalCenter.affiliate.agent.linkSearchPlaceholder')" @keyup.enter="loadAgentLinks(1)" />
          <Button type="button" variant="outline" class="h-10" @click="loadAgentLinks(1)">{{ t('personalCenter.affiliate.agent.search') }}</Button>
        </div>
        <div v-if="!agentLinks.length" class="mt-4 rounded-xl border border-dashed px-4 py-6 text-sm text-muted-foreground">
          {{ t('personalCenter.affiliate.agent.linkEmpty') }}
        </div>
        <div v-else class="mt-4 space-y-3">
          <div v-for="link in agentLinks" :key="link.id" class="rounded-xl border p-4">
            <div class="flex flex-wrap items-center gap-2">
              <b class="text-foreground">{{ link.name }}</b>
              <Badge :variant="link.status === 'active' ? 'success' : 'neutral'" size="sm">{{ link.status === 'active' ? t('personalCenter.affiliate.agent.enable') : t('personalCenter.affiliate.agent.disable') }}</Badge>
              <span class="rounded-md border border-border bg-muted/30 px-1.5 py-0.5 font-mono text-xs text-foreground">{{ link.code }}</span>
              <span class="text-xs text-muted-foreground break-all">{{ origin }}{{ link.path }}</span>
            </div>
            <div class="mt-2 flex flex-wrap gap-x-4 gap-y-1 text-xs text-muted-foreground">
              <span>{{ t('personalCenter.affiliate.agent.clicks') }} {{ link.click_count }}</span>
              <span>{{ t('personalCenter.affiliate.agent.inviteeCount') }} {{ link.invite_count || 0 }}</span>
              <span>{{ t('personalCenter.affiliate.agent.orders') }} {{ link.order_count }}</span>
              <span>{{ t('personalCenter.affiliate.agent.sale') }} {{ link.sale_amount }}</span>
              <span>{{ t('personalCenter.affiliate.agent.profit') }} {{ link.profit_amount }}</span>
              <span>{{ t('personalCenter.affiliate.agent.share') }} {{ link.share_amount }}</span>
            </div>
            <div class="mt-3 flex gap-2">
              <Button type="button" variant="outline" size="sm" @click="copyLink(link)">{{ t('personalCenter.affiliate.agent.copy') }}</Button>
              <Button type="button" variant="outline" size="sm" @click="toggleLink(link)">
                {{ link.status === 'active' ? t('personalCenter.affiliate.agent.disable') : t('personalCenter.affiliate.agent.enable') }}
              </Button>
              <Button type="button" variant="outline" size="sm" @click="startEditLink(link)">{{ t('personalCenter.affiliate.agent.edit') }}</Button>
              <Button type="button" variant="outline" size="sm" @click="deleteLink(link)">{{ t('personalCenter.affiliate.agent.delete') }}</Button>
              <Button type="button" variant="outline" size="sm" @click="viewLinkRegistrations(link)">{{ t('personalCenter.affiliate.agent.viewRegistrations') }}</Button>
            </div>
            <form v-if="editingLinkId === link.id" class="mt-3 flex flex-wrap gap-2" @submit.prevent="handleUpdateLink(link)">
              <Input v-model="editLinkName" type="text" class="h-10 w-full md:w-48" :placeholder="t('personalCenter.affiliate.agent.linkNamePlaceholder')" />
              <Input v-model="editLinkCode" type="text" class="h-10 w-full md:w-48" :placeholder="t('personalCenter.affiliate.agent.linkCodePlaceholder')" />
              <Button type="submit" size="sm" class="h-10">{{ t('personalCenter.affiliate.agent.save') }}</Button>
              <Button type="button" variant="outline" size="sm" class="h-10" @click="editingLinkId = 0">{{ t('personalCenter.affiliate.agent.cancel') }}</Button>
            </form>
          </div>
        </div>
        <PaginationNav :current-page="agentLinksPagination.page" :total-pages="agentLinksPagination.total_page" :loading="agentLinksLoading" :scroll-top="false" @change-page="loadAgentLinks" />
      </div>

      <div id="agent-sub-agents" class="rounded-2xl border bg-card p-7 shadow-sm">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <h3 class="text-lg font-bold text-foreground">{{ t('personalCenter.affiliate.agent.subAgentsTitle') }}</h3>
          <div v-if="subAgentLinkFilter !== null" class="flex items-center gap-2 text-sm text-muted-foreground">
            <span>{{ t('personalCenter.affiliate.agent.linkFilter') }}：<b class="text-foreground">{{ agentSubAgents?.link_name || '-' }}</b><span v-if="agentSubAgents?.link_code" class="ml-1 font-mono text-xs">({{ agentSubAgents.link_code }})</span></span>
            <Button type="button" variant="outline" size="sm" @click="clearLinkFilter">{{ t('personalCenter.affiliate.agent.clearLinkFilter') }}</Button>
          </div>
        </div>
        <div v-if="agentSubAgents" class="mt-3 flex flex-wrap gap-x-5 gap-y-1 text-sm text-muted-foreground">
          <span>{{ t('personalCenter.affiliate.agent.subAgentCount') }} <b class="text-foreground">{{ agentSubAgents.sub_agent_count }}</b></span>
          <span>{{ t('personalCenter.affiliate.agent.inviteeCount') }} <b class="text-foreground">{{ agentSubAgents.invitee_count }}</b></span>
          <span>{{ t('personalCenter.affiliate.agent.childCount') }} <b class="text-foreground">{{ agentSubAgents.child_count || 0 }}</b></span>
          <span>{{ t('personalCenter.affiliate.agent.orders') }} <b class="text-foreground">{{ agentSubAgents.order_count }}</b></span>
          <span>{{ t('personalCenter.affiliate.agent.sale') }} <b class="text-foreground tabular-nums">{{ agentSubAgents.sale_amount }}</b></span>
          <span>{{ t('personalCenter.affiliate.agent.profit') }} <b class="text-foreground tabular-nums">{{ agentSubAgents.profit_amount }}</b></span>
          <span>{{ t('personalCenter.affiliate.agent.share') }} <b class="text-foreground tabular-nums">{{ agentSubAgents.share_amount }}</b></span>
        </div>
        <div v-if="!agentSubAgents?.items?.length" class="mt-4 rounded-xl border border-dashed px-4 py-6 text-sm text-muted-foreground">
          {{ t('personalCenter.affiliate.agent.subAgentsEmpty') }}
        </div>
        <div v-else class="mt-4 overflow-x-auto rounded-xl border">
          <Table>
            <TableHeader>
              <TableRow class="bg-muted/50">
                <TableHead class="px-4">{{ t('personalCenter.affiliate.agent.account') }}</TableHead>
                <TableHead class="px-4">{{ t('personalCenter.affiliate.agent.sourceLink') }}</TableHead>
                <TableHead class="px-4">{{ t('personalCenter.affiliate.agent.registeredAt') }}</TableHead>
                <TableHead class="px-4">{{ t('personalCenter.affiliate.agent.inviteCount') }}</TableHead>
                <TableHead class="px-4">{{ t('personalCenter.affiliate.agent.ownOrders') }}</TableHead>
                <TableHead class="px-4">{{ t('personalCenter.affiliate.agent.ownSale') }}</TableHead>
                <TableHead class="px-4">{{ t('personalCenter.affiliate.agent.orders') }}</TableHead>
                <TableHead class="px-4">{{ t('personalCenter.affiliate.agent.sale') }}</TableHead>
                <TableHead class="px-4">{{ t('personalCenter.affiliate.agent.profit') }}</TableHead>
                <TableHead class="px-4">{{ t('personalCenter.affiliate.agent.share') }}</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <template v-for="item in agentSubAgents.items" :key="item.user_id">
              <TableRow>
                <TableCell class="px-4 text-xs text-foreground">
                  {{ item.account }}<span v-if="!item.is_sub_agent" class="ml-1 text-muted-foreground">({{ t('personalCenter.affiliate.agent.notOpenedSub') }})</span>
                  <button v-if="item.children?.length" type="button" class="ml-2 font-bold text-primary hover:underline" @click="toggleChildren(item.user_id)">
                    {{ expandedChildren[item.user_id] ? t('personalCenter.affiliate.agent.collapseChildren') : `${t('personalCenter.affiliate.agent.expandChildren')} (${item.children.length})` }}
                  </button>
                </TableCell>
                <TableCell class="px-4 text-xs text-muted-foreground">{{ item.link_name || '-' }}<span v-if="item.link_code" class="ml-1 font-mono">({{ item.link_code }})</span></TableCell>
                <TableCell class="px-4 text-xs text-muted-foreground">{{ formatDate(item.registered_at || item.joined_at) }}</TableCell>
                <TableCell class="px-4 tabular-nums text-xs">{{ item.invite_count }}</TableCell>
                <TableCell class="px-4 tabular-nums text-xs">{{ item.own_order_count || 0 }}</TableCell>
                <TableCell class="px-4 tabular-nums text-xs">{{ item.own_sale_amount || '0.00' }}</TableCell>
                <TableCell class="px-4 tabular-nums text-xs">{{ item.order_count }}</TableCell>
                <TableCell class="px-4 tabular-nums text-xs">{{ item.sale_amount }}</TableCell>
                <TableCell class="px-4 tabular-nums text-xs">{{ item.profit_amount }}</TableCell>
                <TableCell class="px-4 tabular-nums text-xs font-bold">{{ item.share_amount }}</TableCell>
              </TableRow>
              <TableRow v-for="child in (expandedChildren[item.user_id] ? (item.children || []) : [])" :key="`child-${child.user_id}`" class="bg-muted/30">
                <TableCell class="px-4 pl-10 text-xs text-foreground">↳ {{ child.account }}<span v-if="!child.is_sub_agent" class="ml-1 text-muted-foreground">({{ t('personalCenter.affiliate.agent.notOpenedSub') }})</span></TableCell>
                <TableCell class="px-4 text-xs text-muted-foreground">{{ t('personalCenter.affiliate.agent.childrenOf') }}<span v-if="child.link_code" class="ml-1 font-mono">({{ child.link_code }})</span></TableCell>
                <TableCell class="px-4 text-xs text-muted-foreground">{{ formatDate(child.registered_at || child.joined_at) }}</TableCell>
                <TableCell class="px-4 tabular-nums text-xs">{{ child.invite_count }}</TableCell>
                <TableCell class="px-4 tabular-nums text-xs">{{ child.own_order_count || 0 }}</TableCell>
                <TableCell class="px-4 tabular-nums text-xs">{{ child.own_sale_amount || '0.00' }}</TableCell>
                <TableCell class="px-4 tabular-nums text-xs">-</TableCell>
                <TableCell class="px-4 tabular-nums text-xs">-</TableCell>
                <TableCell class="px-4 tabular-nums text-xs">-</TableCell>
                <TableCell class="px-4 tabular-nums text-xs">-</TableCell>
              </TableRow>
              </template>
            </TableBody>
          </Table>
        </div>
      </div>

      <div class="rounded-2xl border bg-card p-7 shadow-sm">
        <div class="mb-4 flex items-center justify-between">
          <h3 class="text-lg font-bold text-foreground">{{ t('personalCenter.affiliate.agent.ordersTitle') }}</h3>
          <Button type="button" variant="outline" size="sm" @click="loadAgentOrders(agentOrdersPagination.page)">{{ t('orders.filters.refresh') }}</Button>
        </div>
        <div v-if="agentOrders.length === 0" class="rounded-xl border border-dashed px-4 py-6 text-sm text-muted-foreground">
          {{ t('personalCenter.affiliate.agent.ordersEmpty') }}
        </div>
        <div v-else class="overflow-x-auto rounded-xl border">
          <Table>
            <TableHeader>
              <TableRow class="bg-muted/50">
                <TableHead class="px-4">{{ t('personalCenter.affiliate.table.orderNo') }}</TableHead>
                <TableHead class="px-4">{{ t('personalCenter.affiliate.agent.product') }}</TableHead>
                <TableHead class="px-4">{{ t('personalCenter.affiliate.agent.sale') }}</TableHead>
                <TableHead class="px-4">{{ t('personalCenter.affiliate.agent.cost') }}</TableHead>
                <TableHead class="px-4">{{ t('personalCenter.affiliate.agent.profit') }}</TableHead>
                <TableHead class="px-4">{{ t('personalCenter.affiliate.agent.share') }}</TableHead>
                <TableHead class="px-4">{{ t('personalCenter.affiliate.agent.sourceLink') }}</TableHead>
                <TableHead class="px-4">{{ t('personalCenter.affiliate.table.status') }}</TableHead>
                <TableHead class="px-4">{{ t('personalCenter.affiliate.table.createdAt') }}</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow v-for="item in agentOrders" :key="item.commission_id">
                <TableCell class="px-4 tabular-nums text-xs text-foreground">{{ item.order_no || item.order_id }}</TableCell>
                <TableCell class="px-4 text-xs text-foreground">{{ item.product || '-' }}</TableCell>
                <TableCell class="px-4 tabular-nums text-xs">{{ item.sale_amount }}</TableCell>
                <TableCell class="px-4 tabular-nums text-xs">{{ item.cost_amount }}</TableCell>
                <TableCell class="px-4 tabular-nums text-xs">{{ item.profit_amount }}</TableCell>
                <TableCell class="px-4 tabular-nums text-xs font-bold">{{ item.share_amount }}</TableCell>
                <TableCell class="px-4 text-xs text-muted-foreground">{{ item.source_type === 'sub' ? `${t('personalCenter.affiliate.agent.subSource')} ${item.source_name || ''} · ` : '' }}{{ item.link_name || t('personalCenter.affiliate.agent.directSource') }}<span v-if="item.link_code" class="ml-1 font-mono">({{ item.link_code }})</span></TableCell>
                <TableCell class="px-4"><Badge :variant="commissionStatusVariant(item.status)" size="sm">{{ commissionStatusLabel(item.status) }}</Badge></TableCell>
                <TableCell class="px-4 text-xs text-muted-foreground">{{ formatDate(item.created_at) }}</TableCell>
              </TableRow>
            </TableBody>
          </Table>
        </div>
        <PaginationNav :current-page="agentOrdersPagination.page" :total-pages="agentOrdersPagination.total_page" :loading="agentOrdersLoading" :scroll-top="false" @change-page="loadAgentOrders" />
      </div>
    </template>

    <div v-if="dashboard?.opened" class="rounded-2xl border bg-card p-7 shadow-sm">
      <h3 class="text-lg font-bold text-foreground">{{ t('personalCenter.affiliate.withdrawTitle') }}</h3>
      <p class="mt-1 text-sm text-muted-foreground">{{ t('personalCenter.affiliate.withdrawSubtitle') }}</p>
      <form class="mt-5 grid grid-cols-1 gap-4 md:grid-cols-4" @submit.prevent="handleApplyWithdraw">
        <div>
          <Label class="mb-2 block">{{ t('personalCenter.affiliate.withdrawAmountLabel') }}</Label>
          <Input
            v-model="withdrawForm.amount"
            type="text"
            inputmode="decimal"
            class="h-11"
            :placeholder="t('personalCenter.affiliate.withdrawAmountPlaceholder')"
          />
        </div>
        <div>
          <Label class="mb-2 block">{{ t('personalCenter.affiliate.withdrawChannelLabel') }}</Label>
          <Select v-if="channelOptions.length > 0" v-model="withdrawForm.channel">
            <SelectTrigger class="h-11 w-full"><SelectValue :placeholder="t('personalCenter.affiliate.withdrawChannelPlaceholder')" /></SelectTrigger>
            <SelectContent>
              <SelectItem v-for="channel in channelOptions" :key="channel" :value="channel">{{ channel }}</SelectItem>
            </SelectContent>
          </Select>
          <Input
            v-else
            v-model="withdrawForm.channel"
            type="text"
            class="h-11"
            :placeholder="t('personalCenter.affiliate.withdrawChannelPlaceholder')"
          />
        </div>
        <div>
          <Label class="mb-2 block">{{ t('personalCenter.affiliate.withdrawAccountLabel') }}</Label>
          <Input
            v-model="withdrawForm.account"
            type="text"
            class="h-11"
            :placeholder="t('personalCenter.affiliate.withdrawAccountPlaceholder')"
          />
        </div>
        <div class="flex items-end">
          <Button type="submit" :disabled="submittingWithdraw || dashboard?.status === 'disabled'" class="h-11 w-full px-5 font-bold">
            {{ submittingWithdraw ? t('personalCenter.affiliate.withdrawing') : t('personalCenter.affiliate.withdrawSubmit') }}
          </Button>
        </div>
      </form>
    </div>

    <div v-if="dashboard?.opened && !agentOnly" class="rounded-2xl border bg-card p-7 shadow-sm">
      <div class="mb-4 flex items-center justify-between">
        <h3 class="text-lg font-bold text-foreground">{{ t('personalCenter.affiliate.commissionTitle') }}</h3>
        <Button type="button" variant="outline" size="sm" @click="loadCommissions(commissionsPagination.page)">
          {{ t('orders.filters.refresh') }}
        </Button>
      </div>

      <div v-if="commissionsLoading" class="space-y-3">
        <div v-for="idx in 3" :key="idx" class="h-14 animate-pulse rounded-xl border bg-muted"></div>
      </div>
      <div v-else-if="commissions.length === 0" class="rounded-xl border border-dashed px-4 py-6 text-sm text-muted-foreground">
        {{ t('personalCenter.affiliate.commissionEmpty') }}
      </div>
      <div v-else class="overflow-x-auto rounded-xl border">
        <Table>
          <TableHeader>
            <TableRow class="bg-muted/50">
              <TableHead class="px-4">{{ t('personalCenter.affiliate.table.orderNo') }}</TableHead>
              <TableHead class="px-4">{{ t('personalCenter.affiliate.table.amount') }}</TableHead>
              <TableHead class="px-4">{{ t('personalCenter.affiliate.table.status') }}</TableHead>
              <TableHead class="px-4">{{ t('personalCenter.affiliate.table.createdAt') }}</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-for="item in commissions" :key="item.id">
              <TableCell class="px-4 tabular-nums text-xs text-foreground">-</TableCell>
              <TableCell class="px-4 tabular-nums text-xs text-foreground">{{ item.commission_amount }}</TableCell>
              <TableCell class="px-4">
                <Badge :variant="commissionStatusVariant(item.status)" size="sm">
                  {{ commissionStatusLabel(item.status) }}
                </Badge>
              </TableCell>
              <TableCell class="px-4 text-xs text-muted-foreground">{{ formatDate(item.created_at) }}</TableCell>
            </TableRow>
          </TableBody>
        </Table>
      </div>

      <PaginationNav
        :current-page="commissionsPagination.page"
        :total-pages="commissionsPagination.total_page"
        :loading="commissionsLoading"
        :scroll-top="false"
        @change-page="loadCommissions"
      />
    </div>

    <div v-if="dashboard?.opened" class="rounded-2xl border bg-card p-7 shadow-sm">
      <div class="mb-4 flex items-center justify-between">
        <h3 class="text-lg font-bold text-foreground">{{ t('personalCenter.affiliate.withdrawRecordTitle') }}</h3>
        <Button type="button" variant="outline" size="sm" @click="loadWithdraws(withdrawsPagination.page)">
          {{ t('orders.filters.refresh') }}
        </Button>
      </div>

      <div v-if="withdrawsLoading" class="space-y-3">
        <div v-for="idx in 3" :key="idx" class="h-14 animate-pulse rounded-xl border bg-muted"></div>
      </div>
      <div v-else-if="withdraws.length === 0" class="rounded-xl border border-dashed px-4 py-6 text-sm text-muted-foreground">
        {{ t('personalCenter.affiliate.withdrawEmpty') }}
      </div>
      <div v-else class="overflow-x-auto rounded-xl border">
        <Table>
          <TableHeader>
            <TableRow class="bg-muted/50">
              <TableHead class="px-4">{{ t('personalCenter.affiliate.withdrawTable.amount') }}</TableHead>
              <TableHead class="px-4">{{ t('personalCenter.affiliate.withdrawTable.channel') }}</TableHead>
              <TableHead class="px-4">{{ t('personalCenter.affiliate.withdrawTable.status') }}</TableHead>
              <TableHead class="px-4">{{ t('personalCenter.affiliate.withdrawTable.createdAt') }}</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-for="item in withdraws" :key="item.id">
              <TableCell class="px-4 tabular-nums text-xs text-foreground">{{ item.amount }}</TableCell>
              <TableCell class="px-4 text-xs text-muted-foreground">
                {{ item.channel }}
                <div v-if="item.paid_at" class="mt-0.5">{{ t('personalCenter.affiliate.agent.payoutInfo', { method: item.payout_method || item.channel, note: item.payout_note || '', time: formatDate(item.paid_at) }) }}</div>
              </TableCell>
              <TableCell class="px-4">
                <Badge :variant="withdrawStatusVariant(item.status)" size="sm">
                  {{ withdrawStatusLabel(item.status) }}
                </Badge>
              </TableCell>
              <TableCell class="px-4 text-xs text-muted-foreground">{{ formatDate(item.created_at) }}</TableCell>
            </TableRow>
          </TableBody>
        </Table>
      </div>

      <PaginationNav
        :current-page="withdrawsPagination.page"
        :total-pages="withdrawsPagination.total_page"
        :loading="withdrawsLoading"
        :scroll-top="false"
        @change-page="loadWithdraws"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Megaphone } from 'lucide-vue-next'
import PanelHeading from '../../components/shared/PanelHeading.vue'
import { affiliateAPI, type AffiliateCommissionData, type AffiliateDashboardData, type AffiliateWithdrawData, type AgentDashboardData, type AgentLinkData, type AgentOrderData, type AgentSubAgentsData } from '../../api'
import {
  AFFILIATE_COMMISSION_STATUS_AVAILABLE,
  AFFILIATE_COMMISSION_STATUS_PENDING_CONFIRM,
  AFFILIATE_COMMISSION_STATUS_REJECTED,
  AFFILIATE_COMMISSION_STATUS_WITHDRAWN,
  AFFILIATE_WITHDRAW_STATUS_PAID,
  AFFILIATE_WITHDRAW_STATUS_PENDING_REVIEW,
  AFFILIATE_WITHDRAW_STATUS_REJECTED,
} from '../../constants/affiliate'
import { useAppStore } from '../../stores/app'
import { pageAlertVariant, pageAlertToneClass, type PageAlert } from '../../utils/alerts'
import type { BadgeTone } from '../../utils/status'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Label } from '@/components/ui/label'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import PaginationNav from '../../components/PaginationNav.vue'

const { t } = useI18n()
const props = withDefaults(defineProps<{ agentOnly?: boolean }>(), { agentOnly: false })
const agentOnly = computed(() => props.agentOnly)
const appStore = useAppStore()

const loading = ref(true)
const opening = ref(false)
const submittingWithdraw = ref(false)
const commissionsLoading = ref(false)
const withdrawsLoading = ref(false)
const dashboard = ref<AffiliateDashboardData | null>(null)
const agentDashboard = ref<AgentDashboardData | null>(null)
const agentOrders = ref<AgentOrderData[]>([])
const agentSubAgents = ref<AgentSubAgentsData | null>(null)
const subAgentLinkFilter = ref<number | null>(null)
const expandedChildren = reactive<Record<number, boolean>>({})
const agentOrdersLoading = ref(false)
const newLinkName = ref('')
const newLinkCode = ref('')
const creatingLink = ref(false)
const agentLinks = ref<AgentLinkData[]>([])
const agentLinksTotal = ref(0)
const agentLinksLoading = ref(false)
const linkKeyword = ref('')
const agentLinksPagination = reactive({ page: 1, page_size: 20, total: 0, total_page: 1 })
const editingLinkId = ref(0)
const editLinkName = ref('')
const editLinkCode = ref('')
const origin = typeof window !== 'undefined' ? window.location.origin : ''
const isAgent = computed(() => dashboard.value?.profile_type === 'agent')
const agentPeriods = computed(() => {
  if (!agentDashboard.value) return []
  return [
    { key: 'today', label: t('personalCenter.affiliate.agent.today'), stats: agentDashboard.value.today },
    { key: 'month', label: t('personalCenter.affiliate.agent.month'), stats: agentDashboard.value.month },
    { key: 'total', label: t('personalCenter.affiliate.agent.total'), stats: agentDashboard.value.total },
  ]
})
const agentOrdersPagination = reactive({ page: 1, page_size: 20, total: 0, total_page: 1 })
const panelAlert = ref<PageAlert | null>(null)

const commissions = ref<AffiliateCommissionData[]>([])
const withdraws = ref<AffiliateWithdrawData[]>([])

const commissionsPagination = reactive({
  page: 1,
  page_size: 20,
  total: 0,
  total_page: 1,
})

const withdrawsPagination = reactive({
  page: 1,
  page_size: 20,
  total: 0,
  total_page: 1,
})

const withdrawForm = reactive({
  amount: '',
  channel: '',
  account: '',
})

const channelOptions = computed(() => {
  const channels = appStore.config?.affiliate?.withdraw_channels
  if (!Array.isArray(channels)) return []
  return channels.map((item: any) => String(item || '').trim()).filter(Boolean)
})

const promotionUrl = computed(() => {
  if (!dashboard.value?.affiliate_code) return '-'
  const path = dashboard.value.promotion_path || `/?aff=${dashboard.value.affiliate_code}`
  const origin = typeof window !== 'undefined' ? window.location.origin : ''
  return `${origin}${path}`
})

const conversionRateText = computed(() => {
  const value = Number(dashboard.value?.conversion_rate || 0)
  if (!Number.isFinite(value)) return '0.00%'
  return `${value.toFixed(2)}%`
})

const formatDate = (raw?: string) => {
  if (!raw) return '-'
  const date = new Date(raw)
  if (Number.isNaN(date.getTime())) return raw
  return date.toLocaleString()
}

const loadDashboard = async () => {
  try {
    const response = await affiliateAPI.dashboard()
    dashboard.value = response.data.data || null
  } catch (err: any) {
    panelAlert.value = {
      level: 'error',
      message: err?.message || t('personalCenter.affiliate.errors.loadFailed'),
    }
  }
}

const loadCommissions = async (page = 1) => {
  commissionsLoading.value = true
  try {
    const response = await affiliateAPI.commissions({
      page,
      page_size: commissionsPagination.page_size,
    })
    commissions.value = response.data.data || []
    Object.assign(commissionsPagination, response.data.pagination || commissionsPagination)
  } catch {
    commissions.value = []
  } finally {
    commissionsLoading.value = false
  }
}

const loadWithdraws = async (page = 1) => {
  withdrawsLoading.value = true
  try {
    const response = await affiliateAPI.withdraws({
      page,
      page_size: withdrawsPagination.page_size,
    })
    withdraws.value = response.data.data || []
    Object.assign(withdrawsPagination, response.data.pagination || withdrawsPagination)
  } catch {
    withdraws.value = []
  } finally {
    withdrawsLoading.value = false
  }
}

const loadAgentData = async () => {
  if (!isAgent.value) return
  try {
    const response = await affiliateAPI.agentDashboard()
    agentDashboard.value = response.data.data || null
    await loadAgentSubAgents()
  } catch {
    agentDashboard.value = null
  }
  await Promise.all([loadAgentOrders(1), loadAgentLinks(agentLinksPagination.page)])
}

const loadAgentSubAgents = async () => {
  try {
    const params = subAgentLinkFilter.value === null ? undefined : { link_id: subAgentLinkFilter.value }
    const subResponse = await affiliateAPI.agentSubAgents(params)
    agentSubAgents.value = subResponse.data.data || null
  } catch {
    agentSubAgents.value = null
  }
}

const viewLinkRegistrations = async (link: AgentLinkData) => {
  subAgentLinkFilter.value = link.id
  await loadAgentSubAgents()
  document.getElementById('agent-sub-agents')?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

const clearLinkFilter = async () => {
  subAgentLinkFilter.value = null
  await loadAgentSubAgents()
}

const toggleChildren = (userId: number) => {
  expandedChildren[userId] = !expandedChildren[userId]
}

const loadAgentLinks = async (page = 1) => {
  agentLinksLoading.value = true
  try {
    const response = await affiliateAPI.agentLinks({ page, page_size: agentLinksPagination.page_size, keyword: linkKeyword.value.trim() })
    agentLinks.value = response.data.data || []
    Object.assign(agentLinksPagination, response.data.pagination || agentLinksPagination)
    if (!linkKeyword.value.trim()) agentLinksTotal.value = agentLinksPagination.total
  } catch {
    agentLinks.value = agentDashboard.value?.links || []
  } finally {
    agentLinksLoading.value = false
  }
}

const loadAgentOrders = async (page = 1) => {
  agentOrdersLoading.value = true
  try {
    const response = await affiliateAPI.agentOrders({ page, page_size: agentOrdersPagination.page_size })
    agentOrders.value = response.data.data || []
    Object.assign(agentOrdersPagination, response.data.pagination || agentOrdersPagination)
  } catch {
    agentOrders.value = []
  } finally {
    agentOrdersLoading.value = false
  }
}

const handleCreateLink = async () => {
  creatingLink.value = true
  try {
    await affiliateAPI.createAgentLink({ name: newLinkName.value.trim(), code: newLinkCode.value.trim() })
    newLinkName.value = ''
    newLinkCode.value = ''
    await loadAgentData()
  } catch (err: any) {
    panelAlert.value = { level: 'error', message: err?.message || t('personalCenter.affiliate.errors.loadFailed') }
  } finally {
    creatingLink.value = false
  }
}

const toggleLink = async (link: AgentLinkData) => {
  try {
    await affiliateAPI.setAgentLinkStatus(link.id, { status: link.status === 'active' ? 'disabled' : 'active' })
    await loadAgentData()
  } catch (err: any) {
    panelAlert.value = { level: 'error', message: err?.message || t('personalCenter.affiliate.errors.loadFailed') }
  }
}

const startEditLink = (link: AgentLinkData) => {
  editingLinkId.value = link.id
  editLinkName.value = link.name
  editLinkCode.value = link.code
}

const handleUpdateLink = async (link: AgentLinkData) => {
  try {
    await affiliateAPI.updateAgentLink(link.id, { name: editLinkName.value.trim(), code: editLinkCode.value.trim() })
    editingLinkId.value = 0
    await loadAgentData()
  } catch (err: any) {
    panelAlert.value = { level: 'error', message: err?.message || t('personalCenter.affiliate.errors.loadFailed') }
  }
}

const deleteLink = async (link: AgentLinkData) => {
  if (!window.confirm(t('personalCenter.affiliate.agent.deleteConfirm', { name: link.name }))) return
  try {
    await affiliateAPI.deleteAgentLink(link.id)
    await loadAgentData()
  } catch (err: any) {
    panelAlert.value = { level: 'error', message: err?.message || t('personalCenter.affiliate.errors.loadFailed') }
  }
}

const copyLink = async (link: AgentLinkData) => {
  try {
    await navigator.clipboard.writeText(`${origin}${link.path}`)
    panelAlert.value = { level: 'success', message: t('personalCenter.affiliate.copySuccess') }
  } catch {
    panelAlert.value = { level: 'error', message: t('personalCenter.affiliate.errors.copyFailed') }
  }
}

const reloadOpenedData = async () => {
  if (!dashboard.value?.opened) return
  await Promise.all([loadCommissions(1), loadWithdraws(1), loadAgentData()])
}

const initialize = async () => {
  loading.value = true
  panelAlert.value = null
  await appStore.loadConfig()
  // 分销子站不提供推广返利，直接展示提示，不请求 AFF 接口（后端也会拒绝）。
  if (appStore.isResellerTenant) {
    loading.value = false
    return
  }
  await loadDashboard()
  await reloadOpenedData()
  loading.value = false
}

const openAffiliate = async () => {
  opening.value = true
  panelAlert.value = null
  try {
    await affiliateAPI.open()
    await loadDashboard()
    await reloadOpenedData()
    panelAlert.value = {
      level: 'success',
      message: t('personalCenter.affiliate.openSuccess'),
    }
  } catch (err: any) {
    panelAlert.value = {
      level: 'error',
      message: err?.message || t('personalCenter.affiliate.errors.openFailed'),
    }
  } finally {
    opening.value = false
  }
}

const handleApplyWithdraw = async () => {
  panelAlert.value = null
  if (!withdrawForm.amount.trim()) {
    panelAlert.value = {
      level: 'warning',
      message: t('personalCenter.affiliate.errors.withdrawAmountRequired'),
    }
    return
  }
  if (!withdrawForm.channel.trim()) {
    panelAlert.value = {
      level: 'warning',
      message: t('personalCenter.affiliate.errors.withdrawChannelRequired'),
    }
    return
  }
  if (!withdrawForm.account.trim()) {
    panelAlert.value = {
      level: 'warning',
      message: t('personalCenter.affiliate.errors.withdrawAccountRequired'),
    }
    return
  }

  submittingWithdraw.value = true
  try {
    await affiliateAPI.applyWithdraw({
      amount: withdrawForm.amount.trim(),
      channel: withdrawForm.channel.trim(),
      account: withdrawForm.account.trim(),
    })
    withdrawForm.amount = ''
    withdrawForm.account = ''
    panelAlert.value = {
      level: 'success',
      message: t('personalCenter.affiliate.withdrawSuccess'),
    }
    await Promise.all([loadDashboard(), loadWithdraws(1)])
  } catch (err: any) {
    panelAlert.value = {
      level: 'error',
      message: err?.message || t('personalCenter.affiliate.errors.withdrawFailed'),
    }
  } finally {
    submittingWithdraw.value = false
  }
}

const copyPromotionUrl = async () => {
  if (!dashboard.value?.affiliate_code || !promotionUrl.value || promotionUrl.value === '-') return
  try {
    await navigator.clipboard.writeText(promotionUrl.value)
    panelAlert.value = {
      level: 'success',
      message: t('personalCenter.affiliate.copySuccess'),
    }
  } catch {
    panelAlert.value = {
      level: 'error',
      message: t('personalCenter.affiliate.errors.copyFailed'),
    }
  }
}

const commissionStatusLabel = (status?: string) => {
  if (status === AFFILIATE_COMMISSION_STATUS_PENDING_CONFIRM) return t('personalCenter.affiliate.commissionStatus.pendingConfirm')
  if (status === AFFILIATE_COMMISSION_STATUS_AVAILABLE) return t('personalCenter.affiliate.commissionStatus.available')
  if (status === AFFILIATE_COMMISSION_STATUS_REJECTED) return t('personalCenter.affiliate.commissionStatus.rejected')
  if (status === AFFILIATE_COMMISSION_STATUS_WITHDRAWN) return t('personalCenter.affiliate.commissionStatus.withdrawn')
  return status || '-'
}

const commissionStatusVariant = (status?: string): BadgeTone => {
  if (status === AFFILIATE_COMMISSION_STATUS_PENDING_CONFIRM) return 'warning'
  if (status === AFFILIATE_COMMISSION_STATUS_AVAILABLE) return 'success'
  if (status === AFFILIATE_COMMISSION_STATUS_WITHDRAWN) return 'info'
  return 'neutral'
}

const withdrawStatusLabel = (status?: string) => {
  if (status === AFFILIATE_WITHDRAW_STATUS_PENDING_REVIEW) return t('personalCenter.affiliate.withdrawStatus.pendingReview')
  if (status === AFFILIATE_WITHDRAW_STATUS_REJECTED) return t('personalCenter.affiliate.withdrawStatus.rejected')
  if (status === AFFILIATE_WITHDRAW_STATUS_PAID) return t('personalCenter.affiliate.withdrawStatus.paid')
  return status || '-'
}

const withdrawStatusVariant = (status?: string): BadgeTone => {
  if (status === AFFILIATE_WITHDRAW_STATUS_PENDING_REVIEW) return 'warning'
  if (status === AFFILIATE_WITHDRAW_STATUS_PAID) return 'success'
  return 'neutral'
}

onMounted(() => {
  initialize()
})
</script>
