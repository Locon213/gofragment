package gofragment

type WalletInfo struct {
	Address     string
	State       string
	GramBalance float64
	USDTBalance float64
}

func (w *WalletInfo) String() string {
	return "WalletInfo(address='" + w.Address + "', state='" + w.State + "', gram_balance=" +
		formatFloat(w.GramBalance) + " GRAM, usdt_balance=" + formatFloat(w.USDTBalance) + " USDT)"
}

type StarsResult struct {
	TransactionID string
	Username      string
	Amount        int
}

func (r *StarsResult) String() string {
	return "StarsResult(username='" + r.Username + "', amount=" + itoa(r.Amount) + " stars, tx='" + r.TransactionID + "')"
}

type PremiumResult struct {
	TransactionID string
	Username      string
	Amount        int
}

func (r *PremiumResult) String() string {
	return "PremiumResult(username='" + r.Username + "', amount=" + itoa(r.Amount) + " months, tx='" + r.TransactionID + "')"
}

type StarsGiveawayResult struct {
	TransactionID string
	Channel       string
	Winners       int
	Amount        int
}

func (r *StarsGiveawayResult) String() string {
	return "StarsGiveawayResult(channel='" + r.Channel + "', winners=" + itoa(r.Winners) +
		", amount=" + itoa(r.Amount) + " stars per winner, tx='" + r.TransactionID + "')"
}

type PremiumGiveawayResult struct {
	TransactionID string
	Channel       string
	Winners       int
	Amount        int
}

func (r *PremiumGiveawayResult) String() string {
	return "PremiumGiveawayResult(channel='" + r.Channel + "', winners=" + itoa(r.Winners) +
		", amount=" + itoa(r.Amount) + " months per winner, tx='" + r.TransactionID + "')"
}

type AdsTopupResult struct {
	TransactionID string
	Username      string
	Amount        int
}

func (r *AdsTopupResult) String() string {
	return "AdsTopupResult(username='" + r.Username + "', amount=" + itoa(r.Amount) + " GRAM, tx='" + r.TransactionID + "')"
}

type AdsRechargeResult struct {
	TransactionID string
	Amount        int
}

func (r *AdsRechargeResult) String() string {
	return "AdsRechargeResult(amount=" + itoa(r.Amount) + " GRAM, tx='" + r.TransactionID + "')"
}

type LoginCodeResult struct {
	Number         string
	Code           string
	ActiveSessions int
}

func (r *LoginCodeResult) String() string {
	code := "None"
	if r.Code != "" {
		code = "'" + r.Code + "'"
	}
	return "LoginCodeResult(number='" + r.Number + "', code=" + code + ", active_sessions=" + itoa(r.ActiveSessions) + ")"
}

type TerminateSessionsResult struct {
	Number  string
	Message string
}

func (r *TerminateSessionsResult) String() string {
	return "TerminateSessionsResult(number='" + r.Number + "', message='" + r.Message + "')"
}

type AuctionItem struct {
	Slug   string `json:"slug"`
	Name   string `json:"name"`
	Status string `json:"status"`
	Price  string `json:"price"`
	Date   string `json:"date"`
}

type UsernamesResult struct {
	Items        []AuctionItem
	NextOffsetID string
}

func (r *UsernamesResult) String() string {
	return "UsernamesResult(items=" + itoa(len(r.Items)) + ", next_offset_id='" + r.NextOffsetID + "')"
}

type NumbersResult struct {
	Items        []AuctionItem
	NextOffsetID string
}

func (r *NumbersResult) String() string {
	return "NumbersResult(items=" + itoa(len(r.Items)) + ", next_offset_id='" + r.NextOffsetID + "')"
}

type GiftsResult struct {
	Items      []AuctionItem
	NextOffset int
	HasNext    bool
}

func (r *GiftsResult) String() string {
	return "GiftsResult(items=" + itoa(len(r.Items)) + ", next_offset=" + itoa(r.NextOffset) + ")"
}

type CookieResult struct {
	Cookies map[string]string
	Expires string
}

func (r *CookieResult) String() string {
	return "CookieResult(cookies=" + itoa(len(r.Cookies)) + " keys, expires='" + r.Expires + "')"
}
