package service

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting"
)

const (
	nowPaymentsAPIBaseURL        = "https://api.nowpayments.io/v1"
	nowPaymentsSandboxAPIBaseURL = "https://api-sandbox.nowpayments.io/v1"
	nowPaymentsRequestTimeout    = 30 * time.Second
	nowPaymentsMaxResponseBytes  = 1 << 20
)

var ErrNowPaymentsInvalidSignature = errors.New("invalid NOWPayments IPN signature")

// NowPaymentsInvoiceParams is the body of POST /v1/invoice. OrderID carries our
// trade_no; NOWPayments copies it into the IPN of every payment made on the invoice.
// A PayCurrency locks the invoice page to that coin; without it the customer
// chooses the coin there.
type NowPaymentsInvoiceParams struct {
	PriceAmount      float64 `json:"price_amount"`
	PriceCurrency    string  `json:"price_currency"`
	PayCurrency      string  `json:"pay_currency,omitempty"`
	OrderID          string  `json:"order_id"`
	OrderDescription string  `json:"order_description"`
	IpnCallbackURL   string  `json:"ipn_callback_url"`
	SuccessURL       string  `json:"success_url"`
	CancelURL        string  `json:"cancel_url"`
}

// NowPaymentsInvoice is the part of the invoice the checkout needs.
type NowPaymentsInvoice struct {
	ID         string
	InvoiceURL string
}

// NowPaymentsIPN holds the IPN fields the top-up flow reads. Numbers keep the
// literal NOWPayments sent; null and absent fields are empty strings.
type NowPaymentsIPN struct {
	PaymentID       string
	ParentPaymentID string
	InvoiceID       string
	OrderID         string
	PaymentStatus   string
	PriceAmount     string
	PriceCurrency   string
	ActuallyPaid    string
	PayCurrency     string
}

func CreateNowPaymentsInvoice(ctx context.Context, params *NowPaymentsInvoiceParams) (*NowPaymentsInvoice, error) {
	apiKey := strings.TrimSpace(setting.NowPaymentsApiKey)
	if apiKey == "" {
		return nil, errors.New("NOWPayments API key is not configured")
	}
	requestBody, err := common.Marshal(params)
	if err != nil {
		return nil, fmt.Errorf("failed to encode NOWPayments invoice request: %w", err)
	}

	baseURL := nowPaymentsAPIBaseURL
	if setting.NowPaymentsSandbox {
		baseURL = nowPaymentsSandboxAPIBaseURL
	}
	ctx, cancel := context.WithTimeout(ctx, nowPaymentsRequestTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/invoice", bytes.NewReader(requestBody))
	if err != nil {
		return nil, fmt.Errorf("failed to build NOWPayments invoice request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", apiKey)

	resp, err := GetHttpClient().Do(req)
	if err != nil {
		return nil, fmt.Errorf("NOWPayments invoice request failed: %w", err)
	}
	defer resp.Body.Close()
	responseBody, err := io.ReadAll(io.LimitReader(resp.Body, nowPaymentsMaxResponseBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to read NOWPayments invoice response: %w", err)
	}
	if resp.StatusCode/100 != 2 {
		return nil, fmt.Errorf("NOWPayments invoice API returned status %d: %s", resp.StatusCode, responseBody)
	}

	var invoice struct {
		ID         common.RawMessage `json:"id"`
		InvoiceURL string            `json:"invoice_url"`
	}
	if err := common.Unmarshal(responseBody, &invoice); err != nil {
		return nil, fmt.Errorf("failed to parse NOWPayments invoice response: %w", err)
	}
	if !strings.HasPrefix(invoice.InvoiceURL, "https://") {
		return nil, fmt.Errorf("NOWPayments invoice response has no usable invoice_url: %s", responseBody)
	}
	return &NowPaymentsInvoice{
		ID:         common.JsonRawMessageToString(invoice.ID),
		InvoiceURL: invoice.InvoiceURL,
	}, nil
}

// VerifyNowPaymentsIPN checks the x-nowpayments-sig header, which is the hex
// HMAC-SHA512, keyed with the IPN secret, of the body re-encoded compactly with
// the keys of every object sorted. Numbers keep their original literals so the
// re-encoded text matches what NOWPayments signed.
func VerifyNowPaymentsIPN(body []byte, signature string, ipnSecret string) (*NowPaymentsIPN, error) {
	secret := strings.TrimSpace(ipnSecret)
	if secret == "" {
		return nil, errors.New("NOWPayments IPN secret is not configured")
	}
	var payload map[string]any
	if err := common.UnmarshalUseNumber(body, &payload); err != nil {
		return nil, fmt.Errorf("invalid NOWPayments IPN body: %w", err)
	}
	sortedBody, err := common.MarshalUnescapedHTML(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to encode NOWPayments IPN body: %w", err)
	}
	mac := hmac.New(sha512.New, []byte(secret))
	mac.Write(sortedBody)
	expected := hex.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(expected), []byte(strings.ToLower(strings.TrimSpace(signature)))) {
		return nil, ErrNowPaymentsInvalidSignature
	}

	field := func(key string) string {
		value, ok := payload[key]
		if !ok || value == nil {
			return ""
		}
		return strings.TrimSpace(fmt.Sprint(value))
	}
	return &NowPaymentsIPN{
		PaymentID:       field("payment_id"),
		ParentPaymentID: field("parent_payment_id"),
		InvoiceID:       field("invoice_id"),
		OrderID:         field("order_id"),
		PaymentStatus:   field("payment_status"),
		PriceAmount:     field("price_amount"),
		PriceCurrency:   field("price_currency"),
		ActuallyPaid:    field("actually_paid"),
		PayCurrency:     field("pay_currency"),
	}, nil
}
