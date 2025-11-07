package ssrs

import (
	"context"
	"net/http"
)

// SessionService provides operations for managing user sessions.
type SessionService struct {
	client *Client
}

// SessionInfo represents information about the current session.
type SessionInfo struct {
	SessionID string `json:"SessionId"`
	UserName  string `json:"UserName"`
	Timeout   int    `json:"Timeout"`
}

// CreateSession creates a new authenticated session.
// Note: This is typically handled automatically by Forms authentication.
func (s *SessionService) CreateSession(ctx context.Context) (*SessionInfo, error) {
	req, err := s.client.newRequest(ctx, http.MethodPost, []string{"Session"}, nil, nil)
	if err != nil {
		return nil, err
	}

	var session SessionInfo
	if err := s.client.do(req, &session); err != nil {
		return nil, err
	}

	return &session, nil
}

// GetSession retrieves information about the current session.
func (s *SessionService) GetSession(ctx context.Context) (*SessionInfo, error) {
	req, err := s.client.newRequest(ctx, http.MethodGet, []string{"Session"}, nil, nil)
	if err != nil {
		return nil, err
	}

	var session SessionInfo
	if err := s.client.do(req, &session); err != nil {
		return nil, err
	}

	return &session, nil
}

// DeleteSession deletes the current session (logout).
func (s *SessionService) DeleteSession(ctx context.Context) error {
	req, err := s.client.newRequest(ctx, http.MethodDelete, []string{"Session"}, nil, nil)
	if err != nil {
		return err
	}

	return s.client.do(req, nil)
}
