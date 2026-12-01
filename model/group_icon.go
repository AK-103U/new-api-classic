package model

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/pkg/jsplugin"
	"github.com/QuantumNous/new-api/setting/ratio_setting"
)

const MaxGroupIconDataURIBytes = 256 * 1024

type GroupIcon struct {
	Key       string   `json:"key" gorm:"primaryKey;size:64"`
	Name      string   `json:"name" gorm:"size:64;not null"`
	MediaType string   `json:"media_type" gorm:"size:32;not null"`
	DataURI   LongText `json:"-" gorm:"not null"`
	CreatedAt int64    `json:"created_at" gorm:"not null"`
	UpdatedAt int64    `json:"updated_at" gorm:"not null"`
}

type GroupIconSummary struct {
	Key       string `json:"key"`
	IconKey   string `json:"icon_key"`
	Name      string `json:"name"`
	MediaType string `json:"media_type"`
	URL       string `json:"url"`
	UpdatedAt int64  `json:"updated_at"`
}

func GroupIconURL(key string) string {
	return "/api/pricing/group-icon/" + key
}

func (icon GroupIcon) Summary() GroupIconSummary {
	return GroupIconSummary{
		Key:       icon.Key,
		IconKey:   ratio_setting.CustomGroupIconPrefix + icon.Key,
		Name:      icon.Name,
		MediaType: icon.MediaType,
		URL:       GroupIconURL(icon.Key),
		UpdatedAt: icon.UpdatedAt,
	}
}

func sanitizeGroupIconName(name string, fallback string) string {
	trimmed := strings.TrimSpace(name)
	var b strings.Builder
	for _, r := range trimmed {
		if r < 0x20 || r == 0x7f {
			continue
		}
		b.WriteRune(r)
		if utf8.RuneCountInString(b.String()) >= 64 {
			break
		}
	}
	clean := strings.TrimSpace(b.String())
	if clean == "" {
		return fallback
	}
	return clean
}

// DecodeGroupIconDataURI validates SVG, PNG, or WebP icon uploads and returns
// the media type, decoded bytes, and a normalized data URI.
func DecodeGroupIconDataURI(raw string) (string, []byte, string, error) {
	trimmed := strings.TrimSpace(raw)
	if len(trimmed) > MaxGroupIconDataURIBytes {
		return "", nil, "", fmt.Errorf("group icon must not exceed %d bytes", MaxGroupIconDataURIBytes)
	}
	mediaType, payload, ok := strings.Cut(strings.TrimPrefix(trimmed, "data:"), ";base64,")
	if !strings.HasPrefix(trimmed, "data:") || !ok {
		return "", nil, "", errors.New("group icon must be a base64 data URI")
	}
	switch mediaType {
	case "image/png", "image/svg+xml":
		decoded, err := base64.StdEncoding.Strict().DecodeString(payload)
		if err != nil {
			return "", nil, "", errors.New("group icon payload is not valid base64")
		}
		if err := jsplugin.ValidateIconImage(mediaType, decoded); err != nil {
			return "", nil, "", err
		}
		normalized := fmt.Sprintf("data:%s;base64,%s", mediaType, base64.StdEncoding.EncodeToString(decoded))
		return mediaType, decoded, normalized, nil
	case "image/webp":
		decoded, err := base64.StdEncoding.Strict().DecodeString(payload)
		if err != nil {
			return "", nil, "", errors.New("group icon payload is not valid base64")
		}
		if len(decoded) < 12 || string(decoded[0:4]) != "RIFF" || string(decoded[8:12]) != "WEBP" {
			return "", nil, "", errors.New("group icon WebP payload is not a valid WebP image")
		}
		normalized := fmt.Sprintf("data:%s;base64,%s", mediaType, base64.StdEncoding.EncodeToString(decoded))
		return mediaType, decoded, normalized, nil
	default:
		return "", nil, "", errors.New("group icon must be SVG, PNG, or WebP")
	}
}

func UpsertGroupIcon(name string, rawDataURI string) (*GroupIcon, error) {
	mediaType, decoded, normalizedURI, err := DecodeGroupIconDataURI(rawDataURI)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(append([]byte(mediaType+":"), decoded...))
	key := hex.EncodeToString(sum[:8])
	now := common.GetTimestamp()
	cleanName := sanitizeGroupIconName(name, key)

	var existing GroupIcon
	txErr := DB.Where("key = ?", key).First(&existing).Error
	if txErr == nil {
		updates := map[string]any{
			"updated_at": now,
		}
		if strings.TrimSpace(name) != "" && existing.Name != cleanName {
			updates["name"] = cleanName
			existing.Name = cleanName
		}
		existing.UpdatedAt = now
		if err := DB.Model(&GroupIcon{}).Where("key = ?", key).Updates(updates).Error; err != nil {
			return nil, err
		}
		return &existing, nil
	}

	record := &GroupIcon{
		Key:       key,
		Name:      cleanName,
		MediaType: mediaType,
		DataURI:   LongText(normalizedURI),
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := DB.Create(record).Error; err != nil {
		return nil, err
	}
	return record, nil
}

func GetGroupIcon(key string) (*GroupIcon, error) {
	if !ratio_setting.IsValidCustomGroupIconKey(key) {
		return nil, errors.New("invalid group icon key")
	}
	var icon GroupIcon
	if err := DB.Where("key = ?", key).First(&icon).Error; err != nil {
		return nil, err
	}
	return &icon, nil
}

func ListGroupIcons() ([]GroupIconSummary, error) {
	var icons []GroupIcon
	if err := DB.Select("key", "name", "media_type", "created_at", "updated_at").
		Order("updated_at DESC").
		Find(&icons).Error; err != nil {
		return nil, err
	}
	summaries := make([]GroupIconSummary, 0, len(icons))
	for _, icon := range icons {
		summaries = append(summaries, icon.Summary())
	}
	return summaries, nil
}

func DeleteGroupIcon(key string) error {
	if !ratio_setting.IsValidCustomGroupIconKey(key) {
		return errors.New("invalid group icon key")
	}
	return DB.Where("key = ?", key).Delete(&GroupIcon{}).Error
}
