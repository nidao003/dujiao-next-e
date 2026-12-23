package gormstore

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/dujiao-next/internal/constants"
	affiliatecontract "github.com/dujiao-next/internal/modules/affiliate/contract"
	affiliatedomain "github.com/dujiao-next/internal/modules/affiliate/domain"
	userdomain "github.com/dujiao-next/internal/modules/identity/user/domain"
	orderdomain "github.com/dujiao-next/internal/modules/order/domain"
	"github.com/dujiao-next/internal/shared/money"

	"github.com/glebarez/sqlite"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

func openTestStore(t *testing.T) (*Store, *gorm.DB) {
	t.Helper()
	dsn := fmt.Sprintf("file:affiliate_store_%d?mode=memory&cache=shared", time.Now().UnixNano())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(
		&userdomain.User{},
		&orderdomain.Order{},
		&affiliatedomain.Profile{},
		&affiliatedomain.Click{}, &affiliatedomain.Link{},
		&affiliatedomain.Commission{}, &affiliatedomain.Invite{},
		&affiliatedomain.WithdrawRequest{},
	); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return New(db), db
}

func createTestProfile(t *testing.T, store *Store, userID uint, code string) *affiliatedomain.Profile {
	t.Helper()
	profile := &affiliatedomain.Profile{
		UserID: userID, AffiliateCode: code, Status: constants.AffiliateProfileStatusActive,
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
	if err := store.CreateProfile(profile); err != nil {
		t.Fatalf("create profile: %v", err)
	}
	return profile
}

func TestStoreExcludesSoftDeletedAffiliateRows(t *testing.T) {
	store, db := openTestStore(t)
	user := &userdomain.User{Email: "affiliate-store@example.com", PasswordHash: "x", DisplayName: "affiliate", Status: constants.UserStatusActive}
	if err := db.Create(user).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}
	profile := createTestProfile(t, store, user.ID, "AFFSTORE")
	commission := &affiliatedomain.Commission{
		AffiliateProfileID: profile.ID,
		OrderID:            10,
		CommissionType:     constants.AffiliateCommissionTypeOrder,
		CommissionAmount:   money.FromDecimal(decimal.NewFromInt(12)),
		Status:             constants.AffiliateCommissionStatusAvailable,
	}
	if err := store.CreateCommission(commission); err != nil {
		t.Fatalf("create commission: %v", err)
	}
	request := &affiliatedomain.WithdrawRequest{
		AffiliateProfileID: profile.ID,
		Amount:             money.FromDecimal(decimal.NewFromInt(5)),
		Channel:            "usdt",
		Account:            "T-address",
		Status:             constants.AffiliateWithdrawStatusPendingReview,
	}
	if err := store.CreateWithdraw(request); err != nil {
		t.Fatalf("create withdraw: %v", err)
	}

	deletedAt := time.Now()
	for _, target := range []struct {
		model interface{}
		id    uint
	}{
		{model: &affiliatedomain.Profile{}, id: profile.ID},
		{model: &affiliatedomain.Commission{}, id: commission.ID},
		{model: &affiliatedomain.WithdrawRequest{}, id: request.ID},
	} {
		if err := db.Model(target.model).Where("id = ?", target.id).Update("deleted_at", deletedAt).Error; err != nil {
			t.Fatalf("mark deleted: %v", err)
		}
	}

	if row, err := store.GetProfileByID(profile.ID); err != nil || row != nil {
		t.Fatalf("deleted profile leaked through GetProfileByID: row=%+v err=%v", row, err)
	}
	profiles, total, err := store.ListProfiles(affiliatecontract.ProfileListFilter{Page: 1, PageSize: 20})
	if err != nil || total != 0 || len(profiles) != 0 {
		t.Fatalf("deleted profile leaked through ListProfiles: total=%d rows=%d err=%v", total, len(profiles), err)
	}
	if row, err := store.GetCommissionByOrderAndProfile(commission.OrderID, profile.ID, commission.CommissionType); err != nil || row != nil {
		t.Fatalf("deleted commission leaked: row=%+v err=%v", row, err)
	}
	commissions, total, err := store.ListCommissions(affiliatecontract.CommissionListFilter{Page: 1, PageSize: 20})
	if err != nil || total != 0 || len(commissions) != 0 {
		t.Fatalf("deleted commission leaked through list: total=%d rows=%d err=%v", total, len(commissions), err)
	}
	if row, err := store.GetWithdrawByID(request.ID); err != nil || row != nil {
		t.Fatalf("deleted withdraw leaked: row=%+v err=%v", row, err)
	}
}

