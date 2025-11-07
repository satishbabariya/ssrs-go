package ssrs

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// CacheRefreshPlansService provides operations for the /CacheRefreshPlans endpoint.
type CacheRefreshPlansService struct {
	client *Client
}

// CacheRefreshPlan represents a cache refresh plan in SSRS.
type CacheRefreshPlan struct {
	ID              string                 `json:"Id"`
	CatalogItemPath string                 `json:"CatalogItemPath"`
	Description     string                 `json:"Description"`
	LastExecuted    time.Time              `json:"LastExecuted"`
	LastStatus      string                 `json:"LastStatus"`
	ModifiedBy      string                 `json:"ModifiedBy"`
	ModifiedDate    time.Time              `json:"ModifiedDate"`
	ParameterValues []ReportParameterValue `json:"ParameterValues"`
}

// CacheRefreshPlanCreateRequest describes the payload for creating a cache refresh plan.
type CacheRefreshPlanCreateRequest struct {
	CatalogItemPath string                 `json:"CatalogItemPath"`
	Description     string                 `json:"Description"`
	ScheduleID      string                 `json:"ScheduleId"`
	ParameterValues []ReportParameterValue `json:"ParameterValues,omitempty"`
}

// CacheRefreshPlanUpdateRequest describes updates to a cache refresh plan.
type CacheRefreshPlanUpdateRequest struct {
	Description     string                 `json:"Description,omitempty"`
	ScheduleID      string                 `json:"ScheduleId,omitempty"`
	ParameterValues []ReportParameterValue `json:"ParameterValues,omitempty"`
}

// List retrieves all cache refresh plans for a catalog item.
func (s *CacheRefreshPlansService) List(ctx context.Context, catalogItemPath string) ([]CacheRefreshPlan, error) {
	if catalogItemPath == "" {
		return nil, fmt.Errorf("catalog item path is required")
	}

	segments := []string{"CatalogItems", odataIdentifier(catalogItemPath), "CacheRefreshPlans"}
	req, err := s.client.newRequest(ctx, http.MethodGet, segments, nil, nil)
	if err != nil {
		return nil, err
	}

	var resp ODataList[CacheRefreshPlan]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Value, nil
}

// Get fetches a single cache refresh plan by ID.
func (s *CacheRefreshPlansService) Get(ctx context.Context, id string) (*CacheRefreshPlan, error) {
	if id == "" {
		return nil, fmt.Errorf("id is required")
	}

	segments := []string{"CacheRefreshPlans", odataIdentifier(id)}
	req, err := s.client.newRequest(ctx, http.MethodGet, segments, nil, nil)
	if err != nil {
		return nil, err
	}

	var plan CacheRefreshPlan
	if err := s.client.do(req, &plan); err != nil {
		return nil, err
	}
	return &plan, nil
}

// Create provisions a new cache refresh plan.
func (s *CacheRefreshPlansService) Create(ctx context.Context, payload CacheRefreshPlanCreateRequest) (*CacheRefreshPlan, error) {
	if payload.CatalogItemPath == "" {
		return nil, fmt.Errorf("catalog item path is required")
	}
	if payload.Description == "" {
		return nil, fmt.Errorf("description is required")
	}
	if payload.ScheduleID == "" {
		return nil, fmt.Errorf("schedule id is required")
	}

	req, err := s.client.newRequest(ctx, http.MethodPost, []string{"CacheRefreshPlans"}, nil, payload)
	if err != nil {
		return nil, err
	}

	var plan CacheRefreshPlan
	if err := s.client.do(req, &plan); err != nil {
		return nil, err
	}
	return &plan, nil
}

// Update modifies an existing cache refresh plan.
func (s *CacheRefreshPlansService) Update(ctx context.Context, id string, payload CacheRefreshPlanUpdateRequest) (*CacheRefreshPlan, error) {
	if id == "" {
		return nil, fmt.Errorf("id is required")
	}

	segments := []string{"CacheRefreshPlans", odataIdentifier(id)}
	req, err := s.client.newRequest(ctx, http.MethodPatch, segments, nil, payload)
	if err != nil {
		return nil, err
	}

	var plan CacheRefreshPlan
	if err := s.client.do(req, &plan); err != nil {
		return nil, err
	}
	return &plan, nil
}

// Delete removes a cache refresh plan by ID.
func (s *CacheRefreshPlansService) Delete(ctx context.Context, id string) error {
	if id == "" {
		return fmt.Errorf("id is required")
	}

	segments := []string{"CacheRefreshPlans", odataIdentifier(id)}
	req, err := s.client.newRequest(ctx, http.MethodDelete, segments, nil, nil)
	if err != nil {
		return err
	}

	return s.client.do(req, nil)
}
