package controller

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/logger"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/setting"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"github.com/thanhpk/randstr"
)

// maxNowPaymentsUnpaidOrders caps a user's unpaid NOWPayments orders. Every
// order creates an invoice through the merchant API key, so the cap keeps one
// account from flooding it.
const maxNowPaymentsUnpaidOrders = 3

// NowPaymentsPayRequest is the body of the NOWPayments amount and pay
// endpoints. PayCurrency is a code from setting.NowPaymentsPayCurrencies; only
// the pay endpoint reads it.
type NowPaymentsPayRequest struct {
	Amount      int64  `json:"amount"`
	PayCurrency string `json:"pay_currency"`
}

// Both the preview and the invoice use the same validated price rounded to cents.
func nowPaymentsQuote(c *gin.Context) (NowPaymentsPayRequest, decimal.Decimal, bool) {
	var req NowPaymentsPayRequest
	if !isNowPaymentsTopUpEnabled() {
		paymentError(c, common.NewMessage("NOWPayments configuration is incomplete"))
		return req, decimal.Zero, false
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		paymentError(c, common.NewMessage("Invalid parameters"))
		return req, decimal.Zero, false
	}
	minTopUp := topUpMinAmount(setting.NowPaymentsMinTopUp)
	if req.Amount < minTopUp {
		paymentError(c, common.NewMessage("Top-up amount cannot be less than {{min}}", map[string]any{"min": minTopUp}))
		return req, decimal.Zero, false
	}
	if rejectInvalidTopUpQuota(c, c.GetInt("id"), req.Amount) {
		return req, decimal.Zero, false
	}
	// An order stores whole display units. In tokens mode an amount between
	// two units would be charged in full but credited only its whole units.
	if operation_setting.GetQuotaDisplayType() == operation_setting.QuotaDisplayTypeTokens &&
		!decimal.NewFromInt(req.Amount).Mod(decimal.NewFromFloat(common.QuotaPerUnit)).IsZero() {
		paymentError(c, common.NewMessage("Top-up amount must be a multiple of {{unit}}", map[string]any{"unit": common.QuotaPerUnit}))
		return req, decimal.Zero, false
	}
	group := c.GetString("user_group")
	if group == "" {
		var err error
		group, err = model.GetUserGroup(c.GetInt("id"), true)
		if err != nil {
			paymentError(c, common.NewMessage("Failed to get the user group"))
			return req, decimal.Zero, false
		}
	}
	price := getUnitPricePayMoney(req.Amount, group, setting.NowPaymentsUnitPrice).Round(2)
	if !price.IsPositive() {
		paymentError(c, common.NewMessage("Payment amount is too low"))
		return req, decimal.Zero, false
	}
	return req, price, true
}

func RequestNowPaymentsAmount(c *gin.Context) {
	_, price, ok := nowPaymentsQuote(c)
	if !ok {
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "success", "data": price.StringFixed(2)})
}

