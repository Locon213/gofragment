package gofragment

import (
	"errors"
	"fmt"
	"testing"
)

func TestFragmentError_WithCause(t *testing.T) {
	cause := fmt.Errorf("root cause")
	e := &FragmentError{Message: "outer", Cause: cause}
	expected := "outer: root cause"
	if e.Error() != expected {
		t.Errorf("Error() = %q, want %q", e.Error(), expected)
	}
}

func TestFragmentError_WithoutCause(t *testing.T) {
	e := &FragmentError{Message: "standalone"}
	if e.Error() != "standalone" {
		t.Errorf("Error() = %q, want %q", e.Error(), "standalone")
	}
}

func TestFragmentError_Unwrap(t *testing.T) {
	cause := fmt.Errorf("root")
	e := &FragmentError{Message: "outer", Cause: cause}
	if !errors.Is(e, cause) {
		t.Error("errors.Is should match cause")
	}
}

func TestFragmentError_UnwrapNil(t *testing.T) {
	e := &FragmentError{Message: "no cause"}
	if e.Unwrap() != nil {
		t.Error("Unwrap should return nil")
	}
}

func TestNewFragmentError(t *testing.T) {
	e := newFragmentError("test message")
	if e.Message != "test message" {
		t.Errorf("Message = %q, want %q", e.Message, "test message")
	}
	if e.Cause != nil {
		t.Error("Cause should be nil")
	}
}

func TestNewFragmentErrorf(t *testing.T) {
	e := newFragmentErrorf("val=%d", 42)
	if e.Message != "val=42" {
		t.Errorf("Message = %q, want %q", e.Message, "val=42")
	}
}

func TestConfigurationError(t *testing.T) {
	e := errConfiguration("bad config")
	var target *ConfigurationError
	if !errors.As(e, &target) {
		t.Error("should be ConfigurationError")
	}
}

func TestErrMissingVars(t *testing.T) {
	e := ErrMissingVars("seed", "api_key")
	var target *ConfigurationError
	if !errors.As(e, &target) {
		t.Error("should be ConfigurationError")
	}
	if !contains(e.Error(), "seed") || !contains(e.Error(), "api_key") {
		t.Errorf("error should mention missing vars: %q", e.Error())
	}
}

func TestErrUnsupportedVersion(t *testing.T) {
	e := ErrUnsupportedVersion("V3R2")
	var target *ConfigurationError
	if !errors.As(e, &target) {
		t.Error("should be ConfigurationError")
	}
}

func TestErrInvalidMnemonic(t *testing.T) {
	e := ErrInvalidMnemonic(5)
	var target *ConfigurationError
	if !errors.As(e, &target) {
		t.Error("should be ConfigurationError")
	}
	if !contains(e.Error(), "5") {
		t.Errorf("should mention count: %q", e.Error())
	}
}

func TestErrUnsupportedProvider(t *testing.T) {
	e := ErrUnsupportedProvider("infura")
	var target *ConfigurationError
	if !errors.As(e, &target) {
		t.Error("should be ConfigurationError")
	}
}

func TestErrInvalidMonths(t *testing.T) {
	e := ErrInvalidMonths()
	var target *ConfigurationError
	if !errors.As(e, &target) {
		t.Error("should be ConfigurationError")
	}
}

func TestErrInvalidStarsAmount(t *testing.T) {
	e := ErrInvalidStarsAmount()
	var target *ConfigurationError
	if !errors.As(e, &target) {
		t.Error("should be ConfigurationError")
	}
}

func TestErrInvalidGramAmount(t *testing.T) {
	e := ErrInvalidGramAmount()
	var target *ConfigurationError
	if !errors.As(e, &target) {
		t.Error("should be ConfigurationError")
	}
}

func TestErrInvalidUsername(t *testing.T) {
	e := ErrInvalidUsername("a!")
	var target *ConfigurationError
	if !errors.As(e, &target) {
		t.Error("should be ConfigurationError")
	}
	if !contains(e.Error(), "a!") {
		t.Errorf("should mention username: %q", e.Error())
	}
}

func TestErrInvalidWinnersStars(t *testing.T) {
	e := ErrInvalidWinnersStars()
	var target *ConfigurationError
	if !errors.As(e, &target) {
		t.Error("should be ConfigurationError")
	}
}

func TestErrInvalidWinnersPremium(t *testing.T) {
	e := ErrInvalidWinnersPremium()
	var target *ConfigurationError
	if !errors.As(e, &target) {
		t.Error("should be ConfigurationError")
	}
}

