package ssrs

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

// SubscriptionsService targets the /Subscriptions endpoint.
type SubscriptionsService struct {
	client *Client
}

// ListSubscriptionsOptions customises subscription list calls.
type ListSubscriptionsOptions struct {
	ReportID string
	Owner    string
}

// List retrieves subscriptions matching the provided filter.
func (s *SubscriptionsService) List(ctx context.Context, opts ListSubscriptionsOptions) ([]Subscription, error) {
	query := url.Values{}
	if opts.ReportID != "" {
		query.Set("reportId", opts.ReportID)
	}
	if opts.Owner != "" {
		query.Set("owner", opts.Owner)
	}

	req, err := s.client.newRequest(ctx, http.MethodGet, []string{"Subscriptions"}, query, nil)
	if err != nil {
		return nil, err
	}

	var resp ODataList[Subscription]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}
	return resp.Value, nil
}

// Get fetches a single subscription by ID.
func (s *SubscriptionsService) Get(ctx context.Context, id string) (*Subscription, error) {
	if id == "" {
		return nil, fmt.Errorf("id is required")
	}

	segments := []string{"Subscriptions", odataIdentifier(id)}
	req, err := s.client.newRequest(ctx, http.MethodGet, segments, nil, nil)
	if err != nil {
		return nil, err
	}

	var sub Subscription
	if err := s.client.do(req, &sub); err != nil {
		return nil, err
	}
	return &sub, nil
}

// Create provisions a new subscription for a report.
func (s *SubscriptionsService) Create(ctx context.Context, payload SubscriptionCreateRequest) (*Subscription, error) {
	if payload.ReportID == "" {
		return nil, fmt.Errorf("reportId is required")
	}
	if payload.Description == "" {
		return nil, fmt.Errorf("description is required")
	}
	if payload.EventType == "" {
		return nil, fmt.Errorf("eventType is required")
	}
	if len(payload.ExtensionSettings) == 0 {
		return nil, fmt.Errorf("extension settings are required")
	}

	req, err := s.client.newRequest(ctx, http.MethodPost, []string{"Subscriptions"}, nil, payload)
	if err != nil {
		return nil, err
	}

	var sub Subscription
	if err := s.client.do(req, &sub); err != nil {
		return nil, err
	}
	return &sub, nil
}

// SubscriptionUpdateRequest describes updates to an existing subscription.
type SubscriptionUpdateRequest struct {
	Description       string              `json:"Description,omitempty"`
	EventType         string              `json:"EventType,omitempty"`
	ScheduleID        string              `json:"ScheduleId,omitempty"`
	ExtensionSettings map[string]any      `json:"ExtensionSettings,omitempty"`
	Parameters        map[string][]string `json:"Parameters,omitempty"`
}

// Update modifies an existing subscription.
// This is critical for enterprise environments where subscriptions need to be managed dynamically.
func (s *SubscriptionsService) Update(ctx context.Context, id string, payload SubscriptionUpdateRequest) (*Subscription, error) {
	if id == "" {
		return nil, fmt.Errorf("id is required")
	}

	segments := []string{"Subscriptions", odataIdentifier(id)}
	req, err := s.client.newRequest(ctx, http.MethodPatch, segments, nil, payload)
	if err != nil {
		return nil, err
	}

	var sub Subscription
	if err := s.client.do(req, &sub); err != nil {
		return nil, err
	}
	return &sub, nil
}

// Execute immediately executes a subscription, bypassing its schedule.
// This is useful for testing subscriptions or triggering on-demand report delivery.
func (s *SubscriptionsService) Execute(ctx context.Context, id string) error {
	if id == "" {
		return fmt.Errorf("id is required")
	}

	segments := []string{"Subscriptions", odataIdentifier(id), "Model.Execute"}
	req, err := s.client.newRequest(ctx, http.MethodPost, segments, nil, nil)
	if err != nil {
		return err
	}

	return s.client.do(req, nil)
}

// Enable enables a disabled subscription.
func (s *SubscriptionsService) Enable(ctx context.Context, id string) error {
	if id == "" {
		return fmt.Errorf("id is required")
	}

	segments := []string{"Subscriptions", odataIdentifier(id), "Model.Enable"}
	req, err := s.client.newRequest(ctx, http.MethodPost, segments, nil, nil)
	if err != nil {
		return err
	}

	return s.client.do(req, nil)
}

// Disable disables an active subscription.
func (s *SubscriptionsService) Disable(ctx context.Context, id string) error {
	if id == "" {
		return fmt.Errorf("id is required")
	}

	segments := []string{"Subscriptions", odataIdentifier(id), "Model.Disable"}
	req, err := s.client.newRequest(ctx, http.MethodPost, segments, nil, nil)
	if err != nil {
		return err
	}

	return s.client.do(req, nil)
}

// Delete removes a subscription by ID.
func (s *SubscriptionsService) Delete(ctx context.Context, id string) error {
	if id == "" {
		return fmt.Errorf("id is required")
	}

	segments := []string{"Subscriptions", odataIdentifier(id)}
	req, err := s.client.newRequest(ctx, http.MethodDelete, segments, nil, nil)
	if err != nil {
		return err
	}

	return s.client.do(req, nil)
}
