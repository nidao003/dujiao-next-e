package application

import (
	"math"
	"sort"
	"strings"
	"time"

	affiliatecontract "github.com/dujiao-next/internal/modules/affiliate/contract"
	affiliatedomain "github.com/dujiao-next/internal/modules/affiliate/domain"

	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/shared/money"

	"github.com/shopspring/decimal"
)

// GetUserDashboard 获取用户返利中心数据
func (s *Service) GetUserDashboard(userID uint) (Dashboard, error) {
	dashboard := Dashboard{
		Opened:              false,
		PendingCommission:   money.FromDecimal(decimal.Zero),
		AvailableCommission: money.FromDecimal(decimal.Zero),
		WithdrawnCommission: money.FromDecimal(decimal.Zero),
	}
	if userID == 0 || s.repo == nil {
		return dashboard, nil
	}
	profile, err := s.repo.GetProfileByUserID(userID)
	if err != nil {
		return dashboard, err
	}
	if profile == nil {
		return dashboard, nil
	}

	stats, err := s.buildProfileStats(profile.ID)
	if err != nil {
		return dashboard, err
	}
	dashboard.Opened = true
	dashboard.ProfileType = profile.ProfileType
	dashboard.ProfitSharePercent = profile.ProfitSharePercent
	dashboard.AffiliateCode = profile.AffiliateCode
	dashboard.Status = profile.Status
	dashboard.PromotionPath = "/?aff=" + profile.AffiliateCode
	dashboard.ClickCount = stats.ClickCount
	dashboard.ValidOrderCount = stats.ValidOrderCount
	dashboard.ConversionRate = stats.ConversionRate
	dashboard.PendingCommission = stats.PendingCommission
	dashboard.AvailableCommission = stats.AvailableCommission
	dashboard.WithdrawnCommission = stats.WithdrawnCommission
	return dashboard, nil
}

// GetProductRates 返回当前推广员对某个商品（及其各规格）生效的返利比例。
//
// 比例与结算共用 ResolveAffiliateRate，保证“页面展示的比例”与“实际发放的比例”不会出现两套口径。
// 只对已开通且未停用的推广员开放：比例反映站点的毛利结构，不能暴露给普通访客。
func (s *Service) GetProductRates(userID, productID uint) (ProductRates, error) {
	result := ProductRates{SKUs: []SKURate{}}
	if userID == 0 || productID == 0 || s.repo == nil || s.productRepo == nil {
		return result, ErrNotOpened
	}
	setting, err := s.settings.GetAffiliateSetting()
	if err != nil {
		return result, err
	}
	if !setting.Enabled {
		return result, ErrDisabled
	}
	profile, err := s.repo.GetProfileByUserID(userID)
	if err != nil {
		return result, err
	}
	if profile == nil || strings.TrimSpace(profile.Status) != constants.AffiliateProfileStatusActive {
		return result, ErrNotOpened
	}
	products, err := s.productRepo.ListByIDs([]uint{productID})
	if err != nil {
		return result, err
	}
	if len(products) == 0 || !products[0].IsActive {
		return result, ErrNotFound
	}
	product := products[0]
	globalRate := decimal.NewFromFloat(setting.CommissionRate).Round(2)

	productRate := ResolveAffiliateRate(nil, product.AffiliateRatePercent, globalRate)
	result.RatePercent = money.FromDecimal(productRate)
	if s.skuRepo == nil {
		return result, nil
	}
	skus, err := s.skuRepo.ListByProduct(productID, true)
	if err != nil {
		return result, err
	}
	for _, sku := range skus {
		rate := ResolveAffiliateRate(sku.AffiliateRatePercent, product.AffiliateRatePercent, globalRate)
		result.SKUs = append(result.SKUs, SKURate{SKUID: sku.ID, RatePercent: money.FromDecimal(rate)})
	}
	return result, nil
}

// ListUserCommissions 查询用户佣金记录
func (s *Service) ListUserCommissions(userID uint, page, pageSize int, status string) ([]affiliatedomain.Commission, int64, error) {
	if userID == 0 || s.repo == nil {
		return []affiliatedomain.Commission{}, 0, nil
	}
	profile, err := s.repo.GetProfileByUserID(userID)
	if err != nil {
		return nil, 0, err
	}
	if profile == nil {
		return []affiliatedomain.Commission{}, 0, nil
	}
	return s.repo.ListCommissions(affiliatecontract.CommissionListFilter{
		Page:               page,
		PageSize:           pageSize,
		AffiliateProfileID: profile.ID,
		Status:             strings.TrimSpace(status),
	})
}

