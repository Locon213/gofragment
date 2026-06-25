package gofragment

import (
	"errors"
	"testing"
)

func TestGetCookiesFromBrowser_UnsupportedBrowser(t *testing.T) {
	_, err := GetCookiesFromBrowser("safari")
	if err == nil {
		t.Fatal("expected error for unsupported browser")
	}
	var cookieErr *CookieError
	if !errors.As(err, &cookieErr) {
		t.Errorf("expected CookieError, got %T: %v", err, err)
	}
}

func TestGetCookiesFromBrowser_EmptyString(t *testing.T) {
	_, err := GetCookiesFromBrowser("")
	if err == nil {
		t.Fatal("expected error for empty browser string")
	}
}

func TestSupportedBrowserConstants(t *testing.T) {
	cases := []struct {
		value    SupportedBrowser
		expected string
	}{
		{BrowserChrome, "chrome"},
		{BrowserFirefox, "firefox"},
		{BrowserEdge, "edge"},
		{BrowserBrave, "brave"},
	}
	for _, tc := range cases {
		if string(tc.value) != tc.expected {
			t.Errorf("%v = %q, want %q", tc.value, tc.value, tc.expected)
		}
	}
}
