package gofragment

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strings"
	"time"

	"github.com/xssnick/tonutils-go/address"
	"github.com/xssnick/tonutils-go/liteclient"
	"github.com/xssnick/tonutils-go/ton"
	"github.com/xssnick/tonutils-go/ton/wallet"
	"github.com/xssnick/tonutils-go/tlb"
	"github.com/xssnick/tonutils-go/tvm/cell"
)

type restAPI struct {
	httpClient *http.Client
	baseURL    string
	apiKey     string
	isTonapi   bool
}

func newRestAPI(baseURL, apiKey string, isTonapi bool, timeout time.Duration) *restAPI {
	return &restAPI{
		httpClient: &http.Client{Timeout: timeout},
		baseURL:    strings.TrimRight(baseURL, "/"),
		apiKey:     apiKey,
		isTonapi:   isTonapi,
	}
}

func (a *restAPI) WaitForBlock(seqno uint32) ton.APIClientWrapped { return a }

func (a *restAPI) CurrentMasterchainInfo(ctx context.Context) (*ton.BlockIDExt, error) {
	if a.isTonapi {
		return a.tonapiMasterchainInfo(ctx)
	}
	return a.toncenterMasterchainInfo(ctx)
}

func (a *restAPI) toncenterMasterchainInfo(ctx context.Context) (*ton.BlockIDExt, error) {
	var resp struct {
		Ok     bool `json:"ok"`
		Result struct {
			Last struct {
				Workchain int32  `json:"workchain"`
				Shard     string `json:"shard"`
				Seqno     uint32 `json:"seqno"`
			} `json:"last"`
		} `json:"result"`
		Error string `json:"error"`
	}
	if err := a.doGet(ctx, "/api/v2/getMasterchainInfo", nil, &resp); err != nil {
		return nil, fmt.Errorf("failed to get masterchain info: %w", err)
	}
	if !resp.Ok {
		return nil, fmt.Errorf("toncenter error: %s", resp.Error)
	}
	shard, _ := new(big.Int).SetString(resp.Result.Last.Shard, 16)
	if shard == nil {
		shard = big.NewInt(-9223372036854775808)
	}
	return &ton.BlockIDExt{
		Workchain: resp.Result.Last.Workchain,
		Shard:     shard.Int64(),
		SeqNo:     resp.Result.Last.Seqno,
		RootHash:  make([]byte, 32),
		FileHash:  make([]byte, 32),
	}, nil
}

func (a *restAPI) tonapiMasterchainInfo(ctx context.Context) (*ton.BlockIDExt, error) {
	var resp struct {
		Last struct {
			Seqno     uint32 `json:"seqno"`
			Workchain int32  `json:"workchain"`
			Shard     string `json:"shard"`
		} `json:"last"`
	}
	if err := a.doGet(ctx, "/v2/blockchain/masterchain-info", nil, &resp); err != nil {
		return nil, fmt.Errorf("failed to get masterchain info: %w", err)
	}
	shard, _ := new(big.Int).SetString(resp.Last.Shard, 16)
	if shard == nil {
		shard = big.NewInt(-9223372036854775808)
	}
	return &ton.BlockIDExt{
		Workchain: resp.Last.Workchain,
		Shard:     shard.Int64(),
		SeqNo:     resp.Last.Seqno,
		RootHash:  make([]byte, 32),
		FileHash:  make([]byte, 32),
	}, nil
}

func (a *restAPI) GetAccount(ctx context.Context, block *ton.BlockIDExt, addr *address.Address) (*tlb.Account, error) {
	if a.isTonapi {
		return a.tonapiGetAccount(ctx, addr)
	}
	return a.toncenterGetAccount(ctx, addr)
}

