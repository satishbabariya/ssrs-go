package ssrs

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// PowerBIReportsService provides operations for managing Power BI reports in SSRS.
type PowerBIReportsService struct {
	client *Client
}

// PowerBIReport represents a Power BI report (.pbix) hosted in SSRS.
type PowerBIReport struct {
	ID          string `json:"Id"`
	Name        string `json:"Name"`
	Path        string `json:"Path"`
	Description string `json:"Description"`
	Hidden      bool   `json:"Hidden"`
	Size        int64  `json:"Size"`
	DataModelID string `json:"DataModelId"`
}

// PowerBIReportCreateRequest describes the payload for uploading a Power BI report.
type PowerBIReportCreateRequest struct {
	Name        string `json:"Name"`
	Path        string `json:"Path,omitempty"`
	Description string `json:"Description,omitempty"`
	ParentPath  string `json:"ParentPath"`
	Content     []byte `json:"Content"`
	Overwrite   bool   `json:"Overwrite,omitempty"`
}

// PowerBIReportUpdateRequest describes updates to Power BI report metadata.
type PowerBIReportUpdateRequest struct {
	Description string `json:"Description,omitempty"`
	Hidden      *bool  `json:"Hidden,omitempty"`
}

// List retrieves all Power BI reports, optionally filtered by path.
func (s *PowerBIReportsService) List(ctx context.Context, path string) ([]PowerBIReport, error) {
	query := url.Values{}
	if path != "" {
		query.Set("path", path)
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, []string{"PowerBIReports"}, query, nil)
	if err != nil {
		return nil, err
	}

	var resp ODataList[PowerBIReport]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}

	return resp.Value, nil
}

// Get fetches a single Power BI report by ID.
func (s *PowerBIReportsService) Get(ctx context.Context, id string) (*PowerBIReport, error) {
	if id == "" {
		return nil, fmt.Errorf("id is required")
	}

	segments := []string{"PowerBIReports", odataIdentifier(id)}
	req, err := s.client.newRequest(ctx, http.MethodGet, segments, nil, nil)
	if err != nil {
		return nil, err
	}

	var report PowerBIReport
	if err := s.client.do(req, &report); err != nil {
		return nil, err
	}

	return &report, nil
}

// Create uploads a new Power BI report (.pbix file).
func (s *PowerBIReportsService) Create(ctx context.Context, payload PowerBIReportCreateRequest) (*PowerBIReport, error) {
	if payload.Name == "" {
		return nil, fmt.Errorf("name is required")
	}
	if payload.ParentPath == "" {
		return nil, fmt.Errorf("parent path is required")
	}
	if len(payload.Content) == 0 {
		return nil, fmt.Errorf("content is required")
	}

	req, err := s.client.newRequest(ctx, http.MethodPost, []string{"PowerBIReports"}, nil, payload)
	if err != nil {
		return nil, err
	}

	var report PowerBIReport
	if err := s.client.do(req, &report); err != nil {
		return nil, err
	}

	return &report, nil
}

// Update modifies an existing Power BI report's metadata.
func (s *PowerBIReportsService) Update(ctx context.Context, id string, payload PowerBIReportUpdateRequest) (*PowerBIReport, error) {
	if id == "" {
		return nil, fmt.Errorf("id is required")
	}

	segments := []string{"PowerBIReports", odataIdentifier(id)}
	req, err := s.client.newRequest(ctx, http.MethodPatch, segments, nil, payload)
	if err != nil {
		return nil, err
	}

	var report PowerBIReport
	if err := s.client.do(req, &report); err != nil {
		return nil, err
	}

	return &report, nil
}

// Delete removes a Power BI report by ID.
func (s *PowerBIReportsService) Delete(ctx context.Context, id string) error {
	if id == "" {
		return fmt.Errorf("id is required")
	}

	segments := []string{"PowerBIReports", odataIdentifier(id)}
	req, err := s.client.newRequest(ctx, http.MethodDelete, segments, nil, nil)
	if err != nil {
		return err
	}

	return s.client.do(req, nil)
}

// GetContent downloads the Power BI report content (.pbix file).
func (s *PowerBIReportsService) GetContent(ctx context.Context, id string, w io.Writer) error {
	if id == "" {
		return fmt.Errorf("id is required")
	}
	if w == nil {
		return fmt.Errorf("writer is required")
	}

	segments := []string{"PowerBIReports", odataIdentifier(id), "Content"}
	req, err := s.client.newRequest(ctx, http.MethodGet, segments, nil, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/octet-stream")

	return s.client.do(req, w)
}

// UpdateContent updates the Power BI report content (.pbix file).
func (s *PowerBIReportsService) UpdateContent(ctx context.Context, id string, content []byte) error {
	if id == "" {
		return fmt.Errorf("id is required")
	}
	if len(content) == 0 {
		return fmt.Errorf("content is required")
	}

	segments := []string{"PowerBIReports", odataIdentifier(id), "Content"}
	req, err := s.client.newRequest(ctx, http.MethodPut, segments, nil, content)
	if err != nil {
		return err
	}

	return s.client.do(req, nil)
}
