package contract

import (
	"time"

	orderdomain "github.com/dujiao-next/internal/modules/order/domain"

	productdomain "github.com/dujiao-next/internal/modules/catalog/product/domain"

	"github.com/dujiao-next/internal/modules/affiliate/domain"
	settingsintegration "github.com/dujiao-next/internal/modules/settings/schema/integration"
	"github.com/shopspring/decimal"
)

// OrderReader 是 Affiliate 计算订单佣金所需的最小订单读取端口。
type OrderReader interface {
	GetByID(id uint) (*orderdomain.Order, error)
}

// ProductReader 是 Affiliate 计算可返利金额所需的最小商品读取端口。
type ProductReader interface {
	ListByIDs(ids []uint) ([]productdomain.Product, error)
}

// SKUReader 是 Affiliate 解析 SKU 级返利比例所需的最小规格读取端口。
type SKUReader interface {
	ListByIDs(ids []uint) ([]productdomain.ProductSKU, error)
	ListByProduct(productID uint, onlyActive bool) ([]productdomain.ProductSKU, error)
}

// SettingsReader 是 Affiliate 所需的动态设置读取端口。
type SettingsReader interface {
	GetAffiliateSetting() (settingsintegration.AffiliateSetting, error)
}

type ProfileListFilter struct {
	Page        int
	PageSize    int
	UserID      uint
	Status      string
	Code        string
	Keyword     string
	ProfileType string
}

type CommissionListFilter struct {
	Page               int
	PageSize           int
	AffiliateProfileID uint
	OrderID            uint
	OrderNo            string
	Status             string
	Keyword            string
	ProfileType        string
	CreatedFrom        *time.Time
	CreatedTo          *time.Time
}

type WithdrawListFilter struct {
	Page               int
	PageSize           int
	AffiliateProfileID uint
	Status             string
	Keyword            string
	ProfileType        string
	CreatedFrom        *time.Time
	CreatedTo          *time.Time
}

// Attribution 一次归因解析结果（档案 + 可选分享链接）。
type Attribution struct {
	Profile *domain.Profile
	LinkID  *uint
	Code    string
}

// AgentAggregate 大代理某时间段汇总（仅 profit 模式、非失效佣金）。
type AgentAggregate struct {
	OrderCount   int64
	SaleAmount   decimal.Decimal
	CostAmount   decimal.Decimal
	ProfitAmount decimal.Decimal
	ShareAmount  decimal.Decimal
}

// LinkStats 单个分享链接统计。
type LinkStats struct {
	ClickCount   int64
	OrderCount   int64
	SaleAmount   decimal.Decimal
	ProfitAmount decimal.Decimal
	ShareAmount  decimal.Decimal
}

// SubSourceAggregate 大代理某子代理来源的订单汇总（source_type=sub 的分成记录）。
type SubSourceAggregate struct {
	OrderCount   int64
	SaleAmount   decimal.Decimal
	ProfitAmount decimal.Decimal
	ShareAmount  decimal.Decimal
}

// ProfileOrderAggregate 推广档案自身直推订单汇总。
type ProfileOrderAggregate struct {
	OrderCount   int64
	SaleAmount   decimal.Decimal
	ProfitAmount decimal.Decimal
}

// UserOrderAggregate 账号本人消费汇总（已付款订单）。
type UserOrderAggregate struct {
	OrderCount int64
	SaleAmount decimal.Decimal
}

type ProfileStatsAggregate struct {
	ClickCount          int64
	ValidOrderCount     int64
	PendingCommission   decimal.Decimal
	AvailableCommission decimal.Decimal
	WithdrawnCommission decimal.Decimal
}

