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

	client, err := ssrs.NewClient(baseURL, ssrs.WithBasicAuth(username, password))
	if err != nil {
		log.Fatalf("create client: %v", err)
	}

	ctx := context.Background()
	items, err := client.CatalogItems.List(ctx, ssrs.CatalogItemsListOptions{Path: "/"})
	if err != nil {
		log.Fatalf("list catalog items: %v", err)
	}

	for _, item := range items {
		log.Printf("%s (%s)", item.Path, item.Type)
	}
}
