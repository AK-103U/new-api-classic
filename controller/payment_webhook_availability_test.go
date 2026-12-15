package controller

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha512"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/Calcium-Ion/go-epay/epay"
	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/setting"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/QuantumNous/new-api/setting/system_setting"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func confirmPaymentComplianceForTest(t *testing.T) {
	t.Helper()
	paymentSetting := operation_setting.GetPaymentSetting()
	originalConfirmed := paymentSetting.ComplianceConfirmed
	originalTermsVersion := paymentSetting.ComplianceTermsVersion
	t.Cleanup(func() {
		paymentSetting.ComplianceConfirmed = originalConfirmed
		paymentSetting.ComplianceTermsVersion = originalTermsVersion
	})
	paymentSetting.ComplianceConfirmed = true
	paymentSetting.ComplianceTermsVersion = operation_setting.CurrentComplianceTermsVersion
}

func TestStripeWebhookEnabledRequiresTopUpAndWebhookConfig(t *testing.T) {
	confirmPaymentComplianceForTest(t)
	originalAPISecret := setting.StripeApiSecret
	originalWebhookSecret := setting.StripeWebhookSecret
	originalPriceID := setting.StripePriceId
	t.Cleanup(func() {
		setting.StripeApiSecret = originalAPISecret
		setting.StripeWebhookSecret = originalWebhookSecret
		setting.StripePriceId = originalPriceID
	})

	setting.StripeWebhookSecret = ""
	setting.StripeApiSecret = "sk_test_123"
	setting.StripePriceId = "price_123"
	require.False(t, isStripeWebhookEnabled())

	setting.StripeWebhookSecret = "whsec_test"
	require.True(t, isStripeWebhookEnabled())

	setting.StripePriceId = ""
	require.False(t, isStripeWebhookEnabled())
}

func TestCreemWebhookEnabledRequiresTopUpAndWebhookConfig(t *testing.T) {
	confirmPaymentComplianceForTest(t)
	originalAPIKey := setting.CreemApiKey
	originalProducts := setting.CreemProducts
	originalWebhookSecret := setting.CreemWebhookSecret
	t.Cleanup(func() {
		setting.CreemApiKey = originalAPIKey
		setting.CreemProducts = originalProducts
		setting.CreemWebhookSecret = originalWebhookSecret
	})

	setting.CreemWebhookSecret = ""
	setting.CreemApiKey = "creem_api_key"
	setting.CreemProducts = `[{"productId":"prod_123"}]`
	require.False(t, isCreemWebhookEnabled())

	setting.CreemWebhookSecret = "creem_secret"
	require.True(t, isCreemWebhookEnabled())

	setting.CreemProducts = "[]"
	require.False(t, isCreemWebhookEnabled())
}

func TestWaffoWebhookEnabledRequiresTopUpAndWebhookConfig(t *testing.T) {
	confirmPaymentComplianceForTest(t)
	originalEnabled := setting.WaffoEnabled
	originalSandbox := setting.WaffoSandbox
	originalAPIKey := setting.WaffoApiKey
	originalPrivateKey := setting.WaffoPrivateKey
	originalPublicCert := setting.WaffoPublicCert
	originalSandboxAPIKey := setting.WaffoSandboxApiKey
	originalSandboxPrivateKey := setting.WaffoSandboxPrivateKey
	originalSandboxPublicCert := setting.WaffoSandboxPublicCert
	t.Cleanup(func() {
		setting.WaffoEnabled = originalEnabled
		setting.WaffoSandbox = originalSandbox
		setting.WaffoApiKey = originalAPIKey
		setting.WaffoPrivateKey = originalPrivateKey
		setting.WaffoPublicCert = originalPublicCert
		setting.WaffoSandboxApiKey = originalSandboxAPIKey
		setting.WaffoSandboxPrivateKey = originalSandboxPrivateKey
		setting.WaffoSandboxPublicCert = originalSandboxPublicCert
	})

	setting.WaffoEnabled = true
	setting.WaffoSandbox = false
	setting.WaffoApiKey = ""
	setting.WaffoPrivateKey = "private"
	setting.WaffoPublicCert = "public"
	require.False(t, isWaffoWebhookEnabled())

	setting.WaffoApiKey = "api"
	require.True(t, isWaffoWebhookEnabled())

	setting.WaffoEnabled = false
	require.False(t, isWaffoWebhookEnabled())

	setting.WaffoEnabled = true
	setting.WaffoSandbox = true
	setting.WaffoSandboxApiKey = ""
	setting.WaffoSandboxPrivateKey = "sandbox_private"
	setting.WaffoSandboxPublicCert = "sandbox_public"
	require.False(t, isWaffoWebhookEnabled())

	setting.WaffoSandboxApiKey = "sandbox_api"
	require.True(t, isWaffoWebhookEnabled())
}

func TestWaffoPancakeWebhookEnabledRequiresTopUpAndWebhookConfig(t *testing.T) {
	confirmPaymentComplianceForTest(t)
	originalMerchantID := setting.WaffoPancakeMerchantID
	originalPrivateKey := setting.WaffoPancakePrivateKey
	originalProductID := setting.WaffoPancakeProductID
	t.Cleanup(func() {
		setting.WaffoPancakeMerchantID = originalMerchantID
		setting.WaffoPancakePrivateKey = originalPrivateKey
		setting.WaffoPancakeProductID = originalProductID
	})

	// Presence of all three credentials enables the gateway. Webhook public
	// keys are bundled in the SDK and there is no separate Enabled toggle —
	// clear any of the three fields to disable.
	setting.WaffoPancakeMerchantID = ""
	setting.WaffoPancakePrivateKey = "private"
	setting.WaffoPancakeProductID = "product"
	require.False(t, isWaffoPancakeWebhookEnabled())

	setting.WaffoPancakeMerchantID = "merchant"
	require.True(t, isWaffoPancakeWebhookEnabled())

	setting.WaffoPancakeProductID = ""
	require.False(t, isWaffoPancakeWebhookEnabled())

	setting.WaffoPancakeProductID = "product"
	setting.WaffoPancakePrivateKey = ""
	require.False(t, isWaffoPancakeWebhookEnabled())
}

