package gofragment

import (
	"fmt"
	"strings"
)

type FragmentError struct {
	Message string
	Cause   error
}

func (e *FragmentError) Error() string {
	if e.Cause != nil {
		return e.Message + ": " + e.Cause.Error()
	}
	return e.Message
}

func (e *FragmentError) Unwrap() error {
	return e.Cause
}

func newFragmentError(msg string) *FragmentError {
	return &FragmentError{Message: msg}
}

func newFragmentErrorf(format string, args ...any) *FragmentError {
	return &FragmentError{Message: fmt.Sprintf(format, args...)}
}

type ConfigurationError struct{ FragmentError }

func errConfiguration(msg string) *ConfigurationError {
	return &ConfigurationError{FragmentError{Message: msg}}
}

func errConfigurationf(format string, args ...any) *ConfigurationError {
	return &ConfigurationError{FragmentError{Message: fmt.Sprintf(format, args...)}}
}

func ErrMissingVars(keys ...string) *ConfigurationError {
	return errConfigurationf("Missing required parameter(s): %s.", strings.Join(keys, ", "))
}

func ErrUnsupportedVersion(version string) *ConfigurationError {
	versions := ValidWalletVersions()
	strs := make([]string, len(versions))
	for i, v := range versions {
		strs[i] = string(v)
	}
	return errConfigurationf("Unsupported wallet version '%s'. Supported values: %s.", version, strings.Join(strs, ", "))
}

func ErrInvalidMnemonic(count int) *ConfigurationError {
	return errConfigurationf("Invalid mnemonic phrase: expected 12, 24 words, got %d.", count)
}

func ErrUnsupportedProvider(provider string) *ConfigurationError {
	providers := ValidAPIProviders()
	strs := make([]string, len(providers))
	for i, p := range providers {
		strs[i] = string(p)
	}
	return errConfigurationf("Unsupported API provider '%s'. Supported values: %s.", provider, strings.Join(strs, ", "))
}

func ErrInvalidMonths() *ConfigurationError {
	return errConfiguration("Invalid Premium duration: choose 3, 6, 12 months.")
}

func ErrInvalidStarsAmount() *ConfigurationError {
	return errConfigurationf("Invalid Stars amount: must be an integer between %d and %d.", StarsPurchaseMin, StarsPurchaseMax)
}

func ErrInvalidGramAmount() *ConfigurationError {
	return errConfigurationf("Invalid GRAM (ex TON) amount: must be an integer between %d and %d.", GramTopupMin, GramTopupMax)
}

func ErrInvalidUsername(username string) *ConfigurationError {
	return errConfigurationf(
		"Invalid username '%s'. Must be 5-32 characters and contain only letters (A-Z, a-z), digits (0-9), or underscores (_).",
		username,
	)
}

func ErrInvalidWinnersStars() *ConfigurationError {
	return errConfigurationf("Invalid winners count: must be an integer between %d and %d.", StarsWinnersMin, StarsWinnersMax)
}

func ErrInvalidWinnersPremium() *ConfigurationError {
	return errConfigurationf("Invalid winners count: must be an integer between %d and %d.", PremiumWinnersMin, PremiumWinnersMax)
}

func ErrInvalidStarsPerWinner() *ConfigurationError {
	return errConfigurationf("Invalid Stars per winner: must be an integer between %d and %d.", StarsGiveawayMin, StarsGiveawayMax)
}

func ErrInvalidPaymentMethod(method PaymentMethod) *ConfigurationError {
	return errConfigurationf("Invalid payment method '%s'. Supported values: %s.", method, fmtSupportedPaymentMethods())
}

type CookieError struct{ FragmentError }

func errCookie(msg string) *CookieError {
	return &CookieError{FragmentError{Message: msg}}
}

func errCookief(format string, args ...any) *CookieError {
	return &CookieError{FragmentError{Message: fmt.Sprintf(format, args...)}}
}

func ErrCookieReadFailed(exc error) *CookieError {
	return errCookief("Failed to parse cookies: expected a JSON string or a map, got %v.", exc)
}