// ListUserWithdraws 查询用户提现记录
func (s *Service) ListUserWithdraws(userID uint, page, pageSize int, status string) ([]affiliatedomain.WithdrawRequest, int64, error) {
	if userID == 0 || s.repo == nil {
		return []affiliatedomain.WithdrawRequest{}, 0, nil
	}
	profile, err := s.repo.GetProfileByUserID(userID)
	if err != nil {
		return nil, 0, err
	}
	if profile == nil {
		return []affiliatedomain.WithdrawRequest{}, 0, nil
	}
	return s.repo.ListWithdraws(affiliatecontract.WithdrawListFilter{
		Page:               page,
		PageSize:           pageSize,
		AffiliateProfileID: profile.ID,
		Status:             strings.TrimSpace(status),
	})
}

// ListAdminUsers 后台查询推广用户列表
func (s *Service) ListAdminUsers(filter AdminProfileListFilter) ([]AdminUserItem, int64, error) {
	if s.repo == nil {
		return []AdminUserItem{}, 0, nil
	}
	rows, total, err := s.repo.ListProfiles(affiliatecontract.ProfileListFilter{
		Page:        filter.Page,
		PageSize:    filter.PageSize,
		UserID:      filter.UserID,
		Status:      strings.TrimSpace(filter.Status),
		Code:        strings.TrimSpace(filter.Code),
		Keyword:     strings.TrimSpace(filter.Keyword),
		ProfileType: strings.TrimSpace(filter.ProfileType),
	})
	if err != nil {
		return nil, 0, err
	}
	profileIDs := make([]uint, 0, len(rows))
	for _, row := range rows {
		if row.ID == 0 {
			continue
		}
		profileIDs = append(profileIDs, row.ID)
	}
	statsMap, err := s.repo.GetProfileStatsBatch(profileIDs)
	if err != nil {
		return nil, 0, err
	}
	// 大代理行补链接/注册/销售/分成汇总（口径同 ListAdminAgents），普通推广员保持 0。
	agentIDs := make([]uint, 0, len(rows))
	for _, row := range rows {
		if row.ProfileType == constants.AffiliateProfileTypeAgent {
			agentIDs = append(agentIDs, row.ID)
		}
	}
	registerCounts := map[uint]int64{}
	if len(agentIDs) > 0 {
		invites, err := s.repo.ListInvitesByInviterProfileIDs(agentIDs)
		if err != nil {
			return nil, 0, err
		}
		for _, inv := range invites {
			registerCounts[inv.InviterProfileID]++
		}
	}
	result := make([]AdminUserItem, 0, len(rows))
	for _, row := range rows {
		agg := statsMap[row.ID]
		stats := Stats{
			ClickCount:          agg.ClickCount,
			ValidOrderCount:     agg.ValidOrderCount,
			ConversionRate:      calcAffiliateConversion(agg.ValidOrderCount, agg.ClickCount),
			PendingCommission:   money.FromDecimal(agg.PendingCommission.Round(2)),
			AvailableCommission: money.FromDecimal(agg.AvailableCommission.Round(2)),
			WithdrawnCommission: money.FromDecimal(agg.WithdrawnCommission.Round(2)),
		}
		item := AdminUserItem{Profile: row, Stats: stats}
		if row.ProfileType == constants.AffiliateProfileTypeAgent {
			agentAgg, err := s.repo.SumAgentAggregate(row.ID, nil, nil)
			if err != nil {
				return nil, 0, err
			}
			linkCount, err := s.repo.CountLinksByProfile(row.ID)
			if err != nil {
				return nil, 0, err
			}
			item.LinkCount = linkCount
			item.RegisterCount = registerCounts[row.ID]
			item.SaleAmount = money.FromDecimal(agentAgg.SaleAmount)
			item.ShareAmount = money.FromDecimal(agentAgg.ShareAmount)
		}
		result = append(result, item)
	}
	return result, total, nil
}