func TestNowPaymentsWebhookNeedsOnlyTheIpnSecret(t *testing.T) {
	confirmPaymentComplianceForTest(t)
	originalAPIKey := setting.NowPaymentsApiKey
	originalIpnSecret := setting.NowPaymentsIpnSecret
	t.Cleanup(func() {
		setting.NowPaymentsApiKey = originalAPIKey
		setting.NowPaymentsIpnSecret = originalIpnSecret
	})

	setting.NowPaymentsApiKey = "api-key"
	setting.NowPaymentsIpnSecret = ""
	require.False(t, isNowPaymentsWebhookEnabled())

	setting.NowPaymentsIpnSecret = "ipn-secret"
	oldEnabled, oldPrice := setting.NowPaymentsEnabled, setting.NowPaymentsUnitPrice
	t.Cleanup(func() { setting.NowPaymentsEnabled, setting.NowPaymentsUnitPrice = oldEnabled, oldPrice })
	setting.NowPaymentsEnabled = true
	require.True(t, isNowPaymentsTopUpEnabled())
	setting.NowPaymentsEnabled = false
	assert.False(t, isNowPaymentsTopUpEnabled())
	assert.True(t, isNowPaymentsWebhookEnabled())
	setting.NowPaymentsEnabled = true
	setting.NowPaymentsUnitPrice = 0
	assert.False(t, isNowPaymentsTopUpEnabled())
	require.True(t, isNowPaymentsWebhookEnabled())

	// Clearing the API key, for example while rotating it, stops new orders
	// but keeps settling invoices that were already issued.
	setting.NowPaymentsUnitPrice = 1
	setting.NowPaymentsApiKey = " "
	assert.False(t, isNowPaymentsTopUpEnabled())
	assert.True(t, isNowPaymentsWebhookEnabled())
}

// TestNowPaymentsWebhookSettlesOnlyFinishedFirstPayments leaves model.DB nil,
// so a callback that wrongly reached settlement would panic the handler.
// Each body is already in the sorted compact form NOWPayments signs.
func TestNowPaymentsWebhookSettlesOnlyFinishedFirstPayments(t *testing.T) {
	confirmPaymentComplianceForTest(t)
	originalAPIKey := setting.NowPaymentsApiKey
	originalIpnSecret := setting.NowPaymentsIpnSecret
	originalCurrency := setting.NowPaymentsPriceCurrency
	originalDB := model.DB
	t.Cleanup(func() {
		setting.NowPaymentsApiKey = originalAPIKey
		setting.NowPaymentsIpnSecret = originalIpnSecret
		setting.NowPaymentsPriceCurrency = originalCurrency
		model.DB = originalDB
	})
	setting.NowPaymentsApiKey = "api-key"
	setting.NowPaymentsPriceCurrency = "usd"
	model.DB = nil

	sign := func(body string) string {
		mac := hmac.New(sha512.New, []byte("ipn-secret"))
		mac.Write([]byte(body))
		return hex.EncodeToString(mac.Sum(nil))
	}
	testCases := []struct {
		name      string
		ipnSecret string
		body      string
		signature string
		status    int
	}{
		{
			name:   "gateway disabled",
			body:   `{"order_id":"NOWPAY-1","payment_status":"finished","price_amount":10,"price_currency":"usd"}`,
			status: http.StatusForbidden,
		},
		{
			name:      "signature does not match",
			ipnSecret: "ipn-secret",
			body:      `{"order_id":"NOWPAY-1","payment_status":"finished","price_amount":10,"price_currency":"usd"}`,
			signature: sign(`{"order_id":"NOWPAY-1","payment_status":"finished","price_amount":1,"price_currency":"usd"}`),
			status:    http.StatusBadRequest,
		},
		{
			name:      "partially paid payment",
			ipnSecret: "ipn-secret",
			body:      `{"order_id":"NOWPAY-1","parent_payment_id":null,"payment_status":"partially_paid","price_amount":10,"price_currency":"usd"}`,
			status:    http.StatusOK,
		},
		{
			name:      "expired payment",
			ipnSecret: "ipn-secret",
			body:      `{"order_id":"NOWPAY-1","parent_payment_id":null,"payment_status":"expired","price_amount":10,"price_currency":"usd"}`,
			status:    http.StatusOK,
		},
		{
			name:      "finished repeated deposit",
			ipnSecret: "ipn-secret",
			body:      `{"order_id":"NOWPAY-1","parent_payment_id":5077125051,"payment_status":"finished","price_amount":10,"price_currency":"usd"}`,
			status:    http.StatusOK,
		},
	}
	router := gin.New()
	router.POST("/api/nowpayments/webhook", NowPaymentsWebhook)
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			setting.NowPaymentsIpnSecret = tc.ipnSecret
			signature := tc.signature
			if signature == "" {
				signature = sign(tc.body)
			}
			request := httptest.NewRequest(http.MethodPost, "/api/nowpayments/webhook", strings.NewReader(tc.body))
			request.Header.Set("Content-Type", "application/json")
			request.Header.Set("x-nowpayments-sig", signature)
			recorder := httptest.NewRecorder()
			require.NotPanics(t, func() { router.ServeHTTP(recorder, request) })
			assert.Equal(t, tc.status, recorder.Code)
		})
	}
}

