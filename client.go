package gofragment

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

type blockchainClient interface {
	GetAccountInfo(ctx context.Context) (map[string]any, error)
	GetWalletInfo(ctx context.Context) (*WalletInfo, error)
	ProcessTransaction(ctx context.Context, txData map[string]any, paymentMethod PaymentMethod, requiredAmount *float64) (string, error)
	Close() error
}

type Client struct {
	seed          string
	apiKey        string
	apiProvider   APIProvider
	cookies       map[string]string
	walletVersion WalletVersion
	timeout       time.Duration
	headers       map[string]string
	logger        *slog.Logger

	httpClient *http.Client
	deviceInfo string

	bc blockchainClient
}

func NewClient(seed, apiKey string, cookies any, opts ...Option) (*Client, error) {
	c := &Client{
		seed:          seed,
		apiKey:        apiKey,
		apiProvider:   ProviderTonapi,
		walletVersion: WalletV5R1,
		timeout:       DefaultTimeout,
		logger:        slog.Default(),
	}

	for _, opt := range opts {
		opt(c)
	}

	provider, err := normalizeProvider(c.apiProvider)
	if err != nil {
		return nil, err
	}
	c.apiProvider = provider

	if err := validateCredentials(c.seed, c.apiKey, c.apiProvider); err != nil {
		return nil, err
	}

	parsedCookies, err := parseCookies(cookies)
	if err != nil {
		return nil, err
	}
	if err := validateCookieKeys(parsedCookies); err != nil {
		return nil, err
	}
	c.cookies = parsedCookies

	version, err := normalizeWalletVersion(c.walletVersion)
	if err != nil {
		return nil, err
	}
	c.walletVersion = version

	if c.headers == nil {
		c.headers = make(map[string]string, len(BaseHeaders))
		for k, v := range BaseHeaders {
			c.headers[k] = v
		}
	}

	c.seed = strings.TrimSpace(c.seed)
	if c.apiKey != "" {
		c.apiKey = strings.TrimSpace(c.apiKey)
	}

	c.httpClient = defaultHTTPClient(c.timeout)
	c.deviceInfo = deviceInfoJSON()

	bc, err := newBlockchainClient(c)
	if err != nil {
		return nil, err
	}
	c.bc = bc

	return c, nil
}

func (c *Client) Close() error {
	if c.bc != nil {
		return c.bc.Close()
	}
	return nil
}

func (c *Client) Seed() string         { return c.seed }
func (c *Client) APIKey() string       { return c.apiKey }
func (c *Client) APIProvider() APIProvider { return c.apiProvider }
func (c *Client) WalletVersion() WalletVersion { return c.walletVersion }
func (c *Client) Logger() *slog.Logger { return c.logger }

func (c *Client) Call(ctx context.Context, method string, data map[string]any, pageURL string) (map[string]any, error) {
	if pageURL == "" {
		pageURL = FragmentBaseURL
	}
	if data == nil {
		data = map[string]any{}
	}
	payload := map[string]any{"method": method}
	for k, v := range data {
		payload[k] = v
	}

	callHeaders := apiHeaders(c.headers, pageURL)

	c.logger.Debug("Starting Fragment API call", "method", method, "page", pageURL)

	fragmentHash, err := getFragmentHash(ctx, c.httpClient, c.cookies, callHeaders, pageURL)
	if err != nil {
		c.logger.Error("Failed to get fragment hash", "method", method, "page", pageURL, "error", err)
		return nil, err
	}

	response, err := fragmentRequest(ctx, c.httpClient, c.cookies, fragmentHash, callHeaders, payload)
	if err != nil {
		c.logger.Error("Failed to call Fragment API", "method", method, "page", pageURL, "error", err)
		return nil, err
	}

	c.logger.Debug("Completed Fragment API call", "method", method, "keys", mapKeys(response))
	return response, nil
}

func mapKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}
