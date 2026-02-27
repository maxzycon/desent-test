package database

import (
	"context"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
	"github.com/maxzycon/desent-test/internal/config"
	"github.com/sirupsen/logrus"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

type InitMongoDBParams struct {
	Conf *config.MongoDBConfig
}

var dbMongo *mongo.Database

func InitMongoDB(params *InitMongoDBParams) (dbCon *mongo.Database, err error) {
	credential := options.Credential{
		Username: params.Conf.Username,
		Password: params.Conf.Password,
	}

	// Buat opsi koneksi dengan autentikasi
	clientOptions := options.Client().
		ApplyURI(params.Conf.Address).
		SetAuth(credential)

	// Koneksi ke MongoDB
	client, err := mongo.Connect(context.Background(), clientOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	err = client.Ping(context.Background(), readpref.Primary())
	if err != nil {
		logrus.Info("Ping, mongoDB:", err)
	}

	logrus.Info("connected mongodb")
	dbMongo = client.Database(params.Conf.DBName)
	return
}

func GetMongoDB() *mongo.Database {
	return dbMongo
}