// ListAdminCommissions 后台查询佣金记录
func (s *Service) ListAdminCommissions(filter AdminCommissionListFilter) ([]affiliatedomain.Commission, int64, error) {
	if s.repo == nil {
		return []affiliatedomain.Commission{}, 0, nil
	}
	return s.repo.ListCommissions(affiliatecontract.CommissionListFilter{
		Page:               filter.Page,
		PageSize:           filter.PageSize,
		AffiliateProfileID: filter.AffiliateProfileID,
		OrderNo:            strings.TrimSpace(filter.OrderNo),
		Status:             strings.TrimSpace(filter.Status),
		Keyword:            strings.TrimSpace(filter.Keyword),
		ProfileType:        strings.TrimSpace(filter.ProfileType),
	})
}

// ListAdminWithdraws 后台查询提现申请
func (s *Service) ListAdminWithdraws(filter AdminWithdrawListFilter) ([]affiliatedomain.WithdrawRequest, int64, error) {
	if s.repo == nil {
		return []affiliatedomain.WithdrawRequest{}, 0, nil
	}
	return s.repo.ListWithdraws(affiliatecontract.WithdrawListFilter{
		Page:               filter.Page,
		PageSize:           filter.PageSize,
		AffiliateProfileID: filter.AffiliateProfileID,
		Status:             strings.TrimSpace(filter.Status),
		Keyword:            strings.TrimSpace(filter.Keyword),
		ProfileType:        strings.TrimSpace(filter.ProfileType),
	})
}

func (s *Service) buildProfileStats(profileID uint) (Stats, error) {
	stats := Stats{
		PendingCommission:   money.FromDecimal(decimal.Zero),
		AvailableCommission: money.FromDecimal(decimal.Zero),
		WithdrawnCommission: money.FromDecimal(decimal.Zero),
	}
	if profileID == 0 || s.repo == nil {
		return stats, nil
	}
	clickCount, err := s.repo.CountClicksByProfile(profileID)
	if err != nil {
		return stats, err
	}
	validOrders, err := s.repo.CountValidOrdersByProfile(profileID)
	if err != nil {
		return stats, err
	}
	pendingAmount, err := s.repo.SumCommissionByProfile(profileID, []string{
		constants.AffiliateCommissionStatusPendingConfirm,
	}, false)
	if err != nil {
		return stats, err
	}
	availableAmount, err := s.repo.SumCommissionByProfile(profileID, []string{
		constants.AffiliateCommissionStatusAvailable,
	}, true)
	if err != nil {
		return stats, err
	}
	withdrawnAmount, err := s.repo.SumCommissionByProfile(profileID, []string{
		constants.AffiliateCommissionStatusWithdrawn,
	}, false)
	if err != nil {
		return stats, err
	}

	stats.ClickCount = clickCount
	stats.ValidOrderCount = validOrders
	stats.ConversionRate = calcAffiliateConversion(validOrders, clickCount)
	stats.PendingCommission = money.FromDecimal(pendingAmount)
	stats.AvailableCommission = money.FromDecimal(availableAmount)
	stats.WithdrawnCommission = money.FromDecimal(withdrawnAmount)
	return stats, nil
}

func calcAffiliateConversion(validOrders, clicks int64) float64 {
	if clicks <= 0 || validOrders <= 0 {
		return 0
	}
	value := (float64(validOrders) / float64(clicks)) * 100
	return math.Round(value*100) / 100
}

// GetAgentDashboard 大代理总览：今日/本月/累计 + 待确认/可提现/已提现 + 链接统计。
func (s *Service) GetAgentDashboard(userID uint) (AgentDashboard, error) {
	var result AgentDashboard
	profile, err := s.requireAgentProfile(userID)
	if err != nil {
		return result, err
	}
	result.IsAgent = true
	result.Status = profile.Status
	result.ProfitSharePercent = profile.ProfitSharePercent
	now := time.Now()
	dayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	for _, slot := range []struct {
		from *time.Time
		dst  *AgentPeriodStats
	}{{&dayStart, &result.Today}, {&monthStart, &result.Month}, {nil, &result.Total}} {
		agg, err := s.repo.SumAgentAggregate(profile.ID, slot.from, nil)
		if err != nil {
			return result, err
		}
		*slot.dst = AgentPeriodStats{
			OrderCount:   agg.OrderCount,
			SaleAmount:   money.FromDecimal(agg.SaleAmount),
			CostAmount:   money.FromDecimal(agg.CostAmount),
			ProfitAmount: money.FromDecimal(agg.ProfitAmount),
			ShareAmount:  money.FromDecimal(agg.ShareAmount),
		}
	}
	stats, err := s.buildProfileStats(profile.ID)
	if err != nil {
		return result, err
	}
	result.PendingCommission = stats.PendingCommission
	result.AvailableCommission = stats.AvailableCommission
	result.WithdrawnCommission = stats.WithdrawnCommission
	links, err := s.ListAgentLinks(userID)
	if err != nil {
		return result, err
	}
	result.Links = links
	return result, nil
}

