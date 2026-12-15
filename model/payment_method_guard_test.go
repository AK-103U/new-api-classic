package model

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

func insertUserForPaymentGuardTest(t *testing.T, id int, quota int) *User {
	t.Helper()
	user := &User{
		Id:       id,
		Username: "payment_guard_user",
		Status:   common.UserStatusEnabled,
		Quota:    quota,
	}
	require.NoError(t, DB.Create(user).Error)
	return user
}

func insertSubscriptionPlanForPaymentGuardTest(t *testing.T, id int) *SubscriptionPlan {
	t.Helper()
	plan := &SubscriptionPlan{
		Id:            id,
		Title:         "Guard Plan",
		PriceAmount:   9.99,
		Currency:      "USD",
		DurationUnit:  SubscriptionDurationMonth,
		DurationValue: 1,
		Enabled:       true,
		TotalAmount:   1000,
	}
	require.NoError(t, DB.Create(plan).Error)
	return plan
}

func insertSubscriptionOrderForPaymentGuardTest(t *testing.T, tradeNo string, userID int, planID int, paymentProvider string) {
	t.Helper()
	order := &SubscriptionOrder{
		UserId:          userID,
		PlanId:          planID,
		Money:           9.99,
		TradeNo:         tradeNo,
		PaymentMethod:   paymentProvider,
		PaymentProvider: paymentProvider,
		Status:          common.TopUpStatusPending,
		CreateTime:      time.Now().Unix(),
	}
	require.NoError(t, order.Insert())
}

func insertTopUpForPaymentGuardTest(t *testing.T, tradeNo string, userID int, paymentProvider string) {
	t.Helper()
	topUp := &TopUp{
		UserId:          userID,
		Amount:          2,
		Money:           9.99,
		TradeNo:         tradeNo,
		PaymentMethod:   paymentProvider,
		PaymentProvider: paymentProvider,
		Status:          common.TopUpStatusPending,
		CreateTime:      time.Now().Unix(),
	}
	require.NoError(t, topUp.Insert())
}

func getTopUpStatusForPaymentGuardTest(t *testing.T, tradeNo string) string {
	t.Helper()
	topUp := GetTopUpByTradeNo(tradeNo)
	require.NotNil(t, topUp)
	return topUp.Status
}

func countUserSubscriptionsForPaymentGuardTest(t *testing.T, userID int) int64 {
	t.Helper()
	var count int64
	require.NoError(t, DB.Model(&UserSubscription{}).Where("user_id = ?", userID).Count(&count).Error)
	return count
}

func getUserQuotaForPaymentGuardTest(t *testing.T, userID int) int {
	t.Helper()
	var user User
	require.NoError(t, DB.Select("quota").Where("id = ?", userID).First(&user).Error)
	return user.Quota
}

func TestRechargeWaffoPancake_RejectsMismatchedPaymentMethod(t *testing.T) {
	truncateTables(t)

	insertUserForPaymentGuardTest(t, 101, 0)
	insertTopUpForPaymentGuardTest(t, "waffo-pancake-guard", 101, PaymentProviderStripe)

	err := RechargeWaffoPancake("waffo-pancake-guard")
	require.Error(t, err)

	topUp := GetTopUpByTradeNo("waffo-pancake-guard")
	require.NotNil(t, topUp)
	assert.Equal(t, common.TopUpStatusPending, topUp.Status)
	assert.Equal(t, 0, getUserQuotaForPaymentGuardTest(t, 101))
}

func TestUpdatePendingTopUpStatus_RejectsMismatchedPaymentProvider(t *testing.T) {
	testCases := []struct {
		name                    string
		tradeNo                 string
		storedPaymentProvider   string
		expectedPaymentProvider string
		targetStatus            string
	}{
		{
			name:                    "stripe expire",
			tradeNo:                 "stripe-expire-guard",
			storedPaymentProvider:   PaymentProviderCreem,
			expectedPaymentProvider: PaymentProviderStripe,
			targetStatus:            common.TopUpStatusExpired,
		},
		{
			name:                    "waffo failed",
			tradeNo:                 "waffo-failed-guard",
			storedPaymentProvider:   PaymentProviderStripe,
			expectedPaymentProvider: PaymentProviderWaffo,
			targetStatus:            common.TopUpStatusFailed,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			truncateTables(t)
			insertUserForPaymentGuardTest(t, 150, 0)
			insertTopUpForPaymentGuardTest(t, tc.tradeNo, 150, tc.storedPaymentProvider)

			err := UpdatePendingTopUpStatus(tc.tradeNo, tc.expectedPaymentProvider, tc.targetStatus)
			require.ErrorIs(t, err, ErrPaymentMethodMismatch)
			assert.Equal(t, common.TopUpStatusPending, getTopUpStatusForPaymentGuardTest(t, tc.tradeNo))
		})
	}
}

