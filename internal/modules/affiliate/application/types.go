package application

import (
	"time"

	affiliatedomain "github.com/dujiao-next/internal/modules/affiliate/domain"
	"github.com/dujiao-next/internal/shared/money"

	"github.com/shopspring/decimal"
)

// TrackClickInput 推广点击记录输入。
type TrackClickInput struct {
	AffiliateCode string
	VisitorKey    string
	LandingPath   string
	Referrer      string
	ClientIP      string
	UserAgent     string
}

// WithdrawApplyInput 提现申请输入。
type WithdrawApplyInput struct {
	Amount  decimal.Decimal
	Channel string
	Account string
}

// Dashboard 推广用户中心数据。
type Dashboard struct {
	Opened              bool         `json:"opened"`
	ProfileType         string       `json:"profile_type"`
	ProfitSharePercent  money.Amount `json:"profit_share_percent"`
	AffiliateCode       string       `json:"affiliate_code"`
	Status              string       `json:"status"` // 推广账号状态（active/disabled），停用后推广不再产生佣金
	PromotionPath       string       `json:"promotion_path"`
	ClickCount          int64        `json:"click_count"`
	ValidOrderCount     int64        `json:"valid_order_count"`
	ConversionRate      float64      `json:"conversion_rate"`
	PendingCommission   money.Amount `json:"pending_commission"`
	AvailableCommission money.Amount `json:"available_commission"`
	WithdrawnCommission money.Amount `json:"withdrawn_commission"`
}

// SKURate 是单个规格对推广员生效的返利比例。
type SKURate struct {
	SKUID       uint         `json:"sku_id"`
	RatePercent money.Amount `json:"rate_percent"`
}

// ProductRates 是推广员查看某个商品时生效的返利比例（已按 SKU → 商品 → 全站解析）。
// 0 表示该商品/规格不参与返利。
type ProductRates struct {
	RatePercent money.Amount `json:"rate_percent"`
	SKUs        []SKURate    `json:"skus"`
}

// Stats 推广统计数据。
type Stats struct {
	ClickCount          int64
	ValidOrderCount     int64
	ConversionRate      float64
	PendingCommission   money.Amount
	AvailableCommission money.Amount
	WithdrawnCommission money.Amount
}

// AdminUserItem 后台推广用户列表项。
type AdminUserItem struct {
	Profile affiliatedomain.Profile `json:"profile"`
	Stats   Stats                   `json:"stats"`
	// 以下为大代理汇总（普通推广员为 0），与 ListAdminAgents 口径一致。
	LinkCount     int64        `json:"link_count"`
	RegisterCount int64        `json:"register_count"`
	SaleAmount    money.Amount `json:"sale_amount"`
	ShareAmount   money.Amount `json:"share_amount"`
}

// AdminAgentItem 后台大代理管理列表项：代理档案 + 链接/点击/注册/订单/金额/转化/分成汇总。
type AdminAgentItem struct {
	Profile             affiliatedomain.Profile `json:"profile"`
	LinkCount           int64                   `json:"link_count"`
	ClickCount          int64                   `json:"click_count"`
	RegisterCount       int64                   `json:"register_count"`
	OrderCount          int64                   `json:"order_count"`
	SaleAmount          money.Amount            `json:"sale_amount"`
	ProfitAmount        money.Amount            `json:"profit_amount"`
	ShareAmount         money.Amount            `json:"share_amount"`
	ConversionRate      float64                 `json:"conversion_rate"`
	PendingCommission   money.Amount            `json:"pending_commission"`
	AvailableCommission money.Amount            `json:"available_commission"`
	WithdrawnCommission money.Amount            `json:"withdrawn_commission"`
}

// OrderChannelItem 后台订单渠道：订单归属的大代理/推广员与一级直推、二级子代理来源。
type OrderChannelItem struct {
	OrderID        uint         `json:"order_id"`
	Level          int          `json:"level"` // 1=一级直推 2=二级子代理
	AgentName      string       `json:"agent_name"`
	AgentCode      string       `json:"agent_code"`
	LinkName       string       `json:"link_name,omitempty"`
	LinkCode       string       `json:"link_code,omitempty"`
	SourceName     string       `json:"source_name,omitempty"`
	SharePercent   money.Amount `json:"share_percent"`
	ShareAmount    money.Amount `json:"share_amount"`
	CommissionMode string       `json:"commission_mode"`
}

// AdminProfileListFilter 后台推广用户列表过滤。
type AdminProfileListFilter struct {
	Page        int
	PageSize    int
	UserID      uint
	Status      string
	Code        string
	Keyword     string
	ProfileType string
}

// AdminCommissionListFilter 后台佣金列表过滤。
type AdminCommissionListFilter struct {
	Page               int
	PageSize           int
	AffiliateProfileID uint
	OrderNo            string
	Status             string
	Keyword            string
	ProfileType        string
}

// AdminWithdrawListFilter 后台提现列表过滤。
type AdminWithdrawListFilter struct {
	Page               int
	PageSize           int
	AffiliateProfileID uint
	Status             string
	Keyword            string
	ProfileType        string
}