// ListAgentLinks 大代理分享链接及各链接统计。
func (s *Service) ListAgentLinks(userID uint) ([]AgentLinkItem, error) {
	items, _, err := s.ListAgentLinksPage(userID, 1, MaxAgentLinks, "")
	return items, err
}

// ListAgentLinksPage 分页/搜索链接（最多 500 条，防列表卡顿）。
func (s *Service) ListAgentLinksPage(userID uint, page, pageSize int, keyword string) ([]AgentLinkItem, int64, error) {
	profile, err := s.requireAgentProfile(userID)
	if err != nil {
		return nil, 0, err
	}
	links, err := s.repo.ListLinksByProfile(profile.ID)
	if err != nil {
		return nil, 0, err
	}
	kw := strings.ToLower(strings.TrimSpace(keyword))
	if kw != "" {
		filtered := links[:0]
		for _, link := range links {
			if strings.Contains(strings.ToLower(link.Name), kw) || strings.Contains(strings.ToLower(link.Code), kw) {
				filtered = append(filtered, link)
			}
		}
		links = filtered
	}
	total := int64(len(links))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	start := (page - 1) * pageSize
	if start > len(links) {
		start = len(links)
	}
	end := start + pageSize
	if end > len(links) {
		end = len(links)
	}
	links = links[start:end]
	statsMap, err := s.repo.GetLinkStatsBatch(profile.ID)
	if err != nil {
		return nil, 0, err
	}
	result := make([]AgentLinkItem, 0, len(links))
	for _, link := range links {
		st := statsMap[link.ID]
		result = append(result, AgentLinkItem{
			ID: link.ID, Name: link.Name, Code: link.Code, Status: link.Status,
			Path:         "/?aff=" + link.Code,
			ClickCount:   st.ClickCount,
			OrderCount:   st.OrderCount,
			SaleAmount:   money.FromDecimal(st.SaleAmount),
			ProfitAmount: money.FromDecimal(st.ProfitAmount),
			ShareAmount:  money.FromDecimal(st.ShareAmount),
			CreatedAt:    link.CreatedAt,
		})
		if invites, _, err := s.repo.CountLinkUsage(link.ID); err == nil {
			result[len(result)-1].InviteCount = invites
		}
	}
	return result, total, nil
}