func TestNowPaymentsWebhookRetriesQueryFailureButNotMissingOrder(t *testing.T) {
	confirmPaymentComplianceForTest(t)
	oldDB, oldLogDB, oldQuota := model.DB, model.LOG_DB, common.QuotaPerUnit
	oldRedis := common.RedisEnabled
	key, secret := setting.NowPaymentsApiKey, setting.NowPaymentsIpnSecret
	oldEnabled, oldCurrency := setting.NowPaymentsEnabled, setting.NowPaymentsPriceCurrency
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() {
		model.DB, model.LOG_DB, common.QuotaPerUnit = oldDB, oldLogDB, oldQuota
		common.RedisEnabled = oldRedis
		setting.NowPaymentsApiKey, setting.NowPaymentsIpnSecret = key, secret
		setting.NowPaymentsEnabled, setting.NowPaymentsPriceCurrency = oldEnabled, oldCurrency
		assert.NoError(t, sqlDB.Close())
	})
	model.DB, model.LOG_DB, common.QuotaPerUnit = db, db, 500000
	common.RedisEnabled = false
	setting.NowPaymentsApiKey, setting.NowPaymentsIpnSecret = "", "test-secret"
	setting.NowPaymentsEnabled, setting.NowPaymentsPriceCurrency = false, "usd"
	body := `{"order_id":"NOWPAY-RETRY","payment_status":"finished","price_amount":10,"price_currency":"usd"}`
	mac := hmac.New(sha512.New, []byte(setting.NowPaymentsIpnSecret))
	mac.Write([]byte(body))
	callback := func() int {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPost, "/api/nowpayments/webhook", strings.NewReader(body))
		c.Request.Header.Set("x-nowpayments-sig", hex.EncodeToString(mac.Sum(nil)))
		NowPaymentsWebhook(c)
		return c.Writer.Status()
	}
	// The first lookup fails at the SQL layer. After migration only the row is missing.
	assert.Equal(t, http.StatusInternalServerError, callback())
	require.NoError(t, db.AutoMigrate(&model.TopUp{}, &model.User{}, &model.Log{}))
	assert.Equal(t, http.StatusOK, callback())

	// A delayed invoice can still settle once while new orders are paused and
	// the API key is cleared.
	require.NoError(t, db.Create(&model.User{Id: 42, Username: "retry-test"}).Error)
	order := model.TopUp{UserId: 42, TradeNo: "NOWPAY-RETRY", Amount: 10, Money: 10,
		PaymentProvider: model.PaymentProviderNowPayments, PaymentMethod: model.PaymentMethodNowPayments,
		Status: common.TopUpStatusPending}
	require.NoError(t, order.Insert())
	assert.Equal(t, http.StatusOK, callback())
	assert.Equal(t, http.StatusOK, callback())
	var user model.User
	require.NoError(t, db.First(&user, 42).Error)
	assert.Equal(t, 5_000_000, user.Quota)
	require.NoError(t, db.First(&order, order.Id).Error)
	assert.Equal(t, common.TopUpStatusSuccess, order.Status)
}

func TestNowPaymentsOnlyWalletPrices(t *testing.T) {
	confirmPaymentComplianceForTest(t)
	oldDB, key, secret := model.DB, setting.NowPaymentsApiKey, setting.NowPaymentsIpnSecret
	oldPrice, oldMin := setting.NowPaymentsUnitPrice, setting.NowPaymentsMinTopUp
	oldMethods, oldAddress := operation_setting.PayMethods, operation_setting.PayAddress
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() {
		model.DB, setting.NowPaymentsApiKey, setting.NowPaymentsIpnSecret = oldDB, key, secret
		setting.NowPaymentsUnitPrice, setting.NowPaymentsMinTopUp = oldPrice, oldMin
		operation_setting.PayMethods, operation_setting.PayAddress = oldMethods, oldAddress
		assert.NoError(t, sqlDB.Close())
	})
	require.NoError(t, db.AutoMigrate(&model.User{}))
	require.NoError(t, db.Create(&model.User{Id: 42, Username: "now-test", Group: "default"}).Error)
	model.DB, setting.NowPaymentsApiKey, setting.NowPaymentsIpnSecret = db, "api-key", "test-secret"
	operation_setting.PayMethods = []map[string]string{{"type": "alipay", "name": "Alipay"}}
	operation_setting.PayAddress = ""
	setting.NowPaymentsUnitPrice, setting.NowPaymentsMinTopUp = 1, 1
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Set("id", 42)
	c.Set("user_group", "default")
	c.Request = httptest.NewRequest(http.MethodGet, "/api/user/topup/info", nil)
	GetTopUpInfo(c)
	var info struct {
		Data struct {
			Methods  []map[string]string `json:"pay_methods"`
			Price    float64             `json:"nowpayments_unit_price"`
			Currency string              `json:"nowpayments_price_currency"`
		} `json:"data"`
	}
	require.NoError(t, common.Unmarshal(w.Body.Bytes(), &info))
	require.Len(t, info.Data.Methods, 1)
	assert.Equal(t, "nowpayments", info.Data.Methods[0]["type"])
	assert.Equal(t, 1.0, info.Data.Price)
	assert.Equal(t, "USD", info.Data.Currency)
	setting.NowPaymentsUnitPrice = 0.01
	w = httptest.NewRecorder()
	c, _ = gin.CreateTestContext(w)
	c.Set("id", 42)
	c.Set("user_group", "default")
	c.Request = httptest.NewRequest(http.MethodPost, "/api/user/nowpayments/amount", strings.NewReader(`{"amount":1}`))
	RequestNowPaymentsAmount(c)
	assert.JSONEq(t, `{"message":"success","data":"0.01"}`, w.Body.String())
}

