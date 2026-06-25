package gofragment

import (
	"context"
	"errors"
	"testing"
)

func TestGiveawayStars_WinnersTooLow(t *testing.T) {
	c, _, _ := newTestClient(t)
	_, err := c.GiveawayStars(context.Background(), "@channel", StarsWinnersMin-1, StarsGiveawayMin)
	if err == nil {
		t.Fatal("expected error for winners below minimum")
	}
}

func TestGiveawayStars_WinnersTooHigh(t *testing.T) {
	c, _, _ := newTestClient(t)
	_, err := c.GiveawayStars(context.Background(), "@channel", StarsWinnersMax+1, StarsGiveawayMin)
	if err == nil {
		t.Fatal("expected error for winners above maximum")
	}
}

func TestGiveawayStars_AmountTooLow(t *testing.T) {
	c, _, _ := newTestClient(t)
	_, err := c.GiveawayStars(context.Background(), "@channel", StarsWinnersMin, StarsGiveawayMin-1)
	if err == nil {
		t.Fatal("expected error for amount below minimum")
	}
}

func TestGiveawayStars_AmountTooHigh(t *testing.T) {
	c, _, _ := newTestClient(t)
	_, err := c.GiveawayStars(context.Background(), "@channel", StarsWinnersMin, StarsGiveawayMax+1)
	if err == nil {
		t.Fatal("expected error for amount above maximum")
	}
}

func TestGiveawayStars_InvalidPaymentMethod(t *testing.T) {
	c, _, _ := newTestClient(t)
	_, err := c.GiveawayStars(context.Background(), "@channel", 1, 500, WithGiveawayPaymentMethod(PaymentMethod("btc")))
	if err == nil {
		t.Fatal("expected error for invalid payment method")
	}
}