// ListAgentOrders 大代理订单明细：服务端按本人档案强制过滤，只能看自己的。
func (s *Service) ListAgentOrders(userID uint, page, pageSize int, status string) ([]AgentOrderItem, int64, error) {
	profile, err := s.requireAgentProfile(userID)
	if err != nil {
		return nil, 0, err
	}
	rows, total, err := s.repo.ListCommissions(affiliatecontract.CommissionListFilter{
		Page: page, PageSize: pageSize,
		AffiliateProfileID: profile.ID,
		Status:             strings.TrimSpace(status),
	})
	if err != nil {
		return nil, 0, err
	}
	links, err := s.repo.ListLinksByProfile(profile.ID)
	if err != nil {
		return nil, 0, err
	}
	linkNames := make(map[uint]string, len(links))
	linkCodes := make(map[uint]string, len(links))
	for _, link := range links {
		linkNames[link.ID] = link.Name
		linkCodes[link.ID] = link.Code
	}
	result := make([]AgentOrderItem, 0, len(rows))
	for _, row := range rows {
		if row.CommissionMode != constants.AffiliateCommissionModeProfit {
			continue
		}
		item := AgentOrderItem{
			CommissionID: row.ID,
			OrderID:      row.OrderID,
			OrderNo:      row.Order.OrderNo,
			Product:      row.ProductSummary,
			SaleAmount:   row.SaleAmount,
			CostAmount:   row.CostAmount,
			ProfitAmount: row.ProfitAmount,
			SharePercent: row.RatePercent,
			ShareAmount:  row.CommissionAmount,
			LinkID:       row.AffiliateLinkID,
			SourceType:   row.SourceType,
			Status:       row.Status,
			ConfirmAt:    row.ConfirmAt,
			AvailableAt:  row.AvailableAt,
			CreatedAt:    row.CreatedAt,
		}
		if row.AffiliateLinkID != nil {
			item.LinkName = linkNames[*row.AffiliateLinkID]
			item.LinkCode = linkCodes[*row.AffiliateLinkID]
		}
		if item.LinkCode == "" && item.SourceType != constants.AffiliateCommissionSourceSub {
			// 默认链接直推：标注默认链接 + 档案推广码
			item.LinkName = "默认链接"
			item.LinkCode = profile.AffiliateCode
		}
		if item.SourceType == "" {
			item.SourceType = constants.AffiliateCommissionSourceDirect
		}
		if row.SourceProfileID != nil {
			if src, err := s.repo.GetProfileByID(*row.SourceProfileID); err == nil && src != nil {
				item.SourceName = maskAccount(src.User.Email, src.User.DisplayName)
				if item.LinkCode == "" {
					// 历史子代理分成未带链接：按子代理绑定来源链接回填
					if invite, err := s.repo.GetInviteByUserID(src.UserID); err == nil && invite != nil && invite.InviterLinkID != nil {
						item.LinkID = invite.InviterLinkID
						item.LinkName = linkNames[*invite.InviterLinkID]
						item.LinkCode = linkCodes[*invite.InviterLinkID]
					}
					if item.LinkCode == "" {
						item.LinkName = "默认链接"
						item.LinkCode = profile.AffiliateCode
					}
				}
			}
		}
		result = append(result, item)
	}
	return result, total, nil
}

// maskAccount 账号脱敏：邮箱保留首字符与域名，昵称保留首字。
func maskAccount(email, displayName string) string {
	email = strings.TrimSpace(email)
	if email != "" {
		parts := strings.SplitN(email, "@", 2)
		name := []rune(parts[0])
		masked := "*"
		if len(name) > 0 {
			masked = string(name[0]) + "***"
		}
		if len(parts) == 2 {
			return masked + "@" + parts[1]
		}
		return masked
	}
	name := []rune(strings.TrimSpace(displayName))
	if len(name) > 0 {
		return string(name[0]) + "***"
	}
	return "***"
}

