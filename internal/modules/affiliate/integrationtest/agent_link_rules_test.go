package integrationtest

import (
	"errors"
	"fmt"
	"testing"

	affiliateapp "github.com/dujiao-next/internal/modules/affiliate/application"
	affiliatedomain "github.com/dujiao-next/internal/modules/affiliate/domain"

	"github.com/shopspring/decimal"
)

func TestAgentLinkCustomCodeEditDeleteRules(t *testing.T) {
	svc, db, orders := setupAgentServiceTest(t)
	agentUser := createAffiliateTestUser(t, db, "linkagent@example.com")
	profile, err := svc.AdminOpenAgent(affiliateapp.AdminOpenAgentInput{
		Email: "linkagent@example.com", ProfitSharePercent: decimal.NewFromInt(50),
	})
	if err != nil {
		t.Fatalf("open agent: %v", err)
	}

	// 自定义代码（小写归一化大写）
	link, err := svc.CreateAgentLinkWithCode(agentUser.ID, "渠道A", "channel-a")
	if err != nil || link.Code != "CHANNEL-A" {
		t.Fatalf("custom code: %v %+v", err, link)
	}
	// 重复/保留字/非法代码拦截
	if _, err := svc.CreateAgentLinkWithCode(agentUser.ID, "x", "CHANNEL-A"); !errors.Is(err, affiliateapp.ErrLinkCodeTaken) {
		t.Fatalf("taken: %v", err)
	}
	if _, err := svc.CreateAgentLinkWithCode(agentUser.ID, "x", "admin"); !errors.Is(err, affiliateapp.ErrCodeInvalid) {
		t.Fatalf("reserved: %v", err)
	}
	if _, err := svc.CreateAgentLinkWithCode(agentUser.ID, "x", "a!"); !errors.Is(err, affiliateapp.ErrCodeInvalid) {
		t.Fatalf("invalid: %v", err)
	}
	// 改名+改代码（未使用可改）
	updated, err := svc.UpdateAgentLink(agentUser.ID, link.ID, "渠道A-新", "channel-a2")
	if err != nil || updated.Name != "渠道A-新" || updated.Code != "CHANNEL-A2" {
		t.Fatalf("update: %v %+v", err, updated)
	}
	// 无绑定无订单可删除
	tmp, err := svc.CreateAgentLink(agentUser.ID, "临时")
	if err != nil {
		t.Fatalf("tmp link: %v", err)
	}
	if err := svc.DeleteAgentLink(agentUser.ID, tmp.ID); err != nil {
		t.Fatalf("delete unused: %v", err)
	}
	// 有订单后不可删除、不可改代码，但可改名
	orders.orders[1] = agentOrder(1, profile.ID, &link.ID, updated.Code, "139", "0", "110")
	if err := svc.HandleOrderPaid(1); err != nil {
		t.Fatalf("paid: %v", err)
	}
	if err := svc.DeleteAgentLink(agentUser.ID, link.ID); !errors.Is(err, affiliateapp.ErrLinkInUse) {
		t.Fatalf("delete in use: %v", err)
	}
	if _, err := svc.UpdateAgentLink(agentUser.ID, link.ID, "渠道A-改名", "channel-a3"); !errors.Is(err, affiliateapp.ErrLinkInUse) {
		t.Fatalf("recode in use: %v", err)
	}
	renamed, err := svc.UpdateAgentLink(agentUser.ID, link.ID, "渠道A-改名", "")
	if err != nil || renamed.Name != "渠道A-改名" || renamed.Code != "CHANNEL-A2" {
		t.Fatalf("rename in use: %v %+v", err, renamed)
	}
	// 订单明细带来源链接名+代码
	rows, _, err := svc.ListAgentOrders(agentUser.ID, 1, 20, "")
	if err != nil || len(rows) != 1 || rows[0].LinkName != "渠道A-改名" || rows[0].LinkCode != "CHANNEL-A2" {
		t.Fatalf("order link source: %v %+v", err, rows)
	}
	// 搜索/分页
	page, total, err := svc.ListAgentLinksPage(agentUser.ID, 1, 1, "channel-a2")
	if err != nil || total != 1 || len(page) != 1 {
		t.Fatalf("search page: %v total=%d", err, total)
	}
	// 上限 500：直插补满后创建被拒
	var count int64
	db.Model(&affiliatedomain.Link{}).Where("affiliate_profile_id = ? AND deleted_at IS NULL", profile.ID).Count(&count)
	for i := count; i < affiliateapp.MaxAgentLinks; i++ {
		db.Create(&affiliatedomain.Link{
			AffiliateProfileID: profile.ID,
			Code:               fmt.Sprintf("FILL%04d", i),
			Name:               "填充",
			Status:             "active",
		})
	}
	if _, err := svc.CreateAgentLink(agentUser.ID, "超限"); !errors.Is(err, affiliateapp.ErrLinkLimit) {
		t.Fatalf("limit: %v", err)
	}
}
