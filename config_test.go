package gofragment

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestParseCookies_MapStringString(t *testing.T) {
	result, err := parseCookies(testCookieMap)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 4 {
		t.Errorf("expected 4 cookies, got %d", len(result))
	}
	if result["stel_ssid"] != "test_ssid" {
		t.Errorf("expected stel_ssid=test_ssid, got %s", result["stel_ssid"])
	}
}

func TestParseCookies_JSONString(t *testing.T) {
	result, err := parseCookies(testCookies)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result["stel_token"] != "test_token" {
		t.Errorf("expected stel_token=test_token, got %s", result["stel_token"])
	}
}

func TestParseCookies_EmptyString(t *testing.T) {
	_, err := parseCookies("")
	if err == nil {
		t.Fatal("expected error for empty string")
	}
	var cookieErr *CookieError
	if !errors.As(err, &cookieErr) {
		t.Errorf("expected CookieError, got %T: %v", err, err)
	}
}

func TestParseCookies_InvalidJSON(t *testing.T) {
	_, err := parseCookies("{not valid json}")
	if err == nil {
		t.Fatal("expected error for invalid JSON")
	}
	var cookieErr *CookieError
	if !errors.As(err, &cookieErr) {
		t.Errorf("expected CookieError, got %T: %v", err, err)
	}
}