// GetAgentSubAgents 大代理子代理视图：按链接查看注册账号及其分享注册的账号（两层树）。
// linkID 为 nil 看全部链接；*linkID==0 只看默认链接（无链接快照的绑定）；>0 只看该链接（须属本人）。
// 仅本人下级、账号脱敏。
func (s *Service) GetAgentSubAgents(userID uint, linkID *uint) (AgentSubAgents, error) {
	result := AgentSubAgents{
		SaleAmount: money.FromDecimal(decimal.Zero), ProfitAmount: money.FromDecimal(decimal.Zero),
		ShareAmount: money.FromDecimal(decimal.Zero), Items: []AgentSubAgentItem{},
	}
	profile, err := s.requireAgentProfile(userID)
	if err != nil {
		return result, err
	}
	agentLinks, _ := s.repo.ListLinksByProfile(profile.ID)
	linkByID := make(map[uint]affiliatedomain.Link, len(agentLinks))
	for _, l := range agentLinks {
		linkByID[l.ID] = l
	}
	if linkID != nil {
		result.LinkID = linkID
		if *linkID == 0 {
			result.LinkName = "默认链接"
			result.LinkCode = profile.AffiliateCode
		} else {
			link, ok := linkByID[*linkID]
			if !ok {
				return result, ErrNotFound
			}
			result.LinkName = link.Name
			result.LinkCode = link.Code
		}
	}
	// 第一层：直属下级（可按链接筛选）
	invites, err := s.repo.ListInvitesByInviterProfileIDs([]uint{profile.ID})
	if err != nil {
		return result, err
	}
	type node struct {
		invite affiliatedomain.Invite
		level  int
	}
	nodes := []node{}
	seenUsers := map[uint]bool{userID: true}
	for _, invite := range invites {
		if seenUsers[invite.UserID] {
			continue
		}
		if linkID != nil {
			if *linkID == 0 && invite.InviterLinkID != nil {
				continue
			}
			if *linkID > 0 && (invite.InviterLinkID == nil || *invite.InviterLinkID != *linkID) {
				continue
			}
		}
		seenUsers[invite.UserID] = true
		nodes = append(nodes, node{invite: invite, level: 1})
	}
	if len(nodes) == 0 {
		return result, nil
	}
	inviteeUserIDs := make([]uint, 0, len(nodes))
	for _, n := range nodes {
		inviteeUserIDs = append(inviteeUserIDs, n.invite.UserID)
	}
	profiles, err := s.repo.ListProfilesByUserIDs(inviteeUserIDs)
	if err != nil {
		return result, err
	}
	profileByUser := make(map[uint]affiliatedomain.Profile, len(profiles))
	profileIDs := make([]uint, 0, len(profiles))
	for _, p := range profiles {
		profileByUser[p.UserID] = p
		profileIDs = append(profileIDs, p.ID)
	}
	// 第二层：第一层账号分享注册的账号
	childInvitesByParent := map[uint][]affiliatedomain.Invite{} // parent profileID -> invites
	childUserIDs := []uint{}
	if len(profileIDs) > 0 {
		childInvites, err := s.repo.ListInvitesByInviterProfileIDs(profileIDs)
		if err != nil {
			return result, err
		}
		for _, ci := range childInvites {
			if seenUsers[ci.UserID] {
				continue
			}
			seenUsers[ci.UserID] = true
			childInvitesByParent[ci.InviterProfileID] = append(childInvitesByParent[ci.InviterProfileID], ci)
			childUserIDs = append(childUserIDs, ci.UserID)
		}
	}
	childProfiles, err := s.repo.ListProfilesByUserIDs(childUserIDs)
	if err != nil {
		return result, err
	}
	childProfileByUser := make(map[uint]affiliatedomain.Profile, len(childProfiles))
	childProfileIDs := make([]uint, 0, len(childProfiles))
	for _, p := range childProfiles {
		childProfileByUser[p.UserID] = p
		childProfileIDs = append(childProfileIDs, p.ID)
	}
	// 第二层各自邀请人数（只计数，不再展开第三层）
	inviteCounts := map[uint]int64{}
	allProfileIDs := append(append([]uint{}, profileIDs...), childProfileIDs...)
	if len(allProfileIDs) > 0 {
		grandInvites, err := s.repo.ListInvitesByInviterProfileIDs(allProfileIDs)
		if err != nil {
			return result, err
		}
		for _, ci := range grandInvites {
			inviteCounts[ci.InviterProfileID]++
		}
	}
	orderStats, err := s.repo.GetProfileOrderStatsBatch(profileIDs)
	if err != nil {
		return result, err
	}
	subStats, err := s.repo.GetAgentSubSourceStatsBatch(profile.ID)
	if err != nil {
		return result, err
	}
	ownStats, err := s.repo.GetUserOrderStatsBatch(append(append([]uint{}, inviteeUserIDs...), childUserIDs...))
	if err != nil {
		return result, err
	}
	buildItem := func(invite affiliatedomain.Invite, level int, prof *affiliatedomain.Profile) AgentSubAgentItem {
		item := AgentSubAgentItem{
			UserID: invite.UserID, Level: level, JoinedAt: invite.CreatedAt,
			SaleAmount: money.FromDecimal(decimal.Zero), ProfitAmount: money.FromDecimal(decimal.Zero),
			ShareAmount: money.FromDecimal(decimal.Zero), OwnSaleAmount: money.FromDecimal(decimal.Zero),
		}
		if st, ok := ownStats[invite.UserID]; ok {
			item.OwnOrderCount = st.OrderCount
			item.OwnSaleAmount = money.FromDecimal(st.SaleAmount)
		}
		if prof != nil {
			item.IsSubAgent = true
			item.ProfileType = prof.ProfileType
			item.AffiliateCode = prof.AffiliateCode
			item.Account = maskAccount(prof.User.Email, prof.User.DisplayName)
			item.RegisteredAt = prof.User.CreatedAt
			item.InviteCount = inviteCounts[prof.ID]
		} else if s.userRepo != nil {
			if u, err := s.userRepo.GetByID(invite.UserID); err == nil && u != nil {
				item.Account = maskAccount(u.Email, u.DisplayName)
				item.RegisteredAt = u.CreatedAt
			}
		}
		if item.Account == "" {
			item.Account = "***"
		}
		if item.RegisteredAt.IsZero() {
			item.RegisteredAt = invite.CreatedAt
		}
		return item
	}
	for _, n := range nodes {
		var prof *affiliatedomain.Profile
		if p, ok := profileByUser[n.invite.UserID]; ok {
			pp := p
			prof = &pp
		}
		item := buildItem(n.invite, 1, prof)
		if prof != nil {
			if st, ok := orderStats[prof.ID]; ok {
				item.OrderCount = st.OrderCount
				item.SaleAmount = money.FromDecimal(st.SaleAmount)
				item.ProfitAmount = money.FromDecimal(st.ProfitAmount)
			}
			if st, ok := subStats[prof.ID]; ok {
				// 以子代理来源分成记录为准（订单/销售/利润与分成同口径）
				item.OrderCount = st.OrderCount
				item.SaleAmount = money.FromDecimal(st.SaleAmount)
				item.ProfitAmount = money.FromDecimal(st.ProfitAmount)
				item.ShareAmount = money.FromDecimal(st.ShareAmount)
			}
			result.SubAgentCount++
			// 第二层账号
			for _, ci := range childInvitesByParent[prof.ID] {
				var cprof *affiliatedomain.Profile
				if cp, ok := childProfileByUser[ci.UserID]; ok {
					ccp := cp
					cprof = &ccp
				}
				child := buildItem(ci, 2, cprof)
				child.LinkName = prof.AffiliateCode
				child.LinkCode = prof.AffiliateCode
				if ci.Code != "" {
					child.LinkCode = ci.Code
				}
				item.Children = append(item.Children, child)
				result.ChildCount++
			}
			sort.Slice(item.Children, func(i, j int) bool {
				return item.Children[i].RegisteredAt.Before(item.Children[j].RegisteredAt)
			})
		}
		if n.invite.InviterLinkID != nil {
			item.LinkID = n.invite.InviterLinkID
			if l, ok := linkByID[*n.invite.InviterLinkID]; ok {
				item.LinkName = l.Name
				item.LinkCode = l.Code
			}
		}
		if item.LinkCode == "" {
			zero := uint(0)
			item.LinkID = &zero
			item.LinkName = "默认链接"
			item.LinkCode = profile.AffiliateCode
		}
		result.Items = append(result.Items, item)
		result.OrderCount += item.OrderCount
		result.SaleAmount = money.FromDecimal(result.SaleAmount.Decimal.Add(item.SaleAmount.Decimal).Round(2))
		result.ProfitAmount = money.FromDecimal(result.ProfitAmount.Decimal.Add(item.ProfitAmount.Decimal).Round(2))
		result.ShareAmount = money.FromDecimal(result.ShareAmount.Decimal.Add(item.ShareAmount.Decimal).Round(2))
	}
	result.InviteeCount = int64(len(nodes))
	sort.Slice(result.Items, func(i, j int) bool {
		if result.Items[i].ShareAmount.Decimal.Equal(result.Items[j].ShareAmount.Decimal) {
			return result.Items[i].RegisteredAt.Before(result.Items[j].RegisteredAt)
		}
		return result.Items[i].ShareAmount.Decimal.GreaterThan(result.Items[j].ShareAmount.Decimal)
	})
	return result, nil
}

