package affiliatehttp

import (
	"errors"
	"strconv"
	"strings"

	affiliatedomain "github.com/dujiao-next/internal/modules/affiliate/domain"

	"github.com/dujiao-next/internal/constants"
	affiliateapp "github.com/dujiao-next/internal/modules/affiliate/application"
	"github.com/dujiao-next/internal/platform/http/ginutil"
	"github.com/dujiao-next/internal/platform/http/response"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

// AdminService 是后台推广返利管理端口。
type AdminService interface {
	ListAdminUsers(filter affiliateapp.AdminProfileListFilter) ([]affiliateapp.AdminUserItem, int64, error)
	ListAdminCommissions(filter affiliateapp.AdminCommissionListFilter) ([]affiliatedomain.Commission, int64, error)
	ListAdminWithdraws(filter affiliateapp.AdminWithdrawListFilter) ([]affiliatedomain.WithdrawRequest, int64, error)
	UpdateAffiliateProfileStatus(profileID uint, status string) (*affiliatedomain.Profile, error)
	BatchUpdateAffiliateProfileStatus(profileIDs []uint, status string) (int64, error)
	ReviewWithdraw(adminID, withdrawID uint, action, reason string) (*affiliatedomain.WithdrawRequest, error)
	ReviewWithdrawWithPayout(adminID, withdrawID uint, action, reason, payoutMethod, payoutNote string) (*affiliatedomain.WithdrawRequest, error)
	AdminOpenAgent(input affiliateapp.AdminOpenAgentInput) (*affiliatedomain.Profile, error)
	AdminUpdateAgent(profileID uint, sharePercent decimal.Decimal, remark, status string) (*affiliatedomain.Profile, error)
	ListAdminAgents(filter affiliateapp.AdminProfileListFilter) ([]affiliateapp.AdminAgentItem, int64, error)
	ListAdminOrderChannels(orderIDs []uint) ([]affiliateapp.OrderChannelItem, error)
}

type profileStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

type batchProfileStatusRequest struct {
	ProfileIDs []uint `json:"profile_ids" binding:"required"`
	Status     string `json:"status" binding:"required"`
}

type reviewWithdrawRequest struct {
	Reason       string `json:"reason"`
	PayoutMethod string `json:"payout_method"`
	PayoutNote   string `json:"payout_note"`
}

type openAgentRequest struct {
	UserID             uint    `json:"user_id"`
	Email              string  `json:"email"`
	ProfitSharePercent float64 `json:"profit_share_percent"`
	Remark             string  `json:"remark"`
}

type updateAgentRequest struct {
	ProfitSharePercent *float64 `json:"profit_share_percent"`
	Remark             string   `json:"remark"`
	Status             string   `json:"status"`
}

// AdminHandler 处理后台推广返利管理请求。
type AdminHandler struct {
	svc AdminService
}

func NewAdminHandler(svc AdminService) *AdminHandler {
	if svc == nil {
		panic("affiliate admin handler: service is nil")
	}
	return &AdminHandler{svc: svc}
}

// ListAffiliateUsers 管理端推广用户列表
func (h *AdminHandler) ListAffiliateUsers(c *gin.Context) {
	page, pageSize := ginutil.ParsePagination(c)
	userID, _ := ginutil.ParseQueryUint(c.Query("user_id"), false)

	rows, total, err := h.svc.ListAdminUsers(affiliateapp.AdminProfileListFilter{
		Page:        page,
		PageSize:    pageSize,
		UserID:      userID,
		Status:      strings.TrimSpace(c.Query("status")),
		Code:        strings.TrimSpace(c.Query("code")),
		Keyword:     strings.TrimSpace(c.Query("keyword")),
		ProfileType: strings.TrimSpace(c.Query("profile_type")),
	})
	if err != nil {
		ginutil.RespondError(c, response.CodeInternal, "error.user_fetch_failed", err)
		return
	}
	response.SuccessWithPage(c, rows, response.BuildPagination(page, pageSize, total))
}

// ListAffiliateCommissions 管理端佣金列表
func (h *AdminHandler) ListAffiliateCommissions(c *gin.Context) {
	page, pageSize := ginutil.ParsePagination(c)
	profileID, _ := ginutil.ParseQueryUint(c.Query("affiliate_profile_id"), false)

	rows, total, err := h.svc.ListAdminCommissions(affiliateapp.AdminCommissionListFilter{
		Page:               page,
		PageSize:           pageSize,
		AffiliateProfileID: profileID,
		OrderNo:            strings.TrimSpace(c.Query("order_no")),
		Status:             strings.TrimSpace(c.Query("status")),
		Keyword:            strings.TrimSpace(c.Query("keyword")),
		ProfileType:        strings.TrimSpace(c.Query("profile_type")),
	})
	if err != nil {
		ginutil.RespondError(c, response.CodeInternal, "error.user_fetch_failed", err)
		return
	}
	response.SuccessWithPage(c, rows, response.BuildPagination(page, pageSize, total))
}

// ListAffiliateWithdraws 管理端提现审核列表
func (h *AdminHandler) ListAffiliateWithdraws(c *gin.Context) {
	page, pageSize := ginutil.ParsePagination(c)
	profileID, _ := ginutil.ParseQueryUint(c.Query("affiliate_profile_id"), false)

	rows, total, err := h.svc.ListAdminWithdraws(affiliateapp.AdminWithdrawListFilter{
		Page:               page,
		PageSize:           pageSize,
		AffiliateProfileID: profileID,
		Status:             strings.TrimSpace(c.Query("status")),
		Keyword:            strings.TrimSpace(c.Query("keyword")),
		ProfileType:        strings.TrimSpace(c.Query("profile_type")),
	})
	if err != nil {
		ginutil.RespondError(c, response.CodeInternal, "error.user_fetch_failed", err)
		return
	}
	response.SuccessWithPage(c, rows, response.BuildPagination(page, pageSize, total))
}

// UpdateAffiliateUserStatus 管理端更新返利用户状态
func (h *AdminHandler) UpdateAffiliateUserStatus(c *gin.Context) {
	id, err := ginutil.ParseParamUint(c, "id")
	if err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", nil)
		return
	}

	var req profileStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ginutil.RespondBindError(c, err)
		return
	}

	row, err := h.svc.UpdateAffiliateProfileStatus(id, strings.TrimSpace(req.Status))
	if err != nil {
		switch {
		case errors.Is(err, affiliateapp.ErrNotFound):
			ginutil.RespondError(c, response.CodeNotFound, "error.bad_request", nil)
		case errors.Is(err, affiliateapp.ErrProfileStatusInvalid):
			ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", nil)
		default:
			ginutil.RespondError(c, response.CodeInternal, "error.save_failed", err)
		}
		return
	}
	response.Success(c, row)
}