func TestCompleteSubscriptionOrder_RejectsMismatchedPaymentProvider(t *testing.T) {
	truncateTables(t)

	insertUserForPaymentGuardTest(t, 202, 0)
	plan := insertSubscriptionPlanForPaymentGuardTest(t, 301)
	insertSubscriptionOrderForPaymentGuardTest(t, "sub-guard-order", 202, plan.Id, PaymentProviderStripe)

	err := CompleteSubscriptionOrder("sub-guard-order", `{"provider":"epay"}`, PaymentProviderEpay, "alipay")
	require.ErrorIs(t, err, ErrPaymentMethodMismatch)

	order := GetSubscriptionOrderByTradeNo("sub-guard-order")
	require.NotNil(t, order)
	assert.Equal(t, common.TopUpStatusPending, order.Status)
	assert.Zero(t, countUserSubscriptionsForPaymentGuardTest(t, 202))

	topUp := GetTopUpByTradeNo("sub-guard-order")
	assert.Nil(t, topUp)
}

func TestExpireSubscriptionOrder_RejectsMismatchedPaymentProvider(t *testing.T) {
	truncateTables(t)

	insertUserForPaymentGuardTest(t, 303, 0)
	plan := insertSubscriptionPlanForPaymentGuardTest(t, 401)
	insertSubscriptionOrderForPaymentGuardTest(t, "sub-expire-guard", 303, plan.Id, PaymentProviderStripe)

	err := ExpireSubscriptionOrder("sub-expire-guard", PaymentProviderCreem)
	require.ErrorIs(t, err, ErrPaymentMethodMismatch)

	order := GetSubscriptionOrderByTradeNo("sub-expire-guard")
	require.NotNil(t, order)
	assert.Equal(t, common.TopUpStatusPending, order.Status)
}

func createEpayTestOrder(t *testing.T, userId int, tradeNo string, provider string, status string) TopUp {
	t.Helper()
	topUp := TopUp{
		UserId:          userId,
		Amount:          2,
		Money:           10.0,
		TradeNo:         tradeNo,
		PaymentMethod:   "alipay",
		PaymentProvider: provider,
		CreateTime:      common.GetTimestamp(),
		Status:          status,
	}
	require.NoError(t, DB.Create(&topUp).Error)
	return topUp
}

func TestRechargeEpayCreditsQuotaExactlyOnce(t *testing.T) {
	truncateTables(t)

	oldQuotaPerUnit := common.QuotaPerUnit
	common.QuotaPerUnit = 500000
	t.Cleanup(func() { common.QuotaPerUnit = oldQuotaPerUnit })

	user := insertUserForPaymentGuardTest(t, 501, 0)
	order := createEpayTestOrder(t, user.Id, "EPAYTESTONCE", PaymentProviderEpay, common.TopUpStatusPending)

	alreadyDone, err := RechargeEpay(order.TradeNo, "alipay", "127.0.0.1")
	require.NoError(t, err)
	assert.False(t, alreadyDone)
	assert.Equal(t, 2*500000, getUserQuotaForPaymentGuardTest(t, user.Id))

	reloaded := GetTopUpByTradeNo(order.TradeNo)
	require.NotNil(t, reloaded)
	assert.Equal(t, common.TopUpStatusSuccess, reloaded.Status)
	assert.NotZero(t, reloaded.CompleteTime)

	alreadyDone, err = RechargeEpay(order.TradeNo, "alipay", "127.0.0.1")
	require.NoError(t, err)
	assert.True(t, alreadyDone)
	assert.Equal(t, 2*500000, getUserQuotaForPaymentGuardTest(t, user.Id))
}

