package ssrs

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// CatalogItemsService exposes operations for the /CatalogItems endpoint.
type CatalogItemsService struct {
	client *Client
}

// CatalogItemsListOptions customises catalog listing responses.
type CatalogItemsListOptions struct {
	Path      string
	Search    string
	Recursive bool
	Types     []string
	Top       int
}

// List retrieves catalog items under the given path.
func (s *CatalogItemsService) List(ctx context.Context, opts CatalogItemsListOptions) ([]CatalogItem, error) {
	if opts.Path == "" {
		opts.Path = "/"
	}

	query := url.Values{}
	query.Set("path", opts.Path)
	if opts.Search != "" {
		query.Set("search", opts.Search)
	}
	if opts.Recursive {
		query.Set("recursive", "true")
	}
	if opts.Top > 0 {
		query.Set("$top", fmt.Sprintf("%d", opts.Top))
	}
	if len(opts.Types) > 0 {
		query.Set("types", strings.Join(opts.Types, ","))
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, []string{"CatalogItems"}, query, nil)
	if err != nil {
		return nil, err
	}

	var resp ODataList[CatalogItem]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Value, nil
}

// Get returns details for a catalog item by ID or path.
func (s *CatalogItemsService) Get(ctx context.Context, identifier string) (*CatalogItem, error) {
	if identifier == "" {
		return nil, fmt.Errorf("identifier is required")
	}

	segments := []string{"CatalogItems"}
	if strings.HasPrefix(identifier, "/") {
		query := url.Values{"path": []string{identifier}}
		req, err := s.client.newRequest(ctx, http.MethodGet, segments, query, nil)
		if err != nil {
			return nil, err
		}
		var resp ODataList[CatalogItem]
		if err := s.client.do(req, &resp); err != nil {
			return nil, err
		}
		if len(resp.Value) == 0 {
			return nil, fmt.Errorf("catalog item not found: %s", identifier)
		}
		return &resp.Value[0], nil
	}

	segments = append(segments, odataIdentifier(identifier))
	req, err := s.client.newRequest(ctx, http.MethodGet, segments, nil, nil)
	if err != nil {
		return nil, err
	}

	var item CatalogItem
	if err := s.client.do(req, &item); err != nil {
		return nil, err
	}
	return &item, nil
}

// Create adds a new catalog item.
func (s *CatalogItemsService) Create(ctx context.Context, payload CatalogItemCreateRequest) (*CatalogItem, error) {
	if payload.Name == "" {
		return nil, fmt.Errorf("name is required")
	}
	if payload.ParentPath == "" {
		return nil, fmt.Errorf("parent path is required")
	}
	if payload.ItemType == "" {
		return nil, fmt.Errorf("item type is required")
	}

	body := payload.toAPI()
	req, err := s.client.newRequest(ctx, http.MethodPost, []string{"CatalogItems"}, nil, body)
	if err != nil {
		return nil, err
	}

	var item CatalogItem
	if err := s.client.do(req, &item); err != nil {
		return nil, err
	}
	return &item, nil
}

// Update modifies metadata for an existing catalog item.
func (s *CatalogItemsService) Update(ctx context.Context, id string, payload CatalogItemUpdateRequest) (*CatalogItem, error) {
	if id == "" {
		return nil, fmt.Errorf("id is required")
	}

	segments := []string{"CatalogItems", odataIdentifier(id)}
	req, err := s.client.newRequest(ctx, http.MethodPatch, segments, nil, payload)
	if err != nil {
		return nil, err
	}

	var item CatalogItem
	if err := s.client.do(req, &item); err != nil {
		return nil, err
	}
	return &item, nil
}

// Delete removes a catalog item by ID.
func (s *CatalogItemsService) Delete(ctx context.Context, id string) error {
	if id == "" {
		return fmt.Errorf("id is required")
	}

	segments := []string{"CatalogItems", odataIdentifier(id)}
	req, err := s.client.newRequest(ctx, http.MethodDelete, segments, nil, nil)
	if err != nil {
		return err
	}

	return s.client.do(req, nil)
}
