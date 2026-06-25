package gofragment

import (
	"context"
	"encoding/base64"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/xssnick/tonutils-go/address"
	"github.com/xssnick/tonutils-go/ton"
	"github.com/xssnick/tonutils-go/ton/wallet"
	"github.com/xssnick/tonutils-go/tlb"
	"github.com/xssnick/tonutils-go/tvm/cell"
)

type payloadType int

const (
	payloadText payloadType = iota
	payloadCell
)

type decodedPayload struct {
	text string
	cell *cell.Cell
	kind payloadType
}

func cleanDecode(payloadStr string) (*decodedPayload, error) {
	s := strings.TrimSpace(payloadStr)
	if s == "" {
		return &decodedPayload{text: "", kind: payloadText}, nil
	}

	if i := len(s) % 4; i != 0 {
		s += strings.Repeat("=", 4-i)
	}

	boc, err := base64.URLEncoding.DecodeString(s)
	if err != nil {
		boc, err = base64.StdEncoding.DecodeString(s)
		if err != nil {
			return nil, ErrUnparseable("payload decode", err)
		}
	}

	c, err := cell.FromBOC(boc)
	if err != nil {
		return nil, ErrUnparseable("payload decode", err)
	}

	sl, err := c.BeginParse()
	if err != nil {
		return nil, ErrUnparseable("payload decode", err)
	}

	op, err := sl.LoadUInt(32)
	if err != nil {
		return &decodedPayload{cell: c, kind: payloadCell}, nil
	}

	if op != 0 {
		return &decodedPayload{cell: c, kind: payloadCell}, nil
	}

	text, err := sl.LoadStringSnake()
	if err != nil {
		return &decodedPayload{cell: c, kind: payloadCell}, nil
	}

	return &decodedPayload{text: strings.TrimSpace(text), kind: payloadText}, nil
}

func extractMessage(txData map[string]any) (map[string]any, error) {
	txRaw, ok := txData["transaction"]
	if !ok {
		return nil, ErrInvalidPayload()
	}
	txMap, ok := txRaw.(map[string]any)
	if !ok {
		return nil, ErrInvalidPayload()
	}
	messages, ok := txMap["messages"]
	if !ok {
		return nil, ErrInvalidPayload()
	}
	msgList, ok := messages.([]any)
	if !ok || len(msgList) == 0 {
		return nil, ErrInvalidPayload()
	}
	msg, ok := msgList[0].(map[string]any)
	if !ok {
		return nil, ErrInvalidPayload()
	}
	return msg, nil
}

func checkGramBalance(balanceGram, amountGram, requiredAmount float64) error {
	txPrice := amountGram
	if requiredAmount > 0 {
		txPrice = max(txPrice, requiredAmount)
	}
	required := max(txPrice, MinGramBalance)
	if balanceGram < required {
		return ErrLowGramBalance(balanceGram, required)
	}
	return nil
}

func max(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

func processTransaction(ctx context.Context, bc *tonBlockchain, txData map[string]any, paymentMethod PaymentMethod, requiredAmount *float64) (string, error) {
	message, err := extractMessage(txData)
	if err != nil {
		return "", err
	}

	amountStr := fmt.Sprint(message["amount"])
	amountNano, ok := new(big.Int).SetString(amountStr, 10)
	if !ok {
		amountNano = big.NewInt(0)
	}
	amountGram := float64(amountNano.Int64()) / 1_000_000_000.0

	block, err := bc.api.CurrentMasterchainInfo(ctx)
	if err != nil {
		return "", ErrGramBalanceCheckFailed(fmt.Errorf("failed to get masterchain info: %w", err))
	}

	walletBalance, err := bc.w.GetBalance(ctx, block)
	if err != nil {
		return "", ErrGramBalanceCheckFailed(fmt.Errorf("failed to get wallet balance: %w", err))
	}
	balanceGram := 0.0
	if walletBalance.NanoTON() != nil {
		balanceGram = float64(walletBalance.NanoTON().Int64()) / 1_000_000_000.0
	}

	reqAmt := 0.0
	if requiredAmount != nil {
		reqAmt = *requiredAmount
	}

	if paymentMethod == PayGRAM {
		if err := checkGramBalance(balanceGram, amountGram, reqAmt); err != nil {
			return "", err
		}
	} else {
		if balanceGram < MinGramBalance {
			return "", ErrLowGramBalance(balanceGram, MinGramBalance)
		}

		txRaw, _ := txData["transaction"].(map[string]any)
		fragmentWalletAddrStr, _ := txRaw["from"].(string)

		if fragmentWalletAddrStr != "" {
			fragAddr, err := address.ParseAddr(fragmentWalletAddrStr)
			if err == nil {
				usdtBalance, err := bc.getUSDTBalance(ctx, fragAddr)
				if err != nil {
					return "", ErrUSDTBalanceCheckFailed(err)
				}
				requiredUSDT := reqAmt
				if requiredUSDT == 0 {
					requiredUSDT = MinUSDTBalance
				}
				if usdtBalance < requiredUSDT {
					return "", ErrLowUSDTBalance(usdtBalance, requiredUSDT)
				}
			}
		}
	}

	payloadStr, _ := message["payload"].(string)
	decoded, err := cleanDecode(payloadStr)
	if err != nil {
		return "", err
	}

	var bodyCell *cell.Cell
	if decoded.kind == payloadText {
		bodyCell, err = wallet.CreateCommentCell(decoded.text)
		if err != nil {
			return "", ErrBroadcastFailed(fmt.Errorf("failed to create comment cell: %w", err))
		}
	} else {
		bodyCell = decoded.cell
	}

	destStr, _ := message["address"].(string)
	dest, err := address.ParseAddr(destStr)
	if err != nil {
		return "", ErrBroadcastFailed(fmt.Errorf("invalid destination address: %w", err))
	}

	coins := tlb.FromNanoTON(amountNano)

	msg := wallet.SimpleMessage(dest, coins, bodyCell)

	txHash, err := bc.broadcastWithRetry(ctx, msg)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%x", txHash), nil
}

func (bc *tonBlockchain) broadcastWithRetry(ctx context.Context, msg *wallet.Message) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		ext, err := bc.w.BuildExternalMessage(ctx, msg)
		if err != nil {
			lastErr = ErrBroadcastFailed(fmt.Errorf("failed to build external message: %w", err))
			continue
		}

		txHash := ext.NormalizedHash()

		err = bc.api.SendExternalMessage(ctx, ext)
		if err == nil {
			return txHash, nil
		}

		errStr := strings.ToLower(err.Error())
		if strings.Contains(errStr, "429") && attempt == 0 {
			bc.c.logger.Warn("Broadcast rate-limited (429), retrying", "attempt", attempt+1)
			sleepCtx(ctx, time.Duration(1+attempt)*time.Second)
			continue
		}
		if strings.Contains(errStr, "seqno") && attempt < 2 {
			bc.c.logger.Warn("Broadcast seqno conflict, retrying", "attempt", attempt+2)
			sleepCtx(ctx, time.Duration(2+attempt)*time.Second)
			continue
		}

		if strings.Contains(errStr, "ssl") {
			return nil, ErrBroadcastFailedSSL(err)
		}

		lastErr = ErrBroadcastFailed(err)
		continue
	}

	if lastErr == nil {
		lastErr = ErrBroadcastFailed(fmt.Errorf("transfer loop exited without result"))
	}
	return nil, lastErr
}

func sleepCtx(ctx context.Context, d time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}

var _ = ton.ProofCheckPolicyFast
var _ = tlb.AccountStatusActive
