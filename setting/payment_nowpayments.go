package setting

import (
	"regexp"
	"slices"
	"strings"

	"github.com/QuantumNous/new-api/common"
)

// NowPaymentsEnabled controls new orders only. Existing invoices can still settle.
var (
	NowPaymentsEnabled       = true
	NowPaymentsApiKey        = ""
	NowPaymentsIpnSecret     = ""
	NowPaymentsSandbox       = false
	NowPaymentsPriceCurrency = "usd"
	NowPaymentsReturnUrl     = ""
	NowPaymentsUnitPrice     = 1.0
	NowPaymentsMinTopUp      = 1
	// NowPaymentsPayCurrencies is the coin list the wallet offers. When it is
	// empty the customer picks the coin on the NOWPayments invoice page.
	NowPaymentsPayCurrencies []NowPaymentsPayCurrency
)

// NowPaymentsPayCurrency is a coin the wallet offers for NOWPayments. Code is
// the NOWPayments ticker, such as usdtbsc; an invoice created with it accepts
// only that coin on that chain.
type NowPaymentsPayCurrency struct {
	Name string `json:"name"`
	Code string `json:"code"`
	Icon string `json:"icon"`
}

const (
	maxNowPaymentsPayCurrencies = 50
	// An uploaded icon is a data URL of a file of at most 100 KB.
	maxNowPaymentsPayCurrencyIconLength = 140 * 1024
)

var nowPaymentsCurrencyCodePattern = regexp.MustCompile(`^[a-z0-9]{2,32}$`)

// nowPaymentsIconDataURLPrefixes are the image types the admin upload field
// accepts; the wallet renders the same set.
var nowPaymentsIconDataURLPrefixes = []string{
	"data:image/png;base64,",
	"data:image/jpeg;base64,",
	"data:image/webp;base64,",
	"data:image/svg+xml;base64,",
}

// ParseNowPaymentsPayCurrencies validates the administrator's coin list and
// normalizes codes to the lowercase tickers NOWPayments uses.
func ParseNowPaymentsPayCurrencies(jsonStr string) ([]NowPaymentsPayCurrency, error) {
	if strings.TrimSpace(jsonStr) == "" {
		return nil, nil
	}
	var currencies []NowPaymentsPayCurrency
	if err := common.UnmarshalJsonStr(jsonStr, &currencies); err != nil {
		return nil, common.NewMessage("Invalid pay currency list")
	}
	if len(currencies) > maxNowPaymentsPayCurrencies {
		return nil, common.NewMessage("Invalid pay currency list")
	}
	seen := make(map[string]bool, len(currencies))
	for i := range currencies {
		currency := &currencies[i]
		currency.Name = strings.TrimSpace(currency.Name)
		currency.Code = strings.ToLower(strings.TrimSpace(currency.Code))
		currency.Icon = strings.TrimSpace(currency.Icon)
		if currency.Name == "" {
			return nil, common.NewMessage("Pay currency name is required")
		}
		if !nowPaymentsCurrencyCodePattern.MatchString(currency.Code) {
			return nil, common.NewMessage("Invalid pay currency code: {{code}}", map[string]any{"code": currency.Code})
		}
		if seen[currency.Code] {
			return nil, common.NewMessage("Duplicate pay currency code: {{code}}", map[string]any{"code": currency.Code})
		}
		seen[currency.Code] = true
		if currency.Icon == "" {
			continue
		}
		validIcon := strings.HasPrefix(currency.Icon, "https://") ||
			slices.ContainsFunc(nowPaymentsIconDataURLPrefixes, func(prefix string) bool {
				return strings.HasPrefix(currency.Icon, prefix)
			})
		if !validIcon || len(currency.Icon) > maxNowPaymentsPayCurrencyIconLength {
			return nil, common.NewMessage("Invalid pay currency icon: {{name}}", map[string]any{"name": currency.Name})
		}
	}
	return currencies, nil
}
