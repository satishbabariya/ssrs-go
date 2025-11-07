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

	if reportID == "" {
		log.Fatal("set SSRS_REPORT_ID to a valid report identifier")
	}

	client, err := ssrs.NewClient(baseURL, ssrs.WithBasicAuth(username, password))
	if err != nil {
		log.Fatalf("create client: %v", err)
	}

	ctx := context.Background()

	// Get report metadata
	log.Println("Getting report metadata...")
	report, err := client.Reports.Get(ctx, reportID)
	if err != nil {
		log.Fatalf("get report: %v", err)
	}

	log.Printf("Report: %s", report.Name)
	log.Printf("  Path: %s", report.Path)
	log.Printf("  Type: %s", report.Type)
	log.Printf("  Description: %s", report.Description)

	// List report parameters
	log.Println("\nListing report parameters...")
	params, err := client.Reports.ListParameters(ctx, reportID)
	if err != nil {
		log.Fatalf("list parameters: %v", err)
	}

	for _, param := range params {
		log.Printf("  - %s (%s)", param.Name, param.Type)
		log.Printf("    Prompt: %s", param.Prompt)
		log.Printf("    Nullable: %t, MultiValue: %t", param.Nullable, param.MultiValue)
		if len(param.DefaultValues) > 0 {
			log.Printf("    Default Values: %v", param.DefaultValues)
		}
	}

	// Update report parameters (example)
	if len(params) > 0 {
		log.Println("\nUpdating report parameters...")
		paramUpdates := []ssrs.ReportParameterValue{
			{
				Name:  params[0].Name,
				Value: "UpdatedValue",
			},
		}
		if err := client.Reports.UpdateParameters(ctx, reportID, paramUpdates); err != nil {
			log.Printf("update parameters: %v", err)
		} else {
			log.Println("Parameters updated successfully")
		}
	}

	// Download report definition
	log.Println("\nDownloading report definition...")
	file, err := os.Create("report.rdl")
	if err != nil {
		log.Fatalf("create file: %v", err)
	}
	defer file.Close()

	if err := client.Reports.GetContent(ctx, reportID, file); err != nil {
		log.Fatalf("download report: %v", err)
	}

	log.Println("Report definition downloaded to report.rdl")
}
