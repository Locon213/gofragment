package gofragment

import (
	"context"
	"fmt"
	"math/big"
	"strings"

	"github.com/xssnick/tonutils-go/address"
	"github.com/xssnick/tonutils-go/ton"
	"github.com/xssnick/tonutils-go/tvm/cell"
)

func getJettonBalance(ctx context.Context, bc *tonBlockchain, walletAddr *address.Address, masterAddr string) (float64, error) {
	block, err := bc.api.CurrentMasterchainInfo(ctx)
	if err != nil {
		return 0, fmt.Errorf("failed to get masterchain info: %w", err)
	}

	master, err := address.ParseAddr(masterAddr)
	if err != nil {
		return 0, fmt.Errorf("invalid jetton master address: %w", err)
	}

	ownerSlice := cell.BeginCell().MustStoreAddr(walletAddr).EndCell()

	res, err := bc.api.WaitForBlock(block.SeqNo).RunGetMethod(ctx, block, master, "get_wallet_address", ownerSlice)
	if err != nil {
		if strings.Contains(err.Error(), "not supported") {
			return 0, err
		}
		return 0, fmt.Errorf("failed to get jetton wallet address: %w", err)
	}

	jettonWalletSlice, err := res.Slice(0)
	if err != nil {
		return 0, fmt.Errorf("failed to parse jetton wallet address from result: %w", err)
	}

	jettonWalletAddr, err := jettonWalletSlice.LoadAddr()
	if err != nil {
		return 0, fmt.Errorf("failed to load jetton wallet address: %w", err)
	}

	res, err = bc.api.WaitForBlock(block.SeqNo).RunGetMethod(ctx, block, jettonWalletAddr, "get_wallet_data")
	if err != nil {
		if strings.Contains(err.Error(), "not found") || strings.Contains(err.Error(), "exit_code") {
			return 0, nil
		}
		return 0, fmt.Errorf("failed to get jetton wallet data: %w", err)
	}

	balance, err := res.Int(0)
	if err != nil || balance == nil {
		return 0, nil
	}

	return float64(balance.Int64()) / 1_000_000.0, nil
}

var _ = big.NewInt
var _ = ton.ProofCheckPolicyFast
