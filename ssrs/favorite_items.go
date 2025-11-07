package ssrs

import (
	"context"
	"fmt"
	"net/http"
)

// FavoriteItemsService provides operations for managing user favorite items.
type FavoriteItemsService struct {
	client *Client
}

// FavoriteItem represents a user's favorite catalog item.
type FavoriteItem struct {
	ID   string `json:"Id"`
	Name string `json:"Name"`
	Path string `json:"Path"`
	Type string `json:"Type"`
}

// ListFavoriteItems retrieves all favorite items for the current user.
func (s *FavoriteItemsService) ListFavoriteItems(ctx context.Context) ([]FavoriteItem, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, []string{"FavoriteItems"}, nil, nil)
	if err != nil {
		return nil, err
	}

	var resp ODataList[FavoriteItem]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}

	return resp.Value, nil
}

// AddFavoriteItem adds a catalog item to the current user's favorites.
func (s *FavoriteItemsService) AddFavoriteItem(ctx context.Context, itemID string) error {
	if itemID == "" {
		return fmt.Errorf("itemID is required")
	}

	payload := map[string]string{
		"Id": itemID,
	}

	req, err := s.client.newRequest(ctx, http.MethodPost, []string{"FavoriteItems"}, nil, payload)
	if err != nil {
		return err
	}

	return s.client.do(req, nil)
}

// RemoveFavoriteItem removes a catalog item from the current user's favorites.
func (s *FavoriteItemsService) RemoveFavoriteItem(ctx context.Context, itemID string) error {
	if itemID == "" {
		return fmt.Errorf("itemID is required")
	}

	segments := []string{"FavoriteItems", odataIdentifier(itemID)}
	req, err := s.client.newRequest(ctx, http.MethodDelete, segments, nil, nil)
	if err != nil {
		return err
	}

	return s.client.do(req, nil)
}

// IsFavorite checks if an item is in the current user's favorites.
func (s *FavoriteItemsService) IsFavorite(ctx context.Context, itemID string) (bool, error) {
	favorites, err := s.ListFavoriteItems(ctx)
	if err != nil {
		return false, err
	}

	for _, fav := range favorites {
		if fav.ID == itemID {
			return true, nil
		}
	}

	return false, nil
}