func TestRechargeEpayKeepsRedisAndDatabaseCreditInSync(t *testing.T) {
	truncateTables(t)
	useUserCacheMiniRedis(t)

	oldQuotaPerUnit := common.QuotaPerUnit
	common.QuotaPerUnit = 5
	t.Cleanup(func() { common.QuotaPerUnit = oldQuotaPerUnit })

	user := insertUserForPaymentGuardTest(t, 502, 7)
	require.NoError(t, populateUserCache(*user))
	order := createEpayTestOrder(t, user.Id, "EPAYTESTREDISSYNC", PaymentProviderEpay, common.TopUpStatusPending)

	alreadyDone, err := RechargeEpay(order.TradeNo, "alipay", "127.0.0.1")
	require.NoError(t, err)
	assert.False(t, alreadyDone)
	assert.Equal(t, 17, getUserQuotaForPaymentGuardTest(t, user.Id))
	cached, err := cacheGetUserBase(user.Id)
	require.NoError(t, err)
	assert.Equal(t, 17, cached.Quota)

	alreadyDone, err = RechargeEpay(order.TradeNo, "alipay", "127.0.0.1")
	require.NoError(t, err)
	assert.True(t, alreadyDone)
	cached, err = cacheGetUserBase(user.Id)
	require.NoError(t, err)
	assert.Equal(t, 17, cached.Quota)
}

func TestRechargeEpayUpdatesPaymentMethodToActual(t *testing.T) {
	truncateTables(t)

	oldQuotaPerUnit := common.QuotaPerUnit
	common.QuotaPerUnit = 500000
	t.Cleanup(func() { common.QuotaPerUnit = oldQuotaPerUnit })

	user := insertUserForPaymentGuardTest(t, 503, 0)
	order := createEpayTestOrder(t, user.Id, "EPAYTESTMETHOD", PaymentProviderEpay, common.TopUpStatusPending)

	alreadyDone, err := RechargeEpay(order.TradeNo, "wxpay", "127.0.0.1")
	require.NoError(t, err)
	assert.False(t, alreadyDone)

	reloaded := GetTopUpByTradeNo(order.TradeNo)
	require.NotNil(t, reloaded)
	assert.Equal(t, "wxpay", reloaded.PaymentMethod)
	assert.Equal(t, 2*500000, getUserQuotaForPaymentGuardTest(t, user.Id))
}

func TestRechargeEpayRejectsForeignAndNonPendingOrders(t *testing.T) {
	truncateTables(t)

	oldQuotaPerUnit := common.QuotaPerUnit
	common.QuotaPerUnit = 500000
	t.Cleanup(func() { common.QuotaPerUnit = oldQuotaPerUnit })

	user := insertUserForPaymentGuardTest(t, 504, 7)

	t.Run("order from another payment provider", func(t *testing.T) {
		order := createEpayTestOrder(t, user.Id, "EPAYTESTSTRIPE", PaymentProviderStripe, common.TopUpStatusPending)
		_, err := RechargeEpay(order.TradeNo, "alipay", "127.0.0.1")
		assert.ErrorIs(t, err, ErrPaymentMethodMismatch)
		assert.Equal(t, 7, getUserQuotaForPaymentGuardTest(t, user.Id))
	})

	t.Run("order that is not pending", func(t *testing.T) {
		order := createEpayTestOrder(t, user.Id, "EPAYTESTEXPIRED", PaymentProviderEpay, common.TopUpStatusExpired)
		_, err := RechargeEpay(order.TradeNo, "alipay", "127.0.0.1")
		assert.ErrorIs(t, err, ErrTopUpStatusInvalid)
		assert.Equal(t, 7, getUserQuotaForPaymentGuardTest(t, user.Id))
	})

	t.Run("missing order", func(t *testing.T) {
		_, err := RechargeEpay("EPAYTESTMISSING", "alipay", "127.0.0.1")
		assert.ErrorIs(t, err, ErrTopUpNotFound)
	})
}

func TestRechargeEpayRejectsQuotaOverflowBeforeCompletingOrder(t *testing.T) {
	truncateTables(t)

	oldQuotaPerUnit := common.QuotaPerUnit
	common.QuotaPerUnit = float64(common.MaxWalletQuota + 1)
	t.Cleanup(func() { common.QuotaPerUnit = oldQuotaPerUnit })

	user := insertUserForPaymentGuardTest(t, 505, 3)
	order := createEpayTestOrder(t, user.Id, "EPAYTESTOVERFLOW", PaymentProviderEpay, common.TopUpStatusPending)

	_, err := RechargeEpay(order.TradeNo, "alipay", "127.0.0.1")
	require.Error(t, err)
	assert.Equal(t, 3, getUserQuotaForPaymentGuardTest(t, user.Id))
	assert.Equal(t, common.TopUpStatusPending, getTopUpStatusForPaymentGuardTest(t, order.TradeNo))
}

