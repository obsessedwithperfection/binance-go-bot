package handlers

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/adshao/go-binance/v2"
)

// quit <- 0
// exit(0)
// so both are like same one is to end the process
// and another can be used.


// fix it
// I can separately check the internet connection through ping
// If it is working then we will proceed otherwise we will stop.

func createorder(dict Dict) *binance.CreateOrderResponse {
	fmt.Println("Executing order")
	fmt.Println(dict)
	// var order *binance.CreateOrderResponse
	// var err error
	order, err := client.NewCreateOrderService().
		Symbol(symbol).
		Side(dict.side).
		Price(dict.price).
		Quantity(dict.quantity).
		Type(binance.OrderTypeLimit).
		TimeInForce(binance.TimeInForceTypeGTC).
		Do(context.Background())

		

		// fix it
		// It can give the error because the network is not working
		// so there must be a way to check the network by pinging.

	if haserror(err) {
		fmt.Println(err)
		fmt.Println(dict)
		os.Exit(0)
	}

	fmt.Println(order)

	// this function will block the program until the order is executed.
	orderStatus(order.OrderID)

	return order

	// fix it
	// need to check the order status.

	// handle the error here on this side.

	// suppose that order has been executed.
	// do something here.
	// suppose that order does not execute
	// Suppose that there is an error
	// and if not then

	// Use Test() instead of Do() for testing.

}

func orderStatus(orderid int64) {
	fmt.Println("Checking the status of the order")
	for {
		order, err := client.NewGetOrderService().Symbol(symbol).
			OrderID(orderid).Do(context.Background())

		// fix it
		// It can give the error because the network is not working
		// so there must be a way to check the network by pinging.

		if err != nil {
			fmt.Println(err)
			break
		}

		// It will only return if
		fmt.Println(order.Status)
		if order.Status == binance.OrderStatusTypeFilled {
			fmt.Println("Now breaking the loop")
			break
		}
		time.Sleep(time.Second * 5)
	}
}

func changeState() {

}
