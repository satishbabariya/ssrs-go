package ssrs

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// CommentsService provides operations for managing comments on reports.
type CommentsService struct {
	client *Client
}

// Comment represents a comment on a report.
type Comment struct {
	ID             string    `json:"Id"`
	ItemID         string    `json:"ItemId"`
	UserName       string    `json:"UserName"`
	ThreadID       string    `json:"ThreadId"`
	Message        string    `json:"Message"`
	CreatedDate    time.Time `json:"CreatedDate"`
	ModifiedDate   time.Time `json:"ModifiedDate"`
	AttachmentPath string    `json:"AttachmentPath,omitempty"`
}

// CommentCreateRequest describes the payload for creating a comment.
type CommentCreateRequest struct {
	Message        string `json:"Message"`
	ThreadID       string `json:"ThreadId,omitempty"`
	AttachmentPath string `json:"AttachmentPath,omitempty"`
}

// CommentUpdateRequest describes updates to a comment.
type CommentUpdateRequest struct {
	Message        string `json:"Message"`
	AttachmentPath string `json:"AttachmentPath,omitempty"`
}

// ListComments retrieves all comments for a report.
func (s *CommentsService) ListComments(ctx context.Context, reportID string) ([]Comment, error) {
	if reportID == "" {
		return nil, fmt.Errorf("reportID is required")
	}

	segments := []string{"Reports", odataIdentifier(reportID), "Comments"}
	req, err := s.client.newRequest(ctx, http.MethodGet, segments, nil, nil)
	if err != nil {
		return nil, err
	}

	var resp ODataList[Comment]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}

	return resp.Value, nil
}

// GetComment retrieves a specific comment.
func (s *CommentsService) GetComment(ctx context.Context, reportID, commentID string) (*Comment, error) {
	if reportID == "" {
		return nil, fmt.Errorf("reportID is required")
	}
	if commentID == "" {
		return nil, fmt.Errorf("commentID is required")
	}

	segments := []string{"Reports", odataIdentifier(reportID), "Comments", odataIdentifier(commentID)}
	req, err := s.client.newRequest(ctx, http.MethodGet, segments, nil, nil)
	if err != nil {
		return nil, err
	}

	var comment Comment
	if err := s.client.do(req, &comment); err != nil {
		return nil, err
	}

	return &comment, nil
}

// CreateComment adds a new comment to a report.
func (s *CommentsService) CreateComment(ctx context.Context, reportID string, payload CommentCreateRequest) (*Comment, error) {
	if reportID == "" {
		return nil, fmt.Errorf("reportID is required")
	}
	if payload.Message == "" {
		return nil, fmt.Errorf("message is required")
	}

	segments := []string{"Reports", odataIdentifier(reportID), "Comments"}
	req, err := s.client.newRequest(ctx, http.MethodPost, segments, nil, payload)
	if err != nil {
		return nil, err
	}

	var comment Comment
	if err := s.client.do(req, &comment); err != nil {
		return nil, err
	}

	return &comment, nil
}

// UpdateComment modifies an existing comment.
func (s *CommentsService) UpdateComment(ctx context.Context, reportID, commentID string, payload CommentUpdateRequest) (*Comment, error) {
	if reportID == "" {
		return nil, fmt.Errorf("reportID is required")
	}
	if commentID == "" {
		return nil, fmt.Errorf("commentID is required")
	}
	if payload.Message == "" {
		return nil, fmt.Errorf("message is required")
	}

	segments := []string{"Reports", odataIdentifier(reportID), "Comments", odataIdentifier(commentID)}
	req, err := s.client.newRequest(ctx, http.MethodPatch, segments, nil, payload)
	if err != nil {
		return nil, err
	}

	var comment Comment
	if err := s.client.do(req, &comment); err != nil {
		return nil, err
	}

	return &comment, nil
}

// DeleteComment removes a comment.
func (s *CommentsService) DeleteComment(ctx context.Context, reportID, commentID string) error {
	if reportID == "" {
		return fmt.Errorf("reportID is required")
	}
	if commentID == "" {
		return fmt.Errorf("commentID is required")
	}

	segments := []string{"Reports", odataIdentifier(reportID), "Comments", odataIdentifier(commentID)}
	req, err := s.client.newRequest(ctx, http.MethodDelete, segments, nil, nil)
	if err != nil {
		return err
	}

	return s.client.do(req, nil)
}
