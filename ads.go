package gofragment

import "context"

func (c *Client) TopupGram(ctx context.Context, username string, amount int, opts ...PurchaseOption) (*AdsTopupResult, error) {
	if amount < GramTopupMin || amount > GramTopupMax {
		return nil, ErrInvalidGramAmount()
	}

	o := defaultPurchaseOpts()
	for _, opt := range opts {
		opt(o)
	}

	if _, err := c.Call(ctx, "updateAdsTopupState", map[string]any{
		"mode": "new",
	}, AdsTopupPage); err != nil {
		return nil, err
	}

	result, err := c.Call(ctx, "searchAdsTopupRecipient", map[string]any{
		"query": username,
	}, AdsTopupPage)
	if err != nil {
		return nil, err
	}

	recipient := getRecipient(result)
	if recipient == "" {
		return nil, ErrUserNotFound(username)
	}

	result, err = c.Call(ctx, "initAdsTopupRequest", map[string]any{
		"recipient": recipient,
		"amount":    amount,
	}, AdsTopupPage)
	if err != nil {
		return nil, err
	}

	requiredAmount := parseRequiredPaymentAmount(result)
	reqID := getReqID(result)
	if reqID == "" {
		return nil, ErrNoRequestID("GRAM (ex TON) topup")
	}

	account, err := c.bc.GetAccountInfo(ctx)
	if err != nil {
		return nil, err
	}

	txResult, err := c.Call(ctx, "getAdsTopupLink", map[string]any{
		"account":      toJSONString(account),
		"device":       c.deviceInfo,
		"transaction":  1,
		"id":           reqID,
		"show_sender":  boolToInt(o.showSender),
	}, AdsTopupPage)
	if err != nil {
		return nil, err
	}

	if needVerify, _ := txResult["need_verify"].(bool); needVerify {
		return nil, ErrKYCRequired()
	}

	txHash, err := c.bc.ProcessTransaction(ctx, txResult, PayGRAM, requiredAmount)
	if err != nil {
		return nil, err
	}

	return &AdsTopupResult{
		TransactionID: txHash,
		Username:      username,
		Amount:        amount,
	}, nil
}

func (c *Client) RechargeAds(ctx context.Context, account string, amount int) (*AdsRechargeResult, error) {
	if amount < GramTopupMin || amount > GramTopupMax {
		return nil, ErrInvalidGramAmount()
	}

	if _, err := c.Call(ctx, "updateAdsState", map[string]any{
		"mode": "new",
	}, AdsTopupPage); err != nil {
		return nil, err
	}

	result, err := c.Call(ctx, "initAdsRechargeRequest", map[string]any{
		"account": account,
		"amount":  amount,
	}, AdsTopupPage)
	if err != nil {
		return nil, err
	}

	reqID := getReqID(result)
	if reqID == "" {
		return nil, ErrNoRequestID("Ads recharge")
	}

	accountInfo, err := c.bc.GetAccountInfo(ctx)
	if err != nil {
		return nil, err
	}

	txResult, err := c.Call(ctx, "getAdsRechargeLink", map[string]any{
		"account":     toJSONString(accountInfo),
		"device":      c.deviceInfo,
		"transaction": 1,
		"id":          reqID,
	}, AdsTopupPage)
	if err != nil {
		return nil, err
	}

	if needVerify, _ := txResult["need_verify"].(bool); needVerify {
		return nil, ErrKYCRequired()
	}

	txHash, err := c.bc.ProcessTransaction(ctx, txResult, PayGRAM, nil)
	if err != nil {
		return nil, err
	}

	return &AdsRechargeResult{
		TransactionID: txHash,
		Amount:        amount,
	}, nil
}
