package ssrs

import (
	"context"
	"net/http"
)

// ExtensionsService provides operations for discovering available rendering, delivery,
// and data processing extensions on the report server.
type ExtensionsService struct {
	client *Client
}

// Extension represents a report server extension (rendering, delivery, or data processing).
type Extension struct {
	Name              string   `json:"Name"`
	LocalizedName     string   `json:"LocalizedName"`
	Visible           bool     `json:"Visible"`
	ExtensionType     string   `json:"ExtensionType"`
	IsModelGeneration bool     `json:"IsModelGeneration"`
	FileExtensions    []string `json:"FileExtensions,omitempty"`
}

// RenderingExtension represents a rendering extension (PDF, Excel, Word, etc.).
type RenderingExtension struct {
	Extension
}

// DeliveryExtension represents a delivery extension (Email, FileShare, etc.).
type DeliveryExtension struct {
	Extension
}

// DataExtension represents a data processing extension (SQL, Oracle, etc.).
type DataExtension struct {
	Extension
}

// ListAll retrieves all available extensions on the report server.
func (s *ExtensionsService) ListAll(ctx context.Context) ([]Extension, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, []string{"Extensions"}, nil, nil)
	if err != nil {
		return nil, err
	}

	var resp ODataList[Extension]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}

	return resp.Value, nil
}

// ListRenderingExtensions retrieves all available rendering extensions.
// These are the formats that reports can be exported to (PDF, Excel, Word, HTML, etc.).
//
// Example:
//
//	extensions, err := client.Extensions.ListRenderingExtensions(ctx)
//	for _, ext := range extensions {
//	    fmt.Printf("Format: %s (%s)\n", ext.Name, ext.LocalizedName)
//	}
func (s *ExtensionsService) ListRenderingExtensions(ctx context.Context) ([]RenderingExtension, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, []string{"Extensions", "Rendering"}, nil, nil)
	if err != nil {
		return nil, err
	}

	var resp ODataList[RenderingExtension]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}

	return resp.Value, nil
}

// ListDeliveryExtensions retrieves all available delivery extensions.
// These are the methods that can be used to deliver reports (Email, FileShare, etc.).
//
// Example:
//
//	extensions, err := client.Extensions.ListDeliveryExtensions(ctx)
//	for _, ext := range extensions {
//	    fmt.Printf("Delivery Method: %s (%s)\n", ext.Name, ext.LocalizedName)
//	}
func (s *ExtensionsService) ListDeliveryExtensions(ctx context.Context) ([]DeliveryExtension, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, []string{"Extensions", "Delivery"}, nil, nil)
	if err != nil {
		return nil, err
	}

	var resp ODataList[DeliveryExtension]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}

	return resp.Value, nil
}

// ListDataExtensions retrieves all available data processing extensions.
// These are the data sources that can be used in reports (SQL, Oracle, ODBC, etc.).
//
// Example:
//
//	extensions, err := client.Extensions.ListDataExtensions(ctx)
//	for _, ext := range extensions {
//	    fmt.Printf("Data Source: %s (%s)\n", ext.Name, ext.LocalizedName)
//	}
func (s *ExtensionsService) ListDataExtensions(ctx context.Context) ([]DataExtension, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, []string{"Extensions", "Data"}, nil, nil)
	if err != nil {
		return nil, err
	}

	var resp ODataList[DataExtension]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}

	return resp.Value, nil
}

// GetAvailableRenderFormats returns a list of available rendering format names.
// This is a convenience method for getting just the format names.
func (s *ExtensionsService) GetAvailableRenderFormats(ctx context.Context) ([]string, error) {
	extensions, err := s.ListRenderingExtensions(ctx)
	if err != nil {
		return nil, err
	}

	formats := make([]string, 0, len(extensions))
	for _, ext := range extensions {
		if ext.Visible {
			formats = append(formats, ext.Name)
		}
	}

	return formats, nil
}

// GetAvailableDeliveryMethods returns a list of available delivery method names.
// This is a convenience method for getting just the delivery method names.
func (s *ExtensionsService) GetAvailableDeliveryMethods(ctx context.Context) ([]string, error) {
	extensions, err := s.ListDeliveryExtensions(ctx)
	if err != nil {
		return nil, err
	}

	methods := make([]string, 0, len(extensions))
	for _, ext := range extensions {
		if ext.Visible {
			methods = append(methods, ext.Name)
		}
	}

	return methods, nil
}

// IsRenderFormatAvailable checks if a specific rendering format is available.
func (s *ExtensionsService) IsRenderFormatAvailable(ctx context.Context, format string) (bool, error) {
	formats, err := s.GetAvailableRenderFormats(ctx)
	if err != nil {
		return false, err
	}

	for _, f := range formats {
		if f == format {
			return true, nil
		}
	}

	return false, nil
}

// IsDeliveryMethodAvailable checks if a specific delivery method is available.
func (s *ExtensionsService) IsDeliveryMethodAvailable(ctx context.Context, method string) (bool, error) {
	methods, err := s.GetAvailableDeliveryMethods(ctx)
	if err != nil {
		return false, err
	}

	for _, m := range methods {
		if m == method {
			return true, nil
		}
	}

	return false, nil
}
