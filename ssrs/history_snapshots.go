package ssrs

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// HistorySnapshotsService provides operations for managing report history snapshots.
// History snapshots are point-in-time captures of report data for versioning and auditing.
type HistorySnapshotsService struct {
	client *Client
}

// HistorySnapshot represents a historical snapshot of a report.
type HistorySnapshot struct {
	ID           string    `json:"Id"`
	CreationDate time.Time `json:"CreationDate"`
	Size         int64     `json:"Size"`
	Description  string    `json:"Description"`
}

// HistorySnapshotCreateRequest describes the payload for creating a history snapshot.
type HistorySnapshotCreateRequest struct {
	Description string `json:"Description,omitempty"`
}

// HistorySnapshotUpdateRequest describes updates to a history snapshot.
type HistorySnapshotUpdateRequest struct {
	Description string `json:"Description"`
}

// ListHistorySnapshots retrieves all history snapshots for a report.
func (s *HistorySnapshotsService) ListHistorySnapshots(ctx context.Context, reportID string) ([]HistorySnapshot, error) {
	if reportID == "" {
		return nil, fmt.Errorf("reportID is required")
	}

	segments := []string{"Reports", odataIdentifier(reportID), "HistorySnapshots"}
	req, err := s.client.newRequest(ctx, http.MethodGet, segments, nil, nil)
	if err != nil {
		return nil, err
	}

	var resp ODataList[HistorySnapshot]
	if err := s.client.do(req, &resp); err != nil {
		return nil, err
	}

	return resp.Value, nil
}

// GetHistorySnapshot retrieves a specific history snapshot.
func (s *HistorySnapshotsService) GetHistorySnapshot(ctx context.Context, reportID, snapshotID string) (*HistorySnapshot, error) {
	if reportID == "" {
		return nil, fmt.Errorf("reportID is required")
	}
	if snapshotID == "" {
		return nil, fmt.Errorf("snapshotID is required")
	}

	segments := []string{"Reports", odataIdentifier(reportID), "HistorySnapshots", odataIdentifier(snapshotID)}
	req, err := s.client.newRequest(ctx, http.MethodGet, segments, nil, nil)
	if err != nil {
		return nil, err
	}

	var snapshot HistorySnapshot
	if err := s.client.do(req, &snapshot); err != nil {
		return nil, err
	}

	return &snapshot, nil
}

// CreateHistorySnapshot creates a new history snapshot for a report.
func (s *HistorySnapshotsService) CreateHistorySnapshot(ctx context.Context, reportID string, payload HistorySnapshotCreateRequest) (*HistorySnapshot, error) {
	if reportID == "" {
		return nil, fmt.Errorf("reportID is required")
	}

	segments := []string{"Reports", odataIdentifier(reportID), "HistorySnapshots"}
	req, err := s.client.newRequest(ctx, http.MethodPost, segments, nil, payload)
	if err != nil {
		return nil, err
	}

	var snapshot HistorySnapshot
	if err := s.client.do(req, &snapshot); err != nil {
		return nil, err
	}

	return &snapshot, nil
}

// UpdateHistorySnapshot updates the description of a history snapshot.
func (s *HistorySnapshotsService) UpdateHistorySnapshot(ctx context.Context, reportID, snapshotID string, payload HistorySnapshotUpdateRequest) (*HistorySnapshot, error) {
	if reportID == "" {
		return nil, fmt.Errorf("reportID is required")
	}
	if snapshotID == "" {
		return nil, fmt.Errorf("snapshotID is required")
	}

	segments := []string{"Reports", odataIdentifier(reportID), "HistorySnapshots", odataIdentifier(snapshotID)}
	req, err := s.client.newRequest(ctx, http.MethodPatch, segments, nil, payload)
	if err != nil {
		return nil, err
	}

	var snapshot HistorySnapshot
	if err := s.client.do(req, &snapshot); err != nil {
		return nil, err
	}

	return &snapshot, nil
}

// DeleteHistorySnapshot removes a history snapshot.
func (s *HistorySnapshotsService) DeleteHistorySnapshot(ctx context.Context, reportID, snapshotID string) error {
	if reportID == "" {
		return fmt.Errorf("reportID is required")
	}
	if snapshotID == "" {
		return fmt.Errorf("snapshotID is required")
	}

	segments := []string{"Reports", odataIdentifier(reportID), "HistorySnapshots", odataIdentifier(snapshotID)}
	req, err := s.client.newRequest(ctx, http.MethodDelete, segments, nil, nil)
	if err != nil {
		return err
	}

	return s.client.do(req, nil)
}

// DeleteAllHistorySnapshots removes all history snapshots for a report.
func (s *HistorySnapshotsService) DeleteAllHistorySnapshots(ctx context.Context, reportID string) error {
	if reportID == "" {
		return fmt.Errorf("reportID is required")
	}

	segments := []string{"Reports", odataIdentifier(reportID), "HistorySnapshots"}
	req, err := s.client.newRequest(ctx, http.MethodDelete, segments, nil, nil)
	if err != nil {
		return err
	}

	return s.client.do(req, nil)
}