func TestErrInvalidStarsPerWinner(t *testing.T) {
	e := ErrInvalidStarsPerWinner()
	var target *ConfigurationError
	if !errors.As(e, &target) {
		t.Error("should be ConfigurationError")
	}
}

func TestErrInvalidPaymentMethod(t *testing.T) {
	e := ErrInvalidPaymentMethod(PaymentMethod("btc"))
	var target *ConfigurationError
	if !errors.As(e, &target) {
		t.Error("should be ConfigurationError")
	}
}

func TestCookieError(t *testing.T) {
	e := errCookie("bad cookie")
	var target *CookieError
	if !errors.As(e, &target) {
		t.Error("should be CookieError")
	}
}

func TestErrCookieReadFailed(t *testing.T) {
	cause := fmt.Errorf("inner")
	e := ErrCookieReadFailed(cause)
	var target *CookieError
	if !errors.As(e, &target) {
		t.Error("should be CookieError")
	}
	if !contains(e.Error(), "inner") {
		t.Errorf("should mention cause in message: %q", e.Error())
	}
}

func TestErrCookieMissingKeys(t *testing.T) {
	e := ErrCookieMissingKeys("stel_ssid", "stel_token")
	var target *CookieError
	if !errors.As(e, &target) {
		t.Error("should be CookieError")
	}
	if !contains(e.Error(), "stel_ssid") {
		t.Errorf("should mention missing key: %q", e.Error())
	}
}

func TestErrUnsupportedBrowser(t *testing.T) {
	e := ErrUnsupportedBrowser("safari")
	var target *CookieError
	if !errors.As(e, &target) {
		t.Error("should be CookieError")
	}
}

func TestErrBrowserReadFailed(t *testing.T) {
	cause := fmt.Errorf("read error")
	e := ErrBrowserReadFailed("chrome", cause)
	var target *CookieError
	if !errors.As(e, &target) {
		t.Error("should be CookieError")
	}
}

func TestErrCookieMissingBrowserKeys(t *testing.T) {
	e := ErrCookieMissingBrowserKeys("chrome", "stel_ssid")
	var target *CookieError
	if !errors.As(e, &target) {
		t.Error("should be CookieError")
	}
}

func TestErrCookieExpired(t *testing.T) {
	e := ErrCookieExpired("2025-01-01T00:00:00Z")
	var target *CookieError
	if !errors.As(e, &target) {
		t.Error("should be CookieError")
	}
}

func TestFragmentAPIError(t *testing.T) {
	e := errFragmentAPI("api error")
	var target *FragmentAPIError
	if !errors.As(e, &target) {
		t.Error("should be FragmentAPIError")
	}
}

func TestErrNoRequestID(t *testing.T) {
	e := ErrNoRequestID("Stars purchase")
	var target *FragmentAPIError
	if !errors.As(e, &target) {
		t.Error("should be FragmentAPIError")
	}
	if !contains(e.Error(), "Stars purchase") {
		t.Errorf("should mention context: %q", e.Error())
	}
}

func TestFragmentPageError(t *testing.T) {
	e := errFragmentPage("page error")
	var target *FragmentPageError
	if !errors.As(e, &target) {
		t.Error("should be FragmentPageError")
	}
}

func TestFragmentPageError_IsFragmentPageError(t *testing.T) {
	e := ErrBadStatus(500, "https://fragment.com/test")
	var target *FragmentPageError
	if !errors.As(e, &target) {
		t.Error("should be FragmentPageError")
	}
}

func TestErrBadStatus(t *testing.T) {
	e := ErrBadStatus(404, "https://fragment.com/stars")
	if !contains(e.Error(), "404") || !contains(e.Error(), "stars") {
		t.Errorf("should mention status and url: %q", e.Error())
	}
}

func TestErrHashNotFound(t *testing.T) {
	e := ErrHashNotFound("https://fragment.com/stars")
	if !contains(e.Error(), "hash") {
		t.Errorf("should mention hash: %q", e.Error())
	}
}

func TestUserNotFoundError(t *testing.T) {
	e := ErrUserNotFound("ghost")
	var target *UserNotFoundError
	if !errors.As(e, &target) {
		t.Error("should be UserNotFoundError")
	}
}

func TestErrNotAUser(t *testing.T) {
	e := ErrNotAUser("@channel")
	var target *UserNotFoundError
	if !errors.As(e, &target) {
		t.Error("should be UserNotFoundError")
	}
}

