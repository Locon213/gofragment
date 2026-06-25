package gofragment

import (
	"context"
	"errors"
	"testing"
)

func TestPurchaseStars_AmountTooLow(t *testing.T) {
	c, _, _ := newTestClient(t)
	_, err := c.PurchaseStars(context.Background(), "@user", StarsPurchaseMin-1)
	if err == nil {
		t.Fatal("expected error for amount below minimum")
	}
	var cfgErr *ConfigurationError
	if !errors.As(err, &cfgErr) {
		t.Errorf("expected ConfigurationError, got %T: %v", err, err)
	}
}

func TestPurchaseStars_AmountTooHigh(t *testing.T) {
	c, _, _ := newTestClient(t)
	_, err := c.PurchaseStars(context.Background(), "@user", StarsPurchaseMax+1)
	if err == nil {
		t.Fatal("expected error for amount above maximum")
	}
}

func TestPurchaseStars_InvalidPaymentMethod(t *testing.T) {
	c, _, _ := newTestClient(t)
	_, err := c.PurchaseStars(context.Background(), "@user", 500, WithPaymentMethod(PaymentMethod("btc")))
	if err == nil {
		t.Fatal("expected error for invalid payment method")
	}
	if !contains(err.Error(), "Invalid payment method") {
		t.Errorf("should mention invalid payment method: %q", err.Error())
	}
}

func TestPurchaseStars_Success(t *testing.T) {
	c, transport, bc := newTestClient(t)

	transport.addPageResponse(StarsPage)
	transport.addAPIResponse("searchStarsRecipient", map[string]any{
		"found": map[string]any{"recipient": fakeRecipient},
	})
	transport.addAPIResponse("updateStarsBuyState", map[string]any{})
	transport.addAPIResponse("initBuyStarsRequest", map[string]any{
		"req_id": fakeReqID,
		"amount": "0.5",
	})
	transport.addAPIResponse("getBuyStarsLink", map[string]any{
		"transaction": map[string]any{
			"messages": []any{
				map[string]any{"address": "0:abc", "amount": "500000000", "payload": ""},
			},
		},
	})

	result, err := c.PurchaseStars(context.Background(), "@user", 500)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.TransactionID != fakeTxHash {
		t.Errorf("TransactionID = %q, want %q", result.TransactionID, fakeTxHash)
	}
	if result.Username != "@user" {
		t.Errorf("Username = %q, want @user", result.Username)
	}
	if result.Amount != 500 {
		t.Errorf("Amount = %d, want 500", result.Amount)
	}
	if !bc.processCalled {
		t.Error("ProcessTransaction should have been called")
	}
}

func TestPurchaseStars_PassesPaymentMethod(t *testing.T) {
	c, transport, bc := newTestClient(t)

	transport.addPageResponse(StarsPage)
	transport.addAPIResponse("searchStarsRecipient", map[string]any{
		"found": map[string]any{"recipient": fakeRecipient},
	})
	transport.addAPIResponse("updateStarsBuyState", map[string]any{})
	transport.addAPIResponse("initBuyStarsRequest", map[string]any{
		"req_id": fakeReqID,
		"amount": "0.5",
	})
	transport.addAPIResponse("getBuyStarsLink", map[string]any{
		"transaction": map[string]any{
			"messages": []any{
				map[string]any{"address": "0:abc", "amount": "500000000", "payload": ""},
			},
		},
	})

	_, err := c.PurchaseStars(context.Background(), "@user", 500, WithPaymentMethod(PayUSDTGram))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if bc.lastPayMethod != PayUSDTGram {
		t.Errorf("payment method = %q, want %q", bc.lastPayMethod, PayUSDTGram)
	}
}

func TestPurchaseStars_UserNotFound(t *testing.T) {
	c, transport, _ := newTestClient(t)

	transport.addPageResponse(StarsPage)
	transport.addAPIResponse("searchStarsRecipient", map[string]any{
		"found": map[string]any{},
	})

	_, err := c.PurchaseStars(context.Background(), "@ghost", 500)
	if err == nil {
		t.Fatal("expected error")
	}
	var nfErr *UserNotFoundError
	if !errors.As(err, &nfErr) {
		t.Errorf("expected UserNotFoundError, got %T: %v", err, err)
	}
}

