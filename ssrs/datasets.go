package ssrs

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

// DatasetsService provides operations for the /Datasets endpoint.
type DatasetsService struct {
	client *Client
}

// Dataset represents a dataset definition in SSRS.
type Dataset struct {
	ID                    string `json:"Id"`
	Name                  string `json:"Name"`
	Path                  string `json:"Path"`
	Description           string `json:"Description"`
	QueryExecutionTimeOut int    `json:"QueryExecutionTimeOut"`
}

// DatasetCreateRequest describes the payload for creating a dataset.
type DatasetCreateRequest struct {
	Name        string `json:"Name"`
	Path        string `json:"Path,omitempty"`
	Description string `json:"Description,omitempty"`
	ParentPath  string `json:"ParentPath"`
	Content     []byte `json:"Content,omitempty"`
}

// DatasetUpdateRequest describes updates to dataset metadata.
type DatasetUpdateRequest struct {
	Description string `json:"Description,omitempty"`
}

// List retrieves all datasets, optionally filtered by path.
func (s *DatasetsService) List(ctx context.Context, path string) ([]Dataset, error) {
	query := url.Values{}
	if path != "" {
		query.Set("path", path)
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, []string{"Datasets"}, query, nil)
	if err != nil {
		return nil, err
	}

	var resp ODataList[Dataset]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Value, nil
}

// Get fetches a single dataset by ID.
func (s *DatasetsService) Get(ctx context.Context, id string) (*Dataset, error) {
	if id == "" {
		return nil, fmt.Errorf("id is required")
	}

	segments := []string{"Datasets", odataIdentifier(id)}
	req, err := s.client.newRequest(ctx, http.MethodGet, segments, nil, nil)
	if err != nil {
		return nil, err
	}

	var ds Dataset
	if err := s.client.do(req, &ds); err != nil {
		return nil, err
	}
	return &ds, nil
}

// Update modifies an existing dataset.
func (s *DatasetsService) Update(ctx context.Context, id string, payload DatasetUpdateRequest) (*Dataset, error) {
	if id == "" {
		return nil, fmt.Errorf("id is required")
	}

	segments := []string{"Datasets", odataIdentifier(id)}
	req, err := s.client.newRequest(ctx, http.MethodPatch, segments, nil, payload)
	if err != nil {
		return nil, err
	}

	var ds Dataset
	if err := s.client.do(req, &ds); err != nil {
		return nil, err
	}
	return &ds, nil
}

// Delete removes a dataset by ID.
func (s *DatasetsService) Delete(ctx context.Context, id string) error {
	if id == "" {
		return fmt.Errorf("id is required")
	}

	segments := []string{"Datasets", odataIdentifier(id)}
	req, err := s.client.newRequest(ctx, http.MethodDelete, segments, nil, nil)
	if err != nil {
		return err
	}

	return s.client.do(req, nil)
}
