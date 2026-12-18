package affiliatehttp

import (
	"errors"
	"strconv"
	"strings"

	affiliatedomain "github.com/dujiao-next/internal/modules/affiliate/domain"

	ginutil "github.com/dujiao-next/internal/platform/http/ginutil"

	affiliateapp "github.com/dujiao-next/internal/modules/affiliate/application"
	affiliatepresenter "github.com/dujiao-next/internal/modules/affiliate/transport/presenter"
	"github.com/dujiao-next/internal/platform/http/response"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

// Service 是前台推广返利端口。
type Service interface {
	TrackClick(input affiliateapp.TrackClickInput) error
	OpenAffiliate(userID uint) (*affiliatedomain.Profile, error)
	GetUserDashboard(userID uint) (affiliateapp.Dashboard, error)
	GetProductRates(userID, productID uint) (affiliateapp.ProductRates, error)
	ListUserCommissions(userID uint, page, pageSize int, status string) ([]affiliatedomain.Commission, int64, error)
	ListUserWithdraws(userID uint, page, pageSize int, status string) ([]affiliatedomain.WithdrawRequest, int64, error)
	ApplyWithdraw(userID uint, input affiliateapp.WithdrawApplyInput) (*affiliatedomain.WithdrawRequest, error)
	GetAgentDashboard(userID uint) (affiliateapp.AgentDashboard, error)
	ListAgentLinks(userID uint) ([]affiliateapp.AgentLinkItem, error)
	CreateAgentLink(userID uint, name string) (*affiliatedomain.Link, error)
	CreateAgentLinkWithCode(userID uint, name, code string) (*affiliatedomain.Link, error)
	UpdateAgentLink(userID, linkID uint, name, code string) (*affiliatedomain.Link, error)
	DeleteAgentLink(userID, linkID uint) error
	ListAgentLinksPage(userID uint, page, pageSize int, keyword string) ([]affiliateapp.AgentLinkItem, int64, error)
	SetAgentLinkStatus(userID, linkID uint, status string) error
	ListAgentOrders(userID uint, page, pageSize int, status string) ([]affiliateapp.AgentOrderItem, int64, error)
	BindInvite(userID uint, rawCode, rawVisitorKey string) (*affiliatedomain.Invite, error)
	GetAgentSubAgents(userID uint, linkID *uint) (affiliateapp.AgentSubAgents, error)
}

type trackClickRequest struct {
	AffiliateCode string `json:"affiliate_code" binding:"required"`
	VisitorKey    string `json:"visitor_key"`
	LandingPath   string `json:"landing_path"`
	Referrer      string `json:"referrer"`
}

type withdrawApplyRequest struct {
	Amount  string `json:"amount" binding:"required"`
	Channel string `json:"channel" binding:"required"`
	Account string `json:"account" binding:"required"`
}

// Handler 处理前台推广返利请求。
type Handler struct {
	svc Service
}

func NewHandler(svc Service) *Handler {
	if svc == nil {
		panic("affiliate handler: service is nil")
	}
	return &Handler{svc: svc}
}

// TrackAffiliateClick 记录推广点击
func (h *Handler) TrackAffiliateClick(c *gin.Context) {
	var req trackClickRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ginutil.RespondBindError(c, err)
		return
	}

	if err := h.svc.TrackClick(affiliateapp.TrackClickInput{
		AffiliateCode: req.AffiliateCode,
		VisitorKey:    req.VisitorKey,
		LandingPath:   req.LandingPath,
		Referrer:      req.Referrer,
		ClientIP:      c.ClientIP(),
		UserAgent:     c.GetHeader("User-Agent"),
	}); err != nil {
		ginutil.RespondError(c, response.CodeInternal, "error.save_failed", err)
		return
	}
	response.Success(c, gin.H{"ok": true})
}

// OpenAffiliate 开通推广返利
func (h *Handler) OpenAffiliate(c *gin.Context) {
	uid, ok := ginutil.GetUserID(c)
	if !ok {
		return
	}

	profile, err := h.svc.OpenAffiliate(uid)
	if err != nil {
		switch {
		case errors.Is(err, affiliateapp.ErrDisabled):
			ginutil.RespondError(c, response.CodeBadRequest, "error.forbidden", nil)
		case errors.Is(err, affiliateapp.ErrNotFound):
			ginutil.RespondError(c, response.CodeNotFound, "error.user_not_found", nil)
		default:
			ginutil.RespondError(c, response.CodeInternal, "error.save_failed", err)
		}
		return
	}
	response.Success(c, affiliatepresenter.NewProfile(profile))
}

// GetAffiliateDashboard 获取推广返利看板
func (h *Handler) GetAffiliateDashboard(c *gin.Context) {
	uid, ok := ginutil.GetUserID(c)
	if !ok {
		return
	}
	data, err := h.svc.GetUserDashboard(uid)
	if err != nil {
		ginutil.RespondError(c, response.CodeInternal, "error.user_fetch_failed", err)
		return
	}
	response.Success(c, data)
}