func ErrCookieMissingKeys(keys ...string) *CookieError {
	return errCookief(
		"Fragment cookies are missing or empty for key(s): %s. Open fragment.com in your browser, log in, and copy fresh cookies.",
		strings.Join(keys, ", "),
	)
}

func ErrUnsupportedBrowser(browser string) *CookieError {
	return errCookief("Unsupported browser '%s'.", browser)
}

func ErrBrowserReadFailed(browser string, exc error) *CookieError {
	return errCookief("Failed to read %s cookies: %v. Make sure %s is installed and you are logged in to %s.", browser, exc, browser, FragmentBaseURL)
}

func ErrCookieMissingBrowserKeys(browser string, keys ...string) *CookieError {
	return errCookief(
		"Fragment cookies not found in %s: %s. Make sure you are logged in to %s and have connected your GRAM (ex TON) wallet in %s.",
		browser, strings.Join(keys, ", "), FragmentBaseURL, browser,
	)
}

func ErrCookieExpired(expires string) *CookieError {
	return errCookief("Fragment session cookie expired at %s. Log in to fragment.com in your browser and extract fresh cookies.", expires)
}

type FragmentAPIError struct{ FragmentError }

func errFragmentAPI(msg string) *FragmentAPIError {
	return &FragmentAPIError{FragmentError{Message: msg}}
}

func errFragmentAPIf(format string, args ...any) *FragmentAPIError {
	return &FragmentAPIError{FragmentError{Message: fmt.Sprintf(format, args...)}}
}

func ErrNoRequestID(context string) *FragmentAPIError {
	return errFragmentAPIf(
		"Fragment did not return a request ID for '%s'. Your session may have expired. Refresh your cookies and try again.",
		context,
	)
}

type FragmentPageError struct{ FragmentAPIError }

func errFragmentPage(msg string) *FragmentPageError {
	return &FragmentPageError{FragmentAPIError{FragmentError{Message: msg}}}
}

func errFragmentPagef(format string, args ...any) *FragmentPageError {
	return &FragmentPageError{FragmentAPIError{FragmentError{Message: fmt.Sprintf(format, args...)}}}
}

func ErrBadStatus(status int, url string) *FragmentPageError {
	return errFragmentPagef("Fragment returned HTTP %d when loading %s. Your cookies may be invalid or expired. Refresh them and try again.", status, url)
}

func ErrHashNotFound(url string) *FragmentPageError {
	return errFragmentPagef("Could not extract the API hash from %s. The page structure may have changed, or you may not be logged in. Refresh your cookies.", url)
}

type UserNotFoundError struct{ FragmentAPIError }

func ErrUserNotFound(username string) *UserNotFoundError {
	return &UserNotFoundError{FragmentAPIError{FragmentError{Message: fmt.Sprintf(
		"Telegram user '%s' was not found on Fragment. Double-check the username and make sure the account exists.", username)}}}
}

func ErrNotAUser(username string) *UserNotFoundError {
	return &UserNotFoundError{FragmentAPIError{FragmentError{Message: fmt.Sprintf(
		"'%s' does not belong to a user account. Make sure the username is assigned to a personal Telegram account, not a channel or bot.", username)}}}
}

type AlreadySubscribedError struct{ FragmentAPIError }

func ErrPremiumActive() *AlreadySubscribedError {
	return &AlreadySubscribedError{FragmentAPIError{FragmentError{Message: "This account is already subscribed to Telegram Premium."}}}
}

type AnonymousNumberError struct{ FragmentAPIError }

func ErrNumberNotOwned(number string) *AnonymousNumberError {
	return &AnonymousNumberError{FragmentAPIError{FragmentError{Message: fmt.Sprintf(
		"Number '%s' is not associated with your Fragment account or has no active sessions to terminate.", number)}}}
}

