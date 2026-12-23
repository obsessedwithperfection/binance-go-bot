package handlers

import (
	"binance/mongodb"
	"fmt"
	"strconv"

	"github.com/adshao/go-binance/v2"
)

type Dict struct {
	side     binance.SideType
	quantity string
	price    string
}

type PlaceHub struct {
	// Registered clients.

	// Inbound messages from the clients.
	lastprice chan string
	sell      chan string

	// Register requests from the clients.
	quantity chan float64

	buydict  chan Dict
	selldict chan Dict
	instance *Instance
}

func NewPlaceHub(I *Instance) *PlaceHub {
	return &PlaceHub{
		lastprice: make(chan string),
		sell:      make(chan string),
		quantity:  make(chan float64),
		buydict:   make(chan Dict),
		selldict:  make(chan Dict),
		instance:  I,
	}
}

// var placehub = NewPlaceHub()

// fix it
// always start from the database information.

func (this *PlaceHub) Run() {

	fmt.Println("placehub has been started")

	for {
		select {

		case lastprice := <-this.lastprice:
			fmt.Println(this.instance.ordertype)

			switch this.instance.ordertype {
			case this.instance.od.buy:
				fmt.Println("buy channel")
				this.instance.orderhub.buy <- lastprice
				this.instance.ordertype = this.instance.od.none
			case this.instance.od.sell:
				fmt.Println("sell channel")
				this.instance.orderhub.sell <- lastprice
			}

		case buydict := <-this.buydict:
			order := createorder(buydict)
			this.instance.State.Buy = order
			mongodb.UpdateOrder(this.instance.State)
			this.instance.buyprice, _ = strconv.ParseFloat(buydict.price, 64)
			this.instance.ordertype = this.instance.od.sell

		case selldict := <-this.selldict:
			order := createorder(selldict)
			this.instance.State.Sell = order
			mongodb.UpdateOrder(this.instance.State)
			this.instance.ordertype = this.instance.od.buy
			// After selling the share it will stop because we need to check that if it is working
			// os.Exit(0)
		}

	}
}
