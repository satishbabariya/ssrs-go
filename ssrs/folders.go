package ssrs

import (
	"context"
)

// FoldersService offers folder-specific helpers built on catalog operations.
type FoldersService struct {
	client *Client
}

// ListChildren returns catalog items directly under the target folder path.
func (s *FoldersService) ListChildren(ctx context.Context, path string) ([]CatalogItem, error) {
	opts := CatalogItemsListOptions{Path: path}
	return s.client.CatalogItems.List(ctx, opts)
}

// Create provisions a folder under the specified parent path.
func (s *FoldersService) Create(ctx context.Context, name, parentPath, description string) (*CatalogItem, error) {
	req := CatalogItemCreateRequest{
		Name:        name,
		ParentPath:  parentPath,
		Description: description,
		ItemType:    "Folder",
	}
	return s.client.CatalogItems.Create(ctx, req)
}
