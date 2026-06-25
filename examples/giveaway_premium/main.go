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

	result, err := client.GiveawayPremium(context.Background(),
		"@channel",
		10,
		12,
		gofragment.WithGiveawayPaymentMethod(gofragment.PayGRAM),
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Premium giveaway: %d winners x %d months on %s | tx: %s\n",
		result.Winners, result.Amount, result.Channel, result.TransactionID)
}
