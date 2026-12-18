package application

import (
	"crypto/rand"
	"math/big"
	"regexp"
	"strings"
	"time"

	"github.com/dujiao-next/internal/shared/money"
	"github.com/shopspring/decimal"

	affiliatedomain "github.com/dujiao-next/internal/modules/affiliate/domain"

	"github.com/dujiao-next/internal/constants"
)

// UpdateAffiliateProfileStatus 管理端更新返利用户状态
func (s *Service) UpdateAffiliateProfileStatus(profileID uint, rawStatus string) (*affiliatedomain.Profile, error) {
	if profileID == 0 || s.repo == nil {
		return nil, ErrNotFound
	}
	nextStatus := strings.TrimSpace(rawStatus)
	if nextStatus != constants.AffiliateProfileStatusActive && nextStatus != constants.AffiliateProfileStatusDisabled {
		return nil, ErrProfileStatusInvalid
	}

	profile, err := s.repo.GetProfileByID(profileID)
	if err != nil {
		return nil, err
	}
	if profile == nil {
		return nil, ErrNotFound
	}
	if strings.TrimSpace(profile.Status) == nextStatus {
		return profile, nil
	}
	if err := s.repo.UpdateProfileStatus(profileID, nextStatus, time.Now()); err != nil {
		return nil, err
	}
	return s.repo.GetProfileByID(profileID)
}

// BatchUpdateAffiliateProfileStatus 管理端批量更新返利用户状态
func (s *Service) BatchUpdateAffiliateProfileStatus(profileIDs []uint, rawStatus string) (int64, error) {
	if s.repo == nil {
		return 0, ErrNotFound
	}
	nextStatus := strings.TrimSpace(rawStatus)
	if nextStatus != constants.AffiliateProfileStatusActive && nextStatus != constants.AffiliateProfileStatusDisabled {
		return 0, ErrProfileStatusInvalid
	}
	normalizedIDs := normalizeAffiliateProfileIDs(profileIDs)
	if len(normalizedIDs) == 0 {
		return 0, nil
	}
	return s.repo.BatchUpdateProfileStatus(normalizedIDs, nextStatus, time.Now())
}

// OpenAffiliate 为用户开通推广返利
func (s *Service) OpenAffiliate(userID uint) (*affiliatedomain.Profile, error) {
	if userID == 0 {
		return nil, ErrUserDisabled
	}
	if s.repo == nil || s.userRepo == nil {
		return nil, ErrNotFound
	}
	setting, err := s.settings.GetAffiliateSetting()
	if err != nil {
		return nil, err
	}
	if !setting.Enabled {
		return nil, ErrDisabled
	}

	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrNotFound
	}
	if strings.TrimSpace(user.Status) == constants.UserStatusDisabled {
		return nil, ErrUserDisabled
	}

	existing, err := s.repo.GetProfileByUserID(userID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return existing, nil
	}

	const maxRetry = 8
	for i := 0; i < maxRetry; i++ {
		code, genErr := generateAffiliateCode()
		if genErr != nil {
			return nil, genErr
		}
		profile := &affiliatedomain.Profile{
			UserID:        userID,
			AffiliateCode: code,
			Status:        constants.AffiliateProfileStatusActive,
		}
		if err := s.repo.CreateProfile(profile); err != nil {
			if isUniqueViolation(err) {
				continue
			}
			return nil, err
		}
		created, err := s.repo.GetProfileByID(profile.ID)
		if err != nil {
			return nil, err
		}
		if created != nil {
			return created, nil
		}
		return profile, nil
	}
	return nil, ErrCodeInvalid
}

func normalizeAffiliateProfileIDs(ids []uint) []uint {
	if len(ids) == 0 {
		return []uint{}
	}
	seen := make(map[uint]struct{}, len(ids))
	result := make([]uint, 0, len(ids))
	for _, id := range ids {
		if id == 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		result = append(result, id)
	}
	return result
}

