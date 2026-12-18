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
