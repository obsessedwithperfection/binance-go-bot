package handlers

type Ordertype struct {
	buy  string
	sell string
	none string
}

func GetOrdertype() *Ordertype {
	return &Ordertype{
		buy:  "buy",
		sell: "sell",
		none: "none",
	}
}