package gofragment

import (
	"strings"
	"testing"
)

func TestWalletInfo_String(t *testing.T) {
	w := &WalletInfo{
		Address:     "UQTest123",
		State:       "active",
		GramBalance: 10.5,
		USDTBalance: 5.2,
	}
	s := w.String()
	if !strings.Contains(s, "UQTest123") {
		t.Errorf("String should contain address: %q", s)
	}
	if !strings.Contains(s, "active") {
		t.Errorf("String should contain state: %q", s)
	}
	if !strings.Contains(s, "10.5000") {
		t.Errorf("String should contain gram balance: %q", s)
	}
	if !strings.Contains(s, "5.2000") {
		t.Errorf("String should contain usdt balance: %q", s)
	}
}

func TestStarsResult_String(t *testing.T) {
	r := &StarsResult{
		TransactionID: "abc123",
		Username:      "@user",
		Amount:        500,
	}
	s := r.String()
	if !strings.Contains(s, "@user") {
		t.Errorf("String should contain username: %q", s)
	}
	if !strings.Contains(s, "500") {
		t.Errorf("String should contain amount: %q", s)
	}
	if !strings.Contains(s, "abc123") {
		t.Errorf("String should contain tx id: %q", s)
	}
}

func TestPremiumResult_String(t *testing.T) {
	r := &PremiumResult{
		TransactionID: "tx456",
		Username:      "@user",
		Amount:        12,
	}
	s := r.String()
	if !strings.Contains(s, "12") {
		t.Errorf("String should contain months: %q", s)
	}
	if !strings.Contains(s, "tx456") {
		t.Errorf("String should contain tx id: %q", s)
	}
}

func TestStarsGiveawayResult_String(t *testing.T) {
	r := &StarsGiveawayResult{
		TransactionID: "tx789",
		Channel:       "@channel",
		Winners:       3,
		Amount:        1000,
	}
	s := r.String()
	if !strings.Contains(s, "@channel") {
		t.Errorf("String should contain channel: %q", s)
	}
	if !strings.Contains(s, "3") {
		t.Errorf("String should contain winners: %q", s)
	}
	if !strings.Contains(s, "1000") {
		t.Errorf("String should contain amount: %q", s)
	}
}

func TestPremiumGiveawayResult_String(t *testing.T) {
	r := &PremiumGiveawayResult{
		TransactionID: "tx012",
		Channel:       "@channel",
		Winners:       5,
		Amount:        6,
	}
	s := r.String()
	if !strings.Contains(s, "5") {
		t.Errorf("String should contain winners: %q", s)
	}
	if !strings.Contains(s, "6") {
		t.Errorf("String should contain months: %q", s)
	}
}

func TestAdsTopupResult_String(t *testing.T) {
	r := &AdsTopupResult{
		TransactionID: "tx345",
		Username:      "@user",
		Amount:        100,
	}
	s := r.String()
	if !strings.Contains(s, "@user") {
		t.Errorf("String should contain username: %q", s)
	}
	if !strings.Contains(s, "100") {
		t.Errorf("String should contain amount: %q", s)
	}
}

func TestAdsRechargeResult_String(t *testing.T) {
	r := &AdsRechargeResult{
		TransactionID: "tx678",
		Amount:        500,
	}
	s := r.String()
	if !strings.Contains(s, "500") {
		t.Errorf("String should contain amount: %q", s)
	}
	if !strings.Contains(s, "tx678") {
		t.Errorf("String should contain tx id: %q", s)
	}
}

func TestLoginCodeResult_String_WithCode(t *testing.T) {
	r := &LoginCodeResult{
		Number:         "+1234567890",
		Code:           "12345",
		ActiveSessions: 2,
	}
	s := r.String()
	if !strings.Contains(s, "12345") {
		t.Errorf("String should contain code: %q", s)
	}
	if !strings.Contains(s, "2") {
		t.Errorf("String should contain sessions: %q", s)
	}
}

func TestLoginCodeResult_String_WithoutCode(t *testing.T) {
	r := &LoginCodeResult{
		Number:         "+1234567890",
		Code:           "",
		ActiveSessions: 0,
	}
	s := r.String()
	if !strings.Contains(s, "None") {
		t.Errorf("String should contain 'None' for empty code: %q", s)
	}
}

func TestTerminateSessionsResult_String(t *testing.T) {
	r := &TerminateSessionsResult{
		Number:  "+1234567890",
		Message: "Sessions terminated",
	}
	s := r.String()
	if !strings.Contains(s, "+1234567890") {
		t.Errorf("String should contain number: %q", s)
	}
	if !strings.Contains(s, "Sessions terminated") {
		t.Errorf("String should contain message: %q", s)
	}
}

func TestUsernamesResult_String(t *testing.T) {
	r := &UsernamesResult{
		Items:        []AuctionItem{{Slug: "test", Name: "test"}},
		NextOffsetID: "offset_5",
	}
	s := r.String()
	if !strings.Contains(s, "1") {
		t.Errorf("String should contain item count: %q", s)
	}
	if !strings.Contains(s, "offset_5") {
		t.Errorf("String should contain next offset: %q", s)
	}
}

func TestNumbersResult_String(t *testing.T) {
	r := &NumbersResult{
		Items:        []AuctionItem{{Slug: "number/123", Name: "+123"}},
		NextOffsetID: "",
	}
	s := r.String()
	if !strings.Contains(s, "1") {
		t.Errorf("String should contain item count: %q", s)
	}
}

func TestGiftsResult_String(t *testing.T) {
	r := &GiftsResult{
		Items:      []AuctionItem{{Slug: "gift/test", Name: "Test"}},
		NextOffset: 20,
	}
	s := r.String()
	if !strings.Contains(s, "1") {
		t.Errorf("String should contain item count: %q", s)
	}
	if !strings.Contains(s, "20") {
		t.Errorf("String should contain next offset: %q", s)
	}
}

func TestCookieResult_String(t *testing.T) {
	r := &CookieResult{
		Cookies: map[string]string{
			"stel_ssid": "x",
			"stel_dt":   "x",
		},
		Expires: "2026-01-01T00:00:00Z",
	}
	s := r.String()
	if !strings.Contains(s, "2") {
		t.Errorf("String should contain key count: %q", s)
	}
	if !strings.Contains(s, "2026-01-01") {
		t.Errorf("String should contain expires: %q", s)
	}
}

func TestAuctionItem_Fields(t *testing.T) {
	item := AuctionItem{
		Slug:   "username/test",
		Name:   "@test",
		Status: "On auction",
		Price:  "5.00",
		Date:   "2026-01-01",
	}
	if item.Slug != "username/test" {
		t.Errorf("Slug = %q", item.Slug)
	}
	if item.Name != "@test" {
		t.Errorf("Name = %q", item.Name)
	}
	if item.Status != "On auction" {
		t.Errorf("Status = %q", item.Status)
	}
	if item.Price != "5.00" {
		t.Errorf("Price = %q", item.Price)
	}
	if item.Date != "2026-01-01" {
		t.Errorf("Date = %q", item.Date)
	}
}
