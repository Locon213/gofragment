package gofragment

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"testing"
)

const (
	testSeed    = "join evolve wave wonder service card scare normal cradle almost that student wish benefit park helmet life reveal shrimp scrub elite course glide short"
	testAPIKey  = "test-api-key-0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	testCookies = `{
		"stel_ssid":      "test_ssid",
		"stel_dt":        "test_dt",
		"stel_token":     "test_token",
		"stel_ton_token": "test_ton_token"
	}`
)

var testCookieMap = map[string]string{
	"stel_ssid":      "test_ssid",
	"stel_dt":        "test_dt",
	"stel_token":     "test_token",
	"stel_ton_token": "test_ton_token",
}

const fakeAPIHash = "a1b2c3d4e5f6"
const fakeRecipient = "recipient_token_abc"
const fakeReqID = "req_42"
const fakeTxHash = "deadbeefdeadbeefdeadbeefdeadbeefdeadbeefdeadbeefdeadbeefdeadbeef"
const fakeAccountJSON = `{"address":"0:abc","publicKey":"pub","chain":"-239","walletStateInit":"base64=="}`

// mockBlockchain implements blockchainClient for testing.
type mockBlockchain struct {
	accountInfo    map[string]any
	accountErr     error
	walletInfo     *WalletInfo
	walletErr      error
	txResult       string
	txErr          error
	closed         bool
	mu             sync.Mutex
	lastTxData     map[string]any
	lastPayMethod  PaymentMethod
	lastReqAmount  *float64
	processCalled  bool
}

func (m *mockBlockchain) GetAccountInfo(ctx context.Context) (map[string]any, error) {
	if m.accountErr != nil {
		return nil, m.accountErr
	}
	if m.accountInfo != nil {
		return m.accountInfo, nil
	}
	return map[string]any{
		"address":         "0:abc",
		"publicKey":       "pub",
		"chain":           "-239",
		"walletStateInit": "base64==",
	}, nil
}

func (m *mockBlockchain) GetWalletInfo(ctx context.Context) (*WalletInfo, error) {
	if m.walletErr != nil {
		return nil, m.walletErr
	}
	if m.walletInfo != nil {
		return m.walletInfo, nil
	}
	return &WalletInfo{
		Address:     "UQCppfw5DxWgdVHf3zkmZS8k1mt9oAUYxQLwq2fz3nhO8No5",
		State:       "active",
		GramBalance: 10.5,
		USDTBalance: 5.2,
	}, nil
}

func (m *mockBlockchain) ProcessTransaction(ctx context.Context, txData map[string]any, paymentMethod PaymentMethod, requiredAmount *float64) (string, error) {
	m.mu.Lock()
	m.processCalled = true
	m.lastTxData = txData
	m.lastPayMethod = paymentMethod
	m.lastReqAmount = requiredAmount
	m.mu.Unlock()

	if m.txErr != nil {
		return "", m.txErr
	}
	return m.txResult, nil
}

func (m *mockBlockchain) Close() error {
	m.mu.Lock()
	m.closed = true
	m.mu.Unlock()
	return nil
}

// mockTransport implements http.RoundTripper for testing HTTP interactions.
// It intercepts requests to fragment.com and returns canned responses.
type mockTransport struct {
	mu             sync.Mutex
	responses      map[string][]mockResponse
	permanentResp  map[string]mockResponse
	defaultResp    *mockResponse
	requestLog     []loggedRequest
}

type loggedRequest struct {
	Method string
	URL    string
	Body   string
}

type mockResponse struct {
	statusCode int
	body       string
}

func newMockTransport() *mockTransport {
	return &mockTransport{
		responses:     make(map[string][]mockResponse),
		permanentResp: make(map[string]mockResponse),
	}
}

// addPageResponse sets a permanent response for GET requests to a page URL.
// The response body contains HTML with an embedded API hash.
// Page responses are permanent — they are never consumed.
func (t *mockTransport) addPageResponse(pageURL string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	html := `<html><body><script src="/api?hash=` + fakeAPIHash + `"></script></body></html>`
	t.permanentResp[pageURL] = mockResponse{
		statusCode: 200,
		body:       html,
	}
}

// addAPIResponse adds a JSON response for a POST to /api based on the method field.
func (t *mockTransport) addAPIResponse(method string, response map[string]any) {
	t.mu.Lock()
	defer t.mu.Unlock()
	body, _ := json.Marshal(response)
	key := "POST:/api"
	t.responses[key+":"+method] = append(t.responses[key+":"+method], mockResponse{
		statusCode: 200,
		body:       string(body),
	})
}

// addAPIResponses adds multiple sequential API responses for specific methods.
func (t *mockTransport) addAPIResponses(method string, responses []map[string]any) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, resp := range responses {
		body, _ := json.Marshal(resp)
		t.responses["POST:/api:"+method] = append(t.responses["POST:/api:"+method], mockResponse{
			statusCode: 200,
			body:       string(body),
		})
	}
}

// setDefault sets a fallback response.
func (t *mockTransport) setDefault(statusCode int, body string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.defaultResp = &mockResponse{statusCode: statusCode, body: body}
}

func (t *mockTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	urlStr := req.URL.String()
	method := req.Method
	var bodyStr string
	if req.Body != nil {
		b, _ := io.ReadAll(req.Body)
		bodyStr = string(b)
		req.Body.Close()
	}

	t.requestLog = append(t.requestLog, loggedRequest{
		Method: method,
		URL:    urlStr,
		Body:   bodyStr,
	})

	var key string
	if method == http.MethodGet {
		key = urlStr
	} else if strings.Contains(urlStr, "/api?hash=") {
		m := extractMethodFromBody(bodyStr)
		if m != "" {
			key = "POST:/api:" + m
		} else {
			key = "POST:/api"
		}
	} else {
		key = "POST:" + urlStr
	}

	var resp mockResponse
	if perm, ok := t.permanentResp[key]; ok {
		resp = perm
	} else if queue, ok := t.responses[key]; ok && len(queue) > 0 {
		resp = queue[0]
		if len(queue) > 1 {
			t.responses[key] = queue[1:]
		} else {
			delete(t.responses, key)
		}
	} else if t.defaultResp != nil {
		resp = *t.defaultResp
	} else {
		resp = mockResponse{statusCode: 404, body: `{"error":"no mock for ` + key + `"}`}
	}

	return &http.Response{
		StatusCode: resp.statusCode,
		Body:       io.NopCloser(strings.NewReader(resp.body)),
		Header:     make(http.Header),
	}, nil
}

func extractMethodFromBody(body string) string {
	pairs := strings.Split(body, "&")
	for _, pair := range pairs {
		if strings.HasPrefix(pair, "method=") {
			return strings.TrimPrefix(pair, "method=")
		}
	}
	return ""
}

// newTestClient creates a Client with mocked blockchain and HTTP transport.
// The caller can add responses to the returned mockTransport.
func newTestClient(t *testing.T) (*Client, *mockTransport, *mockBlockchain) {
	t.Helper()

	transport := newMockTransport()
	bc := &mockBlockchain{
		txResult: fakeTxHash,
	}

	c := &Client{
		seed:          testSeed,
		apiKey:        testAPIKey,
		apiProvider:   ProviderTonapi,
		walletVersion: WalletV5R1,
		timeout:       DefaultTimeout,
		cookies:       testCookieMap,
		headers:       make(map[string]string),
		bc:            bc,
		logger:        slog.Default(),
	}
	for k, v := range BaseHeaders {
		c.headers[k] = v
	}
	c.httpClient = &http.Client{Transport: transport}
	c.deviceInfo = deviceInfoJSON()

	return c, transport, bc
}

// newRealTestClient creates a Client via NewClient with test credentials,
// then swaps in a mock transport and mock blockchain.
func newRealTestClient(t *testing.T, opts ...Option) (*Client, *mockTransport, *mockBlockchain) {
	t.Helper()

	c, err := NewClient(testSeed, testAPIKey, testCookieMap, opts...)
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}

	transport := newMockTransport()
	bc := &mockBlockchain{
		txResult: fakeTxHash,
	}
	c.httpClient = &http.Client{Transport: transport}
	c.bc = bc

	return c, transport, bc
}
