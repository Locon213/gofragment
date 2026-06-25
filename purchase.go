package gofragment

import "context"

type PurchaseOption func(*purchaseOpts)

type purchaseOpts struct {
	showSender    bool
	paymentMethod PaymentMethod
}

func WithShowSender(show bool) PurchaseOption {
	return func(o *purchaseOpts) { o.showSender = show }
}

func WithPaymentMethod(m PaymentMethod) PurchaseOption {
	return func(o *purchaseOpts) { o.paymentMethod = m }
}

func defaultPurchaseOpts() *purchaseOpts {
	return &purchaseOpts{
		showSender:    true,
		paymentMethod: PayGRAM,
	}
}

func (c *Client) PurchaseStars(ctx context.Context, username string, amount int, opts ...PurchaseOption) (*StarsResult, error) {
	if amount < StarsPurchaseMin || amount > StarsPurchaseMax {
		return nil, ErrInvalidStarsAmount()
	}

	o := defaultPurchaseOpts()
	for _, opt := range opts {
		opt(o)
	}
	if !o.paymentMethod.Valid() {
		return nil, ErrInvalidPaymentMethod(o.paymentMethod)
	}

	result, err := c.Call(ctx, "searchStarsRecipient", map[string]any{
		"query":    username,
		"quantity": "",
	}, StarsPage)
	if err != nil {
		return nil, err
	}

	if errStr, _ := result["error"].(string); contains(errStr, "assigned to a user") {
		return nil, ErrNotAUser(username)
	}

	recipient := getRecipient(result)
	if recipient == "" {
		return nil, ErrUserNotFound(username)
	}

	if _, err := c.Call(ctx, "updateStarsBuyState", map[string]any{
		"mode": "new", "lv": "false", "dh": stateNonce(),
	}, StarsPage); err != nil {
		return nil, err
	}

	result, err = c.Call(ctx, "initBuyStarsRequest", map[string]any{
		"recipient":       recipient,
		"quantity":        amount,
		"payment_method":  string(o.paymentMethod),
	}, StarsPage)
	if err != nil {
		return nil, err
	}

	requiredAmount := parseRequiredPaymentAmount(result)
	reqID := getReqID(result)
	if reqID == "" {
		return nil, ErrNoRequestID("Stars purchase")
	}

	account, err := c.bc.GetAccountInfo(ctx)
	if err != nil {
		return nil, err
	}

	txResult, err := c.Call(ctx, "getBuyStarsLink", map[string]any{
		"account":      toJSONString(account),
		"device":       c.deviceInfo,
		"transaction":  1,
		"id":           reqID,
		"show_sender":  boolToInt(o.showSender),
	}, StarsPage)
	if err != nil {
		return nil, err
	}

	if needVerify, _ := txResult["need_verify"].(bool); needVerify {
		return nil, ErrKYCRequired()
	}

	txHash, err := c.bc.ProcessTransaction(ctx, txResult, o.paymentMethod, requiredAmount)
	if err != nil {
		return nil, err
	}

	return &StarsResult{
		TransactionID: txHash,
		Username:      username,
		Amount:        amount,
	}, nil
}

func (c *Client) PurchasePremium(ctx context.Context, username string, months int, opts ...PurchaseOption) (*PremiumResult, error) {
	if _, ok := PremiumMonthsValid[months]; !ok {
		return nil, ErrInvalidMonths()
	}

	o := defaultPurchaseOpts()
	for _, opt := range opts {
		opt(o)
	}
	if !o.paymentMethod.Valid() {
		return nil, ErrInvalidPaymentMethod(o.paymentMethod)
	}

	result, err := c.Call(ctx, "searchPremiumGiftRecipient", map[string]any{
		"query":  username,
		"months": months,
	}, PremiumPage)
	if err != nil {
		return nil, err
	}

	if errStr, _ := result["error"].(string); contains(errStr, "assigned to a user") {
		return nil, ErrNotAUser(username)
	}

	recipient := getRecipient(result)
	if recipient == "" {
		return nil, ErrUserNotFound(username)
	}

	if _, err := c.Call(ctx, "updatePremiumState", map[string]any{
		"mode": "new", "lv": "false", "dh": stateNonce(),
	}, PremiumPage); err != nil {
		return nil, err
	}

	result, err = c.Call(ctx, "initGiftPremiumRequest", map[string]any{
		"recipient":      recipient,
		"months":         months,
		"payment_method": string(o.paymentMethod),
	}, PremiumPage)
	if err != nil {
		return nil, err
	}

	if errStr, _ := result["error"].(string); contains(errStr, "already subscribed to telegram premium") {
		return nil, ErrPremiumActive()
	}

	requiredAmount := parseRequiredPaymentAmount(result)
	reqID := getReqID(result)
	if reqID == "" {
		return nil, ErrNoRequestID("Premium purchase")
	}

	account, err := c.bc.GetAccountInfo(ctx)
	if err != nil {
		return nil, err
	}

	txResult, err := c.Call(ctx, "getGiftPremiumLink", map[string]any{
		"account":      toJSONString(account),
		"device":       c.deviceInfo,
		"transaction":  1,
		"id":           reqID,
		"show_sender":  boolToInt(o.showSender),
	}, PremiumPage)
	if err != nil {
		return nil, err
	}

	if needVerify, _ := txResult["need_verify"].(bool); needVerify {
		return nil, ErrKYCRequired()
	}

	txHash, err := c.bc.ProcessTransaction(ctx, txResult, o.paymentMethod, requiredAmount)
	if err != nil {
		return nil, err
	}

	return &PremiumResult{
		TransactionID: txHash,
		Username:      username,
		Amount:        months,
	}, nil
}
