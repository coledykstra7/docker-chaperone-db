package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/dynamodb"
)

type NetworkLog struct {
	UserID string                 `json:"userId"`
	Logs   []map[string]interface{} `json:"logs"`
}


var db *dynamodb.DynamoDB
var tableName = "ChromeNetworkLogs"

func main() {
	endpoint := os.Getenv("DYNAMODB_ENDPOINT")
	if endpoint == "" {
		endpoint = "http://localhost:8000"
	}
	awsSession, err := session.NewSession(&aws.Config{
		Region:   aws.String("us-west-2"),
		Endpoint: aws.String(endpoint),
	})
	if err != nil {
		log.Fatalf("Failed to create AWS session: %v", err)
	}
	db = dynamodb.New(awsSession)

	// Create table if not exists
	ensureTable()

       http.HandleFunc("/logs", func(w http.ResponseWriter, r *http.Request) {
	       handleLogsWithDB(db, w, r)
       })
	log.Println("Go logger listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func ensureTable() {
	_, err := db.DescribeTable(&dynamodb.DescribeTableInput{TableName: aws.String(tableName)})
	if err == nil {
		return
	}
	_, err = db.CreateTable(&dynamodb.CreateTableInput{
		TableName: aws.String(tableName),
		AttributeDefinitions: []*dynamodb.AttributeDefinition{
			{
				AttributeName: aws.String("UserID"),
				AttributeType: aws.String("S"),
			},
		},
		KeySchema: []*dynamodb.KeySchemaElement{
			{
				AttributeName: aws.String("UserID"),
				KeyType:       aws.String("HASH"),
			},
		},
		ProvisionedThroughput: &dynamodb.ProvisionedThroughput{
			ReadCapacityUnits:  aws.Int64(10),
			WriteCapacityUnits: aws.Int64(10),
		},
	})
	if err != nil {
		log.Fatalf("Failed to create table: %v", err)
	}
	log.Println("Created DynamoDB table")
}

func handleLogsWithDB(dynamo *dynamodb.DynamoDB, w http.ResponseWriter, r *http.Request) {
       if r.Method != http.MethodPost {
	       w.WriteHeader(http.StatusMethodNotAllowed)
	       return
       }
       var batch []NetworkLog
       if err := json.NewDecoder(r.Body).Decode(&batch); err != nil {
	       w.WriteHeader(http.StatusBadRequest)
	       fmt.Fprintf(w, "Invalid JSON: %v", err)
	       return
       }
       for _, entry := range batch {
	       if dynamo == nil {
		       // For testing, skip actual DB write
		       continue
	       }
	       item := map[string]*dynamodb.AttributeValue{
		       "UserID": {S: aws.String(entry.UserID)},
		       "Logs":   {S: aws.String(mustMarshal(entry.Logs))},
	       }
	       _, err := dynamo.PutItem(&dynamodb.PutItemInput{
		       TableName: aws.String(tableName),
		       Item:      item,
	       })
	       if err != nil {
		       log.Printf("Failed to put item: %v", err)
	       }
       }
       w.WriteHeader(http.StatusOK)
       fmt.Fprint(w, "Logs stored")
}

func mustMarshal(v interface{}) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "{}"
	}
	return string(b)
}
