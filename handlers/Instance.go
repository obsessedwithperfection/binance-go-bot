package handlers

import (
	"binance/mongodb"
	"fmt"
)

type Instance struct {
	od *Ordertype
	// hello string
	orderhub    *OrderHub
	placehub    *PlaceHub
	ordertype   string
	buyprice    float64
	usdtbalance float64
	profit      float64
	amount      string
	xrpfree     string
	State       mongodb.Order
}

func (I *Instance) Init() {
	I.od = GetOrdertype()
	I.profit = 0.0010
	I.ordertype = I.od.sell
	fmt.Println("at starting instace ", I.ordertype)
	I.buyprice = 0.75620000
	I.usdtbalance = 0.0
	I.amount = "15.0"
	I.xrpfree = "14.0"
	I.State = mongodb.Order{}
	I.placehub = NewPlaceHub(I)
	I.orderhub = NewOrderHub(I)
}

func (I *Instance) Run() {
	go I.placehub.Run()
	go I.orderhub.Run()
}

func NewInstance() *Instance {
	v := Instance{}
	v.Init()
	v.Run()

	fmt.Println(v)
	return &v
}
