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

	result, err := client.PurchaseStars(context.Background(),
		"https://t.me/username",
		500,
		gofragment.WithPaymentMethod(gofragment.PayUSDTGram),
		gofragment.WithShowSender(true),
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("%d Stars sent to %s | tx: %s\n", result.Amount, result.Username, result.TransactionID)
}
