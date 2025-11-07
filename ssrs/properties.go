package ssrs

import (
	"context"
	"fmt"
	"net/http"
)

// PropertiesService provides operations for managing custom properties on catalog items.
type PropertiesService struct {
	client *Client
}

// Property represents a custom property on a catalog item.
type Property struct {
	Name  string `json:"Name"`
	Value string `json:"Value"`
}

// ListProperties retrieves all custom properties for a catalog item.
func (s *PropertiesService) ListProperties(ctx context.Context, itemID string) ([]Property, error) {
	if itemID == "" {
		return nil, fmt.Errorf("itemID is required")
	}

	segments := []string{"CatalogItems", odataIdentifier(itemID), "Properties"}
	req, err := s.client.newRequest(ctx, http.MethodGet, segments, nil, nil)
	if err != nil {
		return nil, err
	}

	var resp ODataList[Property]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}

	return resp.Value, nil
}

// GetProperty retrieves a specific property value.
func (s *PropertiesService) GetProperty(ctx context.Context, itemID, propertyName string) (*Property, error) {
	if itemID == "" {
		return nil, fmt.Errorf("itemID is required")
	}
	if propertyName == "" {
		return nil, fmt.Errorf("propertyName is required")
	}

	segments := []string{"CatalogItems", odataIdentifier(itemID), "Properties", odataIdentifier(propertyName)}
	req, err := s.client.newRequest(ctx, http.MethodGet, segments, nil, nil)
	if err != nil {
		return nil, err
	}

	var prop Property
	if err := s.client.do(req, &prop); err != nil {
		return nil, err
	}

	return &prop, nil
}

// SetProperty sets or updates a property value.
func (s *PropertiesService) SetProperty(ctx context.Context, itemID, propertyName, value string) error {
	if itemID == "" {
		return fmt.Errorf("itemID is required")
	}
	if propertyName == "" {
		return fmt.Errorf("propertyName is required")
	}

	payload := Property{
		Name:  propertyName,
		Value: value,
	}

	segments := []string{"CatalogItems", odataIdentifier(itemID), "Properties"}
	req, err := s.client.newRequest(ctx, http.MethodPut, segments, nil, payload)
	if err != nil {
		return err
	}

	return s.client.do(req, nil)
}

// DeleteProperty removes a custom property.
func (s *PropertiesService) DeleteProperty(ctx context.Context, itemID, propertyName string) error {
	if itemID == "" {
		return fmt.Errorf("itemID is required")
	}
	if propertyName == "" {
		return fmt.Errorf("propertyName is required")
	}

	segments := []string{"CatalogItems", odataIdentifier(itemID), "Properties", odataIdentifier(propertyName)}
	req, err := s.client.newRequest(ctx, http.MethodDelete, segments, nil, nil)
	if err != nil {
		return err
	}

	return s.client.do(req, nil)
}

// SetProperties sets multiple properties at once.
func (s *PropertiesService) SetProperties(ctx context.Context, itemID string, properties map[string]string) error {
	if itemID == "" {
		return fmt.Errorf("itemID is required")
	}
	if len(properties) == 0 {
		return fmt.Errorf("properties cannot be empty")
	}

	props := make([]Property, 0, len(properties))
	for name, value := range properties {
		props = append(props, Property{Name: name, Value: value})
	}

	segments := []string{"CatalogItems", odataIdentifier(itemID), "Properties"}
	req, err := s.client.newRequest(ctx, http.MethodPut, segments, nil, props)
	if err != nil {
		return err
	}

	return s.client.do(req, nil)
}
