package ssrs

import (
	"context"
	"fmt"
	"net/http"
)

// LinkedReportsService provides operations for the /LinkedReports endpoint.
type LinkedReportsService struct {
	client *Client
}

// LinkedReport represents a linked report in SSRS.
type LinkedReport struct {
	ID          string `json:"Id"`
	Name        string `json:"Name"`
	Path        string `json:"Path"`
	Description string `json:"Description"`
	Link        string `json:"Link"`
	Hidden      bool   `json:"Hidden"`
}

// LinkedReportCreateRequest describes the payload for creating a linked report.
type LinkedReportCreateRequest struct {
	Name        string `json:"Name"`
	Path        string `json:"Path,omitempty"`
	Description string `json:"Description,omitempty"`
	ParentPath  string `json:"ParentPath"`
	Link        string `json:"Link"`
	Hidden      bool   `json:"Hidden,omitempty"`
}

// LinkedReportUpdateRequest describes updates to linked report metadata.
type LinkedReportUpdateRequest struct {
	Description string `json:"Description,omitempty"`
	Hidden      *bool  `json:"Hidden,omitempty"`
}

// Get fetches a single linked report by ID.
func (s *LinkedReportsService) Get(ctx context.Context, id string) (*LinkedReport, error) {
	if id == "" {
		return nil, fmt.Errorf("id is required")
	}

	segments := []string{"LinkedReports", odataIdentifier(id)}
	req, err := s.client.newRequest(ctx, http.MethodGet, segments, nil, nil)
	if err != nil {
		return nil, err
	}

	var lr LinkedReport
	if err := s.client.do(req, &lr); err != nil {
		return nil, err
	}
	return &lr, nil
}

// Create provisions a new linked report.
func (s *LinkedReportsService) Create(ctx context.Context, payload LinkedReportCreateRequest) (*LinkedReport, error) {
	if payload.Name == "" {
		return nil, fmt.Errorf("name is required")
	}
	if payload.ParentPath == "" {
		return nil, fmt.Errorf("parent path is required")
	}
	if payload.Link == "" {
		return nil, fmt.Errorf("link is required")
	}

	req, err := s.client.newRequest(ctx, http.MethodPost, []string{"LinkedReports"}, nil, payload)
	if err != nil {
		return nil, err
	}

	var lr LinkedReport
	if err := s.client.do(req, &lr); err != nil {
		return nil, err
	}
	return &lr, nil
}

// Update modifies an existing linked report.
func (s *LinkedReportsService) Update(ctx context.Context, id string, payload LinkedReportUpdateRequest) (*LinkedReport, error) {
	if id == "" {
		return nil, fmt.Errorf("id is required")
	}

	segments := []string{"LinkedReports", odataIdentifier(id)}
	req, err := s.client.newRequest(ctx, http.MethodPatch, segments, nil, payload)
	if err != nil {
		return nil, err
	}

	var lr LinkedReport
	if err := s.client.do(req, &lr); err != nil {
		return nil, err
	}
	return &lr, nil
}

// Delete removes a linked report by ID.
func (s *LinkedReportsService) Delete(ctx context.Context, id string) error {
	if id == "" {
		return fmt.Errorf("id is required")
	}

	segments := []string{"LinkedReports", odataIdentifier(id)}
	req, err := s.client.newRequest(ctx, http.MethodDelete, segments, nil, nil)
	if err != nil {
		return err
	}

	return s.client.do(req, nil)
}
