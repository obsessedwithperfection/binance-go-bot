package handlers

import (
	"fmt"
	"os"
	"strconv"

	"github.com/adshao/go-binance/v2"
)

type OrderHub struct {
	// Registered clients.

	// Inbound messages from the clients.
	lastprice chan string
	buy       chan string
	sell      chan string

	// Register requests from the clients.
	quantity chan float64
	instance *Instance
}

func NewOrderHub(I *Instance) *OrderHub {
	return &OrderHub{
		lastprice: make(chan string),
		buy:       make(chan string),
		sell:      make(chan string),
		quantity:  make(chan float64),
		instance:  I,
	}
}

func (this *OrderHub) Run() {
	fmt.Println("orderhub has been started")
	for {
		select {
		case lastprice := <-this.buy:
			fmt.Println(lastprice)
			var dict Dict
			dict.side = binance.SideTypeBuy
			dict.price = lastprice
			dict.quantity = this.instance.amount
			// close(h.buy)
			this.instance.placehub.buydict <- dict

		case lastprice := <-this.sell:
			fmt.Println(lastprice)

			// fix it
			// os.system("notify-send 'Bought the share' 'Binance Trading bot'")

			price, _ := strconv.ParseFloat(lastprice, 64)

			// fix it
			// Now for buyprice we need to manage the state.

			if this.instance.buyprice <= 0.0 {
				fmt.Println("buy price is 0.0")
				os.Exit(0)
			}

			fmt.Println(this.instance.buyprice)
			fmt.Println(this.instance.profit)

			if (price - this.instance.buyprice) > this.instance.profit {
				var dict Dict
				dict.side = binance.SideTypeSell
				dict.price = lastprice
				dict.quantity = this.instance.xrpfree

			

				this.instance.placehub.selldict <- dict
				this.instance.ordertype = this.instance.od.none
			}
		}

	}
}
