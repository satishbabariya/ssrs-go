package ssrs

import (
	"context"
	"fmt"
	"io"
	"net/http"
)

// ReportsService provides helpers around /Reports endpoints.
type ReportsService struct {
	client *Client
}

// Get fetches report metadata by identifier.
func (s *ReportsService) Get(ctx context.Context, id string) (*CatalogItem, error) {
	if id == "" {
		return nil, fmt.Errorf("id is required")
	}

	segments := []string{"Reports", odataIdentifier(id)}
	req, err := s.client.newRequest(ctx, http.MethodGet, segments, nil, nil)
	if err != nil {
		return nil, err
	}

	var report CatalogItem
	if err := s.client.do(req, &report); err != nil {
		return nil, err
	}
	return &report, nil
}

// ListParameters retrieves the parameters for a report definition.
func (s *ReportsService) ListParameters(ctx context.Context, id string) ([]ReportParameter, error) {
	if id == "" {
		return nil, fmt.Errorf("id is required")
	}

	segments := []string{"Reports", odataIdentifier(id), "Parameters"}
	req, err := s.client.newRequest(ctx, http.MethodGet, segments, nil, nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Value []ReportParameter `json:"value"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Value, nil
}

// UpdateParameters updates parameter defaults for a report.
func (s *ReportsService) UpdateParameters(ctx context.Context, id string, parameters []ReportParameterValue) error {
	if id == "" {
		return fmt.Errorf("id is required")
	}
	if len(parameters) == 0 {
		return fmt.Errorf("parameters cannot be empty")
	}

	payload := map[string]any{
		"Parameters": parameters,
	}

	segments := []string{"Reports", odataIdentifier(id), "Parameters"}
	req, err := s.client.newRequest(ctx, http.MethodPatch, segments, nil, payload)
	if err != nil {
		return err
	}

	return s.client.do(req, nil)
}

// GetContent downloads the report definition (RDL) into the provided writer.
func (s *ReportsService) GetContent(ctx context.Context, id string, w io.Writer) error {
	if id == "" {
		return fmt.Errorf("id is required")
	}
	if w == nil {
		return fmt.Errorf("writer is required")
	}

	segments := []string{"Reports", odataIdentifier(id), "Content"}
	req, err := s.client.newRequest(ctx, http.MethodGet, segments, nil, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/octet-stream")

	return s.client.do(req, w)
}

// RenderRequest describes parameters for rendering a report.
type RenderRequest struct {
	Format     string              `json:"Format"` // PDF, EXCEL, WORD, HTML, IMAGE, CSV, XML
	Parameters map[string][]string `json:"Parameters,omitempty"`
	DeviceInfo map[string]string   `json:"DeviceInfo,omitempty"`
}

// Render executes a report and renders it to the specified format.
// This is a critical enterprise feature for automated report generation.
//
// Example:
//
//	file, _ := os.Create("report.pdf")
//	defer file.Close()
//	err := client.Reports.Render(ctx, reportID, ssrs.RenderRequest{
//	    Format: "PDF",
//	    Parameters: map[string][]string{
//	        "StartDate": {"2025-01-01"},
//	        "EndDate":   {"2025-12-31"},
//	    },
//	}, file)
func (s *ReportsService) Render(ctx context.Context, id string, renderReq RenderRequest, w io.Writer) error {
	if id == "" {
		return fmt.Errorf("id is required")
	}
	if renderReq.Format == "" {
		return fmt.Errorf("format is required")
	}
	if w == nil {
		return fmt.Errorf("writer is required")
	}

	segments := []string{"Reports", odataIdentifier(id), "Render"}
	req, err := s.client.newRequest(ctx, http.MethodPost, segments, nil, renderReq)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/octet-stream")

	return s.client.do(req, w)
}

// GetThumbnail retrieves the thumbnail image for a report.
func (s *ReportsService) GetThumbnail(ctx context.Context, id string, w io.Writer) error {
	if id == "" {
		return fmt.Errorf("id is required")
	}
	if w == nil {
		return fmt.Errorf("writer is required")
	}

	segments := []string{"Reports", odataIdentifier(id), "Thumbnail"}
	req, err := s.client.newRequest(ctx, http.MethodGet, segments, nil, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "image/png")

	return s.client.do(req, w)
}

// ListDataSources retrieves the data sources used by a report.
func (s *ReportsService) ListDataSources(ctx context.Context, id string) ([]DataSource, error) {
	if id == "" {
		return nil, fmt.Errorf("id is required")
	}

	segments := []string{"Reports", odataIdentifier(id), "DataSources"}
	req, err := s.client.newRequest(ctx, http.MethodGet, segments, nil, nil)
	if err != nil {
		return nil, err
	}

	var resp ODataList[DataSource]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}

	return resp.Value, nil
}

// UpdateDataSources updates the data sources for a report.
func (s *ReportsService) UpdateDataSources(ctx context.Context, id string, dataSources []DataSource) error {
	if id == "" {
		return fmt.Errorf("id is required")
	}
	if len(dataSources) == 0 {
		return fmt.Errorf("dataSources cannot be empty")
	}

	segments := []string{"Reports", odataIdentifier(id), "DataSources"}
	req, err := s.client.newRequest(ctx, http.MethodPut, segments, nil, dataSources)
	if err != nil {
		return err
	}

	return s.client.do(req, nil)
}

// ListDatasets retrieves the datasets used by a report.
func (s *ReportsService) ListDatasets(ctx context.Context, id string) ([]Dataset, error) {
	if id == "" {
		return nil, fmt.Errorf("id is required")
	}

	segments := []string{"Reports", odataIdentifier(id), "Datasets"}
	req, err := s.client.newRequest(ctx, http.MethodGet, segments, nil, nil)
	if err != nil {
		return nil, err
	}

	var resp ODataList[Dataset]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}

	return resp.Value, nil
}

// ListResources retrieves the resources used by a report.
func (s *ReportsService) ListResources(ctx context.Context, id string) ([]Resource, error) {
	if id == "" {
		return nil, fmt.Errorf("id is required")
	}

	segments := []string{"Reports", odataIdentifier(id), "Resources"}
	req, err := s.client.newRequest(ctx, http.MethodGet, segments, nil, nil)
	if err != nil {
		return nil, err
	}

	var resp ODataList[Resource]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}

	return resp.Value, nil
}
