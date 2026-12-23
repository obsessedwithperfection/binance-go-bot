package mongodb

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func ListAllDatabaseNames() []string {
	databases, err := mongodbclient.ListDatabaseNames(context.TODO(), emptymap)
	checkError(err)
	return databases
}

func ListAllCollectionNames(databasename string) []string {
	db := mongodbclient.Database(databasename)
	collections, err := db.ListCollectionNames(context.TODO(), emptymap)
	checkError(err)
	return collections
}

func GetAllDocuments(databasename, collectionname string) []bson.M {
	//opts := options.Update().SetUpsert(false)
	collection := mongodbclient.Database(databasename).Collection(collectionname)
	m := make(map[interface{}]interface{})
	cursor, err := collection.Find(context.TODO(), m)
	checkError(err)
	var results []bson.M
	err = cursor.All(context.TODO(), &results)
	checkError(err)

	return results
}

func GetManyDocuments(collection *mongo.Collection, m map[interface{}]interface{}) []bson.M {

	cursor, err := collection.Find(context.TODO(), m)
	checkError(err)

	var results []bson.M
	err = cursor.All(context.TODO(), &results)
	checkError(err)

	return results
}

func GetOneDocument(collection *mongo.Collection, m map[interface{}]interface{}) bson.M {
	var result bson.M

	err := collection.FindOne(context.TODO(), m).Decode(&result)
	checkError(err)

	return result
}