func (a *restAPI) toncenterGetAccount(ctx context.Context, addr *address.Address) (*tlb.Account, error) {
	var resp struct {
		Ok     bool `json:"ok"`
		Result struct {
			Balance string      `json:"balance"`
			State   string      `json:"state"`
			Code    *cell.Cell  `json:"code"`
			Data    *cell.Cell  `json:"data"`
		} `json:"result"`
		Error string `json:"error"`
	}
	params := map[string]string{"address": addr.String()}
	if err := a.doGet(ctx, "/api/v2/getAddressInformation", params, &resp); err != nil {
		return nil, fmt.Errorf("failed to get account: %w", err)
	}
	if !resp.Ok {
		return nil, fmt.Errorf("toncenter error: %s", resp.Error)
	}

	balanceNano, ok := new(big.Int).SetString(resp.Result.Balance, 10)
	if !ok {
		balanceNano = big.NewInt(0)
	}

	acc := &tlb.Account{
		IsActive: resp.Result.State == "active",
		Code:     resp.Result.Code,
		Data:     resp.Result.Data,
	}
	if acc.IsActive {
		acc.State = &tlb.AccountState{
			IsValid: true,
			Address: addr,
			AccountStorage: tlb.AccountStorage{
				Status:  tlb.AccountStatusActive,
				Balance: tlb.FromNanoTON(balanceNano),
			},
		}
	}
	return acc, nil
}

func (a *restAPI) tonapiGetAccount(ctx context.Context, addr *address.Address) (*tlb.Account, error) {
	var resp struct {
		Balance string `json:"balance"`
		Status  string `json:"status"`
	}
	if err := a.doGet(ctx, "/v2/blockchain/accounts/"+addr.String(), nil, &resp); err != nil {
		return nil, fmt.Errorf("failed to get account: %w", err)
	}

	balanceNano, ok := new(big.Int).SetString(resp.Balance, 10)
	if !ok {
		balanceNano = big.NewInt(0)
	}

	acc := &tlb.Account{
		IsActive: resp.Status == "active",
	}
	if acc.IsActive {
		acc.State = &tlb.AccountState{
			IsValid: true,
			Address: addr,
			AccountStorage: tlb.AccountStorage{
				Status:  tlb.AccountStatusActive,
				Balance: tlb.FromNanoTON(balanceNano),
			},
		}
	}
	return acc, nil
}

func (a *restAPI) RunGetMethod(ctx context.Context, block *ton.BlockIDExt, addr *address.Address, method string, params ...any) (*ton.ExecutionResult, error) {
	if a.isTonapi {
		return a.tonapiRunGetMethod(ctx, addr, method, params)
	}
	return a.toncenterRunGetMethod(ctx, addr, method, params)
}

func (a *restAPI) toncenterRunGetMethod(ctx context.Context, addr *address.Address, method string, params []any) (*ton.ExecutionResult, error) {
	var stack [][]any
	for _, p := range params {
		switch v := p.(type) {
		case *big.Int:
			stack = append(stack, []any{"num", "0x" + v.Text(16)})
		case uint64:
			stack = append(stack, []any{"num", fmt.Sprintf("0x%x", v)})
		case int64:
			stack = append(stack, []any{"num", fmt.Sprintf("0x%x", v)})
		case int:
			stack = append(stack, []any{"num", fmt.Sprintf("0x%x", v)})
		case *cell.Cell:
			stack = append(stack, []any{"tvm.Cell", base64.StdEncoding.EncodeToString(v.ToBOC())})
		case *address.Address:
			stack = append(stack, []any{"tvm.Slice", base64.StdEncoding.EncodeToString(
				cell.BeginCell().MustStoreAddr(v).EndCell().ToBOC())})
		default:
			return nil, fmt.Errorf("unsupported stack param type: %T", p)
		}
	}

	body := map[string]any{
		"address": addr.String(),
		"method":  method,
		"stack":   stack,
	}

	var resp struct {
		Ok     bool `json:"ok"`
		Result struct {
			ExitCode int      `json:"exit_code"`
			Stack    [][]any  `json:"stack"`
		} `json:"result"`
		Error string `json:"error"`
	}
	if err := a.doPost(ctx, "/api/v2/runGetMethod", body, &resp); err != nil {
		return nil, fmt.Errorf("failed to run get method: %w", err)
	}
	if !resp.Ok {
		return nil, fmt.Errorf("toncenter error: %s", resp.Error)
	}

	var result []any
	for _, item := range resp.Result.Stack {
		if len(item) != 2 {
			result = append(result, big.NewInt(0))
			continue
		}
		typeName, ok := item[0].(string)
		if !ok {
			result = append(result, big.NewInt(0))
			continue
		}
		valStr, ok := item[1].(string)
		if !ok {
			result = append(result, big.NewInt(0))
			continue
		}
		switch typeName {
		case "num":
			hexStr := strings.TrimPrefix(valStr, "0x")
			if hexStr == "" {
				hexStr = "0"
			}
			n, _ := new(big.Int).SetString(hexStr, 16)
			if n == nil {
				n = big.NewInt(0)
			}
			result = append(result, n)
		default:
			result = append(result, big.NewInt(0))
		}
	}
	return ton.NewExecutionResult(result), nil
}

