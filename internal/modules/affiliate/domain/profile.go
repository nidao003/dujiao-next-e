package domain

import (
	"strings"
	"time"

	"github.com/dujiao-next/internal/shared/money"

	userdomain "github.com/dujiao-next/internal/modules/identity/user/domain"
)

// NormalizeCode 归一化外部输入的推广码，并限制为持久化字段允许的长度。
func NormalizeCode(raw string) string {
	code := strings.TrimSpace(raw)
	if code == "" {
		return ""
	}
	if len(code) > 32 {
		return code[:32]
	}
	return code
}

// Profile 推广返利用户档案
type Profile struct {
	ID            uint   `gorm:"primarykey" json:"id"`                              // 主键
	UserID        uint   `gorm:"not null;uniqueIndex" json:"user_id"`               // 用户ID
	AffiliateCode string `gorm:"type:varchar(32);not null;uniqueIndex" json:"code"` // 联盟短ID
	Status        string `gorm:"type:varchar(20);not null;index" json:"status"`     // 状态
	// ProfileType: standard=自动分销推广员，agent=后台开通的大代理（利润分成，独立于自动分销开关）
	ProfileType        string       `gorm:"type:varchar(20);not null;default:'standard';index" json:"profile_type"`
	ProfitSharePercent money.Amount `gorm:"type:decimal(10,2);not null;default:0" json:"profit_share_percent"` // 大代理利润分成比例（百分比）
	AgentRemark        string       `gorm:"type:varchar(255)" json:"agent_remark,omitempty"`                   // 大代理备注（后台可见）
	CreatedAt          time.Time    `gorm:"index" json:"created_at"`                                           // 创建时间
	UpdatedAt          time.Time    `gorm:"index" json:"updated_at"`                                           // 更新时间
	DeletedAt          *time.Time   `gorm:"index" json:"-"`                                                    // 软删除时间

	User userdomain.User `gorm:"foreignKey:UserID" json:"user,omitempty"` // 用户信息
}

// TableName 指定表名
func (Profile) TableName() string {
	return "affiliate_profiles"
}

// IsAgent 是否为大代理档案。
func (p *Profile) IsAgent() bool {
	return p != nil && strings.TrimSpace(p.ProfileType) == "agent"
}

// Link 大代理分享链接：一个代理可创建多个，每个链接独立归因统计。
type Link struct {
	ID                 uint       `gorm:"primarykey" json:"id"`
	AffiliateProfileID uint       `gorm:"not null;index" json:"affiliate_profile_id"`
	Code               string     `gorm:"type:varchar(32);not null;uniqueIndex" json:"code"`
	Name               string     `gorm:"type:varchar(100);not null" json:"name"` // 备注名，如渠道A
	Status             string     `gorm:"type:varchar(20);not null;index" json:"status"`
	CreatedAt          time.Time  `gorm:"index" json:"created_at"`
	UpdatedAt          time.Time  `gorm:"index" json:"updated_at"`
	DeletedAt          *time.Time `gorm:"index" json:"-"`
}

func (Link) TableName() string { return "affiliate_links" }

// Invite 邀请绑定关系：用户通过推广链接注册/绑定后成为邀请人的下级。
// 下级开通自动分销成为小代理后，其订单同时计入上级大代理利润分成。
// 一个用户只能绑定一个上级，首次绑定后不可更改，防刷层级。
type Invite struct {
	ID               uint       `gorm:"primarykey" json:"id"`
	UserID           uint       `gorm:"not null;uniqueIndex" json:"user_id"`      // 被邀请用户
	InviterProfileID uint       `gorm:"not null;index" json:"inviter_profile_id"` // 邀请人推广档案
	InviterLinkID    *uint      `gorm:"index" json:"inviter_link_id,omitempty"`   // 来源分享链接（大代理）
	Code             string     `gorm:"type:varchar(32);index" json:"code"`       // 绑定时使用的推广码快照
	CreatedAt        time.Time  `gorm:"index" json:"created_at"`
	UpdatedAt        time.Time  `gorm:"index" json:"updated_at"`
	DeletedAt        *time.Time `gorm:"index" json:"-"`
}

func (Invite) TableName() string { return "affiliate_invites" }
