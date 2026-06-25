package gofragment

import "context"

type GiveawayOption func(*giveawayOpts)

type giveawayOpts struct {
	paymentMethod PaymentMethod
}

func WithGiveawayPaymentMethod(m PaymentMethod) GiveawayOption {
	return func(o *giveawayOpts) { o.paymentMethod = m }
}

func defaultGiveawayOpts() *giveawayOpts {
	return &giveawayOpts{paymentMethod: PayGRAM}
}

func (c *Client) GiveawayStars(ctx context.Context, channel string, winners, amount int, opts ...GiveawayOption) (*StarsGiveawayResult, error) {
	if winners < StarsWinnersMin || winners > StarsWinnersMax {
		return nil, ErrInvalidWinnersStars()
	}
	if amount < StarsGiveawayMin || amount > StarsGiveawayMax {
		return nil, ErrInvalidStarsPerWinner()
	}

	o := defaultGiveawayOpts()
	for _, opt := range opts {
		opt(o)
	}
	if !o.paymentMethod.Valid() {
		return nil, ErrInvalidPaymentMethod(o.paymentMethod)
	}

	result, err := c.Call(ctx, "searchStarsGiveawayRecipient", map[string]any{
		"query": channel,
	}, StarsGiveawayPage)
	if err != nil {
		return nil, err
	}

	recipient := getRecipient(result)
	if recipient == "" {
		return nil, ErrUserNotFound(channel)
	}

	if _, err := c.Call(ctx, "updateStarsGiveawayState", map[string]any{
		"mode": "new", "lv": "false", "dh": stateNonce(),
	}, StarsGiveawayPage); err != nil {
		return nil, err
	}

	if _, err := c.Call(ctx, "updateStarsGiveawayPrices", map[string]any{
		"quantity": winners, "stars": amount,
	}, StarsGiveawayPage); err != nil {
		return nil, err
	}

	result, err = c.Call(ctx, "initGiveawayStarsRequest", map[string]any{
		"recipient":      recipient,
		"quantity":       winners,
		"stars":          amount,
		"payment_method": string(o.paymentMethod),
	}, StarsGiveawayPage)
	if err != nil {
		return nil, err
	}

	requiredAmount := parseRequiredPaymentAmount(result)
	reqID := getReqID(result)
	if reqID == "" {
		return nil, ErrNoRequestID("Stars giveaway")
	}

	account, err := c.bc.GetAccountInfo(ctx)
	if err != nil {
		return nil, err
	}

	txResult, err := c.Call(ctx, "getGiveawayStarsLink", map[string]any{
		"account":     toJSONString(account),
		"device":      c.deviceInfo,
		"transaction": 1,
		"id":          reqID,
	}, StarsGiveawayPage)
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

	return &StarsGiveawayResult{
		TransactionID: txHash,
		Channel:       channel,
		Winners:       winners,
		Amount:        amount,
	}, nil
}

func (c *Client) GiveawayPremium(ctx context.Context, channel string, winners int, months int, opts ...GiveawayOption) (*PremiumGiveawayResult, error) {
	if winners < PremiumWinnersMin || winners > PremiumWinnersMax {
		return nil, ErrInvalidWinnersPremium()
	}
	if _, ok := PremiumMonthsValid[months]; !ok {
		return nil, ErrInvalidMonths()
	}

	o := defaultGiveawayOpts()
	for _, opt := range opts {
		opt(o)
	}
	if !o.paymentMethod.Valid() {
		return nil, ErrInvalidPaymentMethod(o.paymentMethod)
	}

	result, err := c.Call(ctx, "searchPremiumGiveawayRecipient", map[string]any{
		"query": channel, "quantity": winners, "months": months,
	}, PremiumGiveawayPage)
	if err != nil {
		return nil, err
	}

	recipient := getRecipient(result)
	if recipient == "" {
		return nil, ErrUserNotFound(channel)
	}

	if _, err := c.Call(ctx, "updatePremiumGiveawayState", map[string]any{
		"mode": "new", "lv": "false", "dh": stateNonce(), "quantity": "",
	}, PremiumGiveawayPage); err != nil {
		return nil, err
	}

	if _, err := c.Call(ctx, "updatePremiumGiveawayPrices", map[string]any{
		"quantity": winners,
	}, PremiumGiveawayPage); err != nil {
		return nil, err
	}

	result, err = c.Call(ctx, "initGiveawayPremiumRequest", map[string]any{
		"recipient":      recipient,
		"quantity":       winners,
		"months":         months,
		"payment_method": string(o.paymentMethod),
	}, PremiumGiveawayPage)
	if err != nil {
		return nil, err
	}

	requiredAmount := parseRequiredPaymentAmount(result)
	reqID := getReqID(result)
	if reqID == "" {
		return nil, ErrNoRequestID("Premium giveaway")
	}

	account, err := c.bc.GetAccountInfo(ctx)
	if err != nil {
		return nil, err
	}

	txResult, err := c.Call(ctx, "getGiveawayPremiumLink", map[string]any{
		"account":     toJSONString(account),
		"device":      c.deviceInfo,
		"transaction": 1,
		"id":          reqID,
	}, PremiumGiveawayPage)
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

	return &PremiumGiveawayResult{
		TransactionID: txHash,
		Channel:       channel,
		Winners:       winners,
		Amount:        months,
	}, nil
}