func RequestNowPaymentsPay(c *gin.Context) {
	req, payMoney, ok := nowPaymentsQuote(c)
	if !ok {
		return
	}
	amount := req.Amount
	id := c.GetInt("id")
	// With a configured coin list the invoice is locked to the chosen coin;
	// without one the customer chooses the coin on the invoice page.
	payCurrency := ""
	if currencies := setting.NowPaymentsPayCurrencies; len(currencies) > 0 {
		payCurrency = strings.ToLower(strings.TrimSpace(req.PayCurrency))
		if !slices.ContainsFunc(currencies, func(currency setting.NowPaymentsPayCurrency) bool {
			return currency.Code == payCurrency
		}) {
			logger.LogWarn(c.Request.Context(), common.LogText("NOWPayments rejected unsupported pay currency user_id=%d pay_currency=%q", id, req.PayCurrency))
			paymentError(c, common.NewMessage("Unsupported payment method"))
			return
		}
	}
	// The per-instance lock keeps one user's parallel clicks from queueing on
	// the database row lock that enforces the unpaid order limit.
	userLockKey := fmt.Sprintf("nowpayments-pay-user-%d", id)
	LockOrder(userLockKey)
	defer UnlockOrder(userLockKey)
	expireMinutes := max(setting.NowPaymentsOrderExpireMinutes, 1)
	expireBefore := time.Now().Add(-time.Duration(expireMinutes) * time.Minute).Unix()
	priceCurrency := strings.ToLower(strings.TrimSpace(setting.NowPaymentsPriceCurrency))
	tradeNo := fmt.Sprintf("NOWPAY-%d-%d-%s", id, time.Now().UnixMilli(), randstr.String(6))
	topUp := &model.TopUp{
		UserId:          id,
		Amount:          normalizeTopUpAmount(amount),
		Money:           payMoney.InexactFloat64(),
		TradeNo:         tradeNo,
		PaymentMethod:   model.PaymentMethodNowPayments,
		PaymentProvider: model.PaymentProviderNowPayments,
		Currency:        priceCurrency,
		CreateTime:      time.Now().Unix(),
		Status:          common.TopUpStatusPending,
	}
	unpaid, err := model.InsertTopUpWithinUnpaidLimit(topUp, expireBefore, maxNowPaymentsUnpaidOrders)
	if errors.Is(err, model.ErrTooManyUnpaidTopUps) {
		logger.LogWarn(c.Request.Context(), common.LogText("NOWPayments rejected order over the unpaid order limit user_id=%d unpaid=%d", id, unpaid))
		paymentError(c, common.NewMessage("You already have {{max}} unpaid orders. Finish paying one, or try again once one expires ({{minutes}} minutes after it was created).", map[string]any{
			"max":     maxNowPaymentsUnpaidOrders,
			"minutes": expireMinutes,
		}))
		return
	}
	if err != nil {
		logger.LogError(c.Request.Context(), common.LogText("NOWPayments failed to create top-up order user_id=%d trade_no=%s amount=%d error=%q", id, tradeNo, amount, err.Error()))
		paymentError(c, common.NewMessage("Failed to create order"))
		return
	}

	returnURL := strings.TrimSpace(setting.NowPaymentsReturnUrl)
	if returnURL == "" {
		returnURL = paymentReturnPath("/wallet?show_history=true")
	}
	invoice, err := service.CreateNowPaymentsInvoice(c.Request.Context(), &service.NowPaymentsInvoiceParams{
		PriceAmount:      payMoney.InexactFloat64(),
		PriceCurrency:    priceCurrency,
		PayCurrency:      payCurrency,
		OrderID:          tradeNo,
		OrderDescription: fmt.Sprintf("Top-up %d", amount),
		IpnCallbackURL:   strings.TrimRight(service.GetCallbackAddress(), "/") + "/api/nowpayments/webhook",
		SuccessURL:       returnURL,
		CancelURL:        returnURL,
	})
	if err != nil {
		logger.LogError(c.Request.Context(), common.LogText("NOWPayments failed to create invoice user_id=%d trade_no=%s error=%q", id, tradeNo, err.Error()))
		topUp.Status = common.TopUpStatusFailed
		_ = topUp.Update()
		paymentError(c, common.NewMessage("Failed to start payment"))
		return
	}
	logger.LogInfo(c.Request.Context(), common.LogText("NOWPayments top-up order created user_id=%d trade_no=%s invoice_id=%s amount=%d money=%s pay_currency=%s sandbox=%t", id, tradeNo, invoice.ID, amount, payMoney.StringFixed(2), payCurrency, setting.NowPaymentsSandbox))

	c.JSON(http.StatusOK, gin.H{
		"message": "success",
		"data": gin.H{
			"checkout_url": invoice.InvoiceURL,
			"order_id":     tradeNo,
		},
	})
}

