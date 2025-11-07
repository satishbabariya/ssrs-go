package ssrs

import (
	"context"
	"fmt"
	"net/http"
)

// AllowedActionsService provides operations for checking user permissions on catalog items.
// This is essential for UI authorization and permission validation.
type AllowedActionsService struct {
	client *Client
}

// AllowedActions represents the actions that the current user is allowed to perform on an item.
type AllowedActions struct {
	// Core permissions
	CreateReport           bool `json:"CreateReport"`
	CreateFolder           bool `json:"CreateFolder"`
	CreateResource         bool `json:"CreateResource"`
	CreateDataSource       bool `json:"CreateDataSource"`
	CreateDataset          bool `json:"CreateDataset"`
	CreateKPI              bool `json:"CreateKPI"`
	CreateLinkedReport     bool `json:"CreateLinkedReport"`
	CreateMobileReport     bool `json:"CreateMobileReport"`
	CreatePowerBIReport    bool `json:"CreatePowerBIReport"`
	CreateSubscription     bool `json:"CreateSubscription"`
	CreateCacheRefreshPlan bool `json:"CreateCacheRefreshPlan"`

	// Item operations
	Read                      bool `json:"Read"`
	Update                    bool `json:"Update"`
	Delete                    bool `json:"Delete"`
	ReadProperties            bool `json:"ReadProperties"`
	UpdateProperties          bool `json:"UpdateProperties"`
	DeleteProperties          bool `json:"DeleteProperties"`
	ReadContent               bool `json:"ReadContent"`
	UpdateContent             bool `json:"UpdateContent"`
	Execute                   bool `json:"Execute"`
	ReadAuthorizationPolicy   bool `json:"ReadAuthorizationPolicy"`
	UpdateAuthorizationPolicy bool `json:"UpdateAuthorizationPolicy"`
	DeleteAuthorizationPolicy bool `json:"DeleteAuthorizationPolicy"`

	// Report-specific
	ReadParameters    bool `json:"ReadParameters"`
	UpdateParameters  bool `json:"UpdateParameters"`
	ReadDataSources   bool `json:"ReadDataSources"`
	UpdateDataSources bool `json:"UpdateDataSources"`
	ReadDatasets      bool `json:"ReadDatasets"`
	UpdateDatasets    bool `json:"UpdateDatasets"`

	// Subscription operations
	ReadSubscriptions   bool `json:"ReadSubscriptions"`
	UpdateSubscriptions bool `json:"UpdateSubscriptions"`
	DeleteSubscriptions bool `json:"DeleteSubscriptions"`

	// History operations
	ReadHistory   bool `json:"ReadHistory"`
	CreateHistory bool `json:"CreateHistory"`
	DeleteHistory bool `json:"DeleteHistory"`

	// Comment operations
	ReadComments   bool `json:"ReadComments"`
	CreateComments bool `json:"CreateComments"`
	UpdateComments bool `json:"UpdateComments"`
	DeleteComments bool `json:"DeleteComments"`

	// System operations
	ManageRoles           bool `json:"ManageRoles"`
	ManageSharedSchedules bool `json:"ManageSharedSchedules"`
	ManageJobs            bool `json:"ManageJobs"`
}

// GetAllowedActions retrieves the actions that the current user is allowed to perform on a catalog item.
// This is used for UI authorization and permission validation before attempting operations.
//
// Example:
//
//	actions, err := client.AllowedActions.GetAllowedActions(ctx, itemID)
//	if err != nil {
//	    return err
//	}
//	if !actions.Update {
//	    return fmt.Errorf("user does not have permission to update this item")
//	}
func (s *AllowedActionsService) GetAllowedActions(ctx context.Context, itemID string) (*AllowedActions, error) {
	if itemID == "" {
		return nil, fmt.Errorf("itemID is required")
	}

	segments := []string{"CatalogItems", odataIdentifier(itemID), "AllowedActions"}
	req, err := s.client.newRequest(ctx, http.MethodGet, segments, nil, nil)
	if err != nil {
		return nil, err
	}

	var actions AllowedActions
	if err := s.client.do(req, &actions); err != nil {
		return nil, err
	}

	return &actions, nil
}

// CanRead checks if the current user can read an item.
func (s *AllowedActionsService) CanRead(ctx context.Context, itemID string) (bool, error) {
	actions, err := s.GetAllowedActions(ctx, itemID)
	if err != nil {
		return false, err
	}
	return actions.Read, nil
}

// CanUpdate checks if the current user can update an item.
func (s *AllowedActionsService) CanUpdate(ctx context.Context, itemID string) (bool, error) {
	actions, err := s.GetAllowedActions(ctx, itemID)
	if err != nil {
		return false, err
	}
	return actions.Update, nil
}

// CanDelete checks if the current user can delete an item.
func (s *AllowedActionsService) CanDelete(ctx context.Context, itemID string) (bool, error) {
	actions, err := s.GetAllowedActions(ctx, itemID)
	if err != nil {
		return false, err
	}
	return actions.Delete, nil
}

// CanManageSecurity checks if the current user can manage security policies for an item.
func (s *AllowedActionsService) CanManageSecurity(ctx context.Context, itemID string) (bool, error) {
	actions, err := s.GetAllowedActions(ctx, itemID)
	if err != nil {
		return false, err
	}
	return actions.UpdateAuthorizationPolicy, nil
}

// CanExecuteReport checks if the current user can execute a report.
func (s *AllowedActionsService) CanExecuteReport(ctx context.Context, reportID string) (bool, error) {
	actions, err := s.GetAllowedActions(ctx, reportID)
	if err != nil {
		return false, err
	}
	return actions.Execute, nil
}

// CanManageSubscriptions checks if the current user can manage subscriptions for a report.
func (s *AllowedActionsService) CanManageSubscriptions(ctx context.Context, reportID string) (bool, error) {
	actions, err := s.GetAllowedActions(ctx, reportID)
	if err != nil {
		return false, err
	}
	return actions.ReadSubscriptions && actions.UpdateSubscriptions, nil
}

// HasAnyPermission checks if the user has any of the specified permissions.
func (s *AllowedActionsService) HasAnyPermission(ctx context.Context, itemID string, checkFuncs ...func(*AllowedActions) bool) (bool, error) {
	actions, err := s.GetAllowedActions(ctx, itemID)
	if err != nil {
		return false, err
	}

	for _, check := range checkFuncs {
		if check(actions) {
			return true, nil
		}
	}

	return false, nil
}

// HasAllPermissions checks if the user has all of the specified permissions.
func (s *AllowedActionsService) HasAllPermissions(ctx context.Context, itemID string, checkFuncs ...func(*AllowedActions) bool) (bool, error) {
	actions, err := s.GetAllowedActions(ctx, itemID)
	if err != nil {
		return false, err
	}

	for _, check := range checkFuncs {
		if !check(actions) {
			return false, nil
		}
	}

	return true, nil
}
