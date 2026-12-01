package controller

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/setting"
	"github.com/QuantumNous/new-api/setting/ratio_setting"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFilterGroupDisplayByUsableGroupsHidesRestrictedGroups(t *testing.T) {
	allDisplay := map[string]ratio_setting.GroupDisplayConfig{
		"default": {Icon: "none"},
		"vip": {
			Icon: "Claude.Color",
			Badge: &ratio_setting.GroupBadgeConfig{
				Label:   "新",
				Variant: "info",
				Icon:    "sparkles",
				Tooltip: "内部新分组",
			},
		},
		"hidden-internal": {
			Icon: "OpenAI",
			Badge: &ratio_setting.GroupBadgeConfig{
				Label:   "内测",
				Tooltip: "仅内部可见",
			},
		},
	}
	usable := map[string]string{
		"default": "Default group",
		"vip":     "VIP group",
	}

	filtered := filterGroupDisplayByUsableGroups(allDisplay, usable)
	assert.Len(t, filtered, 2)
	assert.Contains(t, filtered, "default")
	assert.Contains(t, filtered, "vip")
	assert.NotContains(t, filtered, "hidden-internal")
}

func TestGetPricingIncludesFilteredGroupDisplay(t *testing.T) {
	db := setupModelListControllerTestDB(t)
	require.NoError(t, db.AutoMigrate(&model.Option{}))

	originalUsable := setting.UserUsableGroups2JSONString()
	originalDisplay := ratio_setting.GetGroupDisplayCopy()
	t.Cleanup(func() {
		require.NoError(t, setting.UpdateUserUsableGroupsByJSONString(originalUsable))
		encoded, err := common.Marshal(originalDisplay)
		require.NoError(t, err)
		require.NoError(t, ratio_setting.UpdateGroupDisplayByJSONString(string(encoded)))
	})

	require.NoError(t, setting.UpdateUserUsableGroupsByJSONString(`{"default":"Default","secret":"Secret"}`))
	specialGroups := ratio_setting.GetGroupRatioSetting().GroupSpecialUsableGroup
	oldSpecial := specialGroups.ReadAll()
	t.Cleanup(func() {
		specialGroups.Clear()
		specialGroups.AddAll(oldSpecial)
	})
	specialGroups.Clear()
	specialGroups.Set("default", map[string]string{
		"-:secret": "",
	})

	require.NoError(t, ratio_setting.UpdateGroupDisplayByJSONString(`{
		"default": {"icon": "OpenAI"},
		"secret": {"icon": "Claude.Color", "badge": {"label": "保密", "tooltip": "不应泄露"}}
	}`))

	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = httptest.NewRequest(http.MethodGet, "/api/pricing", nil)
	common.SetContextKey(context, constant.ContextKeyUserGroup, "default")

	GetPricing(context)

	require.Equal(t, http.StatusOK, recorder.Code)
	var body struct {
		Success      bool                                        `json:"success"`
		GroupDisplay map[string]ratio_setting.GroupDisplayConfig `json:"group_display"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &body))
	assert.True(t, body.Success)
	assert.Contains(t, body.GroupDisplay, "default")
	assert.NotContains(t, body.GroupDisplay, "secret")
}

func TestUpdateOptionValidatesGroupDisplay(t *testing.T) {
	_ = modelManagementDB(t, "sqlite", "")
	originalDisplay := ratio_setting.GetGroupDisplayCopy()
	t.Cleanup(func() {
		encoded, err := common.Marshal(originalDisplay)
		require.NoError(t, err)
		require.NoError(t, ratio_setting.UpdateGroupDisplayByJSONString(string(encoded)))
	})

	putDisplay := func(raw string) *httptest.ResponseRecorder {
		t.Helper()
		payload, err := common.Marshal(OptionUpdateRequest{
			Key:   ratio_setting.GroupDisplayOptionKey,
			Value: raw,
		})
		require.NoError(t, err)
		recorder := httptest.NewRecorder()
		context, _ := gin.CreateTestContext(recorder)
		context.Request = httptest.NewRequest(http.MethodPut, "/api/option/", strings.NewReader(string(payload)))
		UpdateOption(context)
		return recorder
	}

	invalid := putDisplay(`{"vip":{"badge":{"label":"新","variant":"bad-color"}}}`)
	require.Equal(t, http.StatusOK, invalid.Code)
	assert.Contains(t, invalid.Body.String(), `"success":false`)
	assert.Contains(t, invalid.Body.String(), "unsupported badge variant")

	valid := putDisplay(`{"vip":{"icon":"Claude.Color","badge":{"label":"新","variant":"info","icon":"sparkles","tooltip":"2026-12-01 上线"}}}`)
	require.Equal(t, http.StatusOK, valid.Code)
	assert.Contains(t, valid.Body.String(), `"success":true`)
	stored := ratio_setting.GetGroupDisplayCopy()
	require.Contains(t, stored, "vip")
	assert.Equal(t, "Claude.Color", stored["vip"].Icon)
	require.NotNil(t, stored["vip"].Badge)
	assert.Equal(t, "新", stored["vip"].Badge.Label)
}

func TestUploadAndServeCustomGroupIconEnforcesVisibilityAndDeleteGuard(t *testing.T) {
	db := setupModelListControllerTestDB(t)
	require.NoError(t, db.AutoMigrate(&model.Option{}, &model.GroupIcon{}))

	originalUsable := setting.UserUsableGroups2JSONString()
	originalDisplay := ratio_setting.GetGroupDisplayCopy()
	specialGroups := ratio_setting.GetGroupRatioSetting().GroupSpecialUsableGroup
	oldSpecial := specialGroups.ReadAll()
	t.Cleanup(func() {
		require.NoError(t, setting.UpdateUserUsableGroupsByJSONString(originalUsable))
		encoded, err := common.Marshal(originalDisplay)
		require.NoError(t, err)
		require.NoError(t, ratio_setting.UpdateGroupDisplayByJSONString(string(encoded)))
		specialGroups.Clear()
		specialGroups.AddAll(oldSpecial)
	})

	require.NoError(t, setting.UpdateUserUsableGroupsByJSONString(`{"default":"Default","secret":"Secret"}`))
	specialGroups.Clear()
	specialGroups.Set("default", map[string]string{"-:secret": ""})

	svgURI := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path d="M0 0h24v24H0z"/></svg>`))
	uploadPayload, err := common.Marshal(uploadGroupIconRequest{Name: "my-logo", DataURI: svgURI})
	require.NoError(t, err)

	uploadRecorder := httptest.NewRecorder()
	uploadCtx, _ := gin.CreateTestContext(uploadRecorder)
	uploadCtx.Request = httptest.NewRequest(http.MethodPost, "/api/option/group_icons", strings.NewReader(string(uploadPayload)))
	UploadGroupIcon(uploadCtx)
	require.Equal(t, http.StatusOK, uploadRecorder.Code)

	var uploadRes struct {
		Success bool                   `json:"success"`
		Data    model.GroupIconSummary `json:"data"`
	}
	require.NoError(t, json.Unmarshal(uploadRecorder.Body.Bytes(), &uploadRes))
	require.True(t, uploadRes.Success)
	key := uploadRes.Data.Key
	require.Len(t, key, 16)

	// Unbound icon is hidden from non-admin viewers, but previewable by admins.
	fetchIcon := func(role int, userGroup string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(rec)
		ctx.Params = gin.Params{{Key: "key", Value: key}}
		ctx.Request = httptest.NewRequest(http.MethodGet, "/api/pricing/group-icon/"+key, nil)
		ctx.Set("role", role)
		common.SetContextKey(ctx, constant.ContextKeyUserGroup, userGroup)
		GetPricingGroupIcon(ctx)
		return rec
	}

	assert.Equal(t, http.StatusNotFound, fetchIcon(common.RoleCommonUser, "default").Code)
	adminPreview := fetchIcon(common.RoleRootUser, "default")
	assert.Equal(t, http.StatusOK, adminPreview.Code)
	assert.Equal(t, "nosniff", adminPreview.Header().Get("X-Content-Type-Options"))
	assert.Contains(t, adminPreview.Header().Get("Content-Security-Policy"), "sandbox")

	// Binding only to secret group still returns 404 for default users.
	require.NoError(t, ratio_setting.UpdateGroupDisplayByJSONString(`{"secret":{"icon":"custom:`+key+`"}}`))
	assert.Equal(t, http.StatusNotFound, fetchIcon(common.RoleCommonUser, "default").Code)

	// Attempting to delete an icon still referenced in GroupDisplay is rejected.
	delBusyRec := httptest.NewRecorder()
	delBusyCtx, _ := gin.CreateTestContext(delBusyRec)
	delBusyCtx.Params = gin.Params{{Key: "key", Value: key}}
	delBusyCtx.Request = httptest.NewRequest(http.MethodDelete, "/api/option/group_icons/"+key, nil)
	DeleteGroupIcon(delBusyCtx)
	assert.Contains(t, delBusyRec.Body.String(), `"success":false`)
	assert.Contains(t, delBusyRec.Body.String(), "secret")

	// Binding to visible group exposes icon with image/svg+xml content type.
	require.NoError(t, ratio_setting.UpdateGroupDisplayByJSONString(`{"default":{"icon":"custom:`+key+`"}}`))
	visibleRes := fetchIcon(common.RoleCommonUser, "default")
	assert.Equal(t, http.StatusOK, visibleRes.Code)
	assert.Equal(t, "image/svg+xml", visibleRes.Header().Get("Content-Type"))

	// Unbinding allows deletion.
	require.NoError(t, ratio_setting.UpdateGroupDisplayByJSONString(`{}`))
	delRec := httptest.NewRecorder()
	delCtx, _ := gin.CreateTestContext(delRec)
	delCtx.Params = gin.Params{{Key: "key", Value: key}}
	delCtx.Request = httptest.NewRequest(http.MethodDelete, "/api/option/group_icons/"+key, nil)
	DeleteGroupIcon(delCtx)
	assert.Contains(t, delRec.Body.String(), `"success":true`)
}