func generateAffiliateCode() (string, error) {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	var builder strings.Builder
	builder.Grow(affiliateCodeLength)
	max := big.NewInt(int64(len(alphabet)))
	for i := 0; i < affiliateCodeLength; i++ {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		builder.WriteByte(alphabet[n.Int64()])
	}
	return builder.String(), nil
}

func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "unique") || strings.Contains(msg, "duplicate")
}

// AdminOpenAgent 后台开通大代理：指定用户（ID 或邮箱）+ 利润分成比例。
// 与自动分销独立：不要求 affiliate_config.enabled，普通用户不能自助开通。
func (s *Service) AdminOpenAgent(input AdminOpenAgentInput) (*affiliatedomain.Profile, error) {
	if s.repo == nil || s.userRepo == nil {
		return nil, ErrNotFound
	}
	share := clampAffiliateRate(input.ProfitSharePercent)
	if share.LessThanOrEqual(decimal.Zero) {
		share = decimal.NewFromInt(50)
	}
	userID := input.UserID
	if userID == 0 && strings.TrimSpace(input.Email) != "" {
		user, err := s.userRepo.GetByEmail(strings.TrimSpace(input.Email))
		if err != nil {
			return nil, err
		}
		if user == nil {
			return nil, ErrNotFound
		}
		userID = user.ID
	}
	if userID == 0 {
		return nil, ErrNotFound
	}
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrNotFound
	}
	if strings.TrimSpace(user.Status) == constants.UserStatusDisabled {
		return nil, ErrUserDisabled
	}
	existing, err := s.repo.GetProfileByUserID(userID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		if err := s.repo.UpdateProfileAgent(existing.ID, constants.AffiliateProfileTypeAgent, share, input.Remark, constants.AffiliateProfileStatusActive, time.Now()); err != nil {
			return nil, err
		}
		return s.repo.GetProfileByID(existing.ID)
	}
	const maxRetry = 8
	for i := 0; i < maxRetry; i++ {
		code, genErr := generateAffiliateCode()
		if genErr != nil {
			return nil, genErr
		}
		profile := &affiliatedomain.Profile{
			UserID:             userID,
			AffiliateCode:      code,
			Status:             constants.AffiliateProfileStatusActive,
			ProfileType:        constants.AffiliateProfileTypeAgent,
			ProfitSharePercent: money.FromDecimal(share),
			AgentRemark:        strings.TrimSpace(input.Remark),
		}
		if err := s.repo.CreateProfile(profile); err != nil {
			if isUniqueViolation(err) {
				continue
			}
			return nil, err
		}
		return s.repo.GetProfileByID(profile.ID)
	}
	return nil, ErrCodeInvalid
}

// AdminUpdateAgent 后台调整大代理分成比例/备注/启停。
func (s *Service) AdminUpdateAgent(profileID uint, sharePercent decimal.Decimal, remark, status string) (*affiliatedomain.Profile, error) {
	if profileID == 0 || s.repo == nil {
		return nil, ErrNotFound
	}
	profile, err := s.repo.GetProfileByID(profileID)
	if err != nil {
		return nil, err
	}
	if profile == nil || !profile.IsAgent() {
		return nil, ErrNotFound
	}
	nextStatus := strings.TrimSpace(status)
	if nextStatus == "" {
		nextStatus = profile.Status
	}
	if nextStatus != constants.AffiliateProfileStatusActive && nextStatus != constants.AffiliateProfileStatusDisabled {
		return nil, ErrProfileStatusInvalid
	}
	share := clampAffiliateRate(sharePercent)
	if share.LessThanOrEqual(decimal.Zero) {
		share = profile.ProfitSharePercent.Decimal
	}
	nextRemark := strings.TrimSpace(remark)
	if nextRemark == "" {
		nextRemark = profile.AgentRemark
	}
	if err := s.repo.UpdateProfileAgent(profileID, constants.AffiliateProfileTypeAgent, share, nextRemark, nextStatus, time.Now()); err != nil {
		return nil, err
	}
	return s.repo.GetProfileByID(profileID)
}

