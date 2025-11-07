package ssrs

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// ResourcesService provides operations for the /Resources endpoint.
type ResourcesService struct {
	client *Client
}

// Resource represents a resource file in SSRS (images, files, etc.).
type Resource struct {
	ID          string `json:"Id"`
	Name        string `json:"Name"`
	Path        string `json:"Path"`
	Description string `json:"Description"`
	ContentType string `json:"ContentType"`
	Size        int64  `json:"Size"`
	Hidden      bool   `json:"Hidden"`
}

// ResourceCreateRequest describes the payload for uploading a resource.
type ResourceCreateRequest struct {
	Name        string `json:"Name"`
	Path        string `json:"Path,omitempty"`
	Description string `json:"Description,omitempty"`
	ParentPath  string `json:"ParentPath"`
	Content     []byte `json:"Content"`
	ContentType string `json:"ContentType"`
	Overwrite   bool   `json:"Overwrite,omitempty"`
}

// ResourceUpdateRequest describes updates to resource metadata.
type ResourceUpdateRequest struct {
	Description string `json:"Description,omitempty"`
	Hidden      *bool  `json:"Hidden,omitempty"`
}

// List retrieves all resources, optionally filtered by path.
func (s *ResourcesService) List(ctx context.Context, path string) ([]Resource, error) {
	query := url.Values{}
	if path != "" {
		query.Set("path", path)
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, []string{"Resources"}, query, nil)
	if err != nil {
		return nil, err
	}

	var resp ODataList[Resource]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Value, nil
}

// Get fetches a single resource by ID.
func (s *ResourcesService) Get(ctx context.Context, id string) (*Resource, error) {
	if id == "" {
		return nil, fmt.Errorf("id is required")
	}

	segments := []string{"Resources", odataIdentifier(id)}
	req, err := s.client.newRequest(ctx, http.MethodGet, segments, nil, nil)
	if err != nil {
		return nil, err
	}

	var res Resource
	if err := s.client.do(req, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// GetContent downloads the resource content into the provided writer.
func (s *ResourcesService) GetContent(ctx context.Context, id string, w io.Writer) error {
	if id == "" {
		return fmt.Errorf("id is required")
	}
	if w == nil {
		return fmt.Errorf("writer is required")
	}

	segments := []string{"Resources", odataIdentifier(id), "Content"}
	req, err := s.client.newRequest(ctx, http.MethodGet, segments, nil, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/octet-stream")

	return s.client.do(req, w)
}

// Create uploads a new resource.
func (s *ResourcesService) Create(ctx context.Context, payload ResourceCreateRequest) (*Resource, error) {
	if payload.Name == "" {
		return nil, fmt.Errorf("name is required")
	}
	if payload.ParentPath == "" {
		return nil, fmt.Errorf("parent path is required")
	}
	if len(payload.Content) == 0 {
		return nil, fmt.Errorf("content is required")
	}
	if payload.ContentType == "" {
		return nil, fmt.Errorf("content type is required")
	}

	body := map[string]any{
		"Name":        payload.Name,
		"ParentPath":  payload.ParentPath,
		"Content":     payload.Content,
		"ContentType": payload.ContentType,
	}
	if payload.Path != "" {
		body["Path"] = payload.Path
	}
	if payload.Description != "" {
		body["Description"] = payload.Description
	}
	if payload.Overwrite {
		body["Overwrite"] = payload.Overwrite
	}

	req, err := s.client.newRequest(ctx, http.MethodPost, []string{"Resources"}, nil, body)
	if err != nil {
		return nil, err
	}

	var res Resource
	if err := s.client.do(req, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// Update modifies an existing resource's metadata.
func (s *ResourcesService) Update(ctx context.Context, id string, payload ResourceUpdateRequest) (*Resource, error) {
	if id == "" {
		return nil, fmt.Errorf("id is required")
	}

	segments := []string{"Resources", odataIdentifier(id)}
	req, err := s.client.newRequest(ctx, http.MethodPatch, segments, nil, payload)
	if err != nil {
		return nil, err
	}

	var res Resource
	if err := s.client.do(req, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// Delete removes a resource by ID.
func (s *ResourcesService) Delete(ctx context.Context, id string) error {
	if id == "" {
		return fmt.Errorf("id is required")
	}

	segments := []string{"Resources", odataIdentifier(id)}
	req, err := s.client.newRequest(ctx, http.MethodDelete, segments, nil, nil)
	if err != nil {
		return err
	}

	return s.client.do(req, nil)
}