type Store interface {
	WithinTransaction(fn func(Store) error) error

	GetProfileByID(id uint) (*domain.Profile, error)
	UpdateProfileStatus(id uint, status string, updatedAt time.Time) error
	BatchUpdateProfileStatus(ids []uint, status string, updatedAt time.Time) (int64, error)
	GetProfileByUserID(userID uint) (*domain.Profile, error)
	GetProfileByCode(code string) (*domain.Profile, error)
	CreateProfile(profile *domain.Profile) error
	UpdateProfileAgent(id uint, profileType string, profitSharePercent decimal.Decimal, remark, status string, updatedAt time.Time) error
	ListProfiles(filter ProfileListFilter) ([]domain.Profile, int64, error)

	CreateLink(link *domain.Link) error
	GetLinkByCode(code string) (*domain.Link, error)
	ListLinksByProfile(profileID uint) ([]domain.Link, error)
	UpdateLinkStatus(id, profileID uint, status string, updatedAt time.Time) (int64, error)
	CountLinksByProfile(profileID uint) (int64, error)
	GetLinkByIDForProfile(id, profileID uint) (*domain.Link, error)
	UpdateLink(id, profileID uint, name, code string, updatedAt time.Time) (int64, error)
	DeleteLink(id, profileID uint, deletedAt time.Time) (int64, error)
	CountLinkUsage(linkID uint) (invites int64, commissions int64, err error)
	GetLatestAttributionByVisitorKey(visitorKey string, since time.Time) (*Attribution, error)
	HasRecentLinkClick(linkID uint, visitorKey, landingPath string, since time.Time) (bool, error)
	SumAgentAggregate(profileID uint, from, to *time.Time) (AgentAggregate, error)
	GetLinkStatsBatch(profileID uint) (map[uint]LinkStats, error)

	CreateClick(click *domain.Click) error
	HasRecentClick(profileID uint, visitorKey, landingPath string, since time.Time) (bool, error)
	GetLatestActiveProfileByVisitorKey(visitorKey string, since time.Time) (*domain.Profile, error)
	CountClicksByProfile(profileID uint) (int64, error)

	GetCommissionByOrderAndProfile(orderID, profileID uint, commissionType string) (*domain.Commission, error)
	CreateCommission(commission *domain.Commission) error
	UpdateCommission(commission *domain.Commission) error
	ListCommissions(filter CommissionListFilter) ([]domain.Commission, int64, error)
	ListCommissionsByOrder(orderID uint, statuses []string) ([]domain.Commission, error)
	ListCommissionsByOrderIDs(orderIDs []uint) ([]domain.Commission, error)
	ListCommissionsByOrderForUpdate(orderID uint, statuses []string) ([]domain.Commission, error)
	ListCommissionsByWithdrawIDForUpdate(withdrawID uint) ([]domain.Commission, error)
	MarkPendingCommissionsAvailable(before, now time.Time) (int64, error)
	CountValidOrdersByProfile(profileID uint) (int64, error)
	SumCommissionByProfile(profileID uint, statuses []string, unboundOnly bool) (decimal.Decimal, error)
	ListAvailableCommissionsForUpdate(profileID uint) ([]domain.Commission, error)
	BatchUpdateCommissions(ids []uint, updates map[string]interface{}) error

	CreateWithdraw(request *domain.WithdrawRequest) error
	UpdateWithdraw(request *domain.WithdrawRequest) error
	GetWithdrawByID(id uint) (*domain.WithdrawRequest, error)
	GetWithdrawByIDForUpdate(id uint) (*domain.WithdrawRequest, error)
	ListWithdraws(filter WithdrawListFilter) ([]domain.WithdrawRequest, int64, error)
	GetProfileStatsBatch(profileIDs []uint) (map[uint]ProfileStatsAggregate, error)

	CreateInvite(invite *domain.Invite) error
	GetInviteByUserID(userID uint) (*domain.Invite, error)
	ListInvitesByInviterProfileIDs(profileIDs []uint) ([]domain.Invite, error)
	ListProfilesByUserIDs(userIDs []uint) ([]domain.Profile, error)
	GetAgentSubSourceStatsBatch(agentProfileID uint) (map[uint]SubSourceAggregate, error)
	GetProfileOrderStatsBatch(profileIDs []uint) (map[uint]ProfileOrderAggregate, error)
	GetUserOrderStatsBatch(userIDs []uint) (map[uint]UserOrderAggregate, error)
}
