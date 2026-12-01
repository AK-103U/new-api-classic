package controller

import (
	"errors"
	"net/http"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/setting/ratio_setting"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type uploadGroupIconRequest struct {
	Name    string `json:"name"`
	DataURI string `json:"data_uri"`
}

func ListGroupIcons(c *gin.Context) {
	icons, err := model.ListGroupIcons()
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, icons)
}

func UploadGroupIcon(c *gin.Context) {
	var request uploadGroupIconRequest
	if err := common.DecodeJson(c.Request.Body, &request); err != nil {
		common.ApiErrorStatus(c, http.StatusBadRequest, common.NewMessage("Invalid parameters"))
		return
	}
	icon, err := model.UpsertGroupIcon(request.Name, request.DataURI)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	recordManageAudit(c, "group_icon.upload", map[string]any{
		"key":        icon.Key,
		"media_type": icon.MediaType,
	})
	common.ApiSuccess(c, icon.Summary())
}

func DeleteGroupIcon(c *gin.Context) {
	key := c.Param("key")
	if !ratio_setting.IsValidCustomGroupIconKey(key) {
		common.ApiErrorStatus(c, http.StatusBadRequest, common.NewMessage("Invalid group icon key"))
		return
	}
	expectedRef := ratio_setting.CustomGroupIconPrefix + key
	for groupName, cfg := range ratio_setting.GetGroupDisplayCopy() {
		if cfg.Icon == expectedRef {
			common.ApiErrorT(c, "This icon is currently used by group {{group}}", map[string]any{
				"group": groupName,
			})
			return
		}
	}
	if err := model.DeleteGroupIcon(key); err != nil {
		common.ApiError(c, err)
		return
	}
	recordManageAudit(c, "group_icon.delete", map[string]any{
		"key": key,
	})
	common.ApiSuccess(c, nil)
}

func canAccessCustomGroupIcon(c *gin.Context, key string) bool {
	if c.GetInt("role") >= common.RoleAdminUser {
		return true
	}
	userGroup := common.GetContextKeyString(c, constant.ContextKeyUserGroup)
	usableGroup := service.GetUserUsableGroups(userGroup)
	expectedRef := ratio_setting.CustomGroupIconPrefix + key
	for groupName, cfg := range ratio_setting.GetGroupDisplayCopy() {
		if cfg.Icon != expectedRef {
			continue
		}
		if _, ok := usableGroup[groupName]; ok {
			return true
		}
	}
	return false
}

// GetPricingGroupIcon serves an uploaded group icon as an inert image response.
// Access mirrors /api/pricing visibility (plus admin preview), and nosniff +
// CSP sandbox prevent SVG execution if accessed directly.
func GetPricingGroupIcon(c *gin.Context) {
	key := c.Param("key")
	if !ratio_setting.IsValidCustomGroupIconKey(key) {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}
	if !canAccessCustomGroupIcon(c, key) {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}
	icon, err := model.GetGroupIcon(key)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.AbortWithStatus(http.StatusNotFound)
			return
		}
		common.ApiError(c, err)
		return
	}
	mediaType, data, _, err := model.DecodeGroupIconDataURI(string(icon.DataURI))
	if err != nil {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}
	c.Header("Cache-Control", "private, max-age=86400")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; sandbox")
	c.Data(http.StatusOK, mediaType, data)
}