func ErrTerminateFailed(number string, exc error) *AnonymousNumberError {
	return &AnonymousNumberError{FragmentAPIError{FragmentError{Message: fmt.Sprintf(
		"Failed to terminate sessions for '%s': %v", number, exc)}}}
}

type TransactionError struct{ FragmentAPIError }

func ErrInvalidPayload() *TransactionError {
	return &TransactionError{FragmentAPIError{FragmentError{Message: "Fragment returned an invalid transaction payload: 'transaction.messages' is missing or empty."}}}
}

func ErrBroadcastFailed(exc error) *TransactionError {
	return &TransactionError{FragmentAPIError{FragmentError{Message: fmt.Sprintf("Transaction broadcast failed: %v", exc), Cause: exc}}}
}

func ErrBroadcastFailedSSL(exc error) *TransactionError {
	return &TransactionError{FragmentAPIError{FragmentError{Message: fmt.Sprintf(
		"Transaction broadcast failed due to an SSL certificate error: %v\nThis usually means your system's CA bundle is missing or outdated.", exc), Cause: exc}}}
}

func ErrDuplicateSeqno() *TransactionError {
	return &TransactionError{FragmentAPIError{FragmentError{Message: "Transaction broadcast failed: the GRAM (ex TON) wallet rejected the message because a previous transaction with the same sequence number (seqno) is still pending confirmation on-chain. Wait a few seconds for the previous transaction to confirm, then retry."}}}
}

type ParseError struct{ FragmentAPIError }

func ErrUnparseable(context string, exc error) *ParseError {
	return &ParseError{FragmentAPIError{FragmentError{Message: fmt.Sprintf("Failed to parse the Fragment API response for '%s': %v", context, exc), Cause: exc}}}
}

type VerificationError struct{ FragmentAPIError }

func ErrKYCRequired() *VerificationError {
	return &VerificationError{FragmentAPIError{FragmentError{Message: "Fragment requires identity verification (KYC) before this action can be completed. Complete verification at https://fragment.com/my/profile and retry."}}}
}

type OperationError struct{ FragmentError }

type WalletError struct{ OperationError }

func errWallet(msg string) *WalletError {
	return &WalletError{OperationError{FragmentError{Message: msg}}}
}

func errWalletf(format string, args ...any) *WalletError {
	return &WalletError{OperationError{FragmentError{Message: fmt.Sprintf(format, args...)}}}
}

func ErrLowGramBalance(balance, required float64) *WalletError {
	return errWalletf("Insufficient GRAM (ex TON) balance: %.4f GRAM (ex TON) available, %.4f GRAM (ex TON) required.", balance, required)
}

func ErrLowUSDTBalance(balance, required float64) *WalletError {
	return errWalletf("Insufficient USDT balance: %.4f USDT available, %.4f USDT required.", balance, required)
}

func ErrGramBalanceCheckFailed(exc error) *WalletError {
	return &WalletError{OperationError{FragmentError{Message: fmt.Sprintf("Failed to fetch GRAM (ex TON) balance: %v", exc), Cause: exc}}}
}

func ErrUSDTBalanceCheckFailed(exc error) *WalletError {
	return &WalletError{OperationError{FragmentError{Message: fmt.Sprintf("Failed to fetch USDT balance: %v", exc), Cause: exc}}}
}

func ErrAccountInfoFailed(exc error) *WalletError {
	return &WalletError{OperationError{FragmentError{Message: fmt.Sprintf("Failed to retrieve wallet account info from GRAM (ex TON) network: %v", exc), Cause: exc}}}
}

func ErrWalletInfoFailed(exc error) *WalletError {
	return &WalletError{OperationError{FragmentError{Message: fmt.Sprintf("Failed to retrieve wallet info from GRAM (ex TON) network: %v", exc), Cause: exc}}}
}

type UnexpectedError struct{ OperationError }

func ErrUnexpected(exc error) *UnexpectedError {
	return &UnexpectedError{OperationError{FragmentError{Message: fmt.Sprintf("An unexpected error occurred during the operation: %v", exc), Cause: exc}}}
}