// ListAdminAgents 后台大代理管理：每个大代理的链接数/点击/注册/下单/金额/转化率/分成汇总。
func (s *Service) ListAdminAgents(filter AdminProfileListFilter) ([]AdminAgentItem, int64, error) {
	if s.repo == nil {
		return []AdminAgentItem{}, 0, nil
	}
	rows, total, err := s.repo.ListProfiles(affiliatecontract.ProfileListFilter{
		Page: filter.Page, PageSize: filter.PageSize, Status: strings.TrimSpace(filter.Status),
		Code: strings.TrimSpace(filter.Code), Keyword: strings.TrimSpace(filter.Keyword),
		ProfileType: "agent",
	})
	if err != nil {
		return nil, 0, err
	}
	profileIDs := make([]uint, 0, len(rows))
	for _, row := range rows {
		profileIDs = append(profileIDs, row.ID)
	}
	statsMap, err := s.repo.GetProfileStatsBatch(profileIDs)
	if err != nil {
		return nil, 0, err
	}
	invites, err := s.repo.ListInvitesByInviterProfileIDs(profileIDs)
	if err != nil {
		return nil, 0, err
	}
	registerCounts := map[uint]int64{}
	for _, inv := range invites {
		registerCounts[inv.InviterProfileID]++
	}
	result := make([]AdminAgentItem, 0, len(rows))
	for _, row := range rows {
		agg, err := s.repo.SumAgentAggregate(row.ID, nil, nil)
		if err != nil {
			return nil, 0, err
		}
		linkCount, err := s.repo.CountLinksByProfile(row.ID)
		if err != nil {
			return nil, 0, err
		}
		st := statsMap[row.ID]
		result = append(result, AdminAgentItem{
			Profile: row, LinkCount: linkCount, ClickCount: st.ClickCount,
			RegisterCount: registerCounts[row.ID], OrderCount: agg.OrderCount,
			SaleAmount: money.FromDecimal(agg.SaleAmount), ProfitAmount: money.FromDecimal(agg.ProfitAmount),
			ShareAmount:         money.FromDecimal(agg.ShareAmount),
			ConversionRate:      calcAffiliateConversion(agg.OrderCount, st.ClickCount),
			PendingCommission:   money.FromDecimal(st.PendingCommission.Round(2)),
			AvailableCommission: money.FromDecimal(st.AvailableCommission.Round(2)),
			WithdrawnCommission: money.FromDecimal(st.WithdrawnCommission.Round(2)),
		})
	}
	return result, total, nil
}

