package ssrs

import (
	"context"
	"net/http"
)

// MeService provides operations for the current authenticated user.
type MeService struct {
	client *Client
}

// UserInfo represents information about the current authenticated user.
type UserInfo struct {
	UserName    string `json:"UserName"`
	DisplayName string `json:"DisplayName"`
	Email       string `json:"Email"`
	IsAdmin     bool   `json:"IsAdmin"`
}

// GetUserInfo retrieves information about the current authenticated user.
func (s *MeService) GetUserInfo(ctx context.Context) (*UserInfo, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, []string{"Me"}, nil, nil)
	if err != nil {
		return nil, err
	}

	var user UserInfo
	if err := s.client.do(req, &user); err != nil {
		return nil, err
	}

	return &user, nil
}

// ListMySubscriptions retrieves all subscriptions owned by the current user.
func (s *MeService) ListMySubscriptions(ctx context.Context) ([]Subscription, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, []string{"Me", "Subscriptions"}, nil, nil)
	if err != nil {
		return nil, err
	}

	var resp ODataList[Subscription]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}

	return resp.Value, nil
}

// ListMyFavorites retrieves all favorite items for the current user.
func (s *MeService) ListMyFavorites(ctx context.Context) ([]CatalogItem, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, []string{"Me", "FavoriteItems"}, nil, nil)
	if err != nil {
		return nil, err
	}

	var resp ODataList[CatalogItem]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}

	return resp.Value, nil
}
