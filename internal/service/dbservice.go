package internal

import (
	"context"
	"log"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
)

type DBClient struct {
	Client *dynamodb.Client
	Ctx    context.Context
}

func CreateDBClient() DBClient {
	ctx := context.Background()
	cfg, err := config.LoadDefaultConfig(ctx,
		config.WithRegion("localhost"),
		config.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider("dummy", "dummy", "")),
	)
	if err != nil {
		log.Fatalf("Unable to load AWS SDK config, %v", err)
	}
	client := dynamodb.NewFromConfig(cfg, func(dbOptions *dynamodb.Options) {
		dbOptions.BaseEndpoint = aws.String("http://localhost:8000")
	})
	return DBClient{Client: client, Ctx: ctx}
}

func (client DBClient) ListTables() (*dynamodb.ListTablesOutput, error) {
	return client.Client.ListTables(client.Ctx, &dynamodb.ListTablesInput{})
}
