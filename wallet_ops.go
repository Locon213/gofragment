package gofragment

import "context"

func (c *Client) GetWallet(ctx context.Context) (*WalletInfo, error) {
	return c.bc.GetWalletInfo(ctx)
}