func (a *restAPI) tonapiRunGetMethod(ctx context.Context, addr *address.Address, method string, params []any) (*ton.ExecutionResult, error) {
	var stack []map[string]any
	for _, p := range params {
		switch v := p.(type) {
		case *big.Int:
			stack = append(stack, map[string]any{"type": "int", "value": v.String()})
		case uint64:
			stack = append(stack, map[string]any{"type": "int", "value": fmt.Sprintf("%d", v)})
		case int:
			stack = append(stack, map[string]any{"type": "int", "value": fmt.Sprintf("%d", v)})
		case *cell.Cell:
			stack = append(stack, map[string]any{"type": "cell", "value": base64.StdEncoding.EncodeToString(v.ToBOC())})
		case *address.Address:
			stack = append(stack, map[string]any{"type": "slice", "value": base64.StdEncoding.EncodeToString(
				cell.BeginCell().MustStoreAddr(v).EndCell().ToBOC())})
		default:
			return nil, fmt.Errorf("unsupported stack param type: %T", p)
		}
	}

	body := map[string]any{
		"address": addr.String(),
		"method":  method,
		"stack":   stack,
	}

	var resp struct {
		ExitCode int      `json:"exit_code"`
		Stack    []struct {
			Type  string `json:"type"`
			Value string `json:"value"`
		} `json:"stack"`
	}
	if err := a.doPost(ctx, "/v2/blockchain/run-method", body, &resp); err != nil {
		return nil, fmt.Errorf("failed to run get method: %w", err)
	}

	var result []any
	for _, item := range resp.Stack {
		switch item.Type {
		case "int":
			n, _ := new(big.Int).SetString(item.Value, 10)
			if n == nil {
				n = big.NewInt(0)
			}
			result = append(result, n)
		default:
			result = append(result, big.NewInt(0))
		}
	}
	return ton.NewExecutionResult(result), nil
}

func (a *restAPI) SendExternalMessage(ctx context.Context, msg *tlb.ExternalMessage) error {
	cellMsg, err := tlb.ToCell(msg)
	if err != nil {
		return fmt.Errorf("failed to serialize external message: %w", err)
	}
	boc := cellMsg.ToBOC()
	bocB64 := base64.StdEncoding.EncodeToString(boc)

	if a.isTonapi {
		return a.tonapiSendBoc(ctx, bocB64)
	}
	return a.toncenterSendBoc(ctx, bocB64)
}

func (a *restAPI) toncenterSendBoc(ctx context.Context, bocB64 string) error {
	body := map[string]string{"boc": bocB64}
	var resp struct {
		Ok     bool   `json:"ok"`
		Error  string `json:"error"`
	}
	if err := a.doPost(ctx, "/api/v2/sendBoc", body, &resp); err != nil {
		return err
	}
	if !resp.Ok {
		return fmt.Errorf("toncenter send error: %s", resp.Error)
	}
	return nil
}

func (a *restAPI) tonapiSendBoc(ctx context.Context, bocB64 string) error {
	body := map[string]string{"boc": bocB64}
	var resp map[string]any
	if err := a.doPost(ctx, "/v2/send/message", body, &resp); err != nil {
		return err
	}
	return nil
}

func (a *restAPI) SendExternalMessageWaitTransaction(ctx context.Context, ext *tlb.ExternalMessage) (*tlb.Transaction, *ton.BlockIDExt, []byte, error) {
	hash := ext.NormalizedHash()
	if err := a.SendExternalMessage(ctx, ext); err != nil {
		return nil, nil, nil, err
	}
	tx := &tlb.Transaction{Hash: hash}
	return tx, &ton.BlockIDExt{}, hash, nil
}

func (a *restAPI) FindLastTransactionByInMsgHash(ctx context.Context, addr *address.Address, msgHash []byte, maxTxNumToScan ...int) (*tlb.Transaction, error) {
	return nil, fmt.Errorf("FindLastTransactionByInMsgHash not supported for REST API")
}

