package ssrs

import (
	"context"
	"fmt"
	"net/http"
)

// SystemService provides operations for system-level administration.
type SystemService struct {
	client *Client
}

// SystemInfo represents information about the report server.
type SystemInfo struct {
	ProductName    string `json:"ProductName"`
	ProductVersion string `json:"ProductVersion"`
	ProductLevel   string `json:"ProductLevel"`
	ProductEdition string `json:"ProductEdition"`
	TimeZone       string `json:"TimeZone"`
}

// SystemProperty represents a system-level property.
type SystemProperty struct {
	Name  string `json:"Name"`
	Value string `json:"Value"`
}

// GetSystemInfo retrieves information about the report server.
func (s *SystemService) GetSystemInfo(ctx context.Context) (*SystemInfo, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, []string{"System"}, nil, nil)
	if err != nil {
		return nil, err
	}

	var info SystemInfo
	if err := s.client.do(req, &info); err != nil {
		return nil, err
	}

	return &info, nil
}

// ListSystemProperties retrieves all system properties.
func (s *SystemService) ListSystemProperties(ctx context.Context) ([]SystemProperty, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, []string{"System", "Properties"}, nil, nil)
	if err != nil {
		return nil, err
	}

	var resp ODataList[SystemProperty]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}

	return resp.Value, nil
}

// GetSystemProperty retrieves a specific system property.
func (s *SystemService) GetSystemProperty(ctx context.Context, propertyName string) (*SystemProperty, error) {
	if propertyName == "" {
		return nil, fmt.Errorf("propertyName is required")
	}

	segments := []string{"System", "Properties", odataIdentifier(propertyName)}
	req, err := s.client.newRequest(ctx, http.MethodGet, segments, nil, nil)
	if err != nil {
		return nil, err
	}

	var prop SystemProperty
	if err := s.client.do(req, &prop); err != nil {
		return nil, err
	}

	return &prop, nil
}

// SetSystemProperty sets or updates a system property.
func (s *SystemService) SetSystemProperty(ctx context.Context, propertyName, value string) error {
	if propertyName == "" {
		return fmt.Errorf("propertyName is required")
	}

	payload := SystemProperty{
		Name:  propertyName,
		Value: value,
	}

	segments := []string{"System", "Properties"}
	req, err := s.client.newRequest(ctx, http.MethodPut, segments, nil, payload)
	if err != nil {
		return err
	}

	return s.client.do(req, nil)
}