func TestGiveawayStars_Success(t *testing.T) {
	c, transport, bc := newTestClient(t)

	transport.addPageResponse(StarsGiveawayPage)
	transport.addAPIResponse("searchStarsGiveawayRecipient", map[string]any{
		"found": map[string]any{"recipient": fakeRecipient},
	})
	transport.addAPIResponse("updateStarsGiveawayState", map[string]any{})
	transport.addAPIResponse("updateStarsGiveawayPrices", map[string]any{})
	transport.addAPIResponse("initGiveawayStarsRequest", map[string]any{
		"req_id": fakeReqID,
		"amount": "3.0",
	})
	transport.addAPIResponse("getGiveawayStarsLink", map[string]any{
		"transaction": map[string]any{
			"messages": []any{
				map[string]any{"address": "0:abc", "amount": "3000000000", "payload": ""},
			},
		},
	})

	result, err := c.GiveawayStars(context.Background(), "@channel", 3, 1000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.TransactionID != fakeTxHash {
		t.Errorf("TransactionID = %q, want %q", result.TransactionID, fakeTxHash)
	}
	if result.Channel != "@channel" {
		t.Errorf("Channel = %q, want @channel", result.Channel)
	}
	if result.Winners != 3 {
		t.Errorf("Winners = %d, want 3", result.Winners)
	}
	if result.Amount != 1000 {
		t.Errorf("Amount = %d, want 1000", result.Amount)
	}
	if !bc.processCalled {
		t.Error("ProcessTransaction should have been called")
	}
}

func TestGiveawayStars_PassesPaymentMethod(t *testing.T) {
	c, transport, bc := newTestClient(t)

	transport.addPageResponse(StarsGiveawayPage)
	transport.addAPIResponse("searchStarsGiveawayRecipient", map[string]any{
		"found": map[string]any{"recipient": fakeRecipient},
	})
	transport.addAPIResponse("updateStarsGiveawayState", map[string]any{})
	transport.addAPIResponse("updateStarsGiveawayPrices", map[string]any{})
	transport.addAPIResponse("initGiveawayStarsRequest", map[string]any{
		"req_id": fakeReqID,
		"amount": "3.0",
	})
	transport.addAPIResponse("getGiveawayStarsLink", map[string]any{
		"transaction": map[string]any{
			"messages": []any{
				map[string]any{"address": "0:abc", "amount": "3000000000", "payload": ""},
			},
		},
	})

	_, err := c.GiveawayStars(context.Background(), "@channel", 3, 1000, WithGiveawayPaymentMethod(PayUSDTGram))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if bc.lastPayMethod != PayUSDTGram {
		t.Errorf("payment method = %q, want %q", bc.lastPayMethod, PayUSDTGram)
	}
}

func TestGiveawayStars_ChannelNotFound(t *testing.T) {
	c, transport, _ := newTestClient(t)

	transport.addPageResponse(StarsGiveawayPage)
	transport.addAPIResponse("searchStarsGiveawayRecipient", map[string]any{
		"found": map[string]any{},
	})

	_, err := c.GiveawayStars(context.Background(), "@ghost", 1, 500)
	if err == nil {
		t.Fatal("expected error")
	}
	var nfErr *UserNotFoundError
	if !errors.As(err, &nfErr) {
		t.Errorf("expected UserNotFoundError, got %T: %v", err, err)
	}
}

func TestGiveawayStars_MissingReqID(t *testing.T) {
	c, transport, _ := newTestClient(t)

	transport.addPageResponse(StarsGiveawayPage)
	transport.addAPIResponse("searchStarsGiveawayRecipient", map[string]any{
		"found": map[string]any{"recipient": fakeRecipient},
	})
	transport.addAPIResponse("updateStarsGiveawayState", map[string]any{})
	transport.addAPIResponse("updateStarsGiveawayPrices", map[string]any{})
	transport.addAPIResponse("initGiveawayStarsRequest", map[string]any{
		"amount": "3.0",
	})

	_, err := c.GiveawayStars(context.Background(), "@channel", 3, 1000)
	if err == nil {
		t.Fatal("expected error for missing req_id")
	}
	var apiErr *FragmentAPIError
	if !errors.As(err, &apiErr) {
		t.Errorf("expected FragmentAPIError, got %T: %v", err, err)
	}
}

func TestGiveawayStars_NeedVerify(t *testing.T) {
	c, transport, _ := newTestClient(t)

	transport.addPageResponse(StarsGiveawayPage)
	transport.addAPIResponse("searchStarsGiveawayRecipient", map[string]any{
		"found": map[string]any{"recipient": fakeRecipient},
	})
	transport.addAPIResponse("updateStarsGiveawayState", map[string]any{})
	transport.addAPIResponse("updateStarsGiveawayPrices", map[string]any{})
	transport.addAPIResponse("initGiveawayStarsRequest", map[string]any{
		"req_id": fakeReqID,
		"amount": "3.0",
	})
	transport.addAPIResponse("getGiveawayStarsLink", map[string]any{
		"need_verify": true,
	})

	_, err := c.GiveawayStars(context.Background(), "@channel", 3, 1000)
	if err == nil {
		t.Fatal("expected KYC error")
	}
	var vErr *VerificationError
	if !errors.As(err, &vErr) {
		t.Errorf("expected VerificationError, got %T: %v", err, err)
	}
}

func TestGiveawayPremium_WinnersTooLow(t *testing.T) {
	c, _, _ := newTestClient(t)
	_, err := c.GiveawayPremium(context.Background(), "@channel", PremiumWinnersMin-1, 12)
	if err == nil {
		t.Fatal("expected error for winners below minimum")
	}
}

func TestGiveawayPremium_WinnersTooHigh(t *testing.T) {
	c, _, _ := newTestClient(t)
	_, err := c.GiveawayPremium(context.Background(), "@channel", PremiumWinnersMax+1, 12)
	if err == nil {
		t.Fatal("expected error for winners above maximum")
	}
}

func TestGiveawayPremium_InvalidMonths(t *testing.T) {
	c, _, _ := newTestClient(t)
	_, err := c.GiveawayPremium(context.Background(), "@channel", 1, 1)
	if err == nil {
		t.Fatal("expected error for invalid months")
	}
}

func TestGiveawayPremium_InvalidPaymentMethod(t *testing.T) {
	c, _, _ := newTestClient(t)
	_, err := c.GiveawayPremium(context.Background(), "@channel", 1, 12, WithGiveawayPaymentMethod(PaymentMethod("btc")))
	if err == nil {
		t.Fatal("expected error for invalid payment method")
	}
}

func TestGiveawayPremium_Success(t *testing.T) {
	c, transport, bc := newTestClient(t)

	transport.addPageResponse(PremiumGiveawayPage)
	transport.addAPIResponse("searchPremiumGiveawayRecipient", map[string]any{
		"found": map[string]any{"recipient": fakeRecipient},
	})
	transport.addAPIResponse("updatePremiumGiveawayState", map[string]any{})
	transport.addAPIResponse("updatePremiumGiveawayPrices", map[string]any{})
	transport.addAPIResponse("initGiveawayPremiumRequest", map[string]any{
		"req_id": fakeReqID,
		"amount": "10.0",
	})
	transport.addAPIResponse("getGiveawayPremiumLink", map[string]any{
		"transaction": map[string]any{
			"messages": []any{
				map[string]any{"address": "0:abc", "amount": "10000000000", "payload": ""},
			},
		},
	})

	result, err := c.GiveawayPremium(context.Background(), "@channel", 5, 12)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.TransactionID != fakeTxHash {
		t.Errorf("TransactionID = %q, want %q", result.TransactionID, fakeTxHash)
	}
	if result.Channel != "@channel" {
		t.Errorf("Channel = %q, want @channel", result.Channel)
	}
	if result.Winners != 5 {
		t.Errorf("Winners = %d, want 5", result.Winners)
	}
	if result.Amount != 12 {
		t.Errorf("Amount = %d, want 12", result.Amount)
	}
	if !bc.processCalled {
		t.Error("ProcessTransaction should have been called")
	}
}

func TestGiveawayPremium_ChannelNotFound(t *testing.T) {
	c, transport, _ := newTestClient(t)

	transport.addPageResponse(PremiumGiveawayPage)
	transport.addAPIResponse("searchPremiumGiveawayRecipient", map[string]any{
		"found": map[string]any{},
	})

	_, err := c.GiveawayPremium(context.Background(), "@ghost", 1, 12)
	if err == nil {
		t.Fatal("expected error")
	}
	var nfErr *UserNotFoundError
	if !errors.As(err, &nfErr) {
		t.Errorf("expected UserNotFoundError, got %T: %v", err, err)
	}
}

func TestGiveawayPremium_NeedVerify(t *testing.T) {
	c, transport, _ := newTestClient(t)

	transport.addPageResponse(PremiumGiveawayPage)
	transport.addAPIResponse("searchPremiumGiveawayRecipient", map[string]any{
		"found": map[string]any{"recipient": fakeRecipient},
	})
	transport.addAPIResponse("updatePremiumGiveawayState", map[string]any{})
	transport.addAPIResponse("updatePremiumGiveawayPrices", map[string]any{})
	transport.addAPIResponse("initGiveawayPremiumRequest", map[string]any{
		"req_id": fakeReqID,
		"amount": "10.0",
	})
	transport.addAPIResponse("getGiveawayPremiumLink", map[string]any{
		"need_verify": true,
	})

	_, err := c.GiveawayPremium(context.Background(), "@channel", 5, 12)
	if err == nil {
		t.Fatal("expected KYC error")
	}
	var vErr *VerificationError
	if !errors.As(err, &vErr) {
		t.Errorf("expected VerificationError, got %T: %v", err, err)
	}
}
