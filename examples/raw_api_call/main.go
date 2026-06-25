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

	result, err := client.Call(context.Background(),
		"searchAuctions",
		map[string]any{
			"type":   "usernames",
			"query":  "durov",
			"sort":   "price_desc",
			"filter": "auction",
		},
		"",
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("API response keys: ")
	for k := range result {
		fmt.Printf("%s ", k)
	}
	fmt.Println()

	if html, ok := result["html"].(string); ok && html != "" {
		fmt.Printf("HTML length: %d bytes\n", len(html))
	}
}
