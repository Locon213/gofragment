package gofragment

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestNewClient_ValidTonapi(t *testing.T) {
	c, err := NewClient(testSeed, testAPIKey, testCookieMap, WithAPIProvider(ProviderTonapi))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer c.Close()

	if c.APIProvider() != ProviderTonapi {
		t.Errorf("APIProvider = %q, want %q", c.APIProvider(), ProviderTonapi)
	}
	if c.WalletVersion() != WalletV5R1 {
		t.Errorf("WalletVersion = %q, want %q", c.WalletVersion(), WalletV5R1)
	}
	if c.Seed() != strings.TrimSpace(testSeed) {
		t.Errorf("Seed should be trimmed")
	}
	if c.APIKey() != testAPIKey {
		t.Errorf("APIKey = %q, want %q", c.APIKey(), testAPIKey)
	}
}

func TestNewClient_ValidToncenter(t *testing.T) {
	c, err := NewClient(testSeed, testAPIKey, testCookieMap, WithAPIProvider(ProviderToncenter))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer c.Close()

	if c.APIProvider() != ProviderToncenter {
		t.Errorf("APIProvider = %q, want %q", c.APIProvider(), ProviderToncenter)
	}
}

func TestNewClient_DefaultProviderIsTonapi(t *testing.T) {
	c, err := NewClient(testSeed, testAPIKey, testCookieMap)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer c.Close()

	if c.APIProvider() != ProviderTonapi {
		t.Errorf("default provider should be tonapi, got %q", c.APIProvider())
	}
}

func TestNewClient_DefaultWalletVersionIsV5R1(t *testing.T) {
	c, err := NewClient(testSeed, testAPIKey, testCookieMap)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer c.Close()

	if c.WalletVersion() != WalletV5R1 {
		t.Errorf("default wallet version should be V5R1, got %q", c.WalletVersion())
	}
}

func TestNewClient_WalletV4R2(t *testing.T) {
	c, err := NewClient(testSeed, testAPIKey, testCookieMap, WithWalletVersion(WalletV4R2))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer c.Close()

	if c.WalletVersion() != WalletV4R2 {
		t.Errorf("WalletVersion = %q, want %q", c.WalletVersion(), WalletV4R2)
	}
}

func TestNewClient_WalletHighloadV2(t *testing.T) {
	c, err := NewClient(testSeed, testAPIKey, testCookieMap, WithWalletVersion(WalletHighloadV2))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer c.Close()

	if c.WalletVersion() != WalletHighloadV2 {
		t.Errorf("WalletVersion = %q, want %q", c.WalletVersion(), WalletHighloadV2)
	}
}

func TestNewClient_InvalidProvider(t *testing.T) {
	_, err := NewClient(testSeed, testAPIKey, testCookieMap, WithAPIProvider("infura"))
	if err == nil {
		t.Fatal("expected error for unsupported provider")
	}
	var cfgErr *ConfigurationError
	if !errors.As(err, &cfgErr) {
		t.Errorf("expected ConfigurationError, got %T: %v", err, err)
	}
}

func TestNewClient_InvalidWalletVersion(t *testing.T) {
	_, err := NewClient(testSeed, testAPIKey, testCookieMap, WithWalletVersion("V3R2"))
	if err == nil {
		t.Fatal("expected error for unsupported wallet version")
	}
	var cfgErr *ConfigurationError
	if !errors.As(err, &cfgErr) {
		t.Errorf("expected ConfigurationError, got %T: %v", err, err)
	}
}

func TestNewClient_EmptySeed(t *testing.T) {
	_, err := NewClient("", testAPIKey, testCookieMap)
	if err == nil {
		t.Fatal("expected error for empty seed")
	}
}

func TestNewClient_WhitespaceSeed(t *testing.T) {
	_, err := NewClient("   ", testAPIKey, testCookieMap)
	if err == nil {
		t.Fatal("expected error for whitespace seed")
	}
}

func TestNewClient_InvalidMnemonicLength(t *testing.T) {
	shortSeed := "word word word"
	_, err := NewClient(shortSeed, testAPIKey, testCookieMap)
	if err == nil {
		t.Fatal("expected error for invalid mnemonic length")
	}
}

func TestNewClient_EmptyAPIKey(t *testing.T) {
	_, err := NewClient(testSeed, "", testCookieMap, WithAPIProvider(ProviderTonapi))
	if err == nil {
		t.Fatal("expected error for empty api key with tonapi")
	}
}