func (a *restAPI) doGet(ctx context.Context, path string, params map[string]string, result any) error {
	fullURL := a.baseURL + path
	if len(params) > 0 {
		var sb strings.Builder
		sb.WriteString("?")
		first := true
		for k, v := range params {
			if !first {
				sb.WriteString("&")
			}
			sb.WriteString(k + "=" + v)
			first = false
		}
		fullURL += sb.String()
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return err
	}
	if a.apiKey != "" {
		if a.isTonapi {
			req.Header.Set("Authorization", "Bearer "+a.apiKey)
		} else {
			req.Header.Set("X-API-Key", a.apiKey)
		}
	}

	resp, err := a.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 150<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}
	return json.Unmarshal(body, result)
}

func (a *restAPI) doPost(ctx context.Context, path string, body any, result any) error {
	buf, err := json.Marshal(body)
	if err != nil {
		return err
	}

	fullURL := a.baseURL + path
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fullURL, bytes.NewReader(buf))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if a.apiKey != "" {
		if a.isTonapi {
			req.Header.Set("Authorization", "Bearer "+a.apiKey)
		} else {
			req.Header.Set("X-API-Key", a.apiKey)
		}
	}

	resp, err := a.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 150<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(respBody))
	}
	return json.Unmarshal(respBody, result)
}