// requireAgentProfile 取登录用户的大代理档案（非大代理返回 ErrNotOpened）。
func (s *Service) requireAgentProfile(userID uint) (*affiliatedomain.Profile, error) {
	if userID == 0 || s.repo == nil {
		return nil, ErrNotOpened
	}
	profile, err := s.repo.GetProfileByUserID(userID)
	if err != nil {
		return nil, err
	}
	if profile == nil || !profile.IsAgent() {
		return nil, ErrNotOpened
	}
	return profile, nil
}

// MaxAgentLinks 每位大代理最多创建的分享链接数。
const MaxAgentLinks = 500

var agentLinkCodePattern = regexp.MustCompile(`^[A-Z0-9][A-Z0-9_-]{2,31}$`)

var reservedLinkCodes = map[string]bool{
	"ADMIN": true, "API": true, "ME": true, "LOGIN": true, "REGISTER": true,
	"PRODUCTS": true, "ORDERS": true, "PAY": true, "REDEEM": true, "SMS": true,
	"BLOG": true, "NOTICE": true, "ABOUT": true, "AFF": true, "RESELLER": true,
	"GUEST": true, "WALLET": true, "SUPPORT": true, "HELP": true,
}

// normalizeCustomLinkCode 校验自定义链接代码：3-32 位字母数字/下划线/连字符，统一大写。
func normalizeCustomLinkCode(raw string) (string, error) {
	code := strings.ToUpper(strings.TrimSpace(raw))
	if code == "" {
		return "", nil
	}
	if !agentLinkCodePattern.MatchString(code) || reservedLinkCodes[code] {
		return "", ErrCodeInvalid
	}
	return code, nil
}

func normalizeLinkName(name string) string {
	linkName := strings.TrimSpace(name)
	if linkName == "" {
		linkName = "默认链接"
	}
	if len([]rune(linkName)) > 100 {
		linkName = string([]rune(linkName)[:100])
	}
	return linkName
}

// checkLinkCodeAvailable 代码不得与推广码或已有链接码冲突（excludeID 为编辑时自身）。
func (s *Service) checkLinkCodeAvailable(code string, excludeID uint) error {
	if existing, err := s.repo.GetProfileByCode(code); err != nil {
		return err
	} else if existing != nil {
		return ErrLinkCodeTaken
	}
	if existing, err := s.repo.GetLinkByCode(code); err != nil {
		return err
	} else if existing != nil && existing.ID != excludeID {
		return ErrLinkCodeTaken
	}
	return nil
}

// CreateAgentLink 大代理创建分享链接（备注名区分渠道）。
func (s *Service) CreateAgentLink(userID uint, name string) (*affiliatedomain.Link, error) {
	return s.CreateAgentLinkWithCode(userID, name, "")
}

// CreateAgentLinkWithCode 创建链接：备注名可自定义，代码可选自定义（空则随机生成），上限 500 条。
func (s *Service) CreateAgentLinkWithCode(userID uint, name, rawCode string) (*affiliatedomain.Link, error) {
	profile, err := s.requireAgentProfile(userID)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(profile.Status) != constants.AffiliateProfileStatusActive {
		return nil, ErrNotOpened
	}
	count, err := s.repo.CountLinksByProfile(profile.ID)
	if err != nil {
		return nil, err
	}
	if count >= MaxAgentLinks {
		return nil, ErrLinkLimit
	}
	linkName := normalizeLinkName(name)
	customCode, err := normalizeCustomLinkCode(rawCode)
	if err != nil {
		return nil, err
	}
	if customCode != "" {
		if err := s.checkLinkCodeAvailable(customCode, 0); err != nil {
			return nil, err
		}
		link := &affiliatedomain.Link{
			AffiliateProfileID: profile.ID, Code: customCode, Name: linkName,
			Status: constants.AffiliateProfileStatusActive,
		}
		if err := s.repo.CreateLink(link); err != nil {
			if isUniqueViolation(err) {
				return nil, ErrLinkCodeTaken
			}
			return nil, err
		}
		return link, nil
	}
	const maxRetry = 8
	for i := 0; i < maxRetry; i++ {
		code, genErr := generateAffiliateCode()
		if genErr != nil {
			return nil, genErr
		}
		if err := s.checkLinkCodeAvailable(code, 0); err != nil {
			if err == ErrLinkCodeTaken {
				continue
			}
			return nil, err
		}
		link := &affiliatedomain.Link{
			AffiliateProfileID: profile.ID, Code: code, Name: linkName,
			Status: constants.AffiliateProfileStatusActive,
		}
		if err := s.repo.CreateLink(link); err != nil {
			if isUniqueViolation(err) {
				continue
			}
			return nil, err
		}
		return link, nil
	}
	return nil, ErrCodeInvalid
}

