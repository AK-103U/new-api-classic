package service

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The IPN body is a documented payment callback with its keys unsorted, a
// nested fee object, nulls, a long float and HTML characters. The signature
// was computed with the Python check from the NOWPayments IPN documentation:
// json.dumps(json.loads(body), separators=(',', ':'), sort_keys=True) signed
// with HMAC-SHA512 under nowPaymentsTestSecret.
const (
	nowPaymentsTestSecret    = "test-ipn-secret"
	nowPaymentsTestBody      = `{"payment_id":5077125051,"parent_payment_id":null,"invoice_id":4522625843,"payment_status":"finished","pay_address":"TXaddress","payin_extra_id":null,"price_amount":9.6,"price_currency":"usd","pay_amount":9.61,"actually_paid":9.61,"actually_paid_at_fiat":0,"pay_currency":"usdttrc20","order_id":"NOWPAY-1-1700000000000-abcdef","order_description":"Top-up 10 <credits> & more","purchase_id":"5312822613","outcome_amount":9.5,"outcome_currency":"usdttrc20","payment_extra_ids":null,"fee":{"currency":"usdttrc20","depositFee":0.09853637216235617,"withdrawalFee":0,"serviceFee":0}}`
	nowPaymentsTestSignature = "3281bb3af6d324756de3ab4fe8a3fd16b84b080b35d1d54896b2e98f3b695ef152901cd4f99618976a42704d4e66e0802221b7180d96bb02a75b7bd17abf47da"
)

func TestVerifyNowPaymentsIPNAcceptsDocumentedSignature(t *testing.T) {
	for name, signature := range map[string]string{
		"lowercase hex": nowPaymentsTestSignature,
		"uppercase hex": strings.ToUpper(nowPaymentsTestSignature),
	} {
		t.Run(name, func(t *testing.T) {
			ipn, err := VerifyNowPaymentsIPN([]byte(nowPaymentsTestBody), signature, nowPaymentsTestSecret)
			require.NoError(t, err)
			assert.Equal(t, NowPaymentsIPN{
				PaymentID:     "5077125051",
				InvoiceID:     "4522625843",
				OrderID:       "NOWPAY-1-1700000000000-abcdef",
				PaymentStatus: "finished",
				PriceAmount:   "9.6",
				PriceCurrency: "usd",
				ActuallyPaid:  "9.61",
				PayCurrency:   "usdttrc20",
			}, *ipn)
		})
	}
}

func TestVerifyNowPaymentsIPNRejectsUntrustedCallbacks(t *testing.T) {
	testCases := []struct {
		name          string
		body          string
		signature     string
		secret        string
		wantSignature bool
	}{
		{
			name:          "signature from another secret",
			body:          nowPaymentsTestBody,
			signature:     nowPaymentsTestSignature,
			secret:        "other-secret",
			wantSignature: true,
		},
		{
			name:          "price changed after signing",
			body:          strings.Replace(nowPaymentsTestBody, `"price_amount":9.6`, `"price_amount":96`, 1),
			signature:     nowPaymentsTestSignature,
			secret:        nowPaymentsTestSecret,
			wantSignature: true,
		},
		{
			name:          "missing signature",
			body:          nowPaymentsTestBody,
			secret:        nowPaymentsTestSecret,
			wantSignature: true,
		},
		{
			name:      "secret not configured",
			body:      nowPaymentsTestBody,
			signature: nowPaymentsTestSignature,
		},
		{
			name:      "body is not one JSON object",
			body:      nowPaymentsTestBody + `{}`,
			signature: nowPaymentsTestSignature,
			secret:    nowPaymentsTestSecret,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ipn, err := VerifyNowPaymentsIPN([]byte(tc.body), tc.signature, tc.secret)
			require.Error(t, err)
			assert.Nil(t, ipn)
			if tc.wantSignature {
				assert.ErrorIs(t, err, ErrNowPaymentsInvalidSignature)
			} else {
				assert.NotErrorIs(t, err, ErrNowPaymentsInvalidSignature)
			}
		})
	}
}
