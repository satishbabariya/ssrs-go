package main

import (
	"context"
	"log"
	"os"

	"github.com/satishbabariya/ssrs-go/ssrs"
)

func main() {
	baseURL := os.Getenv("SSRS_BASE_URL")
	username := os.Getenv("SSRS_USERNAME")
	password := os.Getenv("SSRS_PASSWORD")

	if baseURL == "" || username == "" || password == "" {
		log.Fatal("set SSRS_BASE_URL, SSRS_USERNAME, and SSRS_PASSWORD")
	}

	// Create client with Forms authentication
	// The SDK will automatically handle session creation and cookie management
	client, err := ssrs.NewClient(baseURL, ssrs.WithFormsAuth(username, password))
	if err != nil {
		log.Fatalf("create client: %v", err)
	}

	ctx := context.Background()

	// List catalog items - the first request will create a session
	log.Println("Listing catalog items with Forms authentication...")
	items, err := client.CatalogItems.List(ctx, ssrs.CatalogItemsListOptions{Path: "/"})
	if err != nil {
		log.Fatalf("list catalog items: %v", err)
	}

	log.Printf("Found %d items:", len(items))
	for _, item := range items {
		log.Printf("  - %s (%s)", item.Path, item.Type)
	}

	// Subsequent requests will reuse the session cookie
	log.Println("\nListing folders...")
	folders, err := client.Folders.ListChildren(ctx, "/")
	if err != nil {
		log.Fatalf("list folders: %v", err)
	}

	log.Printf("Found %d folders", len(folders))
}