// UpdateAgentLink 编辑链接备注名/代码。已有绑定或订单时代码不可改（防已分享链接失效），备注名可改。
func (s *Service) UpdateAgentLink(userID, linkID uint, name, rawCode string) (*affiliatedomain.Link, error) {
	profile, err := s.requireAgentProfile(userID)
	if err != nil {
		return nil, err
	}
	link, err := s.repo.GetLinkByIDForProfile(linkID, profile.ID)
	if err != nil {
		return nil, err
	}
	if link == nil {
		return nil, ErrNotFound
	}
	nextName := normalizeLinkName(name)
	nextCode := link.Code
	customCode, err := normalizeCustomLinkCode(rawCode)
	if err != nil {
		return nil, err
	}
	if customCode != "" && customCode != link.Code {
		invites, commissions, err := s.repo.CountLinkUsage(linkID)
		if err != nil {
			return nil, err
		}
		if invites > 0 || commissions > 0 {
			return nil, ErrLinkInUse
		}
		if err := s.checkLinkCodeAvailable(customCode, linkID); err != nil {
			return nil, err
		}
		nextCode = customCode
	}
	updated, err := s.repo.UpdateLink(linkID, profile.ID, nextName, nextCode, time.Now())
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrLinkCodeTaken
		}
		return nil, err
	}
	if updated == 0 {
		return nil, ErrNotFound
	}
	return s.repo.GetLinkByIDForProfile(linkID, profile.ID)
}

// DeleteAgentLink 删除链接：有人通过链接注册绑定或已有订单分成时禁止删除（可停用）。
func (s *Service) DeleteAgentLink(userID, linkID uint) error {
	profile, err := s.requireAgentProfile(userID)
	if err != nil {
		return err
	}
	link, err := s.repo.GetLinkByIDForProfile(linkID, profile.ID)
	if err != nil {
		return err
	}
	if link == nil {
		return ErrNotFound
	}
	invites, commissions, err := s.repo.CountLinkUsage(linkID)
	if err != nil {
		return err
	}
	if invites > 0 || commissions > 0 {
		return ErrLinkInUse
	}
	deleted, err := s.repo.DeleteLink(linkID, profile.ID, time.Now())
	if err != nil {
		return err
	}
	if deleted == 0 {
		return ErrNotFound
	}
	return nil
}

// SetAgentLinkStatus 大代理启停自己的分享链接。
func (s *Service) SetAgentLinkStatus(userID, linkID uint, status string) error {
	profile, err := s.requireAgentProfile(userID)
	if err != nil {
		return err
	}
	next := strings.TrimSpace(status)
	if next != constants.AffiliateProfileStatusActive && next != constants.AffiliateProfileStatusDisabled {
		return ErrProfileStatusInvalid
	}
	updated, err := s.repo.UpdateLinkStatus(linkID, profile.ID, next, time.Now())
	if err != nil {
		return err
	}
	if updated == 0 {
		return ErrNotFound
	}
	return nil
}