// BatchUpdateAffiliateUserStatus 管理端批量更新返利用户状态
func (h *AdminHandler) BatchUpdateAffiliateUserStatus(c *gin.Context) {
	var req batchProfileStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ginutil.RespondBindError(c, err)
		return
	}
	if len(req.ProfileIDs) == 0 {
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", nil)
		return
	}
	updated, err := h.svc.BatchUpdateAffiliateProfileStatus(req.ProfileIDs, strings.TrimSpace(req.Status))
	if err != nil {
		switch {
		case errors.Is(err, affiliateapp.ErrProfileStatusInvalid):
			ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", nil)
		default:
			ginutil.RespondError(c, response.CodeInternal, "error.save_failed", err)
		}
		return
	}
	response.Success(c, gin.H{"updated": updated})
}

// RejectAffiliateWithdraw 拒绝提现申请
func (h *AdminHandler) RejectAffiliateWithdraw(c *gin.Context) {
	adminID, ok := ginutil.GetAdminID(c)
	if !ok {
		return
	}
	id, err := ginutil.ParseParamUint(c, "id")
	if err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", nil)
		return
	}

	var req reviewWithdrawRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ginutil.RespondBindError(c, err)
		return
	}
	row, err := h.svc.ReviewWithdraw(adminID, id, constants.AffiliateWithdrawActionReject, req.Reason)
	if err != nil {
		switch {
		case errors.Is(err, affiliateapp.ErrNotFound):
			ginutil.RespondError(c, response.CodeNotFound, "error.bad_request", nil)
		case errors.Is(err, affiliateapp.ErrWithdrawStatusInvalid):
			ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", nil)
		default:
			ginutil.RespondError(c, response.CodeInternal, "error.save_failed", err)
		}
		return
	}
	response.Success(c, row)
}

