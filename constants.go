package gofragment

import (
	"encoding/json"
	"net/http"
	"time"
)

const (
	FragmentDomain = "fragment.com"
	FragmentBaseURL = "https://" + FragmentDomain

	StarsPage         = FragmentBaseURL + "/stars/buy"
	StarsGiveawayPage = FragmentBaseURL + "/stars/giveaway"
	PremiumPage       = FragmentBaseURL + "/premium/gift"
	PremiumGiveawayPage = FragmentBaseURL + "/premium/giveaway"
	AdsTopupPage      = FragmentBaseURL + "/ads/topup"
	NumbersPage       = FragmentBaseURL + "/numbers"
	GiftsPage         = FragmentBaseURL + "/gifts"

	DefaultTimeout = 30 * time.Second
)

var RequiredCookieKeys = [4]string{"stel_ssid", "stel_dt", "stel_token", "stel_ton_token"}

var BaseHeaders = map[string]string{
	"accept":             "application/json, text/javascript, */*; q=0.01",
	"accept-language":    "en-US,en;q=0.9,uk;q=0.8,ru;q=0.7",
	"content-type":       "application/x-www-form-urlencoded; charset=UTF-8",
	"origin":             FragmentBaseURL,
	"priority":           "u=1, i",
	"sec-ch-ua":          `"Google Chrome";v="147", "Not.A/Brand";v="8", "Chromium";v="147"`,
	"sec-ch-ua-mobile":   "?1",
	"sec-ch-ua-platform": `"Android"`,
	"sec-fetch-dest":     "empty",
	"sec-fetch-mode":     "cors",
	"sec-fetch-site":     "same-origin",
	"user-agent":         "Mozilla/5.0 (Linux; Android 6.0; Nexus 5 Build/MRA58N) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/147.0.0.0 Mobile Safari/537.36",
	"x-requested-with":   "XMLHttpRequest",
}

const USDTGramMasterAddress = "EQCxE6mUtQJKFnGfaROTKOt1lZbDiiX1kCixRv7Nw2Id_sDs"

const (
	StarsPurchaseMin = 50
	StarsPurchaseMax = 10_000_000

	StarsGiveawayMin = 500
	StarsGiveawayMax = 1_000_000

	StarsWinnersMin = 1
	StarsWinnersMax = 15

	PremiumWinnersMin = 1
	PremiumWinnersMax = 24_000

	GramTopupMin = 1
	GramTopupMax = 1_000_000_000

	MinGramBalance = 0.33
	MinUSDTBalance = 0.75
)

var PremiumMonthsValid = map[int]struct{}{3: {}, 6: {}, 12: {}}
var MnemonicWordCountsValid = map[int]struct{}{12: {}, 24: {}}

func deviceInfoJSON() string {
	info := map[string]any{
		"platform":            "iphone",
		"appName":             "Tonkeeper",
		"appVersion":          "26.05.0",
		"maxProtocolVersion":  2,
		"features": []any{
			"SendTransaction",
			map[string]any{"name": "SendTransaction", "maxMessages": 255},
			map[string]any{"name": "SignData", "types": []string{"text", "binary", "cell"}},
		},
	}
	b, _ := json.Marshal(info)
	return string(b)
}

func defaultHTTPClient(timeout time.Duration) *http.Client {
	return &http.Client{Timeout: timeout}
}