func TestNowPaymentsPayCurrencyListIsNormalizedAndValidated(t *testing.T) {
	currencies, err := setting.ParseNowPaymentsPayCurrencies(
		`[{"name":" USDT (BEP-20) ","code":" USDTBSC ","icon":"data:image/png;base64,AAAA"},{"name":"BTC","code":"btc","icon":"https://example.com/btc.png"}]`)
	require.NoError(t, err)
	assert.Equal(t, []setting.NowPaymentsPayCurrency{
		{Name: "USDT (BEP-20)", Code: "usdtbsc", Icon: "data:image/png;base64,AAAA"},
		{Name: "BTC", Code: "btc", Icon: "https://example.com/btc.png"},
	}, currencies)

	currencies, err = setting.ParseNowPaymentsPayCurrencies("")
	require.NoError(t, err)
	assert.Empty(t, currencies)

	rejected := []struct {
		name string
		list string
		key  string
	}{
		{"not a list", `{"code":"btc"}`, "Invalid pay currency list"},
		{"missing name", `[{"name":" ","code":"btc"}]`, "Pay currency name is required"},
		{"ticker with separator", `[{"name":"USDT","code":"usdt-bsc"}]`, "Invalid pay currency code: {{code}}"},
		{"same ticker twice", `[{"name":"A","code":"btc"},{"name":"B","code":"BTC"}]`, "Duplicate pay currency code: {{code}}"},
		{"script icon", `[{"name":"BTC","code":"btc","icon":"javascript:alert(1)"}]`, "Invalid pay currency icon: {{name}}"},
		{"html data icon", `[{"name":"BTC","code":"btc","icon":"data:text/html;base64,PHNjcmlwdD4="}]`, "Invalid pay currency icon: {{name}}"},
		{"relative icon", `[{"name":"BTC","code":"btc","icon":"/btc.png"}]`, "Invalid pay currency icon: {{name}}"},
		{"icon url with userinfo", `[{"name":"BTC","code":"btc","icon":"https://user:pass@example.com/btc.png"}]`, "Invalid pay currency icon: {{name}}"},
		{"upload without image data", `[{"name":"BTC","code":"btc","icon":"data:image/png;base64,"}]`, "Invalid pay currency icon: {{name}}"},
	}
	for _, tc := range rejected {
		t.Run(tc.name, func(t *testing.T) {
			_, err := setting.ParseNowPaymentsPayCurrencies(tc.list)
			var message *common.Message
			require.ErrorAs(t, err, &message)
			assert.Equal(t, tc.key, message.Key)
		})
	}
}

// The pay requests below must be rejected before an order or invoice exists:
// an accepted one would call the NOWPayments API.
func TestNowPaymentsPayRejectsCoinOutsideConfiguredList(t *testing.T) {
	confirmPaymentComplianceForTest(t)
	oldDB, key, secret := model.DB, setting.NowPaymentsApiKey, setting.NowPaymentsIpnSecret
	oldPrice, oldMin, oldCurrencies := setting.NowPaymentsUnitPrice, setting.NowPaymentsMinTopUp, setting.NowPaymentsPayCurrencies
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() {
		model.DB, setting.NowPaymentsApiKey, setting.NowPaymentsIpnSecret = oldDB, key, secret
		setting.NowPaymentsUnitPrice, setting.NowPaymentsMinTopUp = oldPrice, oldMin
		setting.NowPaymentsPayCurrencies = oldCurrencies
		assert.NoError(t, sqlDB.Close())
	})
	require.NoError(t, db.AutoMigrate(&model.User{}, &model.TopUp{}))
	require.NoError(t, db.Create(&model.User{Id: 42, Username: "now-coin", Group: "default"}).Error)
	model.DB, setting.NowPaymentsApiKey, setting.NowPaymentsIpnSecret = db, "api-key", "test-secret"
	setting.NowPaymentsUnitPrice, setting.NowPaymentsMinTopUp = 1, 1
	setting.NowPaymentsPayCurrencies = []setting.NowPaymentsPayCurrency{{Name: "USDT (BEP-20)", Code: "usdtbsc", Icon: "https://example.com/usdt.png"}}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Set("id", 42)
	c.Set("user_group", "default")
	c.Request = httptest.NewRequest(http.MethodGet, "/api/user/topup/info", nil)
	GetTopUpInfo(c)
	var info struct {
		Data struct {
			Currencies []setting.NowPaymentsPayCurrency `json:"nowpayments_pay_currencies"`
		} `json:"data"`
	}
	require.NoError(t, common.Unmarshal(w.Body.Bytes(), &info))
	assert.Equal(t, setting.NowPaymentsPayCurrencies, info.Data.Currencies)

	for _, body := range []string{`{"amount":10}`, `{"amount":10,"pay_currency":"btc"}`} {
		w = httptest.NewRecorder()
		c, _ = gin.CreateTestContext(w)
		c.Set("id", 42)
		c.Set("user_group", "default")
		c.Request = httptest.NewRequest(http.MethodPost, "/api/user/nowpayments/pay", strings.NewReader(body))
		RequestNowPaymentsPay(c)
		assert.JSONEq(t, `{"message":"error","data":"Unsupported payment method","message_key":"Unsupported payment method"}`, w.Body.String(), body)
	}
	var orders int64
	require.NoError(t, db.Model(&model.TopUp{}).Count(&orders).Error)
	assert.Zero(t, orders)
}

