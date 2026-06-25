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
		gofragment.WithAPIProvider(gofragment.ProviderLiteclient),
		gofragment.WithWalletVersion(gofragment.WalletV5R1),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	result, err := client.SearchUsernames(context.Background(),
		gofragment.WithQuery("durov"),
		gofragment.WithSort(gofragment.SortPriceDesc),
		gofragment.WithFilter(gofragment.FilterAuction),
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Found %d results\n", len(result.Items))
	for _, item := range result.Items {
		fmt.Printf("  %s — %s GRAM (status: %s)\n", item.Name, item.Price, item.Status)
	}
	if result.NextOffsetID != "" {
		fmt.Printf("\nMore results: offset %s\n", result.NextOffsetID)
	}
}
