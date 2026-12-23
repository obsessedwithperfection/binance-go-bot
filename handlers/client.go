package handlers

import "github.com/adshao/go-binance/v2"

var (
	api_key    = ""
	api_secret = ""
)
var client *binance.Client

func getClient() {
	// binance.UseTestnet = true
	client = binance.NewClient(api_key, api_secret)
}

// futuresClient := binance.NewFuturesClient(apiKey, secretKey)    // USDT-M Futures
// deliveryClient := binance.NewDeliveryClient(apiKey, secretKey)  // Coin-M Futures
