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
	reportID := os.Getenv("SSRS_REPORT_ID")

	if baseURL == "" || username == "" || password == "" {
		log.Fatal("set SSRS_BASE_URL, SSRS_USERNAME, and SSRS_PASSWORD")
	}

	client, err := ssrs.NewClient(baseURL, ssrs.WithBasicAuth(username, password))
	if err != nil {
		log.Fatalf("create client: %v", err)
	}

	ctx := context.Background()

	// List all subscriptions
	log.Println("Listing subscriptions...")
	subs, err := client.Subscriptions.List(ctx, ssrs.ListSubscriptionsOptions{})
	if err != nil {
		log.Fatalf("list subscriptions: %v", err)
	}

	for _, sub := range subs {
		log.Printf("  - %s (ID: %s) - Report: %s", sub.Description, sub.ID, sub.Report)
		log.Printf("    Last Run: %s, Status: %s", sub.LastRun.Format("2006-01-02 15:04:05"), sub.LastStatus)
	}

	// Create a new subscription (if report ID is provided)
	if reportID != "" {
		log.Println("\nCreating new subscription...")
		newSub, err := client.Subscriptions.Create(ctx, ssrs.SubscriptionCreateRequest{
			ReportID:    reportID,
			Description: "Example Email Subscription",
			EventType:   "TimedSubscription",
			ExtensionSettings: map[string]any{
				"TO":           "user@example.com",
				"RenderFormat": "PDF",
				"Subject":      "Report Subscription",
			},
		})
		if err != nil {
			log.Printf("create subscription: %v", err)
		} else {
			log.Printf("Created subscription: %s (ID: %s)", newSub.Description, newSub.ID)

			// Get subscription details
			log.Println("\nGetting subscription details...")
			sub, err := client.Subscriptions.Get(ctx, newSub.ID)
			if err != nil {
				log.Printf("get subscription: %v", err)
			} else {
				log.Printf("Subscription: %s", sub.Description)
				log.Printf("  Event Type: %s", sub.EventType)
				log.Printf("  Owner: %s", sub.Owner)
			}

			// Delete the subscription
			log.Println("\nDeleting subscription...")
			if err := client.Subscriptions.Delete(ctx, newSub.ID); err != nil {
				log.Printf("delete subscription: %v", err)
			} else {
				log.Println("Subscription deleted successfully")
			}
		}
	}
}
