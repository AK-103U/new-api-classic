package ratio_setting

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/QuantumNous/new-api/types"
)

const GroupDisplayOptionKey = "group_ratio_setting.group_display"

const (
	CustomGroupIconPrefix     = "custom:"
	maxGroupIconRunes         = 120
	maxGroupBadgeLabelRunes   = 24
	maxGroupBadgeTooltipRunes = 200
)

func IsValidCustomGroupIconKey(key string) bool {
	if len(key) != 16 {
		return false
	}
	for i := 0; i < len(key); i++ {
		c := key[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return true
}

func ParseCustomGroupIconRef(icon string) (string, bool) {
	trimmed := strings.TrimSpace(icon)
	if !strings.HasPrefix(trimmed, CustomGroupIconPrefix) {
		return "", false
	}
	key := strings.TrimPrefix(trimmed, CustomGroupIconPrefix)
	if !IsValidCustomGroupIconKey(key) {
		return "", false
	}
	return key, true
}

var allowedGroupBadgeVariants = map[string]struct{}{
	"success":     {},
	"warning":     {},
	"danger":      {},
	"info":        {},
	"neutral":     {},
	"purple":      {},
	"amber":       {},
	"blue":        {},
	"cyan":        {},
	"green":       {},
	"grey":        {},
	"indigo":      {},
	"light-blue":  {},
	"light-green": {},
	"lime":        {},
	"orange":      {},
	"pink":        {},
	"red":         {},
	"teal":        {},
	"violet":      {},
	"yellow":      {},
}

var allowedGroupBadgeIcons = map[string]struct{}{
	"none":         {},
	"sparkles":     {},
	"flame":        {},
	"tag":          {},
	"percent":      {},
	"star":         {},
	"zap":          {},
	"shield-check": {},
}

type GroupBadgeConfig struct {
	Label   string `json:"label,omitempty"`
	Variant string `json:"variant,omitempty"`
	Icon    string `json:"icon,omitempty"`
	Tooltip string `json:"tooltip,omitempty"`
}

type GroupDisplayConfig struct {
	Icon  string            `json:"icon,omitempty"`
	Badge *GroupBadgeConfig `json:"badge,omitempty"`
}

func hasControlChars(s string) bool {
	for _, r := range s {
		if r < 0x20 || r == 0x7f {
			return true
		}
	}
	return false
}

func cloneGroupDisplayConfig(cfg GroupDisplayConfig) (GroupDisplayConfig, bool) {
	icon := strings.TrimSpace(cfg.Icon)
	var badge *GroupBadgeConfig
	if cfg.Badge != nil {
		label := strings.TrimSpace(cfg.Badge.Label)
		if label != "" {
			badge = &GroupBadgeConfig{
				Label:   label,
				Variant: strings.TrimSpace(cfg.Badge.Variant),
				Icon:    strings.TrimSpace(cfg.Badge.Icon),
				Tooltip: strings.TrimSpace(cfg.Badge.Tooltip),
			}
		}
	}
	if icon == "" && badge == nil {
		return GroupDisplayConfig{}, false
	}
	return GroupDisplayConfig{
		Icon:  icon,
		Badge: badge,
	}, true
}

func getGroupDisplayMap() *types.RWMap[string, GroupDisplayConfig] {
	return GetGroupRatioSetting().GroupDisplay
}

func GetGroupDisplayCopy() map[string]GroupDisplayConfig {
	raw := getGroupDisplayMap().ReadAll()
	copied := make(map[string]GroupDisplayConfig, len(raw))
	for groupName, cfg := range raw {
		if sanitized, ok := cloneGroupDisplayConfig(cfg); ok {
			copied[groupName] = sanitized
		}
	}
	return copied
}

func UpdateGroupDisplayByJSONString(jsonStr string) error {
	if err := ValidateGroupDisplayJSON(jsonStr); err != nil {
		return err
	}
	return types.LoadFromJsonString(getGroupDisplayMap(), jsonStr)
}

func ValidateGroupDisplayJSON(raw string) error {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "null" {
		return errors.New("group display config must be a JSON object")
	}
	var parsed map[string]GroupDisplayConfig
	if err := json.Unmarshal([]byte(trimmed), &parsed); err != nil {
		return fmt.Errorf("invalid group display JSON: %w", err)
	}
	if parsed == nil {
		return errors.New("group display config must be a JSON object")
	}
	for groupName, cfg := range parsed {
		name := strings.TrimSpace(groupName)
		if name == "" || name != groupName || hasControlChars(groupName) {
			return errors.New("group display key must be a non-empty trimmed group name")
		}
		if hasControlChars(cfg.Icon) {
			return fmt.Errorf("invalid icon key for group %q", name)
		}
		icon := strings.TrimSpace(cfg.Icon)
		if utf8.RuneCountInString(icon) > maxGroupIconRunes {
			return fmt.Errorf("invalid icon key for group %q", name)
		}
		if strings.HasPrefix(strings.ToLower(icon), CustomGroupIconPrefix) {
			if _, ok := ParseCustomGroupIconRef(icon); !ok {
				return fmt.Errorf("invalid custom icon reference for group %q", name)
			}
		}
		if cfg.Badge != nil {
			if hasControlChars(cfg.Badge.Label) {
				return fmt.Errorf("badge label for group %q contains invalid characters", name)
			}
			label := strings.TrimSpace(cfg.Badge.Label)
			if label == "" {
				return fmt.Errorf("badge label cannot be empty for group %q", name)
			}
			if utf8.RuneCountInString(label) > maxGroupBadgeLabelRunes {
				return fmt.Errorf("badge label for group %q exceeds %d characters", name, maxGroupBadgeLabelRunes)
			}
			if hasControlChars(cfg.Badge.Tooltip) {
				return fmt.Errorf("badge tooltip for group %q contains invalid characters", name)
			}
			tooltip := strings.TrimSpace(cfg.Badge.Tooltip)
			if utf8.RuneCountInString(tooltip) > maxGroupBadgeTooltipRunes {
				return fmt.Errorf("badge tooltip for group %q exceeds %d characters", name, maxGroupBadgeTooltipRunes)
			}
			variant := strings.TrimSpace(cfg.Badge.Variant)
			if variant != "" {
				if _, ok := allowedGroupBadgeVariants[variant]; !ok {
					return fmt.Errorf("unsupported badge variant %q for group %q", variant, name)
				}
			}
			badgeIcon := strings.TrimSpace(cfg.Badge.Icon)
			if badgeIcon != "" {
				if _, ok := allowedGroupBadgeIcons[badgeIcon]; !ok {
					return fmt.Errorf("unsupported badge icon %q for group %q", badgeIcon, name)
				}
			}
		}
	}
	return nil
}