func TestNowPaymentsPayLimitsUnpaidOrdersPerUser(t *testing.T) {
	confirmPaymentComplianceForTest(t)
	oldDB, key, secret := model.DB, setting.NowPaymentsApiKey, setting.NowPaymentsIpnSecret
	oldPrice, oldMin, oldExpire := setting.NowPaymentsUnitPrice, setting.NowPaymentsMinTopUp, setting.NowPaymentsOrderExpireMinutes
	oldCurrencies := setting.NowPaymentsPayCurrencies
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() {
		model.DB, setting.NowPaymentsApiKey, setting.NowPaymentsIpnSecret = oldDB, key, secret
		setting.NowPaymentsUnitPrice, setting.NowPaymentsMinTopUp = oldPrice, oldMin
		setting.NowPaymentsOrderExpireMinutes, setting.NowPaymentsPayCurrencies = oldExpire, oldCurrencies
		assert.NoError(t, sqlDB.Close())
	})
	require.NoError(t, db.AutoMigrate(&model.User{}, &model.TopUp{}))
	require.NoError(t, db.Create(&model.User{Id: 42, Username: "now-limit", Group: "default"}).Error)
	model.DB, setting.NowPaymentsApiKey, setting.NowPaymentsIpnSecret = db, "api-key", "test-secret"
	setting.NowPaymentsUnitPrice, setting.NowPaymentsMinTopUp = 1, 1
	setting.NowPaymentsOrderExpireMinutes, setting.NowPaymentsPayCurrencies = 30, nil
	service.InitHttpClient()

	now := time.Now().Unix()
	for i, minutesAgo := range []int64{1, 10, 29} {
		order := model.TopUp{UserId: 42, TradeNo: fmt.Sprintf("NOWPAY-UNPAID-%d", i), Amount: 10, Money: 10,
			PaymentProvider: model.PaymentProviderNowPayments, PaymentMethod: model.PaymentMethodNowPayments,
			Status: common.TopUpStatusPending, CreateTime: now - minutesAgo*60}
		require.NoError(t, order.Insert())
	}
	// The request context is already canceled, so a request that gets past the
	// limit fails at the invoice call instead of reaching NOWPayments.
	pay := func() map[string]any {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Set("id", 42)
		c.Set("user_group", "default")
		c.Request = httptest.NewRequest(http.MethodPost, "/api/user/nowpayments/pay", strings.NewReader(`{"amount":10}`)).WithContext(ctx)
		RequestNowPaymentsPay(c)
		var body map[string]any
		require.NoError(t, common.Unmarshal(w.Body.Bytes(), &body))
		return body
	}
	countOrders := func() int64 {
		var count int64
		require.NoError(t, db.Model(&model.TopUp{}).Count(&count).Error)
		return count
	}

	body := pay()
	assert.Equal(t, "You already have {{max}} unpaid orders. Finish paying one, or try again once one expires ({{minutes}} minutes after it was created).", body["message_key"])
	assert.Equal(t, map[string]any{"max": float64(3), "minutes": float64(30)}, body["message_params"])
	assert.EqualValues(t, 3, countOrders())

	// Once the oldest order passes the expiry, its slot is free again.
	require.NoError(t, db.Model(&model.TopUp{}).Where("trade_no = ?", "NOWPAY-UNPAID-2").Update("create_time", now-31*60).Error)
	body = pay()
	assert.Equal(t, "Failed to start payment", body["message_key"])
	assert.EqualValues(t, 4, countOrders())
	assert.Equal(t, common.TopUpStatusExpired, model.GetTopUpByTradeNo("NOWPAY-UNPAID-2").Status)
	// The order keeps the currency it was invoiced in.
	var created model.TopUp
	require.NoError(t, db.Where("trade_no NOT LIKE ?", "NOWPAY-UNPAID-%").First(&created).Error)
	assert.Equal(t, "usd", created.Currency)
}

// In tokens display mode an order stores whole units, so the wallet minimum is
// advertised in tokens and an amount between two units is refused instead of
// being charged in full and credited only its whole units.
func TestNowPaymentsTokensModeQuotesWholeUnitsOnly(t *testing.T) {
	confirmPaymentComplianceForTest(t)
	oldDB, key, secret := model.DB, setting.NowPaymentsApiKey, setting.NowPaymentsIpnSecret
	oldPrice, oldMin, oldQuotaPerUnit := setting.NowPaymentsUnitPrice, setting.NowPaymentsMinTopUp, common.QuotaPerUnit
	oldDisplayType, oldAddress := operation_setting.GetGeneralSetting().QuotaDisplayType, operation_setting.PayAddress
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() {
		model.DB, setting.NowPaymentsApiKey, setting.NowPaymentsIpnSecret = oldDB, key, secret
		setting.NowPaymentsUnitPrice, setting.NowPaymentsMinTopUp, common.QuotaPerUnit = oldPrice, oldMin, oldQuotaPerUnit
		operation_setting.GetGeneralSetting().QuotaDisplayType, operation_setting.PayAddress = oldDisplayType, oldAddress
		assert.NoError(t, sqlDB.Close())
	})
	require.NoError(t, db.AutoMigrate(&model.User{}))
	require.NoError(t, db.Create(&model.User{Id: 42, Username: "now-tokens", Group: "default"}).Error)
	model.DB, setting.NowPaymentsApiKey, setting.NowPaymentsIpnSecret = db, "api-key", "test-secret"
	setting.NowPaymentsUnitPrice, setting.NowPaymentsMinTopUp, common.QuotaPerUnit = 1, 1, 500000
	operation_setting.GetGeneralSetting().QuotaDisplayType = operation_setting.QuotaDisplayTypeTokens
	operation_setting.PayAddress = ""

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Set("id", 42)
	c.Set("user_group", "default")
	c.Request = httptest.NewRequest(http.MethodGet, "/api/user/topup/info", nil)
	GetTopUpInfo(c)
	var info struct {
		Data struct {
			Methods []map[string]string `json:"pay_methods"`
			Min     int64               `json:"nowpayments_min_topup"`
		} `json:"data"`
	}
	require.NoError(t, common.Unmarshal(w.Body.Bytes(), &info))
	assert.EqualValues(t, 500000, info.Data.Min)
	require.Len(t, info.Data.Methods, 1)
	assert.Equal(t, "500000", info.Data.Methods[0]["min_topup"])

	testCases := []struct {
		amount int64
		want   string
	}{
		{amount: 1, want: `{"message":"error","data":"Top-up amount cannot be less than 500000","message_key":"Top-up amount cannot be less than {{min}}","message_params":{"min":500000}}`},
		{amount: 750000, want: `{"message":"error","data":"Top-up amount must be a multiple of 500000","message_key":"Top-up amount must be a multiple of {{unit}}","message_params":{"unit":500000}}`},
		{amount: 1000000, want: `{"message":"success","data":"2.00"}`},
	}
	for _, tc := range testCases {
		w = httptest.NewRecorder()
		c, _ = gin.CreateTestContext(w)
		c.Set("id", 42)
		c.Set("user_group", "default")
		c.Request = httptest.NewRequest(http.MethodPost, "/api/user/nowpayments/amount", strings.NewReader(fmt.Sprintf(`{"amount":%d}`, tc.amount)))
		RequestNowPaymentsAmount(c)
		assert.JSONEq(t, tc.want, w.Body.String(), tc.amount)
	}
}