func TestPurchaseStars_NotAUser(t *testing.T) {
	c, transport, _ := newTestClient(t)

	transport.addPageResponse(StarsPage)
	transport.addAPIResponse("searchStarsRecipient", map[string]any{
		"error": "Please enter a username assigned to a user.",
	})

	_, err := c.PurchaseStars(context.Background(), "@channel", 500)
	if err == nil {
		t.Fatal("expected error")
	}
	var nfErr *UserNotFoundError
	if !errors.As(err, &nfErr) {
		t.Errorf("expected UserNotFoundError, got %T: %v", err, err)
	}
}

func TestPurchaseStars_MissingReqID(t *testing.T) {
	c, transport, _ := newTestClient(t)

	transport.addPageResponse(StarsPage)
	transport.addAPIResponse("searchStarsRecipient", map[string]any{
		"found": map[string]any{"recipient": fakeRecipient},
	})
	transport.addAPIResponse("updateStarsBuyState", map[string]any{})
	transport.addAPIResponse("initBuyStarsRequest", map[string]any{
		"amount": "0.5",
	})

	_, err := c.PurchaseStars(context.Background(), "@user", 500)
	if err == nil {
		t.Fatal("expected error for missing req_id")
	}
	var apiErr *FragmentAPIError
	if !errors.As(err, &apiErr) {
		t.Errorf("expected FragmentAPIError, got %T: %v", err, err)
	}
}

func TestPurchaseStars_NeedVerify(t *testing.T) {
	c, transport, _ := newTestClient(t)

	transport.addPageResponse(StarsPage)
	transport.addAPIResponse("searchStarsRecipient", map[string]any{
		"found": map[string]any{"recipient": fakeRecipient},
	})
	transport.addAPIResponse("updateStarsBuyState", map[string]any{})
	transport.addAPIResponse("initBuyStarsRequest", map[string]any{
		"req_id": fakeReqID,
		"amount": "0.5",
	})
	transport.addAPIResponse("getBuyStarsLink", map[string]any{
		"need_verify": true,
	})

	_, err := c.PurchaseStars(context.Background(), "@user", 500)
	if err == nil {
		t.Fatal("expected error for KYC")
	}
	var vErr *VerificationError
	if !errors.As(err, &vErr) {
		t.Errorf("expected VerificationError, got %T: %v", err, err)
	}
}

