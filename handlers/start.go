package handlers

import (
	"binance/mongodb"
	"fmt"

	"github.com/adshao/go-binance/v2"
)

var symbol = "XRPUSDT"

func Start() {
	getClient()
	mongodb.ConnectMongoDB()

	manage := NewManage()
	go manage.Run()

	instance := NewInstance()
	manage.instance <- instance

	wsTradeHandler := func(event *binance.WsTradeEvent) {
		// fmt.Println(event.Price)
		// fmt.Println(event.BuyerOrderID)
		// instance.placehub.lastprice <- event.Price
		manage.lastprice <- event.Price
	}

	errHandler := func(err error) {
		fmt.Println(err)
	}

	doneC, _, err := binance.WsTradeServe(symbol, wsTradeHandler, errHandler)
	if err != nil {
		fmt.Println(err)
		return
	}
	// use stopC to exit
	// go func() {
	// 	time.Sleep(5 * time.Second)
	// 	stopC <- struct{}{}
	// }()
	// remove this if you do not want to be blocked here
	<-doneC

}
