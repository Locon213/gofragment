package gofragment

import (
	"context"
	"errors"
	"testing"
)

func TestTopupGram_AmountTooLow(t *testing.T) {
	c, _, _ := newTestClient(t)
	_, err := c.TopupGram(context.Background(), "@user", GramTopupMin-1)
	if err == nil {
		t.Fatal("expected error for amount below minimum")
	}
}

func TestTopupGram_AmountTooHigh(t *testing.T) {
	c, _, _ := newTestClient(t)
	_, err := c.TopupGram(context.Background(), "@user", GramTopupMax+1)
	if err == nil {
		t.Fatal("expected error for amount above maximum")
	}
}

func TestTopupGram_Success(t *testing.T) {
	c, transport, bc := newTestClient(t)

	transport.addPageResponse(AdsTopupPage)
	transport.addAPIResponse("updateAdsTopupState", map[string]any{})
	transport.addAPIResponse("searchAdsTopupRecipient", map[string]any{
		"found": map[string]any{"recipient": fakeRecipient},
	})
	transport.addAPIResponse("initAdsTopupRequest", map[string]any{
		"req_id": fakeReqID,
		"amount": "1.0",
	})
	transport.addAPIResponse("getAdsTopupLink", map[string]any{
		"transaction": map[string]any{
			"messages": []any{
				map[string]any{"address": "0:abc", "amount": "1000000000", "payload": ""},
			},
		},
	})

	result, err := c.TopupGram(context.Background(), "@user", 100)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.TransactionID != fakeTxHash {
		t.Errorf("TransactionID = %q, want %q", result.TransactionID, fakeTxHash)
	}
	if result.Username != "@user" {
		t.Errorf("Username = %q, want @user", result.Username)
	}
	if result.Amount != 100 {
		t.Errorf("Amount = %d, want 100", result.Amount)
	}
	if !bc.processCalled {
		t.Error("ProcessTransaction should have been called")
	}
}

func TestTopupGram_UserNotFound(t *testing.T) {
	c, transport, _ := newTestClient(t)

	transport.addPageResponse(AdsTopupPage)
	transport.addAPIResponse("updateAdsTopupState", map[string]any{})
	transport.addAPIResponse("searchAdsTopupRecipient", map[string]any{
		"found": map[string]any{},
	})

	_, err := c.TopupGram(context.Background(), "@ghost", 100)
	if err == nil {
		t.Fatal("expected error")
	}
	var nfErr *UserNotFoundError
	if !errors.As(err, &nfErr) {
		t.Errorf("expected UserNotFoundError, got %T: %v", err, err)
	}
}

func TestTopupGram_MissingReqID(t *testing.T) {
	c, transport, _ := newTestClient(t)

	transport.addPageResponse(AdsTopupPage)
	transport.addAPIResponse("updateAdsTopupState", map[string]any{})
	transport.addAPIResponse("searchAdsTopupRecipient", map[string]any{
		"found": map[string]any{"recipient": fakeRecipient},
	})
	transport.addAPIResponse("initAdsTopupRequest", map[string]any{
		"amount": "1.0",
	})

	_, err := c.TopupGram(context.Background(), "@user", 100)
	if err == nil {
		t.Fatal("expected error for missing req_id")
	}
	var apiErr *FragmentAPIError
	if !errors.As(err, &apiErr) {
		t.Errorf("expected FragmentAPIError, got %T: %v", err, err)
	}
}

func TestTopupGram_NeedVerify(t *testing.T) {
	c, transport, _ := newTestClient(t)

	transport.addPageResponse(AdsTopupPage)
	transport.addAPIResponse("updateAdsTopupState", map[string]any{})
	transport.addAPIResponse("searchAdsTopupRecipient", map[string]any{
		"found": map[string]any{"recipient": fakeRecipient},
	})
	transport.addAPIResponse("initAdsTopupRequest", map[string]any{
		"req_id": fakeReqID,
		"amount": "1.0",
	})
	transport.addAPIResponse("getAdsTopupLink", map[string]any{
		"need_verify": true,
	})

	_, err := c.TopupGram(context.Background(), "@user", 100)
	if err == nil {
		t.Fatal("expected KYC error")
	}
	var vErr *VerificationError
	if !errors.As(err, &vErr) {
		t.Errorf("expected VerificationError, got %T: %v", err, err)
	}
}

func TestRechargeAds_AmountTooLow(t *testing.T) {
	c, _, _ := newTestClient(t)
	_, err := c.RechargeAds(context.Background(), "@channel", GramTopupMin-1)
	if err == nil {
		t.Fatal("expected error for amount below minimum")
	}
}

func TestRechargeAds_AmountTooHigh(t *testing.T) {
	c, _, _ := newTestClient(t)
	_, err := c.RechargeAds(context.Background(), "@channel", GramTopupMax+1)
	if err == nil {
		t.Fatal("expected error for amount above maximum")
	}
}

func TestRechargeAds_Success(t *testing.T) {
	c, transport, bc := newTestClient(t)

	transport.addPageResponse(AdsTopupPage)
	transport.addAPIResponse("updateAdsState", map[string]any{})
	transport.addAPIResponse("initAdsRechargeRequest", map[string]any{
		"req_id": fakeReqID,
	})
	transport.addAPIResponse("getAdsRechargeLink", map[string]any{
		"transaction": map[string]any{
			"messages": []any{
				map[string]any{"address": "0:abc", "amount": "500000000", "payload": ""},
			},
		},
	})

	result, err := c.RechargeAds(context.Background(), "@mychannel", 500)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.TransactionID != fakeTxHash {
		t.Errorf("TransactionID = %q, want %q", result.TransactionID, fakeTxHash)
	}
	if result.Amount != 500 {
		t.Errorf("Amount = %d, want 500", result.Amount)
	}
	if !bc.processCalled {
		t.Error("ProcessTransaction should have been called")
	}
}

func TestRechargeAds_MissingReqID(t *testing.T) {
	c, transport, _ := newTestClient(t)

	transport.addPageResponse(AdsTopupPage)
	transport.addAPIResponse("updateAdsState", map[string]any{})
	transport.addAPIResponse("initAdsRechargeRequest", map[string]any{})

	_, err := c.RechargeAds(context.Background(), "@channel", 500)
	if err == nil {
		t.Fatal("expected error for missing req_id")
	}
	var apiErr *FragmentAPIError
	if !errors.As(err, &apiErr) {
		t.Errorf("expected FragmentAPIError, got %T: %v", err, err)
	}
}

func TestRechargeAds_NeedVerify(t *testing.T) {
	c, transport, _ := newTestClient(t)

	transport.addPageResponse(AdsTopupPage)
	transport.addAPIResponse("updateAdsState", map[string]any{})
	transport.addAPIResponse("initAdsRechargeRequest", map[string]any{
		"req_id": fakeReqID,
	})
	transport.addAPIResponse("getAdsRechargeLink", map[string]any{
		"need_verify": true,
	})

	_, err := c.RechargeAds(context.Background(), "@channel", 500)
	if err == nil {
		t.Fatal("expected KYC error")
	}
	var vErr *VerificationError
	if !errors.As(err, &vErr) {
		t.Errorf("expected VerificationError, got %T: %v", err, err)
	}
}
