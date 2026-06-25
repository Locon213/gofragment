package gofragment

import (
	"context"
	"encoding/base64"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/xssnick/tonutils-go/address"
	"github.com/xssnick/tonutils-go/liteclient"
	"github.com/xssnick/tonutils-go/ton"
	"github.com/xssnick/tonutils-go/ton/wallet"
	"github.com/xssnick/tonutils-go/tlb"
)

type tonBlockchain struct {
	api     wallet.TonAPI
	w       *wallet.Wallet
	pool    *liteclient.ConnectionPool
	rest    *restAPI
	seed    []string
	version WalletVersion
	c       *Client
}

func newBlockchainClient(c *Client) (blockchainClient, error) {
	words := strings.Fields(c.seed)
	if len(words) == 0 {
		return nil, ErrInvalidMnemonic(0)
	}

	bc := &tonBlockchain{
		seed:    words,
		version: c.walletVersion,
		c:       c,
	}

	var api wallet.TonAPI

	switch c.apiProvider {
	case ProviderLiteclient:
		pool := liteclient.NewConnectionPool()
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := pool.AddConnectionsFromConfigUrl(ctx, "https://ton-blockchain.github.io/global.config.json"); err != nil {
			return nil, ErrWalletInfoFailed(fmt.Errorf("failed to connect to lite servers: %w", err))
		}
		bc.pool = pool
		api = ton.NewAPIClient(pool, ton.ProofCheckPolicyFast)

	case ProviderToncenter:
		rest := newRestAPI("https://toncenter.com", c.apiKey, false, c.timeout)
		bc.rest = rest
		api = rest

	case ProviderTonapi:
		rest := newRestAPI("https://tonapi.io", c.apiKey, true, c.timeout)
		bc.rest = rest
		api = rest

	default:
		return nil, ErrUnsupportedProvider(string(c.apiProvider))
	}

	bc.api = api

	w, err := wallet.FromSeedWithOptions(api, words, walletVersionConfig(c.walletVersion))
	if err != nil {
		return nil, ErrAccountInfoFailed(fmt.Errorf("failed to create wallet from seed: %w", err))
	}
	bc.w = w

	return bc, nil
}

func walletVersionConfig(v WalletVersion) wallet.VersionConfig {
	switch v {
	case WalletV4R2:
		return wallet.V4R2
	case WalletV5R1:
		return wallet.ConfigV5R1Final{NetworkGlobalID: wallet.MainnetGlobalID, Workchain: 0}
	case WalletHighloadV2:
		return wallet.HighloadV2R2
	case WalletHighloadV3R1:
		return wallet.ConfigHighloadV3{
			MessageTTL: 60,
			MessageBuilder: func(ctx context.Context, subWalletId uint32) (uint32, int64, error) {
				return rand.Uint32(), time.Now().Unix(), nil
			},
		}
	default:
		return wallet.V5R1Final
	}
}

func (bc *tonBlockchain) Close() error {
	if bc.pool != nil {
		bc.pool.Stop()
	}
	return nil
}

func (bc *tonBlockchain) GetAccountInfo(ctx context.Context) (map[string]any, error) {
	w := bc.w
	addr := w.WalletAddress()

	pubKey := w.PrivateKey().Public()
	pubKeyBytes, ok := pubKey.([]byte)
	if !ok {
		return nil, ErrAccountInfoFailed(fmt.Errorf("invalid public key type"))
	}
	pubKeyHex := fmt.Sprintf("%x", pubKeyBytes)

	stateInit, err := wallet.GetStateInit(pubKeyBytes, walletVersionConfig(bc.version), w.GetSubwalletID())
	if err != nil {
		return nil, ErrAccountInfoFailed(fmt.Errorf("failed to get state init: %w", err))
	}

	stateInitCell, err := tlb.ToCell(stateInit)
	if err != nil {
		return nil, ErrAccountInfoFailed(fmt.Errorf("failed to serialize state init: %w", err))
	}

	boc := stateInitCell.ToBOC()
	walletStateInit := base64.StdEncoding.EncodeToString(boc)

	return map[string]any{
		"address":         addr.StringRaw(),
		"publicKey":       pubKeyHex,
		"chain":           "-239",
		"walletStateInit": walletStateInit,
	}, nil
}

func (bc *tonBlockchain) GetWalletInfo(ctx context.Context) (*WalletInfo, error) {
	w := bc.w
	addr := w.WalletAddress()

	block, err := bc.api.CurrentMasterchainInfo(ctx)
	if err != nil {
		return nil, ErrWalletInfoFailed(fmt.Errorf("failed to get masterchain info: %w", err))
	}

	balance, err := w.GetBalance(ctx, block)
	if err != nil {
		return nil, ErrWalletInfoFailed(fmt.Errorf("failed to get balance: %w", err))
	}

	gramBalance := 0.0
	if balance.NanoTON() != nil {
		gramBalance = float64(balance.NanoTON().Int64()) / 1_000_000_000.0
	}

	usdtBalance, err := bc.getUSDTBalance(ctx, addr)
	if err != nil {
		bc.c.logger.Warn("Failed to get USDT balance, defaulting to 0", "error", err)
		usdtBalance = 0
	}

	state := "uninitialized"
	acc, err := bc.api.WaitForBlock(block.SeqNo).GetAccount(ctx, block, addr)
	if err == nil && acc.IsActive && acc.State != nil {
		state = string(acc.State.Status)
	}

	return &WalletInfo{
		Address:     addr.Bounce(false).String(),
		State:       state,
		GramBalance: roundFloat(gramBalance, 4),
		USDTBalance: roundFloat(usdtBalance, 4),
	}, nil
}

func (bc *tonBlockchain) ProcessTransaction(ctx context.Context, txData map[string]any, paymentMethod PaymentMethod, requiredAmount *float64) (string, error) {
	return processTransaction(ctx, bc, txData, paymentMethod, requiredAmount)
}

func (bc *tonBlockchain) getUSDTBalance(ctx context.Context, walletAddr *address.Address) (float64, error) {
	return getJettonBalance(ctx, bc, walletAddr, USDTGramMasterAddress)
}

func roundFloat(f float64, decimals int) float64 {
	mul := 1.0
	for i := 0; i < decimals; i++ {
		mul *= 10
	}
	return float64(int64(f*mul)) / mul
}