// NowPaymentsWebhook handles IPN callbacks. NOWPayments retries a callback
// that does not get a 2xx answer, so only failures a retry can fix answer 5xx.
func NowPaymentsWebhook(c *gin.Context) {
	ctx := c.Request.Context()
	if !isNowPaymentsWebhookEnabled() {
		logger.LogWarn(ctx, common.LogText("NOWPayments webhook rejected reason=webhook_disabled path=%q client_ip=%s", c.Request.RequestURI, c.ClientIP()))
		c.AbortWithStatus(http.StatusForbidden)
		return
	}

	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		logger.LogError(ctx, common.LogText("NOWPayments webhook failed to read request body path=%q client_ip=%s error=%q", c.Request.RequestURI, c.ClientIP(), err.Error()))
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}
	signature := c.GetHeader("x-nowpayments-sig")
	logger.LogInfo(ctx, common.LogText("NOWPayments webhook received request path=%q client_ip=%s signature=%q body=%q", c.Request.RequestURI, c.ClientIP(), signature, string(body)))

	ipn, err := service.VerifyNowPaymentsIPN(body, signature, setting.NowPaymentsIpnSecret)
	if err != nil {
		logger.LogWarn(ctx, common.LogText("NOWPayments webhook signature verification failed path=%q client_ip=%s error=%q", c.Request.RequestURI, c.ClientIP(), err.Error()))
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}
	logger.LogInfo(ctx, common.LogText("NOWPayments webhook verified trade_no=%s payment_id=%s parent_payment_id=%s invoice_id=%s payment_status=%s price=%s %s paid=%s %s client_ip=%s", ipn.OrderID, ipn.PaymentID, ipn.ParentPaymentID, ipn.InvoiceID, ipn.PaymentStatus, ipn.PriceAmount, ipn.PriceCurrency, ipn.ActuallyPaid, ipn.PayCurrency, c.ClientIP()))

	// A customer can start several payments on one invoice (for example by
	// switching coins), so a failed, expired or refunded payment does not
	// close the order: another payment on the same invoice may still finish.
	// Partial payments are left pending for an administrator to resolve.
	if ipn.PaymentStatus != "finished" {
		if ipn.PaymentStatus == "partially_paid" {
			logger.LogWarn(ctx, common.LogText("NOWPayments payment partially paid, order left pending trade_no=%s payment_id=%s price=%s %s paid=%s %s", ipn.OrderID, ipn.PaymentID, ipn.PriceAmount, ipn.PriceCurrency, ipn.ActuallyPaid, ipn.PayCurrency))
		}
		c.Status(http.StatusOK)
		return
	}
	if ipn.OrderID == "" {
		logger.LogWarn(ctx, common.LogText("NOWPayments finished payment has no order number payment_id=%s invoice_id=%s", ipn.PaymentID, ipn.InvoiceID))
		c.Status(http.StatusOK)
		return
	}
	// A repeated deposit to an old address arrives as a child payment whose
	// price need not match the order; it never completes the order by itself.
	if ipn.ParentPaymentID != "" && ipn.ParentPaymentID != "0" {
		logger.LogWarn(ctx, common.LogText("NOWPayments repeated deposit ignored trade_no=%s payment_id=%s parent_payment_id=%s paid=%s %s", ipn.OrderID, ipn.PaymentID, ipn.ParentPaymentID, ipn.ActuallyPaid, ipn.PayCurrency))
		c.Status(http.StatusOK)
		return
	}

	LockOrder(ipn.OrderID)
	defer UnlockOrder(ipn.OrderID)
	alreadyDone, err := model.RechargeNowPayments(ipn.OrderID, ipn.PriceAmount, ipn.PriceCurrency, c.ClientIP())
	switch {
	case err == nil && alreadyDone:
		logger.LogInfo(ctx, common.LogText("NOWPayments duplicate callback ignored trade_no=%s payment_id=%s", ipn.OrderID, ipn.PaymentID))
	case err == nil:
		logger.LogInfo(ctx, common.LogText("NOWPayments top-up succeeded trade_no=%s payment_id=%s price=%s %s client_ip=%s", ipn.OrderID, ipn.PaymentID, ipn.PriceAmount, ipn.PriceCurrency, c.ClientIP()))
	case errors.Is(err, model.ErrTopUpNotFound),
		errors.Is(err, model.ErrPaymentMethodMismatch),
		errors.Is(err, model.ErrTopUpStatusInvalid),
		errors.Is(err, model.ErrTopUpAmountMismatch),
		errors.Is(err, model.ErrInvalidTopUpQuota),
		errors.Is(err, model.ErrTopUpQuotaLimitExceeded):
		// A retry cannot change these outcomes; the order needs an administrator.
		logger.LogError(ctx, common.LogText("NOWPayments top-up rejected trade_no=%s payment_id=%s price=%s %s error=%q", ipn.OrderID, ipn.PaymentID, ipn.PriceAmount, ipn.PriceCurrency, err.Error()))
	default:
		logger.LogError(ctx, common.LogText("NOWPayments top-up processing failed trade_no=%s payment_id=%s error=%q", ipn.OrderID, ipn.PaymentID, err.Error()))
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}
	c.Status(http.StatusOK)
}