func (a *restAPI) Client() ton.LiteClient { return nil }
func (a *restAPI) GetTime(ctx context.Context) (uint32, error) { return 0, errNotSupported("GetTime") }
func (a *restAPI) GetLibraries(ctx context.Context, list ...[]byte) ([]*cell.Cell, error) { return nil, errNotSupported("GetLibraries") }
func (a *restAPI) LookupBlock(ctx context.Context, workchain int32, shard int64, seqno uint32) (*ton.BlockIDExt, error) { return nil, errNotSupported("LookupBlock") }
func (a *restAPI) GetBlockData(ctx context.Context, block *ton.BlockIDExt) (*tlb.Block, error) { return nil, errNotSupported("GetBlockData") }
func (a *restAPI) GetBlockDataAsCell(ctx context.Context, block *ton.BlockIDExt) (*cell.Cell, error) { return nil, errNotSupported("GetBlockDataAsCell") }
func (a *restAPI) GetBlockHeader(ctx context.Context, block *ton.BlockIDExt) (*tlb.BlockHeader, error) { return nil, errNotSupported("GetBlockHeader") }
func (a *restAPI) GetBlockTransactionsV2(ctx context.Context, block *ton.BlockIDExt, count uint32, after ...*ton.TransactionID3) ([]ton.TransactionShortInfo, bool, error) { return nil, false, errNotSupported("GetBlockTransactionsV2") }
func (a *restAPI) GetBlockShardsInfo(ctx context.Context, master *ton.BlockIDExt) ([]*ton.BlockIDExt, error) { return nil, errNotSupported("GetBlockShardsInfo") }
func (a *restAPI) GetBlockchainConfig(ctx context.Context, block *ton.BlockIDExt, onlyParams ...int32) (*tlb.BlockchainConfig, error) { return nil, errNotSupported("GetBlockchainConfig") }
func (a *restAPI) GetMasterchainInfo(ctx context.Context) (*ton.BlockIDExt, error) { return a.CurrentMasterchainInfo(ctx) }
func (a *restAPI) RunGetMethodByID(ctx context.Context, blockInfo *ton.BlockIDExt, addr *address.Address, methodID uint64, params ...any) (*ton.ExecutionResult, error) { return nil, errNotSupported("RunGetMethodByID") }
func (a *restAPI) ListTransactions(ctx context.Context, addr *address.Address, num uint32, lt uint64, txHash []byte) ([]*tlb.Transaction, error) { return nil, errNotSupported("ListTransactions") }
func (a *restAPI) GetTransaction(ctx context.Context, block *ton.BlockIDExt, addr *address.Address, lt uint64) (*tlb.Transaction, error) { return nil, errNotSupported("GetTransaction") }
func (a *restAPI) GetBlockProof(ctx context.Context, known, target *ton.BlockIDExt) (*ton.PartialBlockProof, error) { return nil, errNotSupported("GetBlockProof") }
func (a *restAPI) SubscribeOnTransactions(workerCtx context.Context, addr *address.Address, lastProcessedLT uint64, channel chan<- *tlb.Transaction) {}
func (a *restAPI) VerifyProofChain(ctx context.Context, from, to *ton.BlockIDExt) error { return nil }
func (a *restAPI) WithRetryTimeout(maxRetries int, timeout time.Duration) ton.APIClientWrapped { return a }
func (a *restAPI) WithRetry(maxRetries ...int) ton.APIClientWrapped { return a }
func (a *restAPI) WithTimeout(timeout time.Duration) ton.APIClientWrapped { return a }
func (a *restAPI) WithLSInfoInErrors() ton.APIClientWrapped { return a }
func (a *restAPI) SetTrustedBlock(block *ton.BlockIDExt) {}
func (a *restAPI) SetTrustedBlockFromConfig(cfg *liteclient.GlobalConfig) {}
func (a *restAPI) FindLastTransactionByOutMsgHash(ctx context.Context, addr *address.Address, msgHash []byte, maxTxNumToScan ...int) (*tlb.Transaction, error) { return nil, errNotSupported("FindLastTransactionByOutMsgHash") }
func (a *restAPI) FindLastTransactionByInMsgHashAfterTime(ctx context.Context, addr *address.Address, msgHash []byte, after time.Time) (*tlb.Transaction, error) { return nil, errNotSupported("FindLastTransactionByInMsgHashAfterTime") }
func (a *restAPI) FindLastTransactionByOutMsgHashAfterTime(ctx context.Context, addr *address.Address, msgHash []byte, after time.Time) (*tlb.Transaction, error) { return nil, errNotSupported("FindLastTransactionByOutMsgHashAfterTime") }
func (a *restAPI) GetOutMsgQueueSizes(ctx context.Context, wc *int32, shard *int64) (*ton.OutMsgQueueSizes, error) { return nil, errNotSupported("GetOutMsgQueueSizes") }
func (a *restAPI) GetBlockOutMsgQueueSize(ctx context.Context, block *ton.BlockIDExt) (*ton.BlockOutMsgQueueSize, error) { return nil, errNotSupported("GetBlockOutMsgQueueSize") }
func (a *restAPI) GetDispatchQueueInfo(ctx context.Context, block *ton.BlockIDExt, afterAddr *address.Address, maxAccounts int) (*ton.DispatchQueueInfo, error) { return nil, errNotSupported("GetDispatchQueueInfo") }
func (a *restAPI) GetDispatchQueueMessages(ctx context.Context, block *ton.BlockIDExt, addr *address.Address, afterLT uint64, maxMessages int, options ...func(*ton.GetDispatchQueueMessages)) (*ton.DispatchQueueMessages, error) { return nil, errNotSupported("GetDispatchQueueMessages") }
func (a *restAPI) GetAllNonfinalValidatorGroups(ctx context.Context) (*ton.NonfinalValidatorGroups, error) { return nil, errNotSupported("GetAllNonfinalValidatorGroups") }
func (a *restAPI) GetNonfinalValidatorGroups(ctx context.Context, wc int32, shard int64) (*ton.NonfinalValidatorGroups, error) { return nil, errNotSupported("GetNonfinalValidatorGroups") }
func (a *restAPI) GetNonfinalCandidate(ctx context.Context, id *ton.NonfinalCandidateID) (*ton.NonfinalCandidate, error) { return nil, errNotSupported("GetNonfinalCandidate") }
func (a *restAPI) GetAllNonfinalPendingShardBlocks(ctx context.Context) (*ton.NonfinalPendingShardBlocks, error) { return nil, errNotSupported("GetAllNonfinalPendingShardBlocks") }
func (a *restAPI) GetNonfinalPendingShardBlocks(ctx context.Context, wc int32, shard int64) (*ton.NonfinalPendingShardBlocks, error) { return nil, errNotSupported("GetNonfinalPendingShardBlocks") }

func errNotSupported(method string) error {
	return fmt.Errorf("%s not supported for REST API provider", method)
}

var _ wallet.TonAPI = (*restAPI)(nil)
var _ ton.APIClientWrapped = (*restAPI)(nil)
var _ = hex.EncodeToString
