package handlers

import "fmt"

type Manage struct {
	// Registered clients.

	// Inbound messages from the clients.
	lastprice chan string
	instances []*Instance
	instance  chan *Instance
}

func NewManage() *Manage {
	return &Manage{
		lastprice: make(chan string),
		instances: []*Instance{},
		instance:  make(chan *Instance),
	}
}

// var placehub = NewPlaceHub()

// fix it
// always start from the database information.

func (this *Manage) Run() {

	for {
		select {
		case lastprice := <-this.lastprice:
			// fmt.Println(lastprice)
			for _, instance := range this.instances {
				instance.placehub.lastprice <- lastprice
			}

		case instance := <-this.instance:
			fmt.Println("Added a new instance")
			this.instances = append(this.instances, instance)
		}

	}
}
