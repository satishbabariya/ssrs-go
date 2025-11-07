package ssrs

import (
	"crypto/tls"
	"fmt"
	"net/http"

	"github.com/Azure/go-ntlmssp"
)

// ntlmAuthWrapper implements NTLM authentication using the go-ntlmssp package.
// The ntlmssp.Negotiator handles the NTLM handshake automatically when configured
// as the HTTP client's RoundTripper.
type ntlmAuthWrapper struct {
	username string
	password string
	domain   string
}

func (n *ntlmAuthWrapper) authenticate(req *http.Request) error {
	if n == nil {
		return fmt.Errorf("ntlm authenticator is nil")
	}

	// Set basic auth header which will be used by ntlmssp.Negotiator
	// The Negotiator intercepts this and performs the NTLM handshake
	if n.domain != "" {
		req.SetBasicAuth(n.domain+"\\"+n.username, n.password)
	} else {
		req.SetBasicAuth(n.username, n.password)
	}
	return nil
}

// WithNTLMAuth configures the client to use NTLM authentication.
// This uses the Azure/go-ntlmssp package to handle the NTLM handshake automatically.
//
// Example:
//
//	client, err := ssrs.NewClient(
//	    "https://report-server",
//	    ssrs.WithNTLMAuth("username", "password", "DOMAIN"),
//	)
//
// The domain parameter is optional and can be an empty string.
func WithNTLMAuth(username, password, domain string) ClientOption {
	return func(c *Client) error {
		if username == "" {
			return fmt.Errorf("username is required for NTLM authentication")
		}
		if password == "" {
			return fmt.Errorf("password is required for NTLM authentication")
		}

		// Get the existing transport or create a new one
		var baseTransport http.RoundTripper
		if c.httpClient.Transport != nil {
			baseTransport = c.httpClient.Transport
		} else {
			baseTransport = &http.Transport{
				TLSClientConfig: &tls.Config{
					// Configure TLS settings as needed
				},
			}
		}

		// Wrap the transport with ntlmssp.Negotiator
		// This handles the NTLM authentication handshake automatically
		c.httpClient.Transport = ntlmssp.Negotiator{
			RoundTripper: baseTransport,
		}

		// Store credentials for use in authenticate method
		c.auth = &ntlmAuthWrapper{
			username: username,
			password: password,
			domain:   domain,
		}

		return nil
	}
}

// WithNTLMAuthAndTransport configures the client to use NTLM authentication with a custom transport.
// This is useful when you need to customize the underlying HTTP transport (e.g., for proxy settings,
// TLS configuration, timeouts, etc.).
//
// Example:
//
//	transport := &http.Transport{
//	    TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
//	    Proxy: http.ProxyFromEnvironment,
//	}
//	client, err := ssrs.NewClient(
//	    "https://report-server",
//	    ssrs.WithNTLMAuthAndTransport("username", "password", "DOMAIN", transport),
//	)
func WithNTLMAuthAndTransport(username, password, domain string, transport http.RoundTripper) ClientOption {
	return func(c *Client) error {
		if username == "" {
			return fmt.Errorf("username is required for NTLM authentication")
		}
		if password == "" {
			return fmt.Errorf("password is required for NTLM authentication")
		}
		if transport == nil {
			return fmt.Errorf("transport cannot be nil")
		}

		// Wrap the provided transport with ntlmssp.Negotiator
		c.httpClient.Transport = ntlmssp.Negotiator{
			RoundTripper: transport,
		}

		// Store credentials
		c.auth = &ntlmAuthWrapper{
			username: username,
			password: password,
			domain:   domain,
		}

		return nil
	}
}
