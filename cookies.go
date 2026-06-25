package gofragment

import (
	"context"
	"time"

	"github.com/browserutils/kooky"
	_ "github.com/browserutils/kooky/browser/chrome"
	_ "github.com/browserutils/kooky/browser/edge"
	_ "github.com/browserutils/kooky/browser/firefox"
)

type SupportedBrowser string

const (
	BrowserChrome  SupportedBrowser = "chrome"
	BrowserFirefox SupportedBrowser = "firefox"
	BrowserEdge    SupportedBrowser = "edge"
	BrowserBrave   SupportedBrowser = "brave"
)

func GetCookiesFromBrowser(browser string) (*CookieResult, error) {
	b := SupportedBrowser(browser)
	switch b {
	case BrowserChrome, BrowserFirefox, BrowserEdge, BrowserBrave:
	default:
		return nil, ErrUnsupportedBrowser(browser)
	}

	cookies, err := kooky.ReadCookies(context.Background(), kooky.Domain(FragmentDomain))
	if err != nil {
		return nil, ErrBrowserReadFailed(browser, err)
	}

	cookieMap := make(map[string]string)
	var expiresISO string

	for _, cookie := range cookies {
		if cookie.Name == "" || cookie.Value == "" {
			continue
		}
		cookieMap[cookie.Name] = cookie.Value

		if cookie.Name == "stel_ssid" && !cookie.Expires.IsZero() {
			expiresISO = cookie.Expires.UTC().Format(time.RFC3339)
		}
	}

	var missing []string
	for _, k := range RequiredCookieKeys {
		if cookieMap[k] == "" {
			missing = append(missing, k)
		}
	}
	if len(missing) > 0 {
		return nil, ErrCookieMissingBrowserKeys(browser, missing...)
	}

	if expiresISO != "" {
		expiresTime, err := time.Parse(time.RFC3339, expiresISO)
		if err == nil && expiresTime.Before(time.Now().UTC()) {
			return nil, ErrCookieExpired(expiresISO)
		}
	}

	result := make(map[string]string, len(RequiredCookieKeys))
	for _, k := range RequiredCookieKeys {
		result[k] = cookieMap[k]
	}

	return &CookieResult{
		Cookies: result,
		Expires: expiresISO,
	}, nil
}
