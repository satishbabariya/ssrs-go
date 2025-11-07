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
