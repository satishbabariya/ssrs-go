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

	// List all data sources
	log.Println("Listing data sources...")
	dataSources, err := client.DataSources.List(ctx, "")
	if err != nil {
		log.Fatalf("list data sources: %v", err)
	}

	for _, ds := range dataSources {
		log.Printf("  - %s (%s) - Type: %s", ds.Name, ds.Path, ds.Type)
	}

	// Create a new data source
	log.Println("\nCreating new data source...")
	newDS, err := client.DataSources.Create(ctx, ssrs.DataSourceCreateRequest{
		Name:                "ExampleDataSource",
		ParentPath:          "/",
		Type:                "SQL",
		ConnectionString:    "Data Source=localhost;Initial Catalog=TestDB",
		CredentialRetrieval: "Integrated",
		IsEnabled:           true,
	})
	if err != nil {
		log.Printf("create data source: %v", err)
	} else {
		log.Printf("Created data source: %s (ID: %s)", newDS.Name, newDS.ID)

		// Update the data source
		log.Println("\nUpdating data source...")
		description := "Updated description"
		updatedDS, err := client.DataSources.Update(ctx, newDS.ID, ssrs.DataSourceUpdateRequest{
			Description: description,
		})
		if err != nil {
			log.Printf("update data source: %v", err)
		} else {
			log.Printf("Updated data source: %s", updatedDS.Description)
		}

		// Delete the data source
		log.Println("\nDeleting data source...")
		if err := client.DataSources.Delete(ctx, newDS.ID); err != nil {
			log.Printf("delete data source: %v", err)
		} else {
			log.Println("Data source deleted successfully")
		}
	}
}
