package model

import (
	"encoding/base64"
	"fmt"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func setupGroupIconTestDB(t *testing.T) {
	t.Helper()
	common.SetDatabaseTypes(common.DatabaseTypeSQLite, common.DatabaseTypeSQLite)
	dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared", strings.ReplaceAll(t.Name(), "/", "_"))
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	require.NoError(t, err)
	previousDB := DB
	DB = db
	require.NoError(t, db.AutoMigrate(&GroupIcon{}))
	t.Cleanup(func() {
		DB = previousDB
		sqlDB, closeErr := db.DB()
		if closeErr == nil {
			_ = sqlDB.Close()
		}
	})
}

func TestDecodeGroupIconDataURI(t *testing.T) {
	svgURI := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><circle cx="12" cy="12" r="10"/></svg>`))
	mediaType, decoded, normalized, err := DecodeGroupIconDataURI(svgURI)
	require.NoError(t, err)
	assert.Equal(t, "image/svg+xml", mediaType)
	assert.Contains(t, string(decoded), "<svg")
	assert.Equal(t, svgURI, normalized)

	webpBytes := append([]byte("RIFF\x00\x00\x00\x00WEBPVP8 "), make([]byte, 8)...)
	webpURI := "data:image/webp;base64," + base64.StdEncoding.EncodeToString(webpBytes)
	mediaType, _, _, err = DecodeGroupIconDataURI(webpURI)
	require.NoError(t, err)
	assert.Equal(t, "image/webp", mediaType)

	// Reject hostile SVG script, invalid WebP, unsupported format, and oversized upload.
	badSVG := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`))
	_, _, _, err = DecodeGroupIconDataURI(badSVG)
	assert.Error(t, err)

	badWebP := "data:image/webp;base64," + base64.StdEncoding.EncodeToString([]byte("NOT_A_WEBP_IMAGE"))
	_, _, _, err = DecodeGroupIconDataURI(badWebP)
	assert.Error(t, err)

	badType := "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString([]byte{0xff, 0xd8, 0xff})
	_, _, _, err = DecodeGroupIconDataURI(badType)
	assert.Error(t, err)

	tooLarge := "data:image/png;base64," + strings.Repeat("A", MaxGroupIconDataURIBytes+10)
	_, _, _, err = DecodeGroupIconDataURI(tooLarge)
	assert.Error(t, err)
}

func TestGroupIconPersistenceDeduplicatesAndLists(t *testing.T) {
	setupGroupIconTestDB(t)
	svgURI := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><rect width="20" height="20"/></svg>`))

	first, err := UpsertGroupIcon("Brand Logo", svgURI)
	require.NoError(t, err)
	assert.Len(t, first.Key, 16)
	assert.Equal(t, "Brand Logo", first.Name)

	second, err := UpsertGroupIcon("Renamed Logo", svgURI)
	require.NoError(t, err)
	assert.Equal(t, first.Key, second.Key)

	list, err := ListGroupIcons()
	require.NoError(t, err)
	require.Len(t, list, 1)
	assert.Equal(t, "Renamed Logo", list[0].Name)
	assert.Equal(t, "custom:"+first.Key, list[0].IconKey)

	fetched, err := GetGroupIcon(first.Key)
	require.NoError(t, err)
	assert.Equal(t, svgURI, string(fetched.DataURI))

	require.NoError(t, DeleteGroupIcon(first.Key))
	listAfter, err := ListGroupIcons()
	require.NoError(t, err)
	assert.Empty(t, listAfter)
}