// GetProductRates 查询当前推广员对某个商品及其规格生效的返利比例。
func (h *Handler) GetProductRates(c *gin.Context) {
	uid, ok := ginutil.GetUserID(c)
	if !ok {
		return
	}
	productID, err := ginutil.ParseParamUint(c, "id")
	if err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", nil)
		return
	}
	data, err := h.svc.GetProductRates(uid, productID)
	if err != nil {
		switch {
		case errors.Is(err, affiliateapp.ErrDisabled):
			ginutil.RespondError(c, response.CodeBadRequest, "error.forbidden", nil)
		case errors.Is(err, affiliateapp.ErrNotOpened):
			ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", nil)
		case errors.Is(err, affiliateapp.ErrNotFound):
			ginutil.RespondError(c, response.CodeNotFound, "error.product_not_found", nil)
		default:
			ginutil.RespondError(c, response.CodeInternal, "error.user_fetch_failed", err)
		}
		return
	}
	response.Success(c, data)
}

// ListAffiliateCommissions 查询我的推广佣金记录
func (h *Handler) ListAffiliateCommissions(c *gin.Context) {
	uid, ok := ginutil.GetUserID(c)
	if !ok {
		return
	}
	page, pageSize := ginutil.ParsePagination(c)
	status := strings.TrimSpace(c.Query("status"))

	rows, total, err := h.svc.ListUserCommissions(uid, page, pageSize, status)
	if err != nil {
		ginutil.RespondError(c, response.CodeInternal, "error.user_fetch_failed", err)
		return
	}
	response.SuccessWithPage(c, affiliatepresenter.NewCommissionList(rows), response.BuildPagination(page, pageSize, total))
}

// ListAffiliateWithdraws 查询我的提现申请记录
func (h *Handler) ListAffiliateWithdraws(c *gin.Context) {
	uid, ok := ginutil.GetUserID(c)
	if !ok {
		return
	}
	page, pageSize := ginutil.ParsePagination(c)
	status := strings.TrimSpace(c.Query("status"))

	rows, total, err := h.svc.ListUserWithdraws(uid, page, pageSize, status)
	if err != nil {
		ginutil.RespondError(c, response.CodeInternal, "error.user_fetch_failed", err)
		return
	}
	response.SuccessWithPage(c, affiliatepresenter.NewWithdrawList(rows), response.BuildPagination(page, pageSize, total))
}

// ApplyAffiliateWithdraw 提交提现申请
func (h *Handler) ApplyAffiliateWithdraw(c *gin.Context) {
	uid, ok := ginutil.GetUserID(c)
	if !ok {
		return
	}

	var req withdrawApplyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ginutil.RespondBindError(c, err)
		return
	}
	amount, err := decimal.NewFromString(strings.TrimSpace(req.Amount))
	if err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", nil)
		return
	}

	row, err := h.svc.ApplyWithdraw(uid, affiliateapp.WithdrawApplyInput{
		Amount:  amount,
		Channel: req.Channel,
		Account: req.Account,
	})
	if err != nil {
		switch {
		case errors.Is(err, affiliateapp.ErrDisabled):
			ginutil.RespondError(c, response.CodeBadRequest, "error.forbidden", nil)
		case errors.Is(err, affiliateapp.ErrNotOpened):
			ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", nil)
		case errors.Is(err, affiliateapp.ErrWithdrawAmountInvalid):
			ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", nil)
		case errors.Is(err, affiliateapp.ErrWithdrawChannelInvalid):
			ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", nil)
		case errors.Is(err, affiliateapp.ErrWithdrawInsufficient):
			ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", nil)
		default:
			ginutil.RespondError(c, response.CodeInternal, "error.save_failed", err)
		}
		return
	}
	response.Success(c, affiliatepresenter.NewWithdraw(row))
}

type createAgentLinkRequest struct {
	Name string `json:"name"`
	Code string `json:"code"`
}

type agentLinkStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

func respondAgentError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, affiliateapp.ErrNotOpened):
		ginutil.RespondError(c, response.CodeBadRequest, "error.forbidden", nil)
	case errors.Is(err, affiliateapp.ErrNotFound):
		ginutil.RespondError(c, response.CodeNotFound, "error.bad_request", nil)
	case errors.Is(err, affiliateapp.ErrProfileStatusInvalid):
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", nil)
	case errors.Is(err, affiliateapp.ErrLinkLimit):
		ginutil.RespondError(c, response.CodeBadRequest, "error.agent_link_limit", nil)
	case errors.Is(err, affiliateapp.ErrLinkCodeTaken):
		ginutil.RespondError(c, response.CodeBadRequest, "error.agent_link_code_taken", nil)
	case errors.Is(err, affiliateapp.ErrCodeInvalid):
		ginutil.RespondError(c, response.CodeBadRequest, "error.agent_link_code_invalid", nil)
	case errors.Is(err, affiliateapp.ErrLinkInUse):
		ginutil.RespondError(c, response.CodeBadRequest, "error.agent_link_in_use", nil)
	default:
		ginutil.RespondError(c, response.CodeInternal, "error.save_failed", err)
	}
}

