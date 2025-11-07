package main

import (
	"context"
	"crypto/tls"
	"log"
	"net/http"
	"os"

	"github.com/satishbabariya/ssrs-go/ssrs"
)

func main() {
	baseURL := os.Getenv("SSRS_BASE_URL")
	username := os.Getenv("SSRS_USERNAME")
	password := os.Getenv("SSRS_PASSWORD")
	domain := os.Getenv("SSRS_DOMAIN") // Optional, can be empty

	if baseURL == "" || username == "" || password == "" {
		log.Fatal("set SSRS_BASE_URL, SSRS_USERNAME, and SSRS_PASSWORD")
	}

	// Example 1: Basic NTLM authentication
	log.Println("Creating client with NTLM authentication...")
	client, err := ssrs.NewClient(baseURL, ssrs.WithNTLMAuth(username, password, domain))
	if err != nil {
		log.Fatalf("create client: %v", err)
	}

	ctx := context.Background()

	// List catalog items to verify authentication
	log.Println("\nListing catalog items with NTLM authentication...")
	items, err := client.CatalogItems.List(ctx, ssrs.CatalogItemsListOptions{Path: "/"})
	if err != nil {
		log.Fatalf("list catalog items: %v", err)
	}

	log.Printf("Found %d items:", len(items))
	for _, item := range items {
		log.Printf("  - %s (%s)", item.Path, item.Type)
	}

	// Example 2: NTLM with custom transport (e.g., skip TLS verification for testing)
	if os.Getenv("SSRS_SKIP_TLS_VERIFY") == "true" {
		log.Println("\n--- Using custom transport with TLS verification disabled ---")

		transport := &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: true,
			},
		}

		clientWithCustomTransport, err := ssrs.NewClient(
			baseURL,
			ssrs.WithNTLMAuthAndTransport(username, password, domain, transport),
		)
		if err != nil {
			log.Fatalf("create client with custom transport: %v", err)
		}

		items2, err := clientWithCustomTransport.CatalogItems.List(ctx, ssrs.CatalogItemsListOptions{Path: "/"})
		if err != nil {
			log.Fatalf("list catalog items with custom transport: %v", err)
		}

		log.Printf("Found %d items with custom transport", len(items2))
	}
}