// ListAdminOrderChannels 后台订单渠道：按订单批量返回归因大代理/推广员、一级直推或二级子代理。
func (s *Service) ListAdminOrderChannels(orderIDs []uint) ([]OrderChannelItem, error) {
	if s.repo == nil || len(orderIDs) == 0 {
		return []OrderChannelItem{}, nil
	}
	if len(orderIDs) > 200 {
		orderIDs = orderIDs[:200]
	}
	rows, err := s.repo.ListCommissionsByOrderIDs(orderIDs)
	if err != nil {
		return nil, err
	}
	// 链接名/码批量解析
	linkByID := map[uint]affiliatedomain.Link{}
	seenProfiles := map[uint]bool{}
	for _, row := range rows {
		if row.AffiliateLinkID != nil && !seenProfiles[row.AffiliateProfileID] {
			seenProfiles[row.AffiliateProfileID] = true
			if links, err := s.repo.ListLinksByProfile(row.AffiliateProfileID); err == nil {
				for _, l := range links {
					linkByID[l.ID] = l
				}
			}
		}
	}
	result := make([]OrderChannelItem, 0, len(rows))
	for _, row := range rows {
		if row.Status == constants.AffiliateCommissionStatusRejected {
			continue
		}
		level := 1
		if row.SourceType == constants.AffiliateCommissionSourceSub {
			level = 2
		}
		name := row.AffiliateProfile.AgentRemark
		if name == "" {
			name = maskAccount(row.AffiliateProfile.User.Email, row.AffiliateProfile.User.DisplayName)
		}
		item := OrderChannelItem{
			OrderID: row.OrderID, Level: level, AgentName: name,
			AgentCode:    row.AffiliateProfile.AffiliateCode,
			SharePercent: row.RatePercent, ShareAmount: row.CommissionAmount,
			CommissionMode: row.CommissionMode,
		}
		if row.AffiliateLinkID != nil {
			if l, ok := linkByID[*row.AffiliateLinkID]; ok {
				item.LinkName, item.LinkCode = l.Name, l.Code
			}
		}
		if item.LinkCode == "" && level == 1 {
			item.LinkName, item.LinkCode = "默认链接", row.AffiliateProfile.AffiliateCode
		}
		if row.SourceProfileID != nil {
			if src, err := s.repo.GetProfileByID(*row.SourceProfileID); err == nil && src != nil {
				item.SourceName = maskAccount(src.User.Email, src.User.DisplayName)
			}
		}
		result = append(result, item)
	}
	return result, nil
}
