package gofragment

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"
)

type Option func(*Client)

func WithWalletVersion(v WalletVersion) Option {
	return func(c *Client) { c.walletVersion = v }
}

func WithAPIProvider(p APIProvider) Option {
	return func(c *Client) { c.apiProvider = p }
}

func WithTimeout(d time.Duration) Option {
	return func(c *Client) { c.timeout = d }
}

func WithHeaders(h map[string]string) Option {
	return func(c *Client) { c.headers = h }
}

func WithDefaultHeaders() Option {
	return func(c *Client) {
		c.headers = make(map[string]string, len(BaseHeaders))
		for k, v := range BaseHeaders {
			c.headers[k] = v
		}
	}
}

func parseCookies(cookies any) (map[string]string, error) {
	switch v := cookies.(type) {
	case map[string]string:
		return v, nil
	case string:
		if v == "" {
			return nil, ErrCookieReadFailed(errConfiguration("empty string"))
		}
		var m map[string]string
		if err := json.Unmarshal([]byte(v), &m); err != nil {
			return nil, ErrCookieReadFailed(err)
		}
		return m, nil
	case map[string]any:
		result := make(map[string]string, len(v))
		for k, val := range v {
			if s, ok := val.(string); ok {
				result[k] = s
			} else {
				b, _ := json.Marshal(val)
				result[k] = string(b)
			}
		}
		return result, nil
	default:
		return nil, ErrCookieReadFailed(errConfiguration("unsupported type"))
	}
}

func validateCookieKeys(cookies map[string]string) error {
	var missing []string
	for _, k := range RequiredCookieKeys {
		if strings.TrimSpace(cookies[k]) == "" {
			missing = append(missing, k)
		}
	}
	if len(missing) > 0 {
		return ErrCookieMissingKeys(missing...)
	}
	return nil
}

func normalizeProvider(p APIProvider) (APIProvider, error) {
	p = APIProvider(strings.ToLower(strings.TrimSpace(string(p))))
	if !p.Valid() {
		return "", ErrUnsupportedProvider(string(p))
	}
	return p, nil
}

func normalizeWalletVersion(v WalletVersion) (WalletVersion, error) {
	v = WalletVersion(strings.TrimSpace(string(v)))
	for _, valid := range ValidWalletVersions() {
		if strings.EqualFold(string(v), string(valid)) {
			return valid, nil
		}
	}
	return "", ErrUnsupportedVersion(string(v))
}

func validateCredentials(seed, apiKey string, provider APIProvider) error {
	var missing []string
	if strings.TrimSpace(seed) == "" {
		missing = append(missing, "seed")
	}
	if provider != ProviderLiteclient && strings.TrimSpace(apiKey) == "" {
		missing = append(missing, "api_key")
	}
	if len(missing) > 0 {
		return ErrMissingVars(missing...)
	}

	wordCount := len(strings.Fields(seed))
	if _, ok := MnemonicWordCountsValid[wordCount]; !ok {
		return ErrInvalidMnemonic(wordCount)
	}
	return nil
}

func itoa(n int) string {
	return strconv.Itoa(n)
}

func formatFloat(f float64) string {
	return strconv.FormatFloat(f, 'f', 4, 64)
}
