package ssrs

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// MobileReportsService provides operations for managing mobile reports.
// Note: Mobile reports are a legacy feature in newer versions of SSRS.
type MobileReportsService struct {
	client *Client
}

// MobileReport represents a mobile report in SSRS.
type MobileReport struct {
	ID          string `json:"Id"`
	Name        string `json:"Name"`
	Path        string `json:"Path"`
	Description string `json:"Description"`
	Hidden      bool   `json:"Hidden"`
	Size        int64  `json:"Size"`
}

// MobileReportCreateRequest describes the payload for uploading a mobile report.
type MobileReportCreateRequest struct {
	Name        string `json:"Name"`
	Path        string `json:"Path,omitempty"`
	Description string `json:"Description,omitempty"`
	ParentPath  string `json:"ParentPath"`
	Content     []byte `json:"Content"`
	Overwrite   bool   `json:"Overwrite,omitempty"`
}

// MobileReportUpdateRequest describes updates to mobile report metadata.
type MobileReportUpdateRequest struct {
	Description string `json:"Description,omitempty"`
	Hidden      *bool  `json:"Hidden,omitempty"`
}

// List retrieves all mobile reports, optionally filtered by path.
func (s *MobileReportsService) List(ctx context.Context, path string) ([]MobileReport, error) {
	query := url.Values{}
	if path != "" {
		query.Set("path", path)
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, []string{"MobileReports"}, query, nil)
	if err != nil {
		return nil, err
	}

	var resp ODataList[MobileReport]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}

	return resp.Value, nil
}

// Get fetches a single mobile report by ID.
func (s *MobileReportsService) Get(ctx context.Context, id string) (*MobileReport, error) {
	if id == "" {
		return nil, fmt.Errorf("id is required")
	}

	segments := []string{"MobileReports", odataIdentifier(id)}
	req, err := s.client.newRequest(ctx, http.MethodGet, segments, nil, nil)
	if err != nil {
		return nil, err
	}

	var report MobileReport
	if err := s.client.do(req, &report); err != nil {
		return nil, err
	}

	return &report, nil
}

// Create uploads a new mobile report.
func (s *MobileReportsService) Create(ctx context.Context, payload MobileReportCreateRequest) (*MobileReport, error) {
	if payload.Name == "" {
		return nil, fmt.Errorf("name is required")
	}
	if payload.ParentPath == "" {
		return nil, fmt.Errorf("parent path is required")
	}
	if len(payload.Content) == 0 {
		return nil, fmt.Errorf("content is required")
	}

	req, err := s.client.newRequest(ctx, http.MethodPost, []string{"MobileReports"}, nil, payload)
	if err != nil {
		return nil, err
	}

	var report MobileReport
	if err := s.client.do(req, &report); err != nil {
		return nil, err
	}

	return &report, nil
}

// Update modifies an existing mobile report's metadata.
func (s *MobileReportsService) Update(ctx context.Context, id string, payload MobileReportUpdateRequest) (*MobileReport, error) {
	if id == "" {
		return nil, fmt.Errorf("id is required")
	}

	segments := []string{"MobileReports", odataIdentifier(id)}
	req, err := s.client.newRequest(ctx, http.MethodPatch, segments, nil, payload)
	if err != nil {
		return nil, err
	}

	var report MobileReport
	if err := s.client.do(req, &report); err != nil {
		return nil, err
	}

	return &report, nil
}

// Delete removes a mobile report by ID.
func (s *MobileReportsService) Delete(ctx context.Context, id string) error {
	if id == "" {
		return fmt.Errorf("id is required")
	}

	segments := []string{"MobileReports", odataIdentifier(id)}
	req, err := s.client.newRequest(ctx, http.MethodDelete, segments, nil, nil)
	if err != nil {
		return err
	}

	return s.client.do(req, nil)
}

// GetContent downloads the mobile report content.
func (s *MobileReportsService) GetContent(ctx context.Context, id string, w io.Writer) error {
	if id == "" {
		return fmt.Errorf("id is required")
	}
	if w == nil {
		return fmt.Errorf("writer is required")
	}

	segments := []string{"MobileReports", odataIdentifier(id), "Content"}
	req, err := s.client.newRequest(ctx, http.MethodGet, segments, nil, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/octet-stream")

	return s.client.do(req, w)
}