func TestNowPaymentsOrderExpireMinutesStaysWithinTheInvoiceWindow(t *testing.T) {
	for _, value := range []string{"1", "30", "10080"} {
		assert.NoError(t, setting.ValidateNowPaymentsOrderExpireMinutes(value), value)
	}
	for _, value := range []string{"0", "-5", "10081", "1.5", "", "abc"} {
		err := setting.ValidateNowPaymentsOrderExpireMinutes(value)
		var message *common.Message
		require.ErrorAs(t, err, &message, value)
		assert.Equal(t, "Order expiry must be between {{min}} and {{max}} minutes", message.Key, value)
	}
}

func TestEpayWebhookEnabledRequiresTopUpAndWebhookConfig(t *testing.T) {
	confirmPaymentComplianceForTest(t)
	originalPayAddress := operation_setting.PayAddress
	originalEpayID := operation_setting.EpayId
	originalEpayKey := operation_setting.EpayKey
	paymentSetting := operation_setting.GetPaymentSetting()
	originalSignType := paymentSetting.EpaySignType
	originalMerchantPrivateKey := paymentSetting.EpayMerchantPrivateKey
	originalPlatformPublicKey := paymentSetting.EpayPlatformPublicKey
	originalPayMethods := operation_setting.PayMethods
	t.Cleanup(func() {
		operation_setting.PayAddress = originalPayAddress
		operation_setting.EpayId = originalEpayID
		operation_setting.EpayKey = originalEpayKey
		paymentSetting.EpaySignType = originalSignType
		paymentSetting.EpayMerchantPrivateKey = originalMerchantPrivateKey
		paymentSetting.EpayPlatformPublicKey = originalPlatformPublicKey
		operation_setting.PayMethods = originalPayMethods
	})

	operation_setting.PayAddress = "https://pay.example.com"
	operation_setting.EpayId = "epay_id"
	operation_setting.EpayKey = ""
	paymentSetting.EpaySignType = operation_setting.EpaySignTypeMD5
	operation_setting.PayMethods = []map[string]string{{"type": "alipay"}}
	require.False(t, isEpayWebhookEnabled())

	operation_setting.EpayKey = "epay_key"
	require.True(t, isEpayWebhookEnabled())

	operation_setting.PayMethods = nil
	require.False(t, isEpayWebhookEnabled())

	// RSA needs both keys, and the MD5 key no longer counts.
	operation_setting.PayMethods = []map[string]string{{"type": "alipay"}}
	paymentSetting.EpaySignType = operation_setting.EpaySignTypeRSA
	paymentSetting.EpayMerchantPrivateKey = "merchant_private_key"
	paymentSetting.EpayPlatformPublicKey = ""
	require.False(t, isEpayWebhookEnabled())

	paymentSetting.EpayPlatformPublicKey = "platform_public_key"
	operation_setting.EpayKey = ""
	require.True(t, isEpayWebhookEnabled())
}

// epayCallbackCase is one callback sent to every Epay callback endpoint.
type epayCallbackCase struct {
	name         string
	params       map[string]string
	validPending bool
}

// setupEpayCallbackTest configures an Epay gateway and leaves model.DB nil:
// rejected callbacks and valid non-success events must never reach settlement,
// so an accidental attempt to settle fails the test.
func setupEpayCallbackTest(t *testing.T) {
	t.Helper()
	confirmPaymentComplianceForTest(t)
	originalPayAddress := operation_setting.PayAddress
	originalEpayID := operation_setting.EpayId
	originalEpayKey := operation_setting.EpayKey
	paymentSetting := operation_setting.GetPaymentSetting()
	originalSignType := paymentSetting.EpaySignType
	originalMerchantPrivateKey := paymentSetting.EpayMerchantPrivateKey
	originalPlatformPublicKey := paymentSetting.EpayPlatformPublicKey
	originalPayMethods := operation_setting.PayMethods
	originalServerAddress := system_setting.ServerAddress
	originalDB := model.DB
	t.Cleanup(func() {
		operation_setting.PayAddress = originalPayAddress
		operation_setting.EpayId = originalEpayID
		operation_setting.EpayKey = originalEpayKey
		paymentSetting.EpaySignType = originalSignType
		paymentSetting.EpayMerchantPrivateKey = originalMerchantPrivateKey
		paymentSetting.EpayPlatformPublicKey = originalPlatformPublicKey
		operation_setting.PayMethods = originalPayMethods
		system_setting.ServerAddress = originalServerAddress
		model.DB = originalDB
	})
	operation_setting.PayAddress = "https://pay.example.com"
	operation_setting.EpayId = "epay_id"
	operation_setting.PayMethods = []map[string]string{{"type": "alipay"}}
	system_setting.ServerAddress = "https://dashboard.example.com"
	model.DB = nil
}

