package main

import (
	"context"
	"fmt"
	"log"

	gofragment "github.com/Locon213/gofragment"
)

func main() {
	client, err := gofragment.NewClient(
		"word1 word2 ... word24",
		"YOUR_API_KEY",
		map[string]string{
			"stel_ssid":      "YOUR_STEL_SSID",
			"stel_dt":        "YOUR_STEL_DT",
			"stel_token":     "YOUR_STEL_TOKEN",
			"stel_ton_token": "YOUR_STEL_TON_TOKEN",
		},
		gofragment.WithAPIProvider(gofragment.ProviderTonapi),
		gofragment.WithWalletVersion(gofragment.WalletV5R1),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	wallet, err := client.GetWallet(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Address: %s\n", wallet.Address)
	fmt.Printf("State:   %s\n", wallet.State)
	fmt.Printf("GRAM:    %.4f\n", wallet.GramBalance)
	fmt.Printf("USDT:    %.4f\n", wallet.USDTBalance)
}
