package ssrs

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// ExcelWorkbooksService provides operations for managing Excel workbooks.
type ExcelWorkbooksService struct {
	client *Client
}

// ExcelWorkbook represents an Excel workbook in SSRS.
type ExcelWorkbook struct {
	ID          string `json:"Id"`
	Name        string `json:"Name"`
	Path        string `json:"Path"`
	Description string `json:"Description"`
	Hidden      bool   `json:"Hidden"`
	Size        int64  `json:"Size"`
}

// ExcelWorkbookCreateRequest describes the payload for uploading an Excel workbook.
type ExcelWorkbookCreateRequest struct {
	Name        string `json:"Name"`
	Path        string `json:"Path,omitempty"`
	Description string `json:"Description,omitempty"`
	ParentPath  string `json:"ParentPath"`
	Content     []byte `json:"Content"`
	Overwrite   bool   `json:"Overwrite,omitempty"`
}

// ExcelWorkbookUpdateRequest describes updates to Excel workbook metadata.
type ExcelWorkbookUpdateRequest struct {
	Description string `json:"Description,omitempty"`
	Hidden      *bool  `json:"Hidden,omitempty"`
}

// List retrieves all Excel workbooks, optionally filtered by path.
func (s *ExcelWorkbooksService) List(ctx context.Context, path string) ([]ExcelWorkbook, error) {
	query := url.Values{}
	if path != "" {
		query.Set("path", path)
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, []string{"ExcelWorkbooks"}, query, nil)
	if err != nil {
		return nil, err
	}

	var resp ODataList[ExcelWorkbook]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}

	return resp.Value, nil
}

// Get fetches a single Excel workbook by ID.
func (s *ExcelWorkbooksService) Get(ctx context.Context, id string) (*ExcelWorkbook, error) {
	if id == "" {
		return nil, fmt.Errorf("id is required")
	}

	segments := []string{"ExcelWorkbooks", odataIdentifier(id)}
	req, err := s.client.newRequest(ctx, http.MethodGet, segments, nil, nil)
	if err != nil {
		return nil, err
	}

	var workbook ExcelWorkbook
	if err := s.client.do(req, &workbook); err != nil {
		return nil, err
	}

	return &workbook, nil
}

// Create uploads a new Excel workbook.
func (s *ExcelWorkbooksService) Create(ctx context.Context, payload ExcelWorkbookCreateRequest) (*ExcelWorkbook, error) {
	if payload.Name == "" {
		return nil, fmt.Errorf("name is required")
	}
	if payload.ParentPath == "" {
		return nil, fmt.Errorf("parent path is required")
	}
	if len(payload.Content) == 0 {
		return nil, fmt.Errorf("content is required")
	}

	req, err := s.client.newRequest(ctx, http.MethodPost, []string{"ExcelWorkbooks"}, nil, payload)
	if err != nil {
		return nil, err
	}

	var workbook ExcelWorkbook
	if err := s.client.do(req, &workbook); err != nil {
		return nil, err
	}

	return &workbook, nil
}

// Update modifies an existing Excel workbook's metadata.
func (s *ExcelWorkbooksService) Update(ctx context.Context, id string, payload ExcelWorkbookUpdateRequest) (*ExcelWorkbook, error) {
	if id == "" {
		return nil, fmt.Errorf("id is required")
	}

	segments := []string{"ExcelWorkbooks", odataIdentifier(id)}
	req, err := s.client.newRequest(ctx, http.MethodPatch, segments, nil, payload)
	if err != nil {
		return nil, err
	}

	var workbook ExcelWorkbook
	if err := s.client.do(req, &workbook); err != nil {
		return nil, err
	}

	return &workbook, nil
}

// Delete removes an Excel workbook by ID.
func (s *ExcelWorkbooksService) Delete(ctx context.Context, id string) error {
	if id == "" {
		return fmt.Errorf("id is required")
	}

	segments := []string{"ExcelWorkbooks", odataIdentifier(id)}
	req, err := s.client.newRequest(ctx, http.MethodDelete, segments, nil, nil)
	if err != nil {
		return err
	}

	return s.client.do(req, nil)
}

// GetContent downloads the Excel workbook content.
func (s *ExcelWorkbooksService) GetContent(ctx context.Context, id string, w io.Writer) error {
	if id == "" {
		return fmt.Errorf("id is required")
	}
	if w == nil {
		return fmt.Errorf("writer is required")
	}

	segments := []string{"ExcelWorkbooks", odataIdentifier(id), "Content"}
	req, err := s.client.newRequest(ctx, http.MethodGet, segments, nil, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/octet-stream")

	return s.client.do(req, w)
}