// assertEpayCallbacksVerifyBeforeSettlement sends each callback to the top-up
// and subscription endpoints by GET and POST. Only a valid pending callback is
// accepted; every other callback is rejected.
func assertEpayCallbacksVerifyBeforeSettlement(t *testing.T, cases []epayCallbackCase) {
	t.Helper()
	endpoints := []struct {
		name             string
		path             string
		handler          gin.HandlerFunc
		status           int
		rejectedBody     string
		pendingBody      string
		rejectedLocation string
		pendingLocation  string
	}{
		{
			name: "topup notify", path: "/api/user/epay/notify", handler: EpayNotify,
			status: http.StatusOK, rejectedBody: "fail", pendingBody: "success",
		},
		{
			name: "subscription notify", path: "/api/subscription/epay/notify", handler: SubscriptionEpayNotify,
			status: http.StatusOK, rejectedBody: "fail", pendingBody: "fail",
		},
		{
			name: "subscription return", path: "/api/subscription/epay/return", handler: SubscriptionEpayReturn,
			status:           http.StatusFound,
			rejectedLocation: "https://dashboard.example.com/wallet?pay=fail",
			pendingLocation:  "https://dashboard.example.com/wallet?pay=pending",
		},
	}
	router := gin.New()
	for _, endpoint := range endpoints {
		router.Any(endpoint.path, endpoint.handler)
	}
	for _, endpoint := range endpoints {
		for _, method := range []string{http.MethodGet, http.MethodPost} {
			for _, tc := range cases {
				t.Run(endpoint.name+"/"+method+"/"+tc.name, func(t *testing.T) {
					params := url.Values{}
					for key, value := range tc.params {
						params.Set(key, value)
					}
					request := httptest.NewRequest(method, endpoint.path+"?"+params.Encode(), nil)
					if method == http.MethodPost {
						request = httptest.NewRequest(method, endpoint.path, strings.NewReader(params.Encode()))
						request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
					}
					recorder := httptest.NewRecorder()
					require.NotPanics(t, func() { router.ServeHTTP(recorder, request) })
					assert.Equal(t, endpoint.status, recorder.Code)
					wantBody, wantLocation := endpoint.rejectedBody, endpoint.rejectedLocation
					if tc.validPending {
						wantBody, wantLocation = endpoint.pendingBody, endpoint.pendingLocation
					}
					if wantBody != "" {
						assert.Equal(t, wantBody, recorder.Body.String())
					}
					assert.Equal(t, wantLocation, recorder.Header().Get("Location"))
				})
			}
		}
	}
}

// newEpayRSAKeyPairForTest returns a throwaway key pair as single-line Base64
// text, the format Epay merchant consoles show.
func newEpayRSAKeyPairForTest(t *testing.T) (string, string) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	privateDER, err := x509.MarshalPKCS8PrivateKey(key)
	require.NoError(t, err)
	publicDER, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	require.NoError(t, err)
	return base64.StdEncoding.EncodeToString(privateDER), base64.StdEncoding.EncodeToString(publicDER)
}

func TestEpayCallbacksVerifyBeforeSettlement(t *testing.T) {
	setupEpayCallbackTest(t)
	paymentSetting := operation_setting.GetPaymentSetting()
	paymentSetting.EpaySignType = operation_setting.EpaySignTypeMD5
	operation_setting.EpayKey = "test-key"
	require.True(t, isEpayWebhookEnabled())

	// Both ambiguous maps below had this same valid signing string in v0.0.4.
	// This must fail because of parameter ambiguity, not a mismatched signature.
	ambiguousSign := epay.MD5String("money=1.00&name=item&out_trade_no=other&out_trade_no=order&pid=epay_id&trade_status=TRADE_SUCCESS&type=alipay", "test-key")
	pendingSign := epay.MD5String("money=1.00&name=item%26other&out_trade_no=order&pid=epay_id&trade_status=WAIT_BUYER_PAY&type=alipay", "test-key")
	rows := []struct {
		name         string
		productName  string
		tradeNo      string
		status       string
		sign         string
		validPending bool
	}{
		{"separator in product name", "item&out_trade_no=other", "order", epay.StatusTradeSuccess, ambiguousSign, false},
		{"separator in order number", "item", "other&out_trade_no=order", epay.StatusTradeSuccess, ambiguousSign, false},
		{"invalid signature", "item", "order", epay.StatusTradeSuccess, "invalid", false},
		{"missing signature", "item", "order", epay.StatusTradeSuccess, "", false},
		{"valid pending with literal percent escape", "item%26other", "order", "WAIT_BUYER_PAY", pendingSign, true},
	}
	cases := make([]epayCallbackCase, 0, len(rows))
	for _, row := range rows {
		params := map[string]string{
			"pid": "epay_id", "type": "alipay", "money": "1.00",
			"name": row.productName, "out_trade_no": row.tradeNo,
			"trade_status": row.status, "sign_type": "MD5",
		}
		if row.sign != "" {
			params["sign"] = row.sign
		}
		cases = append(cases, epayCallbackCase{name: row.name, params: params, validPending: row.validPending})
	}
	assertEpayCallbacksVerifyBeforeSettlement(t, cases)
}

