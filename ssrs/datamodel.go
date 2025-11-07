package ssrs

import (
	"context"
	"fmt"
	"net/http"
)

// DataModelService provides operations for managing data model parameters and roles.
// These are advanced features for Power BI reports and Analysis Services integration.
type DataModelService struct {
	client *Client
}

// DataModelParameter represents a parameter in a data model.
type DataModelParameter struct {
	Name                  string `json:"Name"`
	Value                 string `json:"Value"`
	IsValueFieldReference bool   `json:"IsValueFieldReference"`
}

// DataModelRole represents a role in a data model (for row-level security).
type DataModelRole struct {
	Name        string   `json:"Name"`
	Description string   `json:"Description"`
	Members     []string `json:"Members"`
}

// ListDataModelParameters retrieves data model parameters for a report.
func (s *DataModelService) ListDataModelParameters(ctx context.Context, reportID string) ([]DataModelParameter, error) {
	if reportID == "" {
		return nil, fmt.Errorf("reportID is required")
	}

	segments := []string{"Reports", odataIdentifier(reportID), "DataModelParameters"}
	req, err := s.client.newRequest(ctx, http.MethodGet, segments, nil, nil)
	if err != nil {
		return nil, err
	}

	var resp ODataList[DataModelParameter]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}

	return resp.Value, nil
}

// UpdateDataModelParameters updates data model parameters for a report.
func (s *DataModelService) UpdateDataModelParameters(ctx context.Context, reportID string, parameters []DataModelParameter) error {
	if reportID == "" {
		return fmt.Errorf("reportID is required")
	}
	if len(parameters) == 0 {
		return fmt.Errorf("parameters cannot be empty")
	}

	segments := []string{"Reports", odataIdentifier(reportID), "DataModelParameters"}
	req, err := s.client.newRequest(ctx, http.MethodPut, segments, nil, parameters)
	if err != nil {
		return err
	}

	return s.client.do(req, nil)
}

// ListDataModelRoles retrieves data model roles for a report (row-level security).
func (s *DataModelService) ListDataModelRoles(ctx context.Context, reportID string) ([]DataModelRole, error) {
	if reportID == "" {
		return nil, fmt.Errorf("reportID is required")
	}

	segments := []string{"Reports", odataIdentifier(reportID), "DataModelRoles"}
	req, err := s.client.newRequest(ctx, http.MethodGet, segments, nil, nil)
	if err != nil {
		return nil, err
	}

	var resp ODataList[DataModelRole]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}

	return resp.Value, nil
}

// UpdateDataModelRoles updates data model roles for a report.
func (s *DataModelService) UpdateDataModelRoles(ctx context.Context, reportID string, roles []DataModelRole) error {
	if reportID == "" {
		return fmt.Errorf("reportID is required")
	}
	if len(roles) == 0 {
		return fmt.Errorf("roles cannot be empty")
	}

	segments := []string{"Reports", odataIdentifier(reportID), "DataModelRoles"}
	req, err := s.client.newRequest(ctx, http.MethodPut, segments, nil, roles)
	if err != nil {
		return err
	}

	return s.client.do(req, nil)
}
