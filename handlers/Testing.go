package handlers

import (
	"context"
	"fmt"

	"github.com/adshao/go-binance/v2"
)

func Getorderstatus() {

	getClient()

	orderid := int64(4141233862)

	order, err := client.NewGetOrderService().Symbol(symbol).
		OrderID(orderid).Do(context.Background())
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(order)
	fmt.Println(binance.OrderStatusTypeFilled)
	if order.Status == binance.OrderStatusTypeFilled {
		fmt.Println("it is matching")
	}

}