func TestEpayRSAModeSignsOrdersAndVerifiesCallbacks(t *testing.T) {
	setupEpayCallbackTest(t)
	paymentSetting := operation_setting.GetPaymentSetting()
	merchantPrivateKey, merchantPublicKey := newEpayRSAKeyPairForTest(t)
	platformPrivateKey, platformPublicKey := newEpayRSAKeyPairForTest(t)
	paymentSetting.EpaySignType = operation_setting.EpaySignTypeRSA
	// A leftover MD5 key must not be accepted once RSA is selected.
	operation_setting.EpayKey = "test-key"
	paymentSetting.EpayMerchantPrivateKey = merchantPrivateKey
	paymentSetting.EpayPlatformPublicKey = platformPublicKey
	require.True(t, isEpayWebhookEnabled())

	client := GetEpayClient()
	require.NotNil(t, client)
	notifyURL, err := url.Parse("https://dashboard.example.com/api/user/epay/notify")
	require.NoError(t, err)
	returnURL, err := url.Parse("https://dashboard.example.com/usage-logs")
	require.NoError(t, err)
	paymentURL, order, err := client.Purchase(&epay.PurchaseArgs{
		Type: "alipay", ServiceTradeNo: "order", Name: "TUC1", Money: "1.00",
		Device: epay.PC, NotifyUrl: notifyURL, ReturnUrl: returnURL,
	})
	require.NoError(t, err)
	assert.Equal(t, "https://pay.example.com/api/pay/submit", paymentURL)
	assert.Equal(t, epay.SignTypeRSA, order["sign_type"])

	// The platform side holds the merchant public key and signs callbacks with its own private key.
	platform, err := epay.NewClient(&epay.Config{
		PartnerID: "epay_id", SignType: epay.SignTypeRSA,
		MerchantPrivateKey: platformPrivateKey, PlatformPublicKey: merchantPublicKey,
	}, "https://pay.example.com")
	require.NoError(t, err)
	verifiedOrder, err := platform.Verify(order)
	require.NoError(t, err)
	assert.True(t, verifiedOrder.VerifyStatus)

	pending, err := platform.SignParams(map[string]string{
		"type": "alipay", "money": "1.00", "name": "item", "out_trade_no": "order", "trade_status": "WAIT_BUYER_PAY",
	})
	require.NoError(t, err)
	paidFields := map[string]string{
		"type": "alipay", "money": "1.00", "name": "item", "out_trade_no": "order", "trade_status": epay.StatusTradeSuccess,
	}
	paid, err := platform.SignParams(paidFields)
	require.NoError(t, err)
	tampered := maps.Clone(paid)
	tampered["money"] = "100.00"
	merchantSigned, err := client.SignParams(paidFields)
	require.NoError(t, err)
	md5Client, err := epay.NewClient(&epay.Config{PartnerID: "epay_id", Key: "test-key"}, "https://pay.example.com")
	require.NoError(t, err)
	md5Signed, err := md5Client.SignParams(paidFields)
	require.NoError(t, err)
	unsigned := maps.Clone(paid)
	delete(unsigned, "sign")

	assertEpayCallbacksVerifyBeforeSettlement(t, []epayCallbackCase{
		{name: "valid pending signed by platform", params: pending, validPending: true},
		{name: "tampered amount", params: tampered},
		{name: "signed with merchant key", params: merchantSigned},
		{name: "MD5 signature in RSA mode", params: md5Signed},
		{name: "missing signature", params: unsigned},
	})
}

func TestUpdateOptionValidatesEpaySignSettings(t *testing.T) {
	db := setupModelListControllerTestDB(t)
	require.NoError(t, db.AutoMigrate(&model.Option{}))
	originalOptionMap := common.OptionMap
	paymentSetting := operation_setting.GetPaymentSetting()
	originalSignType := paymentSetting.EpaySignType
	originalMerchantPrivateKey := paymentSetting.EpayMerchantPrivateKey
	originalPlatformPublicKey := paymentSetting.EpayPlatformPublicKey
	t.Cleanup(func() {
		common.OptionMap = originalOptionMap
		paymentSetting.EpaySignType = originalSignType
		paymentSetting.EpayMerchantPrivateKey = originalMerchantPrivateKey
		paymentSetting.EpayPlatformPublicKey = originalPlatformPublicKey
	})
	// A site upgraded from an MD5-only release has no saved RSA settings.
	common.OptionMap = map[string]string{
		operation_setting.EpaySignTypeOptionKey:           operation_setting.EpaySignTypeMD5,
		operation_setting.EpayMerchantPrivateKeyOptionKey: "",
		operation_setting.EpayPlatformPublicKeyOptionKey:  "",
	}
	paymentSetting.EpaySignType = operation_setting.EpaySignTypeMD5
	paymentSetting.EpayMerchantPrivateKey = ""
	paymentSetting.EpayPlatformPublicKey = ""
	signTypeKey := operation_setting.EpaySignTypeOptionKey
	privateKeyKey := operation_setting.EpayMerchantPrivateKeyOptionKey
	publicKeyKey := operation_setting.EpayPlatformPublicKeyOptionKey
	merchantPrivateKey, _ := newEpayRSAKeyPairForTest(t)
	_, platformPublicKey := newEpayRSAKeyPairForTest(t)
	const privateKeyError = "The Epay merchant private key is missing or invalid"
	const publicKeyError = "The Epay platform public key is missing or invalid"

	steps := []struct {
		name      string
		key       string
		value     string
		wantError string
	}{
		{"unknown signature type", signTypeKey, "SHA1", "Epay signature type must be MD5 or RSA"},
		{"RSA before keys are saved", signTypeKey, "RSA", privateKeyError},
		{"malformed private key", privateKeyKey, "not a key", privateKeyError},
		{"public key in the private key field", privateKeyKey, platformPublicKey, privateKeyError},
		{"save private key", privateKeyKey, merchantPrivateKey, ""},
		{"RSA before the public key is saved", signTypeKey, "RSA", publicKeyError},
		{"private key in the public key field", publicKeyKey, merchantPrivateKey, publicKeyError},
		{"save public key", publicKeyKey, platformPublicKey, ""},
		{"switch to RSA", signTypeKey, "RSA", ""},
		{"clear private key while RSA is active", privateKeyKey, "", privateKeyError},
		{"switch back to MD5", signTypeKey, "MD5", ""},
	}
	for _, step := range steps {
		err := model.UpdateOption(step.key, step.value)
		if step.wantError == "" {
			require.NoError(t, err, step.name)
			continue
		}
		require.Error(t, err, step.name)
		assert.Equal(t, step.wantError, err.Error(), step.name)
	}
	assert.Equal(t, operation_setting.EpaySignTypeMD5, paymentSetting.EpaySignType)
	assert.Equal(t, merchantPrivateKey, paymentSetting.EpayMerchantPrivateKey)
	assert.Equal(t, platformPublicKey, paymentSetting.EpayPlatformPublicKey)

	// The private key is never sent back to the settings page; the public key may be.
	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = httptest.NewRequest(http.MethodGet, "/api/option/", nil)
	GetOptions(context)
	var response struct {
		Success bool           `json:"success"`
		Data    []model.Option `json:"data"`
	}
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response))
	require.True(t, response.Success)
	returned := make(map[string]string, len(response.Data))
	for _, option := range response.Data {
		returned[option.Key] = option.Value
	}
	assert.Equal(t, operation_setting.EpaySignTypeMD5, returned[signTypeKey])
	assert.Equal(t, platformPublicKey, returned[publicKeyKey])
	assert.NotContains(t, returned, privateKeyKey)
}
