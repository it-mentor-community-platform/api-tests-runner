package currencyexchange_test

import (
	_ "embed"
	"encoding/json"
	"testing"

	"github.com/it-mentor-community-platform/api-tests-runner/tests"
)

//go:embed testdata/currencies.json
var testCurrenciesJSON []byte

//go:embed testdata/exchange_rates.json
var testExchangeRatesJSON []byte

var testCurrencies []Currency
var testExchangeRateInputs []ExchangeRateCreateInput

var apiCurrencies []Currency
var apiExchangeRates []ExchangeRate

func init() {
	_ = json.Unmarshal(testCurrenciesJSON, &testCurrencies)
	_ = json.Unmarshal(testExchangeRatesJSON, &testExchangeRateInputs)
}

func TestMaster(t *testing.T) {
	tests.DeployIsReachable(t)

	t.Run("currencies", func(t *testing.T) {
		t.Run("get", getCurrencies)
		t.Run("post", postCurrencies)
	})
	t.Run("currency", func(t *testing.T) {
		t.Run("get", getCurrency)
	})

	t.Run("exchange rates", func(t *testing.T) {
		t.Run("get", getExchangeRates)
		t.Run("post", postExchangeRates)
	})
	t.Run("exchange rate", func(t *testing.T) {
		t.Run("get", getExchangeRate)
		t.Run("patch", patchExchangeRate)
	})
	t.Run("exchange", func(t *testing.T) {
		t.Run("get", getExchange)
	})
}
