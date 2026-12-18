package application

import (
	"strings"
	"time"

	affiliatedomain "github.com/dujiao-next/internal/modules/affiliate/domain"

	"github.com/dujiao-next/internal/constants"
)

// ResolveOrderAffiliateSnapshot 解析下单归因快照（最近30天最后一次有效点击优先）
func (s *Service) ResolveOrderAffiliateSnapshot(userID uint, rawCode, rawVisitorKey string) (*uint, string, error) {
	profileID, code, _, err := s.ResolveOrderAttribution(userID, rawCode, rawVisitorKey)
	return profileID, code, err
}

// ResolveOrderAttribution 解析下单归因：档案 + 分享链接。
// 大代理独立于自动分销开关；普通推广员仍受开关控制。
func (s *Service) ResolveOrderAttribution(userID uint, rawCode, rawVisitorKey string) (*uint, string, *uint, error) {
	code := affiliatedomain.NormalizeCode(rawCode)
	visitorKey := strings.TrimSpace(rawVisitorKey)
	if s.repo == nil {
		return nil, "", nil, nil
	}
	setting, err := s.settings.GetAffiliateSetting()
	if err != nil {
		return nil, "", nil, err
	}

	if visitorKey != "" {
		attr, err := s.repo.GetLatestAttributionByVisitorKey(visitorKey, time.Now().Add(-affiliateAttributionWindow))
		if err != nil {
			return nil, "", nil, err
		}
		if attr != nil && attr.Profile != nil && (attr.Profile.IsAgent() || setting.Enabled) {
			if userID > 0 && attr.Profile.UserID == userID {
				return nil, "", nil, nil
			}
			profileID := attr.Profile.ID
			return &profileID, attr.Code, attr.LinkID, nil
		}
	}

	if code == "" {
		return nil, "", nil, nil
	}
	profile, linkID, err := s.resolveProfileByAnyCode(code)
	if err != nil {
		return nil, "", nil, err
	}
	if profile == nil || strings.TrimSpace(profile.Status) != constants.AffiliateProfileStatusActive {
		return nil, "", nil, nil
	}
	if !profile.IsAgent() && !setting.Enabled {
		return nil, "", nil, nil
	}
	if userID > 0 && profile.UserID == userID {
		return nil, "", nil, nil
	}
	profileID := profile.ID
	return &profileID, code, linkID, nil
}

// resolveProfileByAnyCode 先按大代理分享链接码、再按档案推广码解析。
func (s *Service) resolveProfileByAnyCode(code string) (*affiliatedomain.Profile, *uint, error) {
	link, err := s.repo.GetLinkByCode(code)
	if err != nil {
		return nil, nil, err
	}
	if link != nil {
		if strings.TrimSpace(link.Status) != constants.AffiliateProfileStatusActive {
			return nil, nil, nil
		}
		profile, err := s.repo.GetProfileByID(link.AffiliateProfileID)
		if err != nil || profile == nil {
			return nil, nil, err
		}
		linkID := link.ID
		return profile, &linkID, nil
	}
	profile, err := s.repo.GetProfileByCode(code)
	return profile, nil, err
}

// TrackClick 记录推广点击（大代理链接不受自动分销开关影响）
func (s *Service) TrackClick(input TrackClickInput) error {
	if s.repo == nil {
		return nil
	}
	code := affiliatedomain.NormalizeCode(input.AffiliateCode)
	if code == "" {
		return nil
	}
	profile, linkID, err := s.resolveProfileByAnyCode(code)
	if err != nil {
		return err
	}
	if profile == nil || strings.TrimSpace(profile.Status) != constants.AffiliateProfileStatusActive {
		return nil
	}
	if !profile.IsAgent() {
		setting, err := s.settings.GetAffiliateSetting()
		if err != nil {
			return err
		}
		if !setting.Enabled {
			return nil
		}
	}
	visitorKey := strings.TrimSpace(input.VisitorKey)
	landingPath := strings.TrimSpace(input.LandingPath)
	if visitorKey != "" {
		var duplicated bool
		var err error
		if linkID != nil {
			duplicated, err = s.repo.HasRecentLinkClick(*linkID, visitorKey, landingPath, time.Now().Add(-affiliateClickDedupeWindow))
		} else {
			duplicated, err = s.repo.HasRecentClick(profile.ID, visitorKey, landingPath, time.Now().Add(-affiliateClickDedupeWindow))
		}
		if err != nil {
			return err
		}
		if duplicated {
			return nil
		}
	}

	click := &affiliatedomain.Click{
		AffiliateProfileID: profile.ID,
		AffiliateLinkID:    linkID,
		VisitorKey:         visitorKey,
		LandingPath:        landingPath,
		Referrer:           strings.TrimSpace(input.Referrer),
		ClientIP:           strings.TrimSpace(input.ClientIP),
		UserAgent:          strings.TrimSpace(input.UserAgent),
		CreatedAt:          time.Now(),
	}
	return s.repo.CreateClick(click)
}