// AgentDashboard 大代理总览。
type AgentDashboard struct {
	IsAgent             bool             `json:"is_agent"`
	Status              string           `json:"status"`
	ProfitSharePercent  money.Amount     `json:"profit_share_percent"`
	Today               AgentPeriodStats `json:"today"`
	Month               AgentPeriodStats `json:"month"`
	Total               AgentPeriodStats `json:"total"`
	PendingCommission   money.Amount     `json:"pending_commission"`
	AvailableCommission money.Amount     `json:"available_commission"`
	WithdrawnCommission money.Amount     `json:"withdrawn_commission"`
	Links               []AgentLinkItem  `json:"links"`
}

// AgentPeriodStats 某时段订单/销售/利润/分成汇总。
type AgentPeriodStats struct {
	OrderCount   int64        `json:"order_count"`
	SaleAmount   money.Amount `json:"sale_amount"`
	CostAmount   money.Amount `json:"cost_amount"`
	ProfitAmount money.Amount `json:"profit_amount"`
	ShareAmount  money.Amount `json:"share_amount"`
}

// AgentLinkItem 分享链接及统计。
type AgentLinkItem struct {
	ID           uint         `json:"id"`
	Name         string       `json:"name"`
	Code         string       `json:"code"`
	Status       string       `json:"status"`
	Path         string       `json:"path"`
	ClickCount   int64        `json:"click_count"`
	InviteCount  int64        `json:"invite_count"`
	OrderCount   int64        `json:"order_count"`
	SaleAmount   money.Amount `json:"sale_amount"`
	ProfitAmount money.Amount `json:"profit_amount"`
	ShareAmount  money.Amount `json:"share_amount"`
	CreatedAt    time.Time    `json:"created_at"`
}

// AgentOrderItem 大代理订单明细（仅本人订单）。
type AgentOrderItem struct {
	CommissionID uint         `json:"commission_id"`
	OrderID      uint         `json:"order_id"`
	OrderNo      string       `json:"order_no"`
	Product      string       `json:"product"`
	SaleAmount   money.Amount `json:"sale_amount"`
	CostAmount   money.Amount `json:"cost_amount"`
	ProfitAmount money.Amount `json:"profit_amount"`
	SharePercent money.Amount `json:"share_percent"`
	ShareAmount  money.Amount `json:"share_amount"`
	LinkID       *uint        `json:"link_id,omitempty"`
	LinkName     string       `json:"link_name,omitempty"`
	LinkCode     string       `json:"link_code,omitempty"`
	SourceType   string       `json:"source_type"` // direct 直推 / sub 子代理
	SourceName   string       `json:"source_name,omitempty"`
	Status       string       `json:"status"`
	ConfirmAt    *time.Time   `json:"confirm_at,omitempty"`
	AvailableAt  *time.Time   `json:"available_at,omitempty"`
	CreatedAt    time.Time    `json:"created_at"`
}

// AgentSubAgentItem 大代理下级（子代理）一行，账号脱敏。
type AgentSubAgentItem struct {
	UserID        uint                `json:"user_id"`
	Account       string              `json:"account"` // 脱敏邮箱/昵称
	Level         int                 `json:"level"`   // 1=直属下级，2+=更深层级
	IsSubAgent    bool                `json:"is_sub_agent"`
	ProfileType   string              `json:"profile_type,omitempty"`
	AffiliateCode string              `json:"affiliate_code,omitempty"`
	LinkID        *uint               `json:"link_id,omitempty"`   // 绑定来源链接ID（空=默认链接）
	LinkName      string              `json:"link_name,omitempty"` // 绑定来源链接备注名
	LinkCode      string              `json:"link_code,omitempty"` // 绑定来源链接代码
	JoinedAt      time.Time           `json:"joined_at"`           // 绑定时间
	RegisteredAt  time.Time           `json:"registered_at"`       // 账号注册时间
	InviteCount   int64               `json:"invite_count"`        // 其邀请人数
	OwnOrderCount int64               `json:"own_order_count"`     // 本人消费订单数（已付款）
	OwnSaleAmount money.Amount        `json:"own_sale_amount"`     // 本人消费金额（实付-退款）
	OrderCount    int64               `json:"order_count"`
	SaleAmount    money.Amount        `json:"sale_amount"`
	ProfitAmount  money.Amount        `json:"profit_amount"`
	ShareAmount   money.Amount        `json:"share_amount"`       // 给大代理带来的分成
	Children      []AgentSubAgentItem `json:"children,omitempty"` // 其分享注册的账号（第二层）
}

// AgentSubAgents 大代理子代理视图：汇总 + 下级列表。
type AgentSubAgents struct {
	LinkID        *uint               `json:"link_id,omitempty"` // 筛选的链接ID（空=全部，0=默认链接）
	LinkName      string              `json:"link_name,omitempty"`
	LinkCode      string              `json:"link_code,omitempty"`
	SubAgentCount int64               `json:"sub_agent_count"` // 已开通分销的下级数
	InviteeCount  int64               `json:"invitee_count"`   // 全部下级人数（含未开通）
	ChildCount    int64               `json:"child_count"`     // 第二层注册账号数
	OrderCount    int64               `json:"order_count"`     // 子代理来源订单
	SaleAmount    money.Amount        `json:"sale_amount"`
	ProfitAmount  money.Amount        `json:"profit_amount"`
	ShareAmount   money.Amount        `json:"share_amount"`
	Items         []AgentSubAgentItem `json:"items"`
}

// AdminOpenAgentInput 后台开通大代理输入。
type AdminOpenAgentInput struct {
	UserID             uint
	Email              string
	ProfitSharePercent decimal.Decimal
	Remark             string
}