func TestRechargeEpayEnforcesFinalWalletQuotaLimit(t *testing.T) {
	oldQuotaPerUnit := common.QuotaPerUnit
	common.QuotaPerUnit = 500000
	t.Cleanup(func() { common.QuotaPerUnit = oldQuotaPerUnit })

	testCases := []struct {
		name         string
		currentQuota int
		wantErr      bool
		wantQuota    int
		wantStatus   string
	}{
		{
			name:         "allows exact highest representable wallet balance",
			currentQuota: common.MaxWalletQuota - 1_000_000,
			wantQuota:    common.MaxWalletQuota,
			wantStatus:   common.TopUpStatusSuccess,
		},
		{
			name:         "rejects balance above wallet quota domain",
			currentQuota: common.MaxWalletQuota - 999_999,
			wantErr:      true,
			wantQuota:    common.MaxWalletQuota - 999_999,
			wantStatus:   common.TopUpStatusPending,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			truncateTables(t)
			user := insertUserForPaymentGuardTest(t, 506, tc.currentQuota)
			order := createEpayTestOrder(t, user.Id, "EPAYTESTWALLETLIMIT", PaymentProviderEpay, common.TopUpStatusPending)

			_, err := RechargeEpay(order.TradeNo, "alipay", "127.0.0.1")
			if tc.wantErr {
				require.ErrorIs(t, err, ErrTopUpQuotaLimitExceeded)
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, tc.wantQuota, getUserQuotaForPaymentGuardTest(t, user.Id))
			assert.Equal(t, tc.wantStatus, getTopUpStatusForPaymentGuardTest(t, order.TradeNo))
		})
	}
}

func TestRechargeNowPaymentsCreditsMatchingPriceExactlyOnce(t *testing.T) {
	truncateTables(t)

	oldQuotaPerUnit := common.QuotaPerUnit
	common.QuotaPerUnit = 500000
	t.Cleanup(func() { common.QuotaPerUnit = oldQuotaPerUnit })

	user := insertUserForPaymentGuardTest(t, 601, 0)
	insertTopUpForPaymentGuardTest(t, "NOWPAY-ONCE", user.Id, PaymentProviderNowPayments)

	// NOWPayments reports the invoice price without trailing zeros.
	alreadyDone, err := RechargeNowPayments("NOWPAY-ONCE", "9.990", "usd", "127.0.0.1")
	require.NoError(t, err)
	assert.False(t, alreadyDone)
	assert.Equal(t, common.TopUpStatusSuccess, getTopUpStatusForPaymentGuardTest(t, "NOWPAY-ONCE"))
	assert.Equal(t, 2*500000, getUserQuotaForPaymentGuardTest(t, user.Id))

	alreadyDone, err = RechargeNowPayments("NOWPAY-ONCE", "9.99", "usd", "127.0.0.1")
	require.NoError(t, err)
	assert.True(t, alreadyDone)
	assert.Equal(t, 2*500000, getUserQuotaForPaymentGuardTest(t, user.Id))
}

func TestRechargeNowPaymentsLeavesOrderPendingOnRejectedCallback(t *testing.T) {
	testCases := []struct {
		name            string
		paymentProvider string
		priceAmount     string
		priceCurrency   string
		wantErr         error
	}{
		{name: "price below the order price", paymentProvider: PaymentProviderNowPayments, priceAmount: "9.98", priceCurrency: "usd", wantErr: ErrTopUpAmountMismatch},
		{name: "price missing", paymentProvider: PaymentProviderNowPayments, priceAmount: "", priceCurrency: "usd", wantErr: ErrTopUpAmountMismatch},
		{name: "price in another currency", paymentProvider: PaymentProviderNowPayments, priceAmount: "9.99", priceCurrency: "eur", wantErr: ErrTopUpAmountMismatch},
		{name: "order from another gateway", paymentProvider: PaymentProviderStripe, priceAmount: "9.99", priceCurrency: "usd", wantErr: ErrPaymentMethodMismatch},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			truncateTables(t)
			user := insertUserForPaymentGuardTest(t, 602, 0)
			insertTopUpForPaymentGuardTest(t, "NOWPAY-REJECT", user.Id, tc.paymentProvider)

			alreadyDone, err := RechargeNowPayments("NOWPAY-REJECT", tc.priceAmount, tc.priceCurrency, "127.0.0.1")
			require.ErrorIs(t, err, tc.wantErr)
			assert.False(t, alreadyDone)
			assert.Equal(t, common.TopUpStatusPending, getTopUpStatusForPaymentGuardTest(t, "NOWPAY-REJECT"))
			assert.Zero(t, getUserQuotaForPaymentGuardTest(t, user.Id))
		})
	}
}

