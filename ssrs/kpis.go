package ssrs

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

// KPIsService provides operations for the /KPIs endpoint.
type KPIsService struct {
	client *Client
}

// KPI represents a Key Performance Indicator in SSRS.
type KPI struct {
	ID            string           `json:"Id"`
	Name          string           `json:"Name"`
	Path          string           `json:"Path"`
	Description   string           `json:"Description"`
	Data          string           `json:"Data"`
	Values        KPIValues        `json:"Values"`
	Visualization KPIVisualization `json:"Visualization"`
}

// KPIValues contains the actual KPI metric values.
type KPIValues struct {
	Value  float64 `json:"Value"`
	Goal   float64 `json:"Goal"`
	Status float64 `json:"Status"`
	Trend  float64 `json:"Trend"`
	Weight float64 `json:"Weight"`
}

// KPIVisualization contains display settings for the KPI.
type KPIVisualization struct {
	DefaultImage  string `json:"DefaultImage"`
	StatusGraphic string `json:"StatusGraphic"`
	TrendGraphic  string `json:"TrendGraphic"`
}

// KPICreateRequest describes the payload for creating a KPI.
type KPICreateRequest struct {
	Name          string           `json:"Name"`
	Path          string           `json:"Path,omitempty"`
	Description   string           `json:"Description,omitempty"`
	ParentPath    string           `json:"ParentPath"`
	Data          string           `json:"Data"`
	Values        KPIValues        `json:"Values"`
	Visualization KPIVisualization `json:"Visualization,omitempty"`
}

// KPIUpdateRequest describes updates to KPI metadata.
type KPIUpdateRequest struct {
	Description   string            `json:"Description,omitempty"`
	Data          string            `json:"Data,omitempty"`
	Values        *KPIValues        `json:"Values,omitempty"`
	Visualization *KPIVisualization `json:"Visualization,omitempty"`
}

// List retrieves all KPIs, optionally filtered by path.
func (s *KPIsService) List(ctx context.Context, path string) ([]KPI, error) {
	query := url.Values{}
	if path != "" {
		query.Set("path", path)
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, []string{"KPIs"}, query, nil)
	if err != nil {
		return nil, err
	}

	var resp ODataList[KPI]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Value, nil
}

// Get fetches a single KPI by ID.
func (s *KPIsService) Get(ctx context.Context, id string) (*KPI, error) {
	if id == "" {
		return nil, fmt.Errorf("id is required")
	}

	segments := []string{"KPIs", odataIdentifier(id)}
	req, err := s.client.newRequest(ctx, http.MethodGet, segments, nil, nil)
	if err != nil {
		return nil, err
	}

	var kpi KPI
	if err := s.client.do(req, &kpi); err != nil {
		return nil, err
	}
	return &kpi, nil
}

// Create provisions a new KPI.
func (s *KPIsService) Create(ctx context.Context, payload KPICreateRequest) (*KPI, error) {
	if payload.Name == "" {
		return nil, fmt.Errorf("name is required")
	}
	if payload.ParentPath == "" {
		return nil, fmt.Errorf("parent path is required")
	}

	req, err := s.client.newRequest(ctx, http.MethodPost, []string{"KPIs"}, nil, payload)
	if err != nil {
		return nil, err
	}

	var kpi KPI
	if err := s.client.do(req, &kpi); err != nil {
		return nil, err
	}
	return &kpi, nil
}

// Update modifies an existing KPI.
func (s *KPIsService) Update(ctx context.Context, id string, payload KPIUpdateRequest) (*KPI, error) {
	if id == "" {
		return nil, fmt.Errorf("id is required")
	}

	segments := []string{"KPIs", odataIdentifier(id)}
	req, err := s.client.newRequest(ctx, http.MethodPatch, segments, nil, payload)
	if err != nil {
		return nil, err
	}

	var kpi KPI
	if err := s.client.do(req, &kpi); err != nil {
		return nil, err
	}
	return &kpi, nil
}

// Delete removes a KPI by ID.
func (s *KPIsService) Delete(ctx context.Context, id string) error {
	if id == "" {
		return fmt.Errorf("id is required")
	}

	segments := []string{"KPIs", odataIdentifier(id)}
	req, err := s.client.newRequest(ctx, http.MethodDelete, segments, nil, nil)
	if err != nil {
		return err
	}

	return s.client.do(req, nil)
}