func TestStoreDoesNotPreloadSoftDeletedCommissionOrder(t *testing.T) {
	store, db := openTestStore(t)
	user := &userdomain.User{Email: "affiliate-deleted-order@example.com", PasswordHash: "x", Status: constants.UserStatusActive}
	if err := db.Create(user).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}
	profile := createTestProfile(t, store, user.ID, "AFFDELETEDORDER")
	order := &orderdomain.Order{
		OrderNo:  "AFF-DELETED-ORDER",
		Status:   constants.OrderStatusPaid,
		Currency: "USD",
	}
	if err := db.Create(order).Error; err != nil {
		t.Fatalf("create order: %v", err)
	}
	commission := &affiliatedomain.Commission{
		AffiliateProfileID: profile.ID,
		OrderID:            order.ID,
		CommissionType:     constants.AffiliateCommissionTypeOrder,
		CommissionAmount:   money.FromDecimal(decimal.NewFromInt(12)),
		Status:             constants.AffiliateCommissionStatusAvailable,
	}
	if err := store.CreateCommission(commission); err != nil {
		t.Fatalf("create commission: %v", err)
	}
	deletedAt := time.Now()
	if err := db.Model(order).Update("deleted_at", &deletedAt).Error; err != nil {
		t.Fatalf("soft delete order: %v", err)
	}

	rows, total, err := store.ListCommissions(affiliatecontract.CommissionListFilter{
		Page:     1,
		PageSize: 20,
		OrderID:  order.ID,
	})
	if err != nil {
		t.Fatalf("list commissions: %v", err)
	}
	if total != 1 || len(rows) != 1 {
		t.Fatalf("expected commission to remain visible, total=%d rows=%d", total, len(rows))
	}
	if rows[0].Order.ID != 0 {
		t.Fatalf("soft-deleted order leaked through preload: %+v", rows[0].Order)
	}
}