func TestInsertTopUpWithinUnpaidLimitOnlyExpiresStaleOrdersOfThatUserAndProvider(t *testing.T) {
	truncateTables(t)
	now := time.Now().Unix()
	expireBefore := now - 30*60
	insertUserForPaymentGuardTest(t, 603, 0)
	insertOrder := func(tradeNo string, userID int, provider string, status string, createTime int64) {
		topUp := &TopUp{UserId: userID, Amount: 2, Money: 9.99, TradeNo: tradeNo, PaymentMethod: provider,
			PaymentProvider: provider, Status: status, CreateTime: createTime}
		require.NoError(t, topUp.Insert())
	}
	insertOrder("NOWPAY-RECENT-A", 603, PaymentProviderNowPayments, common.TopUpStatusPending, now)
	insertOrder("NOWPAY-RECENT-B", 603, PaymentProviderNowPayments, common.TopUpStatusPending, expireBefore)
	insertOrder("NOWPAY-STALE", 603, PaymentProviderNowPayments, common.TopUpStatusPending, expireBefore-1)
	insertOrder("NOWPAY-PAID", 603, PaymentProviderNowPayments, common.TopUpStatusSuccess, expireBefore-1)
	insertOrder("NOWPAY-OTHER-USER", 604, PaymentProviderNowPayments, common.TopUpStatusPending, expireBefore-1)
	insertOrder("EPAY-STALE", 603, PaymentProviderEpay, common.TopUpStatusPending, expireBefore-1)
	newOrder := func(tradeNo string) *TopUp {
		return &TopUp{UserId: 603, Amount: 2, Money: 9.99, TradeNo: tradeNo, PaymentMethod: PaymentMethodNowPayments,
			PaymentProvider: PaymentProviderNowPayments, Status: common.TopUpStatusPending, CreateTime: now}
	}

	unpaid, err := InsertTopUpWithinUnpaidLimit(newOrder("NOWPAY-NEW"), expireBefore, 3)
	require.NoError(t, err)
	assert.EqualValues(t, 2, unpaid)
	for tradeNo, want := range map[string]string{
		"NOWPAY-RECENT-A":   common.TopUpStatusPending,
		"NOWPAY-RECENT-B":   common.TopUpStatusPending,
		"NOWPAY-NEW":        common.TopUpStatusPending,
		"NOWPAY-STALE":      common.TopUpStatusExpired,
		"NOWPAY-PAID":       common.TopUpStatusSuccess,
		"NOWPAY-OTHER-USER": common.TopUpStatusPending,
		"EPAY-STALE":        common.TopUpStatusPending,
	} {
		assert.Equal(t, want, getTopUpStatusForPaymentGuardTest(t, tradeNo), tradeNo)
	}

	unpaid, err = InsertTopUpWithinUnpaidLimit(newOrder("NOWPAY-OVER"), expireBefore, 3)
	require.ErrorIs(t, err, ErrTooManyUnpaidTopUps)
	assert.EqualValues(t, 3, unpaid)
	assert.Nil(t, GetTopUpByTradeNo("NOWPAY-OVER"))
}

// The order keeps the currency it was invoiced in, so changing the configured
// currency does not strand invoices issued before the change.
func TestRechargeNowPaymentsComparesTheCurrencyTheOrderWasInvoicedIn(t *testing.T) {
	truncateTables(t)
	oldQuotaPerUnit, oldCurrency := common.QuotaPerUnit, setting.NowPaymentsPriceCurrency
	common.QuotaPerUnit = 500000
	t.Cleanup(func() { common.QuotaPerUnit, setting.NowPaymentsPriceCurrency = oldQuotaPerUnit, oldCurrency })
	user := insertUserForPaymentGuardTest(t, 607, 0)
	insertTopUpForPaymentGuardTest(t, "NOWPAY-USD", user.Id, PaymentProviderNowPayments)
	insertTopUpForPaymentGuardTest(t, "NOWPAY-LEGACY", user.Id, PaymentProviderNowPayments)
	require.NoError(t, DB.Model(&TopUp{}).Where("trade_no = ?", "NOWPAY-USD").Update("currency", "usd").Error)
	setting.NowPaymentsPriceCurrency = "eur"

	_, err := RechargeNowPayments("NOWPAY-USD", "9.99", "eur", "127.0.0.1")
	require.ErrorIs(t, err, ErrTopUpAmountMismatch)
	alreadyDone, err := RechargeNowPayments("NOWPAY-USD", "9.99", "USD", "127.0.0.1")
	require.NoError(t, err)
	assert.False(t, alreadyDone)
	assert.Equal(t, common.TopUpStatusSuccess, getTopUpStatusForPaymentGuardTest(t, "NOWPAY-USD"))

	// An order created before the currency was stored uses the configured one.
	_, err = RechargeNowPayments("NOWPAY-LEGACY", "9.99", "usd", "127.0.0.1")
	require.ErrorIs(t, err, ErrTopUpAmountMismatch)
	_, err = RechargeNowPayments("NOWPAY-LEGACY", "9.99", "eur", "127.0.0.1")
	require.NoError(t, err)
	assert.Equal(t, 2*2*500000, getUserQuotaForPaymentGuardTest(t, user.Id))
}