// PayAffiliateWithdraw 标记提现已支付
func (h *AdminHandler) PayAffiliateWithdraw(c *gin.Context) {
	adminID, ok := ginutil.GetAdminID(c)
	if !ok {
		return
	}
	id, err := ginutil.ParseParamUint(c, "id")
	if err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", nil)
		return
	}
	var req reviewWithdrawRequest
	_ = c.ShouldBindJSON(&req)
	row, err := h.svc.ReviewWithdrawWithPayout(adminID, id, constants.AffiliateWithdrawActionPay, "", req.PayoutMethod, req.PayoutNote)
	if err != nil {
		switch {
		case errors.Is(err, affiliateapp.ErrNotFound):
			ginutil.RespondError(c, response.CodeNotFound, "error.bad_request", nil)
		case errors.Is(err, affiliateapp.ErrWithdrawStatusInvalid):
			ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", nil)
		default:
			ginutil.RespondError(c, response.CodeInternal, "error.save_failed", err)
		}
		return
	}
	response.Success(c, row)
}

// OpenAgent 后台开通大代理（私下谈定，指定用户+分成比例）
func (h *AdminHandler) OpenAgent(c *gin.Context) {
	var req openAgentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ginutil.RespondBindError(c, err)
		return
	}
	share := decimal.NewFromInt(50)
	if req.ProfitSharePercent > 0 {
		share = decimal.NewFromFloat(req.ProfitSharePercent)
	}
	profile, err := h.svc.AdminOpenAgent(affiliateapp.AdminOpenAgentInput{
		UserID: req.UserID, Email: req.Email, ProfitSharePercent: share, Remark: req.Remark,
	})
	if err != nil {
		switch {
		case errors.Is(err, affiliateapp.ErrNotFound):
			ginutil.RespondError(c, response.CodeNotFound, "error.user_not_found", nil)
		case errors.Is(err, affiliateapp.ErrUserDisabled):
			ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", nil)
		default:
			ginutil.RespondError(c, response.CodeInternal, "error.save_failed", err)
		}
		return
	}
	response.Success(c, profile)
}

// UpdateAgent 后台调整大代理比例/备注/启停
func (h *AdminHandler) UpdateAgent(c *gin.Context) {
	id, err := ginutil.ParseParamUint(c, "id")
	if err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", nil)
		return
	}
	var req updateAgentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ginutil.RespondBindError(c, err)
		return
	}
	share := decimal.Zero
	if req.ProfitSharePercent != nil {
		share = decimal.NewFromFloat(*req.ProfitSharePercent)
	} else if raw := strings.TrimSpace(c.Query("profit_share_percent")); raw != "" {
		if v, perr := strconv.ParseFloat(raw, 64); perr == nil {
			share = decimal.NewFromFloat(v)
		}
	}
	profile, err := h.svc.AdminUpdateAgent(id, share, req.Remark, req.Status)
	if err != nil {
		if errors.Is(err, affiliateapp.ErrNotFound) {
			ginutil.RespondError(c, response.CodeNotFound, "error.bad_request", nil)
			return
		}
		ginutil.RespondError(c, response.CodeInternal, "error.save_failed", err)
		return
	}
	response.Success(c, profile)
}

// ListAdminAgents 管理端大代理管理列表（链接/点击/注册/订单/金额/转化/分成）。
func (h *AdminHandler) ListAdminAgents(c *gin.Context) {
	page, pageSize := ginutil.ParsePagination(c)
	rows, total, err := h.svc.ListAdminAgents(affiliateapp.AdminProfileListFilter{
		Page: page, PageSize: pageSize,
		Status: strings.TrimSpace(c.Query("status")), Code: strings.TrimSpace(c.Query("code")),
		Keyword: strings.TrimSpace(c.Query("keyword")),
	})
	if err != nil {
		ginutil.RespondError(c, response.CodeInternal, "error.user_fetch_failed", err)
		return
	}
	response.SuccessWithPage(c, rows, response.BuildPagination(page, pageSize, total))
}

// ListAdminOrderChannels 管理端订单渠道批量查询：?order_ids=1,2,3
func (h *AdminHandler) ListAdminOrderChannels(c *gin.Context) {
	ids := []uint{}
	for _, part := range strings.Split(c.Query("order_ids"), ",") {
		if id, err := strconv.ParseUint(strings.TrimSpace(part), 10, 64); err == nil && id > 0 {
			ids = append(ids, uint(id))
		}
	}
	rows, err := h.svc.ListAdminOrderChannels(ids)
	if err != nil {
		ginutil.RespondError(c, response.CodeInternal, "error.user_fetch_failed", err)
		return
	}
	response.Success(c, rows)
}
