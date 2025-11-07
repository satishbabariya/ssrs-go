package ssrs

import (
	"context"
	"fmt"
	"net/http"
)

// PoliciesService provides operations for managing security policies on catalog items.
// This is critical for enterprise security and role-based access control.
type PoliciesService struct {
	client *Client
}

// Policy represents a security policy that grants permissions to users or groups.
type Policy struct {
	GroupUserName string `json:"GroupUserName"`
	Roles         []Role `json:"Roles"`
}

// Role represents a security role that can be assigned to users or groups.
type Role struct {
	Name        string `json:"Name"`
	Description string `json:"Description"`
}

// PolicyUpdateRequest describes the payload for updating item policies.
type PolicyUpdateRequest struct {
	Policies              []Policy `json:"Policies"`
	InheritParentSecurity bool     `json:"InheritParentSecurity"`
}

// GetItemPolicies retrieves the security policies for a catalog item.
// This shows which users/groups have access and what roles they have.
func (s *PoliciesService) GetItemPolicies(ctx context.Context, itemID string) ([]Policy, bool, error) {
	if itemID == "" {
		return nil, false, fmt.Errorf("itemID is required")
	}

	segments := []string{"CatalogItems", odataIdentifier(itemID), "Policies"}
	req, err := s.client.newRequest(ctx, http.MethodGet, segments, nil, nil)
	if err != nil {
		return nil, false, err
	}

	var resp struct {
		Policies              []Policy `json:"Policies"`
		InheritParentSecurity bool     `json:"InheritParentSecurity"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, false, err
	}

	return resp.Policies, resp.InheritParentSecurity, nil
}

// SetItemPolicies sets the security policies for a catalog item.
// This is used to grant or revoke access to users and groups.
//
// Example:
//
//	policies := []ssrs.Policy{
//	    {
//	        GroupUserName: "DOMAIN\\Administrators",
//	        Roles: []ssrs.Role{{Name: "Content Manager"}},
//	    },
//	    {
//	        GroupUserName: "DOMAIN\\ReportUsers",
//	        Roles: []ssrs.Role{{Name: "Browser"}},
//	    },
//	}
//	err := client.Policies.SetItemPolicies(ctx, itemID, policies, false)
func (s *PoliciesService) SetItemPolicies(ctx context.Context, itemID string, policies []Policy, inheritParent bool) error {
	if itemID == "" {
		return fmt.Errorf("itemID is required")
	}
	if len(policies) == 0 && !inheritParent {
		return fmt.Errorf("policies cannot be empty unless inheriting from parent")
	}

	payload := PolicyUpdateRequest{
		Policies:              policies,
		InheritParentSecurity: inheritParent,
	}

	segments := []string{"CatalogItems", odataIdentifier(itemID), "Policies"}
	req, err := s.client.newRequest(ctx, http.MethodPut, segments, nil, payload)
	if err != nil {
		return err
	}

	return s.client.do(req, nil)
}

// InheritParentPolicies configures an item to inherit security policies from its parent folder.
// This is useful for applying consistent security across folder hierarchies.
func (s *PoliciesService) InheritParentPolicies(ctx context.Context, itemID string) error {
	if itemID == "" {
		return fmt.Errorf("itemID is required")
	}

	segments := []string{"CatalogItems", odataIdentifier(itemID), "Policies", "Model.InheritParentPolicy"}
	req, err := s.client.newRequest(ctx, http.MethodPost, segments, nil, nil)
	if err != nil {
		return err
	}

	return s.client.do(req, nil)
}

// DeleteItemPolicies removes all security policies from an item, making it inherit from parent.
func (s *PoliciesService) DeleteItemPolicies(ctx context.Context, itemID string) error {
	if itemID == "" {
		return fmt.Errorf("itemID is required")
	}

	segments := []string{"CatalogItems", odataIdentifier(itemID), "Policies"}
	req, err := s.client.newRequest(ctx, http.MethodDelete, segments, nil, nil)
	if err != nil {
		return err
	}

	return s.client.do(req, nil)
}

// GetEffectivePolicies retrieves the effective security policies for an item,
// including inherited policies from parent folders.
func (s *PoliciesService) GetEffectivePolicies(ctx context.Context, itemID string) ([]Policy, error) {
	if itemID == "" {
		return nil, fmt.Errorf("itemID is required")
	}

	segments := []string{"CatalogItems", odataIdentifier(itemID), "Policies", "Model.EffectivePolicies"}
	req, err := s.client.newRequest(ctx, http.MethodGet, segments, nil, nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Policies []Policy `json:"Policies"`
	}
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}

	return resp.Policies, nil
}

// GrantAccess is a convenience method to grant access to a user or group with specific roles.
// It retrieves existing policies, adds the new policy, and updates the item.
func (s *PoliciesService) GrantAccess(ctx context.Context, itemID, userOrGroup string, roles []string) error {
	if itemID == "" {
		return fmt.Errorf("itemID is required")
	}
	if userOrGroup == "" {
		return fmt.Errorf("userOrGroup is required")
	}
	if len(roles) == 0 {
		return fmt.Errorf("roles cannot be empty")
	}

	// Get existing policies
	existingPolicies, inheritParent, err := s.GetItemPolicies(ctx, itemID)
	if err != nil {
		return fmt.Errorf("get existing policies: %w", err)
	}

	// Check if user/group already has a policy
	found := false
	for i, policy := range existingPolicies {
		if policy.GroupUserName == userOrGroup {
			// Update existing policy
			for _, roleName := range roles {
				// Check if role already exists
				roleExists := false
				for _, existingRole := range policy.Roles {
					if existingRole.Name == roleName {
						roleExists = true
						break
					}
				}
				if !roleExists {
					existingPolicies[i].Roles = append(existingPolicies[i].Roles, Role{Name: roleName})
				}
			}
			found = true
			break
		}
	}

	// Add new policy if user/group doesn't exist
	if !found {
		newRoles := make([]Role, len(roles))
		for i, roleName := range roles {
			newRoles[i] = Role{Name: roleName}
		}
		existingPolicies = append(existingPolicies, Policy{
			GroupUserName: userOrGroup,
			Roles:         newRoles,
		})
	}

	// Update policies
	return s.SetItemPolicies(ctx, itemID, existingPolicies, inheritParent)
}

// RevokeAccess is a convenience method to revoke all access from a user or group.
func (s *PoliciesService) RevokeAccess(ctx context.Context, itemID, userOrGroup string) error {
	if itemID == "" {
		return fmt.Errorf("itemID is required")
	}
	if userOrGroup == "" {
		return fmt.Errorf("userOrGroup is required")
	}

	// Get existing policies
	existingPolicies, inheritParent, err := s.GetItemPolicies(ctx, itemID)
	if err != nil {
		return fmt.Errorf("get existing policies: %w", err)
	}

	// Remove the policy for the specified user/group
	newPolicies := make([]Policy, 0, len(existingPolicies))
	for _, policy := range existingPolicies {
		if policy.GroupUserName != userOrGroup {
			newPolicies = append(newPolicies, policy)
		}
	}

	// Update policies
	return s.SetItemPolicies(ctx, itemID, newPolicies, inheritParent)
}