func TestPurchaseStars_ShowSenderOption(t *testing.T) {
	c, transport, _ := newTestClient(t)

	transport.addPageResponse(StarsPage)
	transport.addAPIResponse("searchStarsRecipient", map[string]any{
		"found": map[string]any{"recipient": fakeRecipient},
	})
	transport.addAPIResponse("updateStarsBuyState", map[string]any{})
	transport.addAPIResponse("initBuyStarsRequest", map[string]any{
		"req_id": fakeReqID,
		"amount": "0.5",
	})
	transport.addAPIResponse("getBuyStarsLink", map[string]any{
		"transaction": map[string]any{
			"messages": []any{
				map[string]any{"address": "0:abc", "amount": "500000000", "payload": ""},
			},
		},
	})

	_, err := c.PurchaseStars(context.Background(), "@user", 500, WithShowSender(false))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestPurchasePremium_InvalidMonths(t *testing.T) {
	c, _, _ := newTestClient(t)
	_, err := c.PurchasePremium(context.Background(), "@user", 1)
	if err == nil {
		t.Fatal("expected error for invalid months")
	}
}

func TestPurchasePremium_Success(t *testing.T) {
	c, transport, bc := newTestClient(t)

	transport.addPageResponse(PremiumPage)
	transport.addAPIResponse("searchPremiumGiftRecipient", map[string]any{
		"found": map[string]any{"recipient": fakeRecipient},
	})
	transport.addAPIResponse("updatePremiumState", map[string]any{})
	transport.addAPIResponse("initGiftPremiumRequest", map[string]any{
		"req_id": fakeReqID,
		"amount": "5.0",
	})
	transport.addAPIResponse("getGiftPremiumLink", map[string]any{
		"transaction": map[string]any{
			"messages": []any{
				map[string]any{"address": "0:abc", "amount": "5000000000", "payload": ""},
			},
		},
	})

	result, err := c.PurchasePremium(context.Background(), "@user", 12)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.TransactionID != fakeTxHash {
		t.Errorf("TransactionID = %q, want %q", result.TransactionID, fakeTxHash)
	}
	if result.Username != "@user" {
		t.Errorf("Username = %q, want @user", result.Username)
	}
	if result.Amount != 12 {
		t.Errorf("Amount = %d, want 12", result.Amount)
	}
	if !bc.processCalled {
		t.Error("ProcessTransaction should have been called")
	}
}

func TestPurchasePremium_AlreadySubscribed(t *testing.T) {
	c, transport, _ := newTestClient(t)

	transport.addPageResponse(PremiumPage)
	transport.addAPIResponse("searchPremiumGiftRecipient", map[string]any{
		"found": map[string]any{"recipient": fakeRecipient},
	})
	transport.addAPIResponse("updatePremiumState", map[string]any{})
	transport.addAPIResponse("initGiftPremiumRequest", map[string]any{
		"error": "This user is already subscribed to Telegram Premium.",
	})

	_, err := c.PurchasePremium(context.Background(), "@user", 12)
	if err == nil {
		t.Fatal("expected error")
	}
	var subErr *AlreadySubscribedError
	if !errors.As(err, &subErr) {
		t.Errorf("expected AlreadySubscribedError, got %T: %v", err, err)
	}
}

func TestPurchasePremium_UserNotFound(t *testing.T) {
	c, transport, _ := newTestClient(t)

	transport.addPageResponse(PremiumPage)
	transport.addAPIResponse("searchPremiumGiftRecipient", map[string]any{
		"found": map[string]any{},
	})

	_, err := c.PurchasePremium(context.Background(), "@ghost", 12)
	if err == nil {
		t.Fatal("expected error")
	}
	var nfErr *UserNotFoundError
	if !errors.As(err, &nfErr) {
		t.Errorf("expected UserNotFoundError, got %T: %v", err, err)
	}
}

func TestPurchasePremium_InvalidPaymentMethod(t *testing.T) {
	c, _, _ := newTestClient(t)
	_, err := c.PurchasePremium(context.Background(), "@user", 12, WithPaymentMethod(PaymentMethod("btc")))
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestPurchasePremium_NeedVerify(t *testing.T) {
	c, transport, _ := newTestClient(t)

	transport.addPageResponse(PremiumPage)
	transport.addAPIResponse("searchPremiumGiftRecipient", map[string]any{
		"found": map[string]any{"recipient": fakeRecipient},
	})
	transport.addAPIResponse("updatePremiumState", map[string]any{})
	transport.addAPIResponse("initGiftPremiumRequest", map[string]any{
		"req_id": fakeReqID,
		"amount": "5.0",
	})
	transport.addAPIResponse("getGiftPremiumLink", map[string]any{
		"need_verify": true,
	})

	_, err := c.PurchasePremium(context.Background(), "@user", 12)
	if err == nil {
		t.Fatal("expected KYC error")
	}
	var vErr *VerificationError
	if !errors.As(err, &vErr) {
		t.Errorf("expected VerificationError, got %T: %v", err, err)
	}
}

func TestPurchasePremium_MissingReqID(t *testing.T) {
	c, transport, _ := newTestClient(t)

	transport.addPageResponse(PremiumPage)
	transport.addAPIResponse("searchPremiumGiftRecipient", map[string]any{
		"found": map[string]any{"recipient": fakeRecipient},
	})
	transport.addAPIResponse("updatePremiumState", map[string]any{})
	transport.addAPIResponse("initGiftPremiumRequest", map[string]any{
		"amount": "5.0",
	})

	_, err := c.PurchasePremium(context.Background(), "@user", 12)
	if err == nil {
		t.Fatal("expected error for missing req_id")
	}
	var apiErr *FragmentAPIError
	if !errors.As(err, &apiErr) {
		t.Errorf("expected FragmentAPIError, got %T: %v", err, err)
	}
}