func TestAlreadySubscribedError(t *testing.T) {
	e := ErrPremiumActive()
	var target *AlreadySubscribedError
	if !errors.As(e, &target) {
		t.Error("should be AlreadySubscribedError")
	}
}

func TestAnonymousNumberError(t *testing.T) {
	e := ErrNumberNotOwned("+1234567890")
	var target *AnonymousNumberError
	if !errors.As(e, &target) {
		t.Error("should be AnonymousNumberError")
	}
}

func TestErrTerminateFailed(t *testing.T) {
	cause := fmt.Errorf("network")
	e := ErrTerminateFailed("+123", cause)
	var target *AnonymousNumberError
	if !errors.As(e, &target) {
		t.Error("should be AnonymousNumberError")
	}
}

func TestTransactionError(t *testing.T) {
	e := ErrInvalidPayload()
	var target *TransactionError
	if !errors.As(e, &target) {
		t.Error("should be TransactionError")
	}
}

func TestErrBroadcastFailed(t *testing.T) {
	cause := fmt.Errorf("network error")
	e := ErrBroadcastFailed(cause)
	var target *TransactionError
	if !errors.As(e, &target) {
		t.Error("should be TransactionError")
	}
	if !errors.Is(e, cause) {
		t.Error("should unwrap to cause")
	}
}

func TestErrBroadcastFailedSSL(t *testing.T) {
	cause := fmt.Errorf("ssl cert error")
	e := ErrBroadcastFailedSSL(cause)
	var target *TransactionError
	if !errors.As(e, &target) {
		t.Error("should be TransactionError")
	}
}

func TestErrDuplicateSeqno(t *testing.T) {
	e := ErrDuplicateSeqno()
	var target *TransactionError
	if !errors.As(e, &target) {
		t.Error("should be TransactionError")
	}
}

func TestParseError(t *testing.T) {
	cause := fmt.Errorf("bad json")
	e := ErrUnparseable("context", cause)
	var target *ParseError
	if !errors.As(e, &target) {
		t.Error("should be ParseError")
	}
}

func TestVerificationError(t *testing.T) {
	e := ErrKYCRequired()
	var target *VerificationError
	if !errors.As(e, &target) {
		t.Error("should be VerificationError")
	}
}

func TestWalletError(t *testing.T) {
	e := ErrLowGramBalance(1.0, 5.0)
	var target *WalletError
	if !errors.As(e, &target) {
		t.Error("should be WalletError")
	}
}

func TestErrLowGramBalance(t *testing.T) {
	e := ErrLowGramBalance(1.5, 3.0)
	if !contains(e.Error(), "1.5000") || !contains(e.Error(), "3.0000") {
		t.Errorf("should mention balances: %q", e.Error())
	}
}

func TestErrLowUSDTBalance(t *testing.T) {
	e := ErrLowUSDTBalance(0.5, 1.0)
	if !contains(e.Error(), "0.5000") || !contains(e.Error(), "1.0000") {
		t.Errorf("should mention balances: %q", e.Error())
	}
}

func TestErrGramBalanceCheckFailed(t *testing.T) {
	cause := fmt.Errorf("timeout")
	e := ErrGramBalanceCheckFailed(cause)
	var target *WalletError
	if !errors.As(e, &target) {
		t.Error("should be WalletError")
	}
}

func TestErrUSDTBalanceCheckFailed(t *testing.T) {
	cause := fmt.Errorf("timeout")
	e := ErrUSDTBalanceCheckFailed(cause)
	var target *WalletError
	if !errors.As(e, &target) {
		t.Error("should be WalletError")
	}
}

func TestErrAccountInfoFailed(t *testing.T) {
	cause := fmt.Errorf("connection refused")
	e := ErrAccountInfoFailed(cause)
	var target *WalletError
	if !errors.As(e, &target) {
		t.Error("should be WalletError")
	}
}

func TestErrWalletInfoFailed(t *testing.T) {
	cause := fmt.Errorf("connection refused")
	e := ErrWalletInfoFailed(cause)
	var target *WalletError
	if !errors.As(e, &target) {
		t.Error("should be WalletError")
	}
}

func TestUnexpectedError(t *testing.T) {
	cause := fmt.Errorf("boom")
	e := ErrUnexpected(cause)
	var target *UnexpectedError
	if !errors.As(e, &target) {
		t.Error("should be UnexpectedError")
	}
}