func TestStoreWithinTransactionRollsBack(t *testing.T) {
	store, db := openTestStore(t)
	wantErr := errors.New("rollback")
	err := store.WithinTransaction(func(tx affiliatecontract.Store) error {
		if err := tx.CreateProfile(&affiliatedomain.Profile{
			UserID: 99, AffiliateCode: "AFFROLLBACK", Status: constants.AffiliateProfileStatusActive,
		}); err != nil {
			return err
		}
		return wantErr
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("expected rollback error, got %v", err)
	}
	var count int64
	if err := db.Model(&affiliatedomain.Profile{}).Where("affiliate_code = ?", "AFFROLLBACK").Count(&count).Error; err != nil {
		t.Fatalf("count profiles: %v", err)
	}
	if count != 0 {
		t.Fatalf("transaction committed %d profile rows", count)
	}
}

func TestStoreListByProfileType(t *testing.T) {
	store, db := openTestStore(t)
	mkUser := func(email string) *userdomain.User {
		user := &userdomain.User{Email: email, PasswordHash: "x", Status: constants.UserStatusActive}
		if err := db.Create(user).Error; err != nil {
			t.Fatalf("create user: %v", err)
		}
		return user
	}
	standard := createTestProfile(t, store, mkUser("standard@example.com").ID, "AFFSTD")
	if err := db.Model(standard).Update("profile_type", constants.AffiliateProfileTypeStandard).Error; err != nil {
		t.Fatalf("set standard type: %v", err)
	}
	agent := createTestProfile(t, store, mkUser("agent@example.com").ID, "AFFAGENT")
	if err := db.Model(agent).Updates(map[string]interface{}{
		"profile_type":         constants.AffiliateProfileTypeAgent,
		"profit_share_percent": decimal.NewFromInt(50),
	}).Error; err != nil {
		t.Fatalf("set agent type: %v", err)
	}
	for i, profile := range []*affiliatedomain.Profile{standard, agent} {
		if err := store.CreateCommission(&affiliatedomain.Commission{
			AffiliateProfileID: profile.ID, OrderID: uint(100 + i),
			CommissionType:   constants.AffiliateCommissionTypeOrder,
			CommissionAmount: money.FromDecimal(decimal.NewFromInt(10)),
			Status:           constants.AffiliateCommissionStatusAvailable,
		}); err != nil {
			t.Fatalf("create commission: %v", err)
		}
		if err := store.CreateWithdraw(&affiliatedomain.WithdrawRequest{
			AffiliateProfileID: profile.ID,
			Amount:             money.FromDecimal(decimal.NewFromInt(5)),
			Channel:            "usdt", Account: "T-address",
			Status: constants.AffiliateWithdrawStatusPendingReview,
		}); err != nil {
			t.Fatalf("create withdraw: %v", err)
		}
	}

	// 类型单独过滤
	rows, total, err := store.ListCommissions(affiliatecontract.CommissionListFilter{
		Page: 1, PageSize: 20, ProfileType: constants.AffiliateProfileTypeAgent,
	})
	if err != nil || total != 1 || len(rows) != 1 || rows[0].AffiliateProfileID != agent.ID {
		t.Fatalf("agent commissions: total=%d rows=%+v err=%v", total, rows, err)
	}
	if rows[0].AffiliateProfile.ProfileType != constants.AffiliateProfileTypeAgent {
		t.Fatalf("profile_type not preloaded: %+v", rows[0].AffiliateProfile)
	}
	// 类型 + keyword 组合（join 只加一次，不应报别名冲突）
	rows, total, err = store.ListCommissions(affiliatecontract.CommissionListFilter{
		Page: 1, PageSize: 20, ProfileType: constants.AffiliateProfileTypeAgent, Keyword: "agent@example.com",
	})
	if err != nil || total != 1 || len(rows) != 1 {
		t.Fatalf("agent commissions with keyword: total=%d rows=%d err=%v", total, len(rows), err)
	}
	rows, total, err = store.ListCommissions(affiliatecontract.CommissionListFilter{
		Page: 1, PageSize: 20, ProfileType: constants.AffiliateProfileTypeStandard, Keyword: "agent@example.com",
	})
	if err != nil || total != 0 || len(rows) != 0 {
		t.Fatalf("standard commissions with agent keyword: total=%d rows=%d err=%v", total, len(rows), err)
	}

	withdraws, total, err := store.ListWithdraws(affiliatecontract.WithdrawListFilter{
		Page: 1, PageSize: 20, ProfileType: constants.AffiliateProfileTypeAgent, Keyword: "agent@example.com",
	})
	if err != nil || total != 1 || len(withdraws) != 1 || withdraws[0].AffiliateProfileID != agent.ID {
		t.Fatalf("agent withdraws with keyword: total=%d rows=%+v err=%v", total, withdraws, err)
	}
	withdraws, total, err = store.ListWithdraws(affiliatecontract.WithdrawListFilter{
		Page: 1, PageSize: 20, ProfileType: constants.AffiliateProfileTypeStandard,
	})
	if err != nil || total != 1 || len(withdraws) != 1 || withdraws[0].AffiliateProfileID != standard.ID {
		t.Fatalf("standard withdraws: total=%d rows=%+v err=%v", total, withdraws, err)
	}
}