func TestNewClient_LiteclientNoAPIKey(t *testing.T) {
	_, err := NewClient(testSeed, "", testCookieMap, WithAPIProvider(ProviderLiteclient))
	if err != nil {
		var wErr *WalletError
		if errors.As(err, &wErr) {
			t.Skipf("liteclient requires network: %v", err)
		}
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestNewClient_CookiesAsJSONString(t *testing.T) {
	c, err := NewClient(testSeed, testAPIKey, testCookies)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer c.Close()

	if c.cookies["stel_ssid"] != "test_ssid" {
		t.Errorf("stel_ssid = %q, want %q", c.cookies["stel_ssid"], "test_ssid")
	}
}

func TestNewClient_CookiesAsMapStringAny(t *testing.T) {
	input := map[string]any{
		"stel_ssid":      "val1",
		"stel_dt":        "val2",
		"stel_token":     "val3",
		"stel_ton_token": "val4",
	}
	c, err := NewClient(testSeed, testAPIKey, input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer c.Close()

	if c.cookies["stel_ssid"] != "val1" {
		t.Errorf("stel_ssid = %q, want %q", c.cookies["stel_ssid"], "val1")
	}
}

func TestNewClient_MissingCookieKey(t *testing.T) {
	bad := map[string]string{
		"stel_ssid": "x",
		"stel_dt":   "x",
	}
	_, err := NewClient(testSeed, testAPIKey, bad)
	if err == nil {
		t.Fatal("expected error for missing cookie keys")
	}
	var cookieErr *CookieError
	if !errors.As(err, &cookieErr) {
		t.Errorf("expected CookieError, got %T: %v", err, err)
	}
}

func TestNewClient_EmptyCookieValue(t *testing.T) {
	bad := map[string]string{
		"stel_ssid":      "x",
		"stel_dt":        "x",
		"stel_token":     "",
		"stel_ton_token": "x",
	}
	_, err := NewClient(testSeed, testAPIKey, bad)
	if err == nil {
		t.Fatal("expected error for empty cookie value")
	}
}

func TestNewClient_InvalidCookiesJSON(t *testing.T) {
	_, err := NewClient(testSeed, testAPIKey, "{not valid json}")
	if err == nil {
		t.Fatal("expected error for invalid JSON cookies")
	}
}

func TestNewClient_WithTimeout(t *testing.T) {
	c, err := NewClient(testSeed, testAPIKey, testCookieMap, WithTimeout(5*time.Second))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer c.Close()

	if c.timeout != 5*time.Second {
		t.Errorf("timeout = %v, want 5s", c.timeout)
	}
}

func TestNewClient_WithHeaders(t *testing.T) {
	custom := map[string]string{
		"user-agent": "TestAgent/1.0",
		"accept":     "application/json",
	}
	c, err := NewClient(testSeed, testAPIKey, testCookieMap, WithHeaders(custom))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer c.Close()

	if c.headers["user-agent"] != "TestAgent/1.0" {
		t.Errorf("user-agent = %q, want %q", c.headers["user-agent"], "TestAgent/1.0")
	}
}

func TestNewClient_WithDefaultHeaders(t *testing.T) {
	c, err := NewClient(testSeed, testAPIKey, testCookieMap, WithDefaultHeaders())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer c.Close()

	if c.headers["user-agent"] != BaseHeaders["user-agent"] {
		t.Errorf("should have base headers")
	}
}

func TestNewClient_HasDeviceInfo(t *testing.T) {
	c, err := NewClient(testSeed, testAPIKey, testCookieMap)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer c.Close()

	if c.deviceInfo == "" {
		t.Error("deviceInfo should not be empty")
	}
}

func TestNewClient_HasHTTPClient(t *testing.T) {
	c, err := NewClient(testSeed, testAPIKey, testCookieMap)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer c.Close()

	if c.httpClient == nil {
		t.Error("httpClient should not be nil")
	}
}

func TestNewClient_LoggerNotNil(t *testing.T) {
	c, err := NewClient(testSeed, testAPIKey, testCookieMap)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer c.Close()

	if c.Logger() == nil {
		t.Error("Logger should not be nil")
	}
}

func TestClient_Close(t *testing.T) {
	c, err := NewClient(testSeed, testAPIKey, testCookieMap)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if err := c.Close(); err != nil {
		t.Fatalf("Close error: %v", err)
	}
}

func TestClient_Close_NilBlockchain(t *testing.T) {
	c := &Client{}
	if err := c.Close(); err != nil {
		t.Fatalf("Close with nil bc should not error: %v", err)
	}
}

func TestClient_Call_DefaultPageURL(t *testing.T) {
	c, transport, _ := newTestClient(t)

	transport.addPageResponse(FragmentBaseURL)
	transport.addAPIResponse("testMethod", map[string]any{"status": "ok"})

	result, err := c.Call(context.Background(), "testMethod", nil, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result["status"] != "ok" {
		t.Errorf("status = %v, want ok", result["status"])
	}
}

func TestClient_Call_WithPageURL(t *testing.T) {
	c, transport, _ := newTestClient(t)

	transport.addPageResponse(StarsPage)
	transport.addAPIResponse("searchStarsRecipient", map[string]any{
		"found": map[string]any{"recipient": fakeRecipient},
	})

	result, err := c.Call(context.Background(), "searchStarsRecipient", map[string]any{
		"query": "test",
	}, StarsPage)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if getRecipient(result) != fakeRecipient {
		t.Errorf("recipient = %q, want %q", getRecipient(result), fakeRecipient)
	}
}

func TestClient_Call_NilDataBecomesEmptyMap(t *testing.T) {
	c, transport, _ := newTestClient(t)

	transport.addPageResponse(FragmentBaseURL)
	transport.addAPIResponse("testMethod", map[string]any{"ok": true})

	result, err := c.Call(context.Background(), "testMethod", nil, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result["ok"] != true {
		t.Errorf("ok = %v, want true", result["ok"])
	}
}
