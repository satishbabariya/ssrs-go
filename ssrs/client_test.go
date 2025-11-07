package ssrs

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNewClientSetsServices(t *testing.T) {
	client, err := NewClient("https://example.com", WithBasicAuth("user", "pass"))
	if err != nil {
		t.Fatalf("NewClient returned error: %v", err)
	}

	if client.CatalogItems == nil || client.Reports == nil || client.Folders == nil || client.Subscriptions == nil {
		t.Fatalf("expected service clients to be initialized")
	}
}

func TestCatalogItemsList(t *testing.T) {
	called := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		if r.URL.Path != "/reports/api/v2.0/CatalogItems" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if got := r.URL.Query().Get("path"); got != "/" {
			t.Fatalf("expected path query '/', got %s", got)
		}
		if got := r.Header.Get("Authorization"); got != "Basic dXNlcjpwYXNz" {
			t.Fatalf("expected basic auth header, got %s", got)
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(ODataList[CatalogItem]{
			Value: []CatalogItem{{ID: "1", Name: "Item"}},
		})
	}))
	defer server.Close()

	client, err := NewClient(server.URL, WithBasicAuth("user", "pass"))
	if err != nil {
		t.Fatalf("NewClient returned error: %v", err)
	}

	items, err := client.CatalogItems.List(context.Background(), CatalogItemsListOptions{})
	if err != nil {
		t.Fatalf("List returned error: %v", err)
	}
	if !called {
		t.Fatalf("expected handler to be called")
	}
	if len(items) != 1 || items[0].ID != "1" {
		t.Fatalf("unexpected items: %+v", items)
	}
}

func TestReportsGetContentSetsAccept(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Accept") != "application/octet-stream" {
			t.Fatalf("expected Accept header application/octet-stream, got %s", r.Header.Get("Accept"))
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("data"))
	}))
	defer server.Close()

	client, err := NewClient(server.URL, WithBasicAuth("user", "pass"))
	if err != nil {
		t.Fatalf("NewClient returned error: %v", err)
	}

	var buf strings.Builder
	if err := client.Reports.GetContent(context.Background(), "abc", &buf); err != nil {
		t.Fatalf("GetContent returned error: %v", err)
	}
	if buf.String() != "data" {
		t.Fatalf("unexpected content: %s", buf.String())
	}
}

func TestSubscriptionsCreateSendsPayload(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("expected POST, got %s", r.Method)
		}
		var req SubscriptionCreateRequest
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &req)
		if req.ReportID != "report" {
			t.Fatalf("unexpected payload: %s", string(body))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	}))
	defer server.Close()

	client, err := NewClient(server.URL, WithBasicAuth("user", "pass"))
	if err != nil {
		t.Fatalf("NewClient returned error: %v", err)
	}

	payload := SubscriptionCreateRequest{
		ReportID:    "report",
		Description: "desc",
		EventType:   "TimedSubscription",
		ExtensionSettings: map[string]any{
			"DeliveryMethod": "Email",
		},
	}

	sub, err := client.Subscriptions.Create(context.Background(), payload)
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
	if sub.ReportID != "report" {
		t.Fatalf("unexpected response: %+v", sub)
	}
}
