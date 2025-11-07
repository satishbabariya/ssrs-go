package ssrs

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Azure/go-ntlmssp"
)

func TestWithNTLMAuth(t *testing.T) {
	tests := []struct {
		name        string
		username    string
		password    string
		domain      string
		expectError bool
	}{
		{
			name:        "valid credentials with domain",
			username:    "user",
			password:    "pass",
			domain:      "DOMAIN",
			expectError: false,
		},
		{
			name:        "valid credentials without domain",
			username:    "user",
			password:    "pass",
			domain:      "",
			expectError: false,
		},
		{
			name:        "missing username",
			username:    "",
			password:    "pass",
			domain:      "DOMAIN",
			expectError: true,
		},
		{
			name:        "missing password",
			username:    "user",
			password:    "",
			domain:      "DOMAIN",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := NewClient(
				"https://example.com",
				WithNTLMAuth(tt.username, tt.password, tt.domain),
			)

			if tt.expectError {
				if err == nil {
					t.Errorf("expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			// Verify the transport is wrapped with ntlmssp.Negotiator
			if _, ok := client.httpClient.Transport.(ntlmssp.Negotiator); !ok {
				t.Errorf("expected transport to be ntlmssp.Negotiator, got %T", client.httpClient.Transport)
			}

			// Verify the auth wrapper is set
			if client.auth == nil {
				t.Errorf("expected auth to be set")
			}

			wrapper, ok := client.auth.(*ntlmAuthWrapper)
			if !ok {
				t.Errorf("expected auth to be *ntlmAuthWrapper, got %T", client.auth)
			}

			if wrapper.username != tt.username {
				t.Errorf("expected username %q, got %q", tt.username, wrapper.username)
			}
			if wrapper.password != tt.password {
				t.Errorf("expected password %q, got %q", tt.password, wrapper.password)
			}
			if wrapper.domain != tt.domain {
				t.Errorf("expected domain %q, got %q", tt.domain, wrapper.domain)
			}
		})
	}
}

func TestWithNTLMAuthAndTransport(t *testing.T) {
	customTransport := &http.Transport{}

	client, err := NewClient(
		"https://example.com",
		WithNTLMAuthAndTransport("user", "pass", "DOMAIN", customTransport),
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify the transport is wrapped with ntlmssp.Negotiator
	negotiator, ok := client.httpClient.Transport.(ntlmssp.Negotiator)
	if !ok {
		t.Fatalf("expected transport to be ntlmssp.Negotiator, got %T", client.httpClient.Transport)
	}

	// Verify the custom transport is used as the RoundTripper
	if negotiator.RoundTripper != customTransport {
		t.Errorf("expected custom transport to be used")
	}
}

func TestNTLMAuthWrapperAuthenticate(t *testing.T) {
	tests := []struct {
		name           string
		username       string
		password       string
		domain         string
		expectedHeader string
	}{
		{
			name:           "with domain",
			username:       "user",
			password:       "pass",
			domain:         "DOMAIN",
			expectedHeader: "Basic RE9NQUlOXHVzZXI6cGFzcw==", // Base64 of "DOMAIN\user:pass"
		},
		{
			name:           "without domain",
			username:       "user",
			password:       "pass",
			domain:         "",
			expectedHeader: "Basic dXNlcjpwYXNz", // Base64 of "user:pass"
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wrapper := &ntlmAuthWrapper{
				username: tt.username,
				password: tt.password,
				domain:   tt.domain,
			}

			req := httptest.NewRequest("GET", "https://example.com", nil)
			err := wrapper.authenticate(req)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			authHeader := req.Header.Get("Authorization")
			if authHeader != tt.expectedHeader {
				t.Errorf("expected Authorization header %q, got %q", tt.expectedHeader, authHeader)
			}
		})
	}
}

func TestNTLMAuthWrapperAuthenticateNil(t *testing.T) {
	var wrapper *ntlmAuthWrapper
	req := httptest.NewRequest("GET", "https://example.com", nil)

	err := wrapper.authenticate(req)
	if err == nil {
		t.Errorf("expected error for nil wrapper")
	}
}

func TestWithNTLMAuthAndTransportNilTransport(t *testing.T) {
	_, err := NewClient(
		"https://example.com",
		WithNTLMAuthAndTransport("user", "pass", "DOMAIN", nil),
	)

	if err == nil {
		t.Errorf("expected error for nil transport")
	}
}
