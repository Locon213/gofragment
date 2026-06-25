# Contributing to gofragment

## Development setup

```bash
git clone https://github.com/Locon213/gofragment.git
cd gofragment
go mod download
```

## Running checks

```bash
# Format
gofmt -l -w .
goimports -l -w .

# Vet
go vet ./...

# Tests
go test ./...

# Tests with verbose output
go test -v ./...
```

All three must pass before opening a PR.

## Project structure

```
gofragment/
  client.go           — Client struct and NewClient entry point
  config.go           — Option pattern, cookie/credential validation
  constants.go        — URLs, limits, base headers, device info
  enums.go            — PaymentMethod, WalletVersion, APIProvider, SortOrder, AuctionFilter
  errors.go           — Error hierarchy (FragmentError and all subtypes)
  models.go           — Result structs (WalletInfo, StarsResult, etc.)
  transport.go        — HTTP transport: cookie headers, form encoding, Fragment API requests
  parser.go           — HTML parsers for auction rows, gift items, login codes
  transaction.go      — Transaction processing: payload decoding, balance checks, broadcast
  blockchain.go       — TON blockchain client (liteclient), wallet creation, account info
  rest_api.go         — REST API client (tonapi / toncenter) implementing wallet.TonAPI
  jetton.go           — Jetton (USDT) balance retrieval
  purchase.go         — PurchaseStars, PurchasePremium
  giveaway.go         — GiveawayStars, GiveawayPremium
  ads.go              — TopupGram, RechargeAds
  numbers.go          — GetLoginCode, ToggleLoginCodes, TerminateSessions
  marketplace.go      — SearchUsernames, SearchNumbers, SearchGifts
  cookies.go          — Browser cookie extraction (Chrome, Firefox, Edge, Brave)
  helpers.go          — Shared utility functions
  wallet_ops.go       — GetWallet
  examples/           — Runnable usage examples
  pyfragment/         — Python port (separate project)
```

## Conventions

- All public methods live on `Client` and accept `context.Context` as the first argument.
- Use the functional options pattern (`With*` functions) for optional parameters.
- All errors implement the `error` interface and support `errors.Is` / `errors.As` via `Unwrap`.
- Error constructors are named `Err*` and return typed errors (`*ConfigurationError`, `*CookieError`, etc.).
- Internal functions are unexported and prefixed with a lowercase verb (`parse*`, `validate*`, `normalize*`).
- Tests are internal (`package gofragment`) to access unexported fields. Mock HTTP via `mockTransport` and blockchain via `mockBlockchain` — no network required.
- Keep examples self-contained and runnable with `go run ./examples/<name>/`.

## Testing

Tests use two mock types defined in `testhelpers_test.go`:

- **`mockTransport`** — implements `http.RoundTripper`, intercepts all HTTP requests. Page responses (GET) are permanent; API responses (POST) are queued per method and consumed in order.
- **`mockBlockchain`** — implements the `blockchainClient` interface, returns canned account info, wallet info, and transaction results.

```go
c, transport, bc := newTestClient(t)
transport.addPageResponse(StarsPage)
transport.addAPIResponse("searchStarsRecipient", map[string]any{
    "found": map[string]any{"recipient": "token"},
})
```

Never make real network calls in tests. All tests must pass offline.

## Pull requests

- Keep PRs focused — one feature or fix per PR.
- Add or update tests for any changed behaviour.
- Run `gofmt`, `go vet`, and `go test ./...` before submitting.
