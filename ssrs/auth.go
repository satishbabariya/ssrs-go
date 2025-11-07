package ssrs

import (
	"fmt"
	"net/http"
)

// authenticator authenticates HTTP requests prior to dispatch.
type authenticator interface {
	authenticate(*http.Request) error
}

// BasicAuthenticator performs HTTP Basic authentication which maps to SSRS Windows/Forms credentials.
type BasicAuthenticator struct {
	Username string
	Password string
}

// NewBasicAuthenticator constructs a BasicAuthenticator.
func NewBasicAuthenticator(username, password string) *BasicAuthenticator {
	return &BasicAuthenticator{Username: username, Password: password}
}

func (b *BasicAuthenticator) authenticate(req *http.Request) error {
	if b == nil {
		return fmt.Errorf("basic authenticator is nil")
	}
	req.SetBasicAuth(b.Username, b.Password)
	return nil
}

// BearerTokenAuthenticator sets the Authorization header using a bearer token.
type BearerTokenAuthenticator struct {
	Token string
}

// NewBearerTokenAuthenticator constructs a BearerTokenAuthenticator.
func NewBearerTokenAuthenticator(token string) *BearerTokenAuthenticator {
	return &BearerTokenAuthenticator{Token: token}
}

func (b *BearerTokenAuthenticator) authenticate(req *http.Request) error {
	if b == nil {
		return fmt.Errorf("bearer token authenticator is nil")
	}
	req.Header.Set("Authorization", "Bearer "+b.Token)
	return nil
}

// CookieAuthenticator attaches a pre-negotiated authentication cookie to the request.
type CookieAuthenticator struct {
	Cookie *http.Cookie
}

// NewCookieAuthenticator constructs a CookieAuthenticator.
func NewCookieAuthenticator(cookie *http.Cookie) *CookieAuthenticator {
	return &CookieAuthenticator{Cookie: cookie}
}

func (c *CookieAuthenticator) authenticate(req *http.Request) error {
	if c == nil || c.Cookie == nil {
		return fmt.Errorf("cookie authenticator requires a cookie")
	}
	req.AddCookie(c.Cookie)
	return nil
}

// WithBasicAuth configures the client to use HTTP basic authentication.
func WithBasicAuth(username, password string) ClientOption {
	return WithAuthenticator(NewBasicAuthenticator(username, password))
}

// WithBearerToken configures the client to use bearer token authentication.
func WithBearerToken(token string) ClientOption {
	return WithAuthenticator(NewBearerTokenAuthenticator(token))
}

// WithCookieAuth configures the client to use a fixed authentication cookie.
func WithCookieAuth(cookie *http.Cookie) ClientOption {
	return WithAuthenticator(NewCookieAuthenticator(cookie))
}