// GetAgentDashboard 大代理总览（非大代理返回 forbidden，成本数据不对普通用户开放）
func (h *Handler) GetAgentDashboard(c *gin.Context) {
	uid, ok := ginutil.GetUserID(c)
	if !ok {
		return
	}
	data, err := h.svc.GetAgentDashboard(uid)
	if err != nil {
		respondAgentError(c, err)
		return
	}
	response.Success(c, data)
}

func (h *Handler) ListAgentLinks(c *gin.Context) {
	uid, ok := ginutil.GetUserID(c)
	if !ok {
		return
	}
	page, pageSize := ginutil.ParsePagination(c)
	rows, total, err := h.svc.ListAgentLinksPage(uid, page, pageSize, strings.TrimSpace(c.Query("keyword")))
	if err != nil {
		respondAgentError(c, err)
		return
	}
	response.SuccessWithPage(c, rows, response.BuildPagination(page, pageSize, total))
}

func (h *Handler) CreateAgentLink(c *gin.Context) {
	uid, ok := ginutil.GetUserID(c)
	if !ok {
		return
	}
	var req createAgentLinkRequest
	_ = c.ShouldBindJSON(&req)
	link, err := h.svc.CreateAgentLinkWithCode(uid, req.Name, req.Code)
	if err != nil {
		respondAgentError(c, err)
		return
	}
	response.Success(c, gin.H{
		"id": link.ID, "name": link.Name, "code": link.Code, "status": link.Status,
		"path": "/?aff=" + link.Code, "created_at": link.CreatedAt,
	})
}

func (h *Handler) SetAgentLinkStatus(c *gin.Context) {
	uid, ok := ginutil.GetUserID(c)
	if !ok {
		return
	}
	id, err := ginutil.ParseParamUint(c, "id")
	if err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", nil)
		return
	}
	var req agentLinkStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ginutil.RespondBindError(c, err)
		return
	}
	if err := h.svc.SetAgentLinkStatus(uid, id, req.Status); err != nil {
		respondAgentError(c, err)
		return
	}
	response.Success(c, gin.H{"ok": true})
}

func (h *Handler) UpdateAgentLink(c *gin.Context) {
	uid, ok := ginutil.GetUserID(c)
	if !ok {
		return
	}
	id, err := ginutil.ParseParamUint(c, "id")
	if err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", nil)
		return
	}
	var req createAgentLinkRequest
	_ = c.ShouldBindJSON(&req)
	link, err := h.svc.UpdateAgentLink(uid, id, req.Name, req.Code)
	if err != nil {
		respondAgentError(c, err)
		return
	}
	response.Success(c, gin.H{
		"id": link.ID, "name": link.Name, "code": link.Code, "status": link.Status,
		"path": "/?aff=" + link.Code, "created_at": link.CreatedAt,
	})
}

func (h *Handler) DeleteAgentLink(c *gin.Context) {
	uid, ok := ginutil.GetUserID(c)
	if !ok {
		return
	}
	id, err := ginutil.ParseParamUint(c, "id")
	if err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", nil)
		return
	}
	if err := h.svc.DeleteAgentLink(uid, id); err != nil {
		respondAgentError(c, err)
		return
	}
	response.Success(c, gin.H{"ok": true})
}

func (h *Handler) ListAgentOrders(c *gin.Context) {
	uid, ok := ginutil.GetUserID(c)
	if !ok {
		return
	}
	page, pageSize := ginutil.ParsePagination(c)
	rows, total, err := h.svc.ListAgentOrders(uid, page, pageSize, strings.TrimSpace(c.Query("status")))
	if err != nil {
		respondAgentError(c, err)
		return
	}
	response.SuccessWithPage(c, rows, response.BuildPagination(page, pageSize, total))
}

type bindInviteRequest struct {
	AffiliateCode       string `json:"affiliate_code"`
	AffiliateVisitorKey string `json:"affiliate_visitor_key"`
}

// BindInvite 登录/注册后绑定邀请上级（首次绑定不可更改，静默失败不影响登录）。
func (h *Handler) BindInvite(c *gin.Context) {
	uid, ok := ginutil.GetUserID(c)
	if !ok {
		return
	}
	var req bindInviteRequest
	_ = c.ShouldBindJSON(&req)
	invite, err := h.svc.BindInvite(uid, req.AffiliateCode, req.AffiliateVisitorKey)
	if err != nil {
		ginutil.RespondError(c, response.CodeInternal, "error.save_failed", err)
		return
	}
	response.Success(c, gin.H{"bound": invite != nil})
}

// GetAgentSubAgents 大代理子代理视图（非大代理 forbidden）。
func (h *Handler) GetAgentSubAgents(c *gin.Context) {
	uid, ok := ginutil.GetUserID(c)
	if !ok {
		return
	}
	var linkID *uint
	if raw := c.Query("link_id"); raw != "" {
		parsed, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", err)
			return
		}
		v := uint(parsed)
		linkID = &v
	}
	data, err := h.svc.GetAgentSubAgents(uid, linkID)
	if err != nil {
		respondAgentError(c, err)
		return
	}
	response.Success(c, data)
}