func TestRechargeNowPaymentsSettlesLatePaymentOnLocallyExpiredOrder(t *testing.T) {
	truncateTables(t)
	oldQuotaPerUnit := common.QuotaPerUnit
	common.QuotaPerUnit = 500000
	t.Cleanup(func() { common.QuotaPerUnit = oldQuotaPerUnit })
	user := insertUserForPaymentGuardTest(t, 605, 0)
	insertTopUpForPaymentGuardTest(t, "NOWPAY-LATE", user.Id, PaymentProviderNowPayments)
	insertTopUpForPaymentGuardTest(t, "NOWPAY-FAILED", user.Id, PaymentProviderNowPayments)
	require.NoError(t, DB.Model(&TopUp{}).Where("trade_no = ?", "NOWPAY-LATE").Update("status", common.TopUpStatusExpired).Error)
	require.NoError(t, DB.Model(&TopUp{}).Where("trade_no = ?", "NOWPAY-FAILED").Update("status", common.TopUpStatusFailed).Error)

	alreadyDone, err := RechargeNowPayments("NOWPAY-LATE", "9.99", "usd", "127.0.0.1")
	require.NoError(t, err)
	assert.False(t, alreadyDone)
	assert.Equal(t, common.TopUpStatusSuccess, getTopUpStatusForPaymentGuardTest(t, "NOWPAY-LATE"))
	assert.Equal(t, 2*500000, getUserQuotaForPaymentGuardTest(t, user.Id))

	// An order whose invoice was never created stays closed.
	_, err = RechargeNowPayments("NOWPAY-FAILED", "9.99", "usd", "127.0.0.1")
	require.ErrorIs(t, err, ErrTopUpStatusInvalid)
	assert.Equal(t, 2*500000, getUserQuotaForPaymentGuardTest(t, user.Id))
}

func TestManualCompleteTopUpAcceptsExpiredOrderOnlyForNowPayments(t *testing.T) {
	truncateTables(t)
	oldQuotaPerUnit := common.QuotaPerUnit
	common.QuotaPerUnit = 500000
	t.Cleanup(func() { common.QuotaPerUnit = oldQuotaPerUnit })
	user := insertUserForPaymentGuardTest(t, 606, 0)
	insertTopUpForPaymentGuardTest(t, "NOWPAY-EXPIRED", user.Id, PaymentProviderNowPayments)
	insertTopUpForPaymentGuardTest(t, "STRIPE-EXPIRED", user.Id, PaymentProviderStripe)
	require.NoError(t, DB.Model(&TopUp{}).Where("trade_no IN ?", []string{"NOWPAY-EXPIRED", "STRIPE-EXPIRED"}).
		Update("status", common.TopUpStatusExpired).Error)

	require.NoError(t, ManualCompleteTopUp("NOWPAY-EXPIRED", "127.0.0.1"))
	assert.Equal(t, common.TopUpStatusSuccess, getTopUpStatusForPaymentGuardTest(t, "NOWPAY-EXPIRED"))
	assert.Equal(t, 2*500000, getUserQuotaForPaymentGuardTest(t, user.Id))

	// Completing it again changes nothing and records no second top-up log.
	countTopUpLogs := func() int64 {
		var count int64
		require.NoError(t, LOG_DB.Model(&Log{}).Where("type = ?", LogTypeTopup).Count(&count).Error)
		return count
	}
	logs := countTopUpLogs()
	require.EqualValues(t, 1, logs)
	require.NoError(t, ManualCompleteTopUp("NOWPAY-EXPIRED", "127.0.0.1"))
	assert.Equal(t, logs, countTopUpLogs())
	assert.Equal(t, 2*500000, getUserQuotaForPaymentGuardTest(t, user.Id))

	err := ManualCompleteTopUp("STRIPE-EXPIRED", "127.0.0.1")
	var message *common.Message
	require.ErrorAs(t, err, &message)
	assert.Equal(t, "Order is not pending payment and cannot be completed", message.Key)
	assert.Equal(t, common.TopUpStatusExpired, getTopUpStatusForPaymentGuardTest(t, "STRIPE-EXPIRED"))
	assert.Equal(t, 2*500000, getUserQuotaForPaymentGuardTest(t, user.Id))
}

