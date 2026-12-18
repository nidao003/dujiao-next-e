package integrationtest

import (
	"fmt"
	"testing"
	"time"

	affiliateapp "github.com/dujiao-next/internal/modules/affiliate/application"
	affiliatedomain "github.com/dujiao-next/internal/modules/affiliate/domain"
	affiliategormstore "github.com/dujiao-next/internal/modules/affiliate/infrastructure/gormstore"
	productdomain "github.com/dujiao-next/internal/modules/catalog/product/domain"
	userdomain "github.com/dujiao-next/internal/modules/identity/user/domain"
	userstore "github.com/dujiao-next/internal/modules/identity/user/infrastructure/gormstore"
	orderdomain "github.com/dujiao-next/internal/modules/order/domain"
	settingsapp "github.com/dujiao-next/internal/modules/settings/application"
	settingsintegration "github.com/dujiao-next/internal/modules/settings/schema/integration"
	"github.com/dujiao-next/internal/shared/money"
	"github.com/dujiao-next/internal/testkit/memorysettings"

	"github.com/dujiao-next/internal/constants"
	"github.com/glebarez/sqlite"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type fakeProductReader struct{}

func (fakeProductReader) ListByIDs(ids []uint) ([]productdomain.Product, error) {
	rate := money.FromDecimal(decimal.NewFromInt(5))
	return []productdomain.Product{{ID: 1, IsActive: true, AffiliateRatePercent: &rate}}, nil
}

func TestAgentSubAgentTwoLevels(t *testing.T) {
	dsn := fmt.Sprintf("file:affiliate_sub_%d?mode=memory&cache=shared", time.Now().UnixNano())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if err := db.AutoMigrate(&userdomain.User{}, &affiliatedomain.Profile{}, &affiliatedomain.Click{},
		&affiliatedomain.Link{}, &affiliatedomain.Commission{}, &affiliatedomain.WithdrawRequest{},
		&affiliatedomain.Invite{}, &orderdomain.Order{}, &orderdomain.OrderItem{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	settingSvc := settingsapp.NewService(memorysettings.New())
	if _, err := settingSvc.UpdateAffiliateSetting(settingsintegration.AffiliateSetting{
		Enabled: true, CommissionRate: 3, ConfirmDays: 7, MinWithdrawAmount: 20,
		WithdrawChannels: []string{"alipay", "usdt"},
	}); err != nil {
		t.Fatalf("setting: %v", err)
	}
	orders := &fakeOrderReader{orders: map[uint]*orderdomain.Order{}}
	svc := affiliateapp.NewService(affiliategormstore.New(db), userstore.New(db), orders, fakeProductReader{}, nil, settingSvc)

	agentUser := createAffiliateTestUser(t, db, "bigagent@example.com")
	subUser := createAffiliateTestUser(t, db, "subagent@example.com")
	deepUser := createAffiliateTestUser(t, db, "deep@example.com")
	agentProfile, err := svc.AdminOpenAgent(affiliateapp.AdminOpenAgentInput{UserID: agentUser.ID, ProfitSharePercent: decimal.NewFromInt(50)})
	if err != nil {
		t.Fatalf("open agent: %v", err)
	}
	link, err := svc.CreateAgentLink(agentUser.ID, "渠道A")
	if err != nil {
		t.Fatalf("link: %v", err)
	}
	// 小代理通过大代理链接绑定并开通自动分销
	invite, err := svc.BindInvite(subUser.ID, link.Code, "")
	if err != nil || invite == nil || invite.InviterProfileID != agentProfile.ID {
		t.Fatalf("bind sub: %v %+v", err, invite)
	}
	// 重复绑定不改上级
	again, _ := svc.BindInvite(subUser.ID, agentProfile.AffiliateCode, "")
	if again == nil || again.ID != invite.ID {
		t.Fatalf("rebind should keep first: %+v", again)
	}
	subProfile, err := svc.OpenAffiliate(subUser.ID)
	if err != nil || subProfile == nil {
		t.Fatalf("open sub: %v", err)
	}
	// 深一层：deep 绑定小代理并开通（两层口径下其订单不计大代理）
	if _, err := svc.BindInvite(deepUser.ID, subProfile.AffiliateCode, ""); err != nil {
		t.Fatalf("bind deep: %v", err)
	}
	deepProfile, err := svc.OpenAffiliate(deepUser.ID)
	if err != nil {
		t.Fatalf("open deep: %v", err)
	}

	// 小代理带来的订单：实付134 成本110 利润24；小代理返利5%×134=6.7，大代理分成50%×24=12
	orders.orders[1] = agentOrder(1, subProfile.ID, nil, subProfile.AffiliateCode, "139", "5", "110")
	if err := svc.HandleOrderPaid(1); err != nil {
		t.Fatalf("paid1: %v", err)
	}
	if err := svc.HandleOrderPaid(1); err != nil { // 幂等防双计
		t.Fatalf("paid1 again: %v", err)
	}
	var commissions []affiliatedomain.Commission
	if err := db.Where("order_id = 1").Find(&commissions).Error; err != nil || len(commissions) != 2 {
		t.Fatalf("order1 commissions=%d err=%v", len(commissions), err)
	}
	byProfile := map[uint]affiliatedomain.Commission{}
	for _, c := range commissions {
		byProfile[c.AffiliateProfileID] = c
	}
	if got := byProfile[subProfile.ID].CommissionAmount.Decimal.String(); got != "6.7" {
		t.Fatalf("sub rebate=%s want 6.7", got)
	}
	agentComm := byProfile[agentProfile.ID]
	if agentComm.CommissionAmount.Decimal.String() != "12" || agentComm.SourceType != constants.AffiliateCommissionSourceSub ||
		agentComm.SourceProfileID == nil || *agentComm.SourceProfileID != subProfile.ID {
		t.Fatalf("agent sub share mismatch: %+v", agentComm)
	}

	// 深层订单不计大代理（两层口径）
	orders.orders[2] = agentOrder(2, deepProfile.ID, nil, deepProfile.AffiliateCode, "139", "5", "110")
	if err := svc.HandleOrderPaid(2); err != nil {
		t.Fatalf("paid2: %v", err)
	}
	var agentCount int64
	db.Model(&affiliatedomain.Commission{}).Where("order_id = 2 AND affiliate_profile_id = ?", agentProfile.ID).Count(&agentCount)
	if agentCount != 0 {
		t.Fatalf("deep order should not pay agent, count=%d", agentCount)
	}

	// 大代理直推订单只计一次（不叠加子代理分成）
	orders.orders[3] = agentOrder(3, agentProfile.ID, &link.ID, link.Code, "139", "5", "110")
	if err := svc.HandleOrderPaid(3); err != nil {
		t.Fatalf("paid3: %v", err)
	}
	db.Model(&affiliatedomain.Commission{}).Where("order_id = 3 AND affiliate_profile_id = ?", agentProfile.ID).Count(&agentCount)
	if agentCount != 1 {
		t.Fatalf("direct order agent commissions=%d want 1", agentCount)
	}

	// 子代理页面：只看直属下级、脱敏、汇总
	view, err := svc.GetAgentSubAgents(agentUser.ID, nil)
	if err != nil {
		t.Fatalf("sub view: %v", err)
	}
	if view.InviteeCount != 1 || view.SubAgentCount != 1 || len(view.Items) != 1 {
		t.Fatalf("view counts: %+v", view)
	}
	item := view.Items[0]
	if item.Account != "s***@example.com" || !item.IsSubAgent || item.InviteCount != 1 ||
		item.OrderCount != 1 || item.ShareAmount.Decimal.String() != "12" || view.ShareAmount.Decimal.String() != "12" {
		t.Fatalf("view item: %+v", item)
	}
	// 两层树：第一层下级带第二层注册账号（deep），脱敏且标记已开通分销
	if len(item.Children) != 1 || item.Children[0].Account != "d***@example.com" ||
		!item.Children[0].IsSubAgent || item.Children[0].Level != 2 || view.ChildCount != 1 {
		t.Fatalf("children tree: %+v child_count=%d", item.Children, view.ChildCount)
	}
	// 按链接筛选：渠道A 链接下有小代理，默认链接下为空，别人的链接报错
	byLink, err := svc.GetAgentSubAgents(agentUser.ID, &link.ID)
	if err != nil || byLink.InviteeCount != 1 || byLink.LinkCode != link.Code {
		t.Fatalf("by link: %v %+v", err, byLink)
	}
	zero := uint(0)
	byDefault, err := svc.GetAgentSubAgents(agentUser.ID, &zero)
	if err != nil || byDefault.InviteeCount != 0 {
		t.Fatalf("by default link: %v %+v", err, byDefault)
	}
	other := uint(99999)
	if _, err := svc.GetAgentSubAgents(agentUser.ID, &other); err == nil {
		t.Fatal("foreign link should be rejected")
	}
	// 越权：小代理/普通用户看不到大代理子代理页
	if _, err := svc.GetAgentSubAgents(subUser.ID, nil); err == nil {
		t.Fatal("sub-agent should not access agent sub-agents view")
	}
	// 订单明细标注来源
	rows, _, err := svc.ListAgentOrders(agentUser.ID, 1, 20, "")
	if err != nil {
		t.Fatalf("agent orders: %v", err)
	}
	foundSub := false
	for _, r := range rows {
		if r.OrderID == 1 && r.SourceType == constants.AffiliateCommissionSourceSub && r.SourceName == "s***@example.com" {
			foundSub = true
		}
	}
	if !foundSub {
		t.Fatalf("sub source row missing: %+v", rows)
	}
}