// BindInvite 用户通过推广链接注册/登录后绑定上级（首次绑定不可更改）。
// 仅新账号（注册 30 天内）可绑定，防老用户事后刷层级；大代理链接不受自动分销开关影响。
func (s *Service) BindInvite(userID uint, rawCode, rawVisitorKey string) (*affiliatedomain.Invite, error) {
	if userID == 0 || s.repo == nil || s.userRepo == nil {
		return nil, nil
	}
	existing, err := s.repo.GetInviteByUserID(userID)
	if err != nil || existing != nil {
		return existing, err
	}
	user, err := s.userRepo.GetByID(userID)
	if err != nil || user == nil {
		return nil, err
	}
	if !user.CreatedAt.IsZero() && time.Since(user.CreatedAt) > affiliateAttributionWindow {
		return nil, nil
	}
	setting, err := s.settings.GetAffiliateSetting()
	if err != nil {
		return nil, err
	}
	var inviter *affiliatedomain.Profile
	var linkID *uint
	code := affiliatedomain.NormalizeCode(rawCode)
	if code != "" {
		inviter, linkID, err = s.resolveProfileByAnyCode(code)
		if err != nil {
			return nil, err
		}
	}
	if inviter == nil && strings.TrimSpace(rawVisitorKey) != "" {
		attr, err := s.repo.GetLatestAttributionByVisitorKey(strings.TrimSpace(rawVisitorKey), time.Now().Add(-affiliateAttributionWindow))
		if err != nil {
			return nil, err
		}
		if attr != nil {
			inviter, linkID, code = attr.Profile, attr.LinkID, attr.Code
		}
	}
	if inviter == nil || strings.TrimSpace(inviter.Status) != constants.AffiliateProfileStatusActive {
		return nil, nil
	}
	if inviter.UserID == userID {
		return nil, nil
	}
	if !inviter.IsAgent() && !setting.Enabled {
		return nil, nil
	}
	// 防环：邀请人的上级链里不能已有本人。
	seen := map[uint]bool{userID: true}
	currentUserID := inviter.UserID
	for depth := 0; depth < 10 && currentUserID > 0; depth++ {
		if seen[currentUserID] {
			return nil, nil
		}
		seen[currentUserID] = true
		parent, err := s.repo.GetInviteByUserID(currentUserID)
		if err != nil {
			return nil, err
		}
		if parent == nil {
			break
		}
		parentProfile, err := s.repo.GetProfileByID(parent.InviterProfileID)
		if err != nil {
			return nil, err
		}
		if parentProfile == nil {
			break
		}
		currentUserID = parentProfile.UserID
	}
	invite := &affiliatedomain.Invite{
		UserID:           userID,
		InviterProfileID: inviter.ID,
		InviterLinkID:    linkID,
		Code:             code,
	}
	if err := s.repo.CreateInvite(invite); err != nil {
		if isUniqueViolation(err) {
			return s.repo.GetInviteByUserID(userID)
		}
		return nil, err
	}
	return invite, nil
}

// agentAncestors 两层口径：仅直属上级是大代理时计提，不做更深递归。
type agentAncestor struct {
	profile *affiliatedomain.Profile
	linkID  *uint // 子代理绑定时使用的分享链接
}

func (s *Service) agentAncestors(fromUserID uint) ([]agentAncestor, error) {
	invite, err := s.repo.GetInviteByUserID(fromUserID)
	if err != nil || invite == nil {
		return nil, err
	}
	inviter, err := s.repo.GetProfileByID(invite.InviterProfileID)
	if err != nil || inviter == nil || !inviter.IsAgent() {
		return nil, err
	}
	return []agentAncestor{{profile: inviter, linkID: invite.InviterLinkID}}, nil
}