// nowPaymentsMatrixTopUpBeforeCurrency is the top_ups schema of the release
// before TopUp.Currency, used to test the upgrade migration.
type nowPaymentsMatrixTopUpBeforeCurrency struct {
	Id              int     `json:"id"`
	UserId          int     `json:"user_id" gorm:"index"`
	Amount          int64   `json:"amount"`
	Money           float64 `json:"money"`
	TradeNo         string  `json:"trade_no" gorm:"unique;type:varchar(255);index"`
	PaymentMethod   string  `json:"payment_method" gorm:"type:varchar(50)"`
	PaymentProvider string  `json:"payment_provider" gorm:"type:varchar(50);default:''"`
	CreateTime      int64   `json:"create_time"`
	CompleteTime    int64   `json:"complete_time"`
	Status          string  `json:"status"`
}

func (nowPaymentsMatrixTopUpBeforeCurrency) TableName() string {
	return "nowpay_matrix_top_ups"
}

// TestNowPaymentsTopUpDatabaseMatrix verifies the TopUp.Currency migration,
// the unpaid order limit under concurrent requests, and settlement by the
// stored currency on every supported database.
func TestNowPaymentsTopUpDatabaseMatrix(t *testing.T) {
	for _, dialect := range []string{"sqlite", "mysql", "postgres"} {
		t.Run(dialect, func(t *testing.T) {
			var driver gorm.Dialector
			switch dialect {
			case "sqlite":
				driver = sqlite.Open(":memory:")
			case "mysql":
				dsn := os.Getenv("TEST_MYSQL_DSN")
				if dsn == "" {
					t.Skip("TEST_MYSQL_DSN is not configured")
				}
				driver = mysql.Open(dsn)
			case "postgres":
				dsn := os.Getenv("TEST_POSTGRES_DSN")
				if dsn == "" {
					t.Skip("TEST_POSTGRES_DSN is not configured")
				}
				driver = postgres.New(postgres.Config{DSN: dsn, PreferSimpleProtocol: true})
			}
			db, err := gorm.Open(driver, &gorm.Config{NamingStrategy: schema.NamingStrategy{TablePrefix: "nowpay_matrix_"}})
			require.NoError(t, err)
			sqlDB, err := db.DB()
			require.NoError(t, err)
			if dialect == "sqlite" {
				// Every connection to :memory: opens a separate database.
				sqlDB.SetMaxOpenConns(1)
			}
			previousDB, previousLogDB, previousType := DB, LOG_DB, common.MainDatabaseType()
			previousQuotaPerUnit, previousCurrency := common.QuotaPerUnit, setting.NowPaymentsPriceCurrency
			DB, LOG_DB = db, db
			common.SetMainDatabaseType(common.DatabaseType(dialect))
			initCol()
			common.QuotaPerUnit, setting.NowPaymentsPriceCurrency = 500000, "usd"
			t.Cleanup(func() {
				assert.NoError(t, db.Migrator().DropTable(&TopUp{}, &User{}, &Log{}))
				DB, LOG_DB = previousDB, previousLogDB
				common.SetMainDatabaseType(previousType)
				initCol()
				common.QuotaPerUnit, setting.NowPaymentsPriceCurrency = previousQuotaPerUnit, previousCurrency
				assert.NoError(t, sqlDB.Close())
			})
			versionSQL := "SELECT version()"
			if dialect == "sqlite" {
				versionSQL = "SELECT sqlite_version()"
			}
			var version string
			require.NoError(t, db.Raw(versionSQL).Scan(&version).Error)
			t.Logf("database version: %s", version)
			require.NoError(t, db.Migrator().DropTable(&TopUp{}, &User{}, &Log{}))

			// Fresh database: migrating twice is a no-op the second time.
			var executed []string
			require.NoError(t, db.Callback().Raw().After("gorm:raw").Register("nowpay_matrix:record", func(tx *gorm.DB) {
				executed = append(executed, tx.Statement.SQL.String())
			}))
			require.NoError(t, db.AutoMigrate(&TopUp{}))
			require.NotEmpty(t, executed)
			executed = nil
			require.NoError(t, db.AutoMigrate(&TopUp{}))
			assert.Empty(t, executed)
			assert.True(t, db.Migrator().HasColumn(&TopUp{}, "currency"))
			require.NoError(t, db.Migrator().DropTable(&TopUp{}))

			// Upgrade: the column is added once, existing rows and the unique
			// trade number survive.
			now := time.Now().Unix()
			require.NoError(t, db.AutoMigrate(&nowPaymentsMatrixTopUpBeforeCurrency{}))
			legacy := nowPaymentsMatrixTopUpBeforeCurrency{UserId: 1, Amount: 2, Money: 9.99, TradeNo: "NOWPAY-LEGACY",
				PaymentMethod: PaymentMethodNowPayments, PaymentProvider: PaymentProviderNowPayments,
				Status: common.TopUpStatusPending, CreateTime: now}
			require.NoError(t, db.Create(&legacy).Error)
			executed = nil
			require.NoError(t, db.AutoMigrate(&TopUp{}))
			require.Len(t, executed, 1)
			assert.Contains(t, strings.ToLower(executed[0]), "add")
			assert.Contains(t, executed[0], "currency")
			executed = nil
			require.NoError(t, db.AutoMigrate(&TopUp{}))
			assert.Empty(t, executed)
			require.NoError(t, db.Callback().Raw().Remove("nowpay_matrix:record"))
			upgraded := GetTopUpByTradeNo("NOWPAY-LEGACY")
			require.NotNil(t, upgraded)
			assert.Equal(t, TopUp{Id: legacy.Id, UserId: 1, Amount: 2, Money: 9.99, TradeNo: "NOWPAY-LEGACY",
				PaymentMethod: PaymentMethodNowPayments, PaymentProvider: PaymentProviderNowPayments,
				Status: common.TopUpStatusPending, CreateTime: now}, *upgraded)
			assert.Error(t, db.Create(&TopUp{UserId: 1, TradeNo: "NOWPAY-LEGACY"}).Error)

			// Concurrent pay requests for a user with two unpaid orders: the
			// user row lock lets exactly one of them take the third slot.
			require.NoError(t, db.AutoMigrate(&User{}, &Log{}))
			require.NoError(t, db.Create(&User{Id: 1, Username: "nowpay-matrix", Status: common.UserStatusEnabled}).Error)
			require.NoError(t, db.Create(&TopUp{UserId: 1, Amount: 2, Money: 9.99, TradeNo: "NOWPAY-SECOND",
				PaymentMethod: PaymentMethodNowPayments, PaymentProvider: PaymentProviderNowPayments,
				Currency: "usd", Status: common.TopUpStatusPending, CreateTime: now}).Error)
			start := make(chan struct{})
			errs := make([]error, 2)
			var wg sync.WaitGroup
			for i := range errs {
				wg.Go(func() {
					<-start
					_, errs[i] = InsertTopUpWithinUnpaidLimit(&TopUp{UserId: 1, Amount: 2, Money: 9.99,
						TradeNo: fmt.Sprintf("NOWPAY-RACE-%d", i), PaymentMethod: PaymentMethodNowPayments,
						PaymentProvider: PaymentProviderNowPayments, Currency: "usd",
						Status: common.TopUpStatusPending, CreateTime: now}, now-30*60, 3)
				})
			}
			close(start)
			wg.Wait()
			var created, rejected int
			for _, err := range errs {
				switch {
				case err == nil:
					created++
				case errors.Is(err, ErrTooManyUnpaidTopUps):
					rejected++
				default:
					t.Fatalf("unexpected error: %v", err)
				}
			}
			assert.Equal(t, 1, created)
			assert.Equal(t, 1, rejected)
			var pending int64
			require.NoError(t, db.Model(&TopUp{}).Where("user_id = ? AND status = ?", 1, common.TopUpStatusPending).Count(&pending).Error)
			assert.EqualValues(t, 3, pending)

			// Settlement reads the stored currency, and an upgraded row without
			// one uses the configured currency.
			setting.NowPaymentsPriceCurrency = "eur"
			_, err = RechargeNowPayments("NOWPAY-SECOND", "9.99", "eur", "127.0.0.1")
			require.ErrorIs(t, err, ErrTopUpAmountMismatch)
			_, err = RechargeNowPayments("NOWPAY-SECOND", "9.99", "usd", "127.0.0.1")
			require.NoError(t, err)
			_, err = RechargeNowPayments("NOWPAY-LEGACY", "9.99", "eur", "127.0.0.1")
			require.NoError(t, err)
			assert.Equal(t, 2*2*500000, getUserQuotaForPaymentGuardTest(t, 1))
			assert.Equal(t, "usd", GetTopUpByTradeNo("NOWPAY-SECOND").Currency)
		})
	}
}
