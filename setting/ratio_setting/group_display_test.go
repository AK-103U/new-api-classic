package ratio_setting

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateGroupDisplayJSON(t *testing.T) {
	validJSON := `{
		"default": {"icon": "none"},
		"vip": {"icon": "custom:0123456789abcdef"},
		"Gemini-Ultra蒸馏": {
			"icon": "Gemini.Color",
			"badge": {
				"label": "新",
				"variant": "info",
				"icon": "sparkles",
				"tooltip": "新分组，2026-12-01 上线"
			}
		}
	}`
	assert.NoError(t, ValidateGroupDisplayJSON(validJSON))
	assert.NoError(t, ValidateGroupDisplayJSON(`{}`))

	cases := []struct {
		name  string
		input string
	}{
		{name: "empty string", input: ""},
		{name: "null literal", input: "null"},
		{name: "array", input: "[]"},
		{name: "invalid json", input: "{"},
		{name: "empty group key", input: `{"": {"icon": "OpenAI"}}`},
		{name: "whitespace padded group key", input: `{" vip": {"icon": "OpenAI"}}`},
		{name: "control char in icon", input: "{\"vip\":{\"icon\":\"OpenAI\\n\"}}"},
		{name: "oversized icon", input: `{"vip":{"icon":"` + strings.Repeat("a", 121) + `"}}`},
		{name: "malformed custom icon ref", input: `{"vip":{"icon":"custom:not-hex"}}`},
		{name: "empty badge label", input: `{"vip":{"badge":{"label":"   "}}}`},
		{name: "oversized badge label", input: `{"vip":{"badge":{"label":"` + strings.Repeat("a", 25) + `"}}}`},
		{name: "oversized badge tooltip", input: `{"vip":{"badge":{"label":"新","tooltip":"` + strings.Repeat("a", 201) + `"}}}`},
		{name: "unsupported badge variant", input: `{"vip":{"badge":{"label":"新","variant":"rainbow"}}}`},
		{name: "unsupported badge icon", input: `{"vip":{"badge":{"label":"新","icon":"rocket"}}}`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Error(t, ValidateGroupDisplayJSON(tc.input))
		})
	}
}

func TestGetGroupDisplayCopyNilSafeAndIsolated(t *testing.T) {
	original := groupRatioSetting.GroupDisplay
	t.Cleanup(func() {
		groupRatioSetting.GroupDisplay = original
	})

	groupRatioSetting.GroupDisplay = nil
	assert.Empty(t, GetGroupDisplayCopy())
	assert.NotNil(t, groupRatioSetting.GroupDisplay)

	require.NoError(t, UpdateGroupDisplayByJSONString(`{
		"vip": {"icon": " Claude.Color ", "badge": {"label": " 新 ", "variant": "info", "icon": "sparkles", "tooltip": " 新上线 "}},
		"empty": {"icon": "  "}
	}`))

	copied := GetGroupDisplayCopy()
	require.Len(t, copied, 1)
	require.Contains(t, copied, "vip")
	assert.Equal(t, "Claude.Color", copied["vip"].Icon)
	require.NotNil(t, copied["vip"].Badge)
	assert.Equal(t, "新", copied["vip"].Badge.Label)
	assert.Equal(t, "新上线", copied["vip"].Badge.Tooltip)

	// Mutating the returned copy must not alter stored config.
	copied["vip"].Badge.Label = "mutated"
	assert.Equal(t, "新", GetGroupDisplayCopy()["vip"].Badge.Label)
}
