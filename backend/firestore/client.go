package firestore

import (
	"context"
	"log"
	"os"

	"cloud.google.com/go/firestore"
	firebase "firebase.google.com/go/v4"
	"google.golang.org/api/option"
)

type Client struct {
	client         *firestore.Client
	subcollectionID string
}

func NewClient() (*Client, error) {
	ctx := context.Background()

	// Get service account path from environment
	serviceAccountPath := os.Getenv("FIREBASE_SERVICE_ACCOUNT_PATH")
	if serviceAccountPath == "" {
		serviceAccountPath = "./firebase-service-account.json"
	}

	// Get subcollection ID from environment
	subcollectionID := os.Getenv("FIRESTORE_SUBCOLLECTION_ID")
	if subcollectionID == "" {
		subcollectionID = "workshop-2024"
	}

	// Initialize Firebase app
	opt := option.WithCredentialsFile(serviceAccountPath)
	app, err := firebase.NewApp(ctx, nil, opt)
	if err != nil {
		return nil, err
	}

	// Get Firestore client
	client, err := app.Firestore(ctx)
	if err != nil {
		return nil, err
	}

	log.Printf("Firestore client initialized with subcollection: %s", subcollectionID)

	return &Client{
		client:         client,
		subcollectionID: subcollectionID,
	}, nil
}

func (c *Client) Close() error {
	return c.client.Close()
}

// GetCollection returns the subcollection reference
func (c *Client) GetCollection(name string) *firestore.CollectionRef {
	return c.client.Collection("workshop").Doc(c.subcollectionID).Collection(name)
}

// GetContext returns a background context
func (c *Client) GetContext() context.Context {
	return context.Background()
}