func TestParseCookies_MapStringAny(t *testing.T) {
	input := map[string]any{
		"stel_ssid":      "val1",
		"stel_dt":        "val2",
		"stel_token":     "val3",
		"stel_ton_token": "val4",
	}
	result, err := parseCookies(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result["stel_ssid"] != "val1" {
		t.Errorf("expected stel_ssid=val1, got %s", result["stel_ssid"])
	}
}

func TestParseCookies_MapStringAnyNonString(t *testing.T) {
	input := map[string]any{
		"stel_ssid":      123,
		"stel_dt":        "val2",
		"stel_token":     "val3",
		"stel_ton_token": "val4",
	}
	result, err := parseCookies(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result["stel_ssid"] != "123" {
		t.Errorf("expected stel_ssid=123, got %s", result["stel_ssid"])
	}
}

func TestParseCookies_UnsupportedType(t *testing.T) {
	_, err := parseCookies(12345)
	if err == nil {
		t.Fatal("expected error for unsupported type")
	}
	var cookieErr *CookieError
	if !errors.As(err, &cookieErr) {
		t.Errorf("expected CookieError, got %T: %v", err, err)
	}
}

func TestValidateCookieKeys_AllPresent(t *testing.T) {
	err := validateCookieKeys(testCookieMap)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestValidateCookieKeys_MissingKey(t *testing.T) {
	bad := map[string]string{
		"stel_ssid":      "x",
		"stel_dt":        "x",
		"stel_token":     "x",
		"stel_ton_token": "",
	}
	err := validateCookieKeys(bad)
	if err == nil {
		t.Fatal("expected error for missing key")
	}
	var cookieErr *CookieError
	if !errors.As(err, &cookieErr) {
		t.Errorf("expected CookieError, got %T: %v", err, err)
	}
}

func TestValidateCookieKeys_WhitespaceValue(t *testing.T) {
	bad := map[string]string{
		"stel_ssid":      "x",
		"stel_dt":        "   ",
		"stel_token":     "x",
		"stel_ton_token": "x",
	}
	err := validateCookieKeys(bad)
	if err == nil {
		t.Fatal("expected error for whitespace-only value")
	}
}

func TestNormalizeProvider_Valid(t *testing.T) {
	cases := []struct {
		input    APIProvider
		expected APIProvider
	}{
		{ProviderTonapi, ProviderTonapi},
		{ProviderToncenter, ProviderToncenter},
		{ProviderLiteclient, ProviderLiteclient},
		{"TONAPI", ProviderTonapi},
		{"  Toncenter  ", ProviderToncenter},
	}
	for _, tc := range cases {
		got, err := normalizeProvider(tc.input)
		if err != nil {
			t.Errorf("normalizeProvider(%q) error: %v", tc.input, err)
		}
		if got != tc.expected {
			t.Errorf("normalizeProvider(%q) = %q, want %q", tc.input, got, tc.expected)
		}
	}
}

func TestNormalizeProvider_Invalid(t *testing.T) {
	_, err := normalizeProvider("infura")
	if err == nil {
		t.Fatal("expected error for unsupported provider")
	}
	var cfgErr *ConfigurationError
	if !errors.As(err, &cfgErr) {
		t.Errorf("expected ConfigurationError, got %T: %v", err, err)
	}
}

func TestNormalizeWalletVersion_Valid(t *testing.T) {
	cases := []struct {
		input    WalletVersion
		expected WalletVersion
	}{
		{WalletV4R2, WalletV4R2},
		{WalletV5R1, WalletV5R1},
		{WalletHighloadV2, WalletHighloadV2},
		{WalletHighloadV3R1, WalletHighloadV3R1},
		{"v5r1", WalletV5R1},
		{"  v4r2  ", WalletV4R2},
		{"highloadv2", WalletHighloadV2},
		{"HIGHLOADV3R1", WalletHighloadV3R1},
	}
	for _, tc := range cases {
		got, err := normalizeWalletVersion(tc.input)
		if err != nil {
			t.Errorf("normalizeWalletVersion(%q) error: %v", tc.input, err)
		}
		if got != tc.expected {
			t.Errorf("normalizeWalletVersion(%q) = %q, want %q", tc.input, got, tc.expected)
		}
	}
}

func TestNormalizeWalletVersion_Invalid(t *testing.T) {
	_, err := normalizeWalletVersion("V3R2")
	if err == nil {
		t.Fatal("expected error for unsupported version")
	}
	var cfgErr *ConfigurationError
	if !errors.As(err, &cfgErr) {
		t.Errorf("expected ConfigurationError, got %T: %v", err, err)
	}
}

func TestValidateCredentials_Valid(t *testing.T) {
	err := validateCredentials(testSeed, testAPIKey, ProviderTonapi)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestValidateCredentials_EmptySeed(t *testing.T) {
	err := validateCredentials("", testAPIKey, ProviderTonapi)
	if err == nil {
		t.Fatal("expected error for empty seed")
	}
	var cfgErr *ConfigurationError
	if !errors.As(err, &cfgErr) {
		t.Errorf("expected ConfigurationError, got %T", err)
	}
}

func TestValidateCredentials_WhitespaceSeed(t *testing.T) {
	err := validateCredentials("   ", testAPIKey, ProviderTonapi)
	if err == nil {
		t.Fatal("expected error for whitespace seed")
	}
}

func TestValidateCredentials_EmptyAPIKey(t *testing.T) {
	err := validateCredentials(testSeed, "", ProviderTonapi)
	if err == nil {
		t.Fatal("expected error for empty api key with tonapi")
	}
}

func TestValidateCredentials_LiteclientNoAPIKey(t *testing.T) {
	err := validateCredentials(testSeed, "", ProviderLiteclient)
	if err != nil {
		t.Fatalf("liteclient should not require api key: %v", err)
	}
}

func TestValidateCredentials_BothMissing(t *testing.T) {
	err := validateCredentials("", "", ProviderTonapi)
	if err == nil {
		t.Fatal("expected error for both missing")
	}
}

func TestValidateCredentials_InvalidMnemonicLength(t *testing.T) {
	badSeed := "word word word"
	err := validateCredentials(badSeed, testAPIKey, ProviderTonapi)
	if err == nil {
		t.Fatal("expected error for invalid mnemonic length")
	}
}

func TestValidateCredentials_12Words(t *testing.T) {
	seed := "abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon about"
	err := validateCredentials(seed, testAPIKey, ProviderTonapi)
	if err != nil {
		t.Fatalf("12-word mnemonic should be valid: %v", err)
	}
}

func TestValidateCredentials_24Words(t *testing.T) {
	seed := "abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon about"
	err := validateCredentials(seed, testAPIKey, ProviderTonapi)
	if err != nil {
		t.Fatalf("24-word mnemonic should be valid: %v", err)
	}
}

func TestItoa(t *testing.T) {
	cases := []struct {
		input    int
		expected string
	}{
		{0, "0"},
		{42, "42"},
		{-1, "-1"},
		{1000000, "1000000"},
	}
	for _, tc := range cases {
		if got := itoa(tc.input); got != tc.expected {
			t.Errorf("itoa(%d) = %q, want %q", tc.input, got, tc.expected)
		}
	}
}

func TestFormatFloat(t *testing.T) {
	cases := []struct {
		input    float64
		expected string
	}{
		{0, "0.0000"},
		{1.5, "1.5000"},
		{10.5555, "10.5555"},
		{3.14159265, "3.1416"},
	}
	for _, tc := range cases {
		if got := formatFloat(tc.input); got != tc.expected {
			t.Errorf("formatFloat(%v) = %q, want %q", tc.input, got, tc.expected)
		}
	}
}

func TestParseCookies_NilInput(t *testing.T) {
	_, err := parseCookies(nil)
	if err == nil {
		t.Fatal("expected error for nil input")
	}
}

func TestParseCookies_JSONStringRoundTrip(t *testing.T) {
	original := map[string]string{
		"stel_ssid":      "a",
		"stel_dt":        "b",
		"stel_token":     "c",
		"stel_ton_token": "d",
	}
	data, _ := json.Marshal(original)
	result, err := parseCookies(string(data))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for k, v := range original {
		if result[k] != v {
			t.Errorf("result[%q] = %q, want %q", k, result[k], v)
		}
	}
}
