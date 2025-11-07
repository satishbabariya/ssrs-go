package ssrs

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
)

// FormsAuthenticator performs Forms-based authentication with automatic session management.
type FormsAuthenticator struct {
	client   *Client
	username string
	password string
	cookie   *http.Cookie
	mu       sync.RWMutex
}

// NewFormsAuthenticator constructs a FormsAuthenticator.
func NewFormsAuthenticator(username, password string) *FormsAuthenticator {
	return &FormsAuthenticator{
		username: username,
		password: password,
	}
}

func (f *FormsAuthenticator) authenticate(req *http.Request) error {
	if f == nil {
		return fmt.Errorf("forms authenticator is nil")
	}

	// Check if we already have a session cookie
	f.mu.RLock()
	cookie := f.cookie
	f.mu.RUnlock()

	if cookie != nil {
		req.AddCookie(cookie)
		return nil
	}

	// Need to create a new session
	if err := f.createSession(req.Context()); err != nil {
		return fmt.Errorf("create forms session: %w", err)
	}

	// Add the newly created cookie
	f.mu.RLock()
	if f.cookie != nil {
		req.AddCookie(f.cookie)
	}
	f.mu.RUnlock()

	return nil
}

func (f *FormsAuthenticator) createSession(ctx context.Context) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	// Double-check after acquiring lock
	if f.cookie != nil {
		return nil
	}

	if f.client == nil {
		return fmt.Errorf("client not set on forms authenticator")
	}

	// Build session creation request
	sessionURL := f.client.baseURL.String() + "/reports/api/" + f.client.apiVersion + "/Session"

	loginPayload := map[string]string{
		"username": f.username,
		"password": f.password,
	}
	body, err := json.Marshal(loginPayload)
	if err != nil {
		return fmt.Errorf("marshal login payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, sessionURL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create session request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := f.client.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("execute session request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("session creation failed with status: %d", resp.StatusCode)
	}

	// Extract session cookie
	for _, c := range resp.Cookies() {
		if c.Name == ".AspNetCore.Cookies" || c.Name == "sqlAuthCookie" || c.Name == "FormsAuth" {
			f.cookie = c
			break
		}
	}

	if f.cookie == nil {
		return fmt.Errorf("no session cookie returned from server")
	}

	return nil
}

// WithFormsAuth configures the client to use Forms-based authentication with session management.
func WithFormsAuth(username, password string) ClientOption {
	return func(c *Client) error {
		auth := NewFormsAuthenticator(username, password)
		auth.client = c
		c.auth = auth
		return nil
	}
}
