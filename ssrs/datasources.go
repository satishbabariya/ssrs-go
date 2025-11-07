package ssrs

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

// DataSourcesService provides operations for the /DataSources endpoint.
type DataSourcesService struct {
	client *Client
}

// DataSource represents a data source definition in SSRS.
type DataSource struct {
	ID                                        string `json:"Id"`
	Name                                      string `json:"Name"`
	Path                                      string `json:"Path"`
	Description                               string `json:"Description"`
	Type                                      string `json:"Type"`
	ConnectionString                          string `json:"ConnectionString"`
	CredentialRetrieval                       string `json:"CredentialRetrieval"`
	CredentialsByUser                         bool   `json:"CredentialsByUser"`
	CredentialsInServer                       bool   `json:"CredentialsInServer"`
	DataSourceSubType                         string `json:"DataSourceSubType"`
	IsEnabled                                 bool   `json:"IsEnabled"`
	IsOriginalConnectionStringExpressionBased bool   `json:"IsOriginalConnectionStringExpressionBased"`
	IsConnectionStringOverridden              bool   `json:"IsConnectionStringOverridden"`
	IsReference                               bool   `json:"IsReference"`
}

// DataSourceCreateRequest describes the payload for creating a data source.
type DataSourceCreateRequest struct {
	Name                string `json:"Name"`
	Path                string `json:"Path,omitempty"`
	Description         string `json:"Description,omitempty"`
	Type                string `json:"Type"`
	ConnectionString    string `json:"ConnectionString"`
	CredentialRetrieval string `json:"CredentialRetrieval"`
	DataSourceSubType   string `json:"DataSourceSubType,omitempty"`
	IsEnabled           bool   `json:"IsEnabled"`
	ParentPath          string `json:"ParentPath"`
}

// DataSourceUpdateRequest describes updates to data source metadata.
type DataSourceUpdateRequest struct {
	Description         string  `json:"Description,omitempty"`
	ConnectionString    *string `json:"ConnectionString,omitempty"`
	CredentialRetrieval *string `json:"CredentialRetrieval,omitempty"`
	IsEnabled           *bool   `json:"IsEnabled,omitempty"`
}

// List retrieves all data sources, optionally filtered by path.
func (s *DataSourcesService) List(ctx context.Context, path string) ([]DataSource, error) {
	query := url.Values{}
	if path != "" {
		query.Set("path", path)
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, []string{"DataSources"}, query, nil)
	if err != nil {
		return nil, err
	}

	var resp ODataList[DataSource]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Value, nil
}

// Get fetches a single data source by ID.
func (s *DataSourcesService) Get(ctx context.Context, id string) (*DataSource, error) {
	if id == "" {
		return nil, fmt.Errorf("id is required")
	}

	segments := []string{"DataSources", odataIdentifier(id)}
	req, err := s.client.newRequest(ctx, http.MethodGet, segments, nil, nil)
	if err != nil {
		return nil, err
	}

	var ds DataSource
	if err := s.client.do(req, &ds); err != nil {
		return nil, err
	}
	return &ds, nil
}

// Create provisions a new data source.
func (s *DataSourcesService) Create(ctx context.Context, payload DataSourceCreateRequest) (*DataSource, error) {
	if payload.Name == "" {
		return nil, fmt.Errorf("name is required")
	}
	if payload.Type == "" {
		return nil, fmt.Errorf("type is required")
	}
	if payload.ParentPath == "" {
		return nil, fmt.Errorf("parent path is required")
	}

	req, err := s.client.newRequest(ctx, http.MethodPost, []string{"DataSources"}, nil, payload)
	if err != nil {
		return nil, err
	}

	var ds DataSource
	if err := s.client.do(req, &ds); err != nil {
		return nil, err
	}
	return &ds, nil
}

// Update modifies an existing data source.
func (s *DataSourcesService) Update(ctx context.Context, id string, payload DataSourceUpdateRequest) (*DataSource, error) {
	if id == "" {
		return nil, fmt.Errorf("id is required")
	}

	segments := []string{"DataSources", odataIdentifier(id)}
	req, err := s.client.newRequest(ctx, http.MethodPatch, segments, nil, payload)
	if err != nil {
		return nil, err
	}

	var ds DataSource
	if err := s.client.do(req, &ds); err != nil {
		return nil, err
	}
	return &ds, nil
}

// Delete removes a data source by ID.
func (s *DataSourcesService) Delete(ctx context.Context, id string) error {
	if id == "" {
		return fmt.Errorf("id is required")
	}

	segments := []string{"DataSources", odataIdentifier(id)}
	req, err := s.client.newRequest(ctx, http.MethodDelete, segments, nil, nil)
	if err != nil {
		return err
	}

	return s.client.do(req, nil)
}

// TestConnectionResult represents the result of testing a data source connection.
type TestConnectionResult struct {
	Success      bool   `json:"Success"`
	ErrorMessage string `json:"ErrorMessage,omitempty"`
}

// TestConnection tests the connection to a data source.
// This is critical for enterprise deployments to validate data source configurations.
//
// Example:
//
//	result, err := client.DataSources.TestConnection(ctx, dataSourceID)
//	if err != nil {
//	    return err
//	}
//	if !result.Success {
//	    log.Printf("Connection failed: %s", result.ErrorMessage)
//	}
func (s *DataSourcesService) TestConnection(ctx context.Context, id string) (*TestConnectionResult, error) {
	if id == "" {
		return nil, fmt.Errorf("id is required")
	}

	segments := []string{"DataSources", odataIdentifier(id), "Model.TestConnection"}
	req, err := s.client.newRequest(ctx, http.MethodPost, segments, nil, nil)
	if err != nil {
		return nil, err
	}

	var result TestConnectionResult
	if err := s.client.do(req, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// SetCredentials sets the credentials for a data source.
// This is used for secure credential management in enterprise environments.
type DataSourceCredentials struct {
	CredentialRetrieval string `json:"CredentialRetrieval"` // "Store", "Integrated", "Prompt", "None"
	UserName            string `json:"UserName,omitempty"`
	Password            string `json:"Password,omitempty"`
	WindowsCredentials  bool   `json:"WindowsCredentials,omitempty"`
	ImpersonateUser     bool   `json:"ImpersonateUser,omitempty"`
}

// SetCredentials sets the credentials for a data source.
func (s *DataSourcesService) SetCredentials(ctx context.Context, id string, credentials DataSourceCredentials) error {
	if id == "" {
		return fmt.Errorf("id is required")
	}

	segments := []string{"DataSources", odataIdentifier(id), "Model.SetCredentials"}
	req, err := s.client.newRequest(ctx, http.MethodPost, segments, nil, credentials)
	if err != nil {
		return err
	}

	return s.client.do(req, nil)
}
