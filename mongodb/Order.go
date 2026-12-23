package mongodb

import (
	"context"
	"fmt"

	"github.com/adshao/go-binance/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Order struct {
	Buy  *binance.CreateOrderResponse
	Sell *binance.CreateOrderResponse
}

func UpdateOrder(order Order) {

	fmt.Println("updating the order")

	collection := mongodbclient.Database(db.BINANCE).Collection("orders")

	//fix it
	//check if the data gets escaped or not
	// page := Page{title, body, footer}
	// fix it
	// set upsert meaning
	opts := options.FindOneAndUpdate().SetUpsert(true).SetSort(bson.D{{"$natural", -1}})

	filter := bson.D{{}}
	// update := bson.D{{"$set", bson.D{{"instanttutoring", inputvalue}}}}
	update := bson.D{{"$set", order}}
	collection.FindOneAndUpdate(context.TODO(), filter, update, opts)

	// return checkError(err)

}
