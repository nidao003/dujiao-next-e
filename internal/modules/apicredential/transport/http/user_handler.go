package apicredentialhttp

import (
	apicredentialdomain "github.com/dujiao-next/internal/modules/apicredential/domain"

	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/platform/http/ginutil"
	"github.com/dujiao-next/internal/platform/http/response"

	"github.com/gin-gonic/gin"
)

// UserService 是用户中心 API 凭证接口实际使用的应用能力。
type UserService interface {
	GetByUserID(userID uint) (*apicredentialdomain.ApiCredential, error)
	Apply(userID uint) (*apicredentialdomain.ApiCredential, error)
	RegenerateByUserID(userID uint) (string, error)
	SetActiveByUserID(userID uint, active bool) error
}

type UserHandler struct {
	service UserService
}

func NewUserHandler(service UserService) *UserHandler {
	return &UserHandler{service: service}
}

// GetMyApiCredential 查看自己的 API 凭证状态
func (h *UserHandler) GetMyApiCredential(c *gin.Context) {
	userID, ok := ginutil.GetUserID(c)
	if !ok {
		return
	}

	cred, err := h.service.GetByUserID(userID)
	if err != nil {
		ginutil.RespondError(c, response.CodeInternal, "error.api_credential_fetch_failed", err)
		return
	}

	if cred == nil {
		response.Success(c, gin.H{"status": "none", "closed": true})
		return
	}

	result := gin.H{
		"closed":     true,
		"id":         cred.ID,
		"status":     cred.Status,
		"is_active":  cred.IsActive,
		"created_at": cred.CreatedAt,
	}

	if cred.Status == constants.ApiCredentialStatusRejected {
		result["reject_reason"] = cred.RejectReason
	}

	if cred.Status == constants.ApiCredentialStatusApproved {
		result["api_key"] = cred.ApiKey
		result["approved_at"] = cred.ApprovedAt
		result["last_used_at"] = cred.LastUsedAt
		// Secret 末 4 位（掩码展示）
		if len(cred.ApiSecret) >= 4 {
			result["api_secret_tail"] = cred.ApiSecret[len(cred.ApiSecret)-4:]
		}
	}

	response.Success(c, result)
}

// 用户侧 API 申请已关闭（2026-12-18 道哥定：不开放 API）。
// 申请/重新生成/启停一律拒绝；管理员接口与系统内部接口不受影响。

// ApplyApiCredential 申请 API 对接权限（已关闭）
func (h *UserHandler) ApplyApiCredential(c *gin.Context) {
	if _, ok := ginutil.GetUserID(c); !ok {
		return
	}
	ginutil.RespondError(c, response.CodeForbidden, "error.api_credential_closed", nil)
}

// RegenerateMyApiCredential 重新生成 Secret（已关闭）
func (h *UserHandler) RegenerateMyApiCredential(c *gin.Context) {
	if _, ok := ginutil.GetUserID(c); !ok {
		return
	}
	ginutil.RespondError(c, response.CodeForbidden, "error.api_credential_closed", nil)
}

// UpdateMyApiCredentialStatusRequest 更新凭证状态请求
type UpdateMyApiCredentialStatusRequest struct {
	IsActive bool `json:"is_active"`
}

// UpdateMyApiCredentialStatus 启用/禁用自己的凭证（已关闭）
func (h *UserHandler) UpdateMyApiCredentialStatus(c *gin.Context) {
	if _, ok := ginutil.GetUserID(c); !ok {
		return
	}
	ginutil.RespondError(c, response.CodeForbidden, "error.api_credential_closed", nil)
}
