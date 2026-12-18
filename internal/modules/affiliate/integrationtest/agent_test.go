package integrationtest

import (
	"fmt"
	"testing"
	"time"

	affiliateapp "github.com/dujiao-next/internal/modules/affiliate/application"
	affiliatedomain "github.com/dujiao-next/internal/modules/affiliate/domain"
	affiliategormstore "github.com/dujiao-next/internal/modules/affiliate/infrastructure/gormstore"
	userdomain "github.com/dujiao-next/internal/modules/identity/user/domain"
	userstore "github.com/dujiao-next/internal/modules/identity/user/infrastructure/gormstore"
	orderdomain "github.com/dujiao-next/internal/modules/order/domain"
	settingsapp "github.com/dujiao-next/internal/modules/settings/application"
	settingsintegration "github.com/dujiao-next/internal/modules/settings/schema/integration"
	"github.com/dujiao-next/internal/shared/jsonmap"
	"github.com/dujiao-next/internal/shared/money"
	"github.com/dujiao-next/internal/testkit/memorysettings"

	"github.com/dujiao-next/internal/constants"
	"github.com/glebarez/sqlite"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type fakeOrderReader struct{ orders map[uint]*orderdomain.Order }

func (f *fakeOrderReader) GetByID(id uint) (*orderdomain.Order, error) { return f.orders[id], nil }

func setupAgentServiceTest(t *testing.T) (*affiliateapp.Service, *gorm.DB, *fakeOrderReader) {
	t.Helper()
	dsn := fmt.Sprintf("file:affiliate_agent_%d?mode=memory&cache=shared", time.Now().UnixNano())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&userdomain.User{}, &affiliatedomain.Profile{}, &affiliatedomain.Click{}, &affiliatedomain.Link{}, &affiliatedomain.Commission{}, &affiliatedomain.Invite{}, &affiliatedomain.WithdrawRequest{},
		&affiliatedomain.Commission{}, &affiliatedomain.WithdrawRequest{}, &affiliatedomain.Link{},
		&orderdomain.Order{}, &orderdomain.OrderItem{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	settingSvc := settingsapp.NewService(memorysettings.New())
	// 自动分销关闭：大代理必须独立运行
	if _, err := settingSvc.UpdateAffiliateSetting(settingsintegration.AffiliateSetting{
		Enabled: false, ConfirmDays: 7, MinWithdrawAmount: 20,
		WithdrawChannels: []string{"alipay", "usdt"},
	}); err != nil {
		t.Fatalf("setting: %v", err)
	}
	orders := &fakeOrderReader{orders: map[uint]*orderdomain.Order{}}
	svc := affiliateapp.NewService(affiliategormstore.New(db), userstore.New(db), orders, nil, nil, settingSvc)
	return svc, db, orders
}

func agentOrder(id uint, profileID uint, linkID *uint, code string, sale, coupon, cost string) *orderdomain.Order {
	paidAt := time.Now()
	return &orderdomain.Order{
		ID: id, OrderNo: fmt.Sprintf("DJ-AGENT-%d", id), Status: constants.OrderStatusPaid,
		TotalAmount:        money.FromDecimal(decimal.RequireFromString(sale)),
		AffiliateProfileID: &profileID, AffiliateCode: code, AffiliateLinkID: linkID,
		PaidAt: &paidAt,
		Items: []orderdomain.OrderItem{{
			ProductID: 1, TitleJSON: jsonmap.JSON{"zh-CN": "ChatGPT Plus"},
			TotalPrice:     money.FromDecimal(decimal.RequireFromString(sale)),
			CouponDiscount: money.FromDecimal(decimal.RequireFromString(coupon)),
			CostPrice:      money.FromDecimal(decimal.RequireFromString(cost)),
			Quantity:       1,
		}},
	}
}

func TestAgentProfitShareFlow(t *testing.T) {
	svc, db, orders := setupAgentServiceTest(t)
	agentUser := createAffiliateTestUser(t, db, "agent@example.com")
	otherUser := createAffiliateTestUser(t, db, "other@example.com")

	// 普通用户不能自助开通（自动分销关闭）
	if _, err := svc.OpenAffiliate(otherUser.ID); err == nil {
		t.Fatal("standard open should be disabled")
	}
	// 后台开通大代理 50%
	profile, err := svc.AdminOpenAgent(affiliateapp.AdminOpenAgentInput{
		Email: "agent@example.com", ProfitSharePercent: decimal.NewFromInt(50), Remark: "大渠道",
	})
	if err != nil || profile == nil || !profile.IsAgent() {
		t.Fatalf("open agent: %v %+v", err, profile)
	}
	// 多个分享链接
	linkA, err := svc.CreateAgentLink(agentUser.ID, "渠道A")
	if err != nil {
		t.Fatalf("linkA: %v", err)
	}
	linkB, err := svc.CreateAgentLink(agentUser.ID, "渠道B")
	if err != nil || linkB.Code == linkA.Code {
		t.Fatalf("linkB: %v", err)
	}
	// 非大代理不能建链接/看订单（越权）
	if _, err := svc.CreateAgentLink(otherUser.ID, "x"); err == nil {
		t.Fatal("non-agent create link should fail")
	}
	if _, _, err := svc.ListAgentOrders(otherUser.ID, 1, 20, ""); err == nil {
		t.Fatal("non-agent list orders should fail")
	}
	if err := svc.SetAgentLinkStatus(otherUser.ID, linkA.ID, constants.AffiliateProfileStatusDisabled); err == nil {
		t.Fatal("non-agent toggle link should fail")
	}

	// 点击归因到链接A（自动分销关闭仍生效）
	if err := svc.TrackClick(affiliateapp.TrackClickInput{AffiliateCode: linkA.Code, VisitorKey: "v1", LandingPath: "/"}); err != nil {
		t.Fatalf("track: %v", err)
	}
	profileID, code, linkID, err := svc.ResolveOrderAttribution(0, "", "v1")
	if err != nil || profileID == nil || *profileID != profile.ID || linkID == nil || *linkID != linkA.ID || code != linkA.Code {
		t.Fatalf("attribution: %v %v %s %v", err, profileID, code, linkID)
	}

	// 订单实付 139-5券=134，成本110，利润24，分成50%=12
	orders.orders[1] = agentOrder(1, profile.ID, &linkA.ID, linkA.Code, "139", "5", "110")
	if err := svc.HandleOrderPaid(1); err != nil {
		t.Fatalf("paid: %v", err)
	}
	// 幂等
	if err := svc.HandleOrderPaid(1); err != nil {
		t.Fatalf("paid again: %v", err)
	}
	rows, total, err := svc.ListAgentOrders(agentUser.ID, 1, 20, "")
	if err != nil || total != 1 || len(rows) != 1 {
		t.Fatalf("orders: %v total=%d rows=%d", err, total, len(rows))
	}
	row := rows[0]
	if row.SaleAmount.Decimal.String() != "134" || row.CostAmount.Decimal.String() != "110" ||
		row.ProfitAmount.Decimal.String() != "24" || row.ShareAmount.Decimal.String() != "12" || row.LinkName != "渠道A" {
		t.Fatalf("row mismatch: %+v", row)
	}
	dash, err := svc.GetAgentDashboard(agentUser.ID)
	if err != nil || dash.Today.OrderCount != 1 || dash.Month.ShareAmount.Decimal.String() != "12" ||
		dash.PendingCommission.Decimal.String() != "12" || len(dash.Links) != 2 {
		t.Fatalf("dashboard: %v %+v", err, dash)
	}
	if dash.Links[0].ClickCount != 1 || dash.Links[0].OrderCount != 1 {
		t.Fatalf("link stats: %+v", dash.Links[0])
	}

	// 负利润不计分成但保留记录
	orders.orders[2] = agentOrder(2, profile.ID, &linkB.ID, linkB.Code, "100", "0", "110")
	if err := svc.HandleOrderPaid(2); err != nil {
		t.Fatalf("paid2: %v", err)
	}
	rows, _, _ = svc.ListAgentOrders(agentUser.ID, 1, 20, "")
	foundZero := false
	for _, r := range rows {
		if r.OrderID == 2 && r.ShareAmount.Decimal.IsZero() && r.ProfitAmount.Decimal.String() == "-10" {
			foundZero = true
		}
	}
	if !foundZero {
		t.Fatalf("negative profit row missing: %+v", rows)
	}

	// 退款冲销：订单1全额退款后分成归零失效
	if err := svc.HandleOrderCanceled(1, "order_refunded"); err != nil {
		t.Fatalf("cancel: %v", err)
	}
	dash, _ = svc.GetAgentDashboard(agentUser.ID)
	if !dash.PendingCommission.Decimal.IsZero() {
		t.Fatalf("pending after refund should be 0, got %s", dash.PendingCommission.Decimal)
	}
}

func TestAgentWithdrawOfflinePayout(t *testing.T) {
	svc, db, orders := setupAgentServiceTest(t)
	agentUser := createAffiliateTestUser(t, db, "agent2@example.com")
	profile, err := svc.AdminOpenAgent(affiliateapp.AdminOpenAgentInput{
		UserID: agentUser.ID, ProfitSharePercent: decimal.NewFromInt(50),
	})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	link, err := svc.CreateAgentLink(agentUser.ID, "渠道A")
	if err != nil {
		t.Fatalf("link: %v", err)
	}
	// 利润 100，分成 50
	orders.orders[1] = agentOrder(1, profile.ID, &link.ID, link.Code, "210", "0", "110")
	if err := svc.HandleOrderPaid(1); err != nil {
		t.Fatalf("paid: %v", err)
	}
	// 确认期内不可提现
	if _, err := svc.ApplyWithdraw(agentUser.ID, affiliateapp.WithdrawApplyInput{
		Amount: decimal.NewFromInt(50), Channel: "alipay", Account: "agent@alipay",
	}); err == nil {
		t.Fatal("withdraw during confirm period should fail")
	}
	// 到期转可提现
	if err := svc.ConfirmDueCommissions(time.Now().Add(8 * 24 * time.Hour)); err != nil {
		t.Fatalf("confirm: %v", err)
	}
	req, err := svc.ApplyWithdraw(agentUser.ID, affiliateapp.WithdrawApplyInput{
		Amount: decimal.NewFromInt(50), Channel: "usdt", Account: "TExampleAddress",
	})
	if err != nil || req == nil {
		t.Fatalf("apply withdraw: %v", err)
	}
	// 线下转账后后台标记已打款，记录方式/备注/时间
	paid, err := svc.ReviewWithdrawWithPayout(1, req.ID, constants.AffiliateWithdrawActionPay, "", "usdt", "tx尾号1234")
	if err != nil || paid.Status != constants.AffiliateWithdrawStatusPaid ||
		paid.PayoutMethod != "usdt" || paid.PayoutNote != "tx尾号1234" || paid.PaidAt == nil {
		t.Fatalf("pay: %v %+v", err, paid)
	}
	dash, _ := svc.GetAgentDashboard(agentUser.ID)
	if dash.WithdrawnCommission.Decimal.String() != "50" {
		t.Fatalf("withdrawn: %s", dash.WithdrawnCommission.Decimal)
	}
}
