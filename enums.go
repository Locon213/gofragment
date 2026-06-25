package gofragment

import "strings"

type PaymentMethod string

const (
	PayGRAM     PaymentMethod = "ton"
	PayUSDTGram PaymentMethod = "usdt_ton"

	PayUSDTEth  PaymentMethod = "usdt_eth"
	PayUSDTPol  PaymentMethod = "usdt_pol"
	PayUSDCEth  PaymentMethod = "usdc_eth"
	PayUSDCBase PaymentMethod = "usdc_base"
	PayUSDCPol  PaymentMethod = "usdc_pol"
)

func (m PaymentMethod) Valid() bool {
	switch m {
	case PayGRAM, PayUSDTGram, PayUSDTEth, PayUSDTPol, PayUSDCEth, PayUSDCBase, PayUSDCPol:
		return true
	}
	return false
}

func ValidPaymentMethods() []PaymentMethod {
	return []PaymentMethod{PayGRAM, PayUSDTGram, PayUSDTEth, PayUSDTPol, PayUSDCEth, PayUSDCBase, PayUSDCPol}
}

type WalletVersion string

const (
	WalletV4R2          WalletVersion = "V4R2"
	WalletV5R1          WalletVersion = "V5R1"
	WalletHighloadV2    WalletVersion = "HighloadV2"
	WalletHighloadV3R1  WalletVersion = "HighloadV3R1"
)

func (v WalletVersion) Valid() bool {
	switch v {
	case WalletV4R2, WalletV5R1, WalletHighloadV2, WalletHighloadV3R1:
		return true
	}
	return false
}

func ValidWalletVersions() []WalletVersion {
	return []WalletVersion{WalletV4R2, WalletV5R1, WalletHighloadV2, WalletHighloadV3R1}
}

type APIProvider string

const (
	ProviderLiteclient APIProvider = "liteclient"
	ProviderTonapi     APIProvider = "tonapi"
	ProviderToncenter  APIProvider = "toncenter"
)

func (p APIProvider) Valid() bool {
	switch p {
	case ProviderLiteclient, ProviderTonapi, ProviderToncenter:
		return true
	}
	return false
}

func ValidAPIProviders() []APIProvider {
	return []APIProvider{ProviderLiteclient, ProviderTonapi, ProviderToncenter}
}

type SortOrder string

const (
	SortPriceDesc SortOrder = "price_desc"
	SortPriceAsc  SortOrder = "price_asc"
	SortListed    SortOrder = "listed"
	SortEnding    SortOrder = "ending"
)

type AuctionFilter string

const (
	FilterAuction AuctionFilter = "auction"
	FilterSale    AuctionFilter = "sale"
	FilterSold    AuctionFilter = "sold"
	FilterAvailable AuctionFilter = ""
)

func fmtSupportedPaymentMethods() string {
	methods := ValidPaymentMethods()
	strs := make([]string, len(methods))
	for i, m := range methods {
		strs[i] = string(m)
	}
	return strings.Join(strs, ", ")
}
