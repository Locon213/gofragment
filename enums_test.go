package gofragment

import "testing"

func TestPaymentMethod_Valid(t *testing.T) {
	valid := ValidPaymentMethods()
	for _, m := range valid {
		if !m.Valid() {
			t.Errorf("%q should be valid", m)
		}
	}
}

func TestPaymentMethod_Invalid(t *testing.T) {
	invalid := PaymentMethod("btc")
	if invalid.Valid() {
		t.Errorf("%q should be invalid", invalid)
	}
}

func TestPaymentMethod_ValidCount(t *testing.T) {
	if len(ValidPaymentMethods()) != 7 {
		t.Errorf("expected 7 payment methods, got %d", len(ValidPaymentMethods()))
	}
}

func TestWalletVersion_Valid(t *testing.T) {
	valid := ValidWalletVersions()
	for _, v := range valid {
		if !v.Valid() {
			t.Errorf("%q should be valid", v)
		}
	}
}

func TestWalletVersion_Invalid(t *testing.T) {
	invalid := WalletVersion("V3R2")
	if invalid.Valid() {
		t.Errorf("%q should be invalid", invalid)
	}
}

func TestWalletVersion_ValidCount(t *testing.T) {
	if len(ValidWalletVersions()) != 4 {
		t.Errorf("expected 4 wallet versions, got %d", len(ValidWalletVersions()))
	}
}

func TestAPIProvider_Valid(t *testing.T) {
	valid := ValidAPIProviders()
	for _, p := range valid {
		if !p.Valid() {
			t.Errorf("%q should be valid", p)
		}
	}
}

func TestAPIProvider_Invalid(t *testing.T) {
	invalid := APIProvider("infura")
	if invalid.Valid() {
		t.Errorf("%q should be invalid", invalid)
	}
}

func TestAPIProvider_ValidCount(t *testing.T) {
	if len(ValidAPIProviders()) != 3 {
		t.Errorf("expected 3 API providers, got %d", len(ValidAPIProviders()))
	}
}

func TestSortOrderConstants(t *testing.T) {
	cases := []SortOrder{SortPriceDesc, SortPriceAsc, SortListed, SortEnding}
	for _, s := range cases {
		if string(s) == "" {
			t.Errorf("sort order should not be empty")
		}
	}
}

func TestAuctionFilterConstants(t *testing.T) {
	if FilterAuction != "auction" {
		t.Errorf("FilterAuction = %q, want %q", FilterAuction, "auction")
	}
	if FilterSale != "sale" {
		t.Errorf("FilterSale = %q, want %q", FilterSale, "sale")
	}
	if FilterSold != "sold" {
		t.Errorf("FilterSold = %q, want %q", FilterSold, "sold")
	}
	if FilterAvailable != "" {
		t.Errorf("FilterAvailable = %q, want empty", FilterAvailable)
	}
}

func TestFmtSupportedPaymentMethods(t *testing.T) {
	result := fmtSupportedPaymentMethods()
	if result == "" {
		t.Error("expected non-empty string")
	}
	for _, m := range ValidPaymentMethods() {
		if !contains(result, string(m)) {
			t.Errorf("expected %q to contain %q", result, m)
		}
	}
}
