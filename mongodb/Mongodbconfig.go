package mongodb

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

//fix it
//Set up username and password for mongodbclient databases

//fix it
//try to insert a new document with duplicate object id and see what happens.

type Databases struct {
	BINANCE string
}

var db = Databases{
	BINANCE: "binance",
}

var emptymap = make(map[interface{}]interface{})
var mongodbclient *mongo.Client
var err error

func ConnectMongoDB() {
	// Set client options
	// clientOptions := options.Client().ApplyURI("mongodb://localhost:27017")
	clientOptions := options.Client().ApplyURI("mongodb://localhost:27017")

	// Connect to MongoDB
	mongodbclient, err = mongo.Connect(context.TODO(), clientOptions)
	checkError(err)

	// Check the connection
	err = mongodbclient.Ping(context.TODO(), nil)
	checkError(err)

	fmt.Println("Connected to MongoDB!")
}

func checkError(err error) bool {
	if err != nil {
		//fix it
		//mongodb error log file
		//logerror.LogDatabaseErrors(err.Error())
		panic(err.Error())
	} else {
		return true
	}
}

func CheckError(err error) bool {
	return checkError(err)
}
