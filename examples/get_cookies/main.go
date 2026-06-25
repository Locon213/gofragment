package main

import (
	"fmt"
	"log"

	gofragment "github.com/Locon213/gofragment"
)

func main() {
	result, err := gofragment.GetCookiesFromBrowser("chrome")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Found %d Fragment cookies (expires: %s)\n",
		len(result.Cookies), result.Expires)
	for k, v := range result.Cookies {
		fmt.Printf("  %s = %s...\n", k, v[:min(len(v), 10)])
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
