# NTLM Authentication Example

This example demonstrates how to use NTLM (Windows-integrated) authentication with the SSRS Go SDK.

## Overview

NTLM authentication is commonly used in Windows environments where SQL Server Reporting Services is configured for Windows Authentication. The SDK uses the [Azure/go-ntlmssp](https://github.com/Azure/go-ntlmssp) package to handle the NTLM handshake automatically.

## How It Works

The `go-ntlmssp` package provides an `ntlmssp.Negotiator` that acts as an HTTP `RoundTripper`. When you configure the client with `WithNTLMAuth`, the SDK:

1. Wraps the HTTP transport with `ntlmssp.Negotiator`
2. Sets credentials via `SetBasicAuth` on each request
3. The Negotiator intercepts the request and performs the NTLM handshake automatically

This is transparent to your code - you just make normal API calls and the authentication happens behind the scenes.

## Prerequisites

Set the following environment variables:

```bash
export SSRS_BASE_URL="https://your-report-server"
export SSRS_USERNAME="your-username"
export SSRS_PASSWORD="your-password"
export SSRS_DOMAIN="YOUR-DOMAIN"  # Optional, can be omitted
```

## Basic Usage

```go
client, err := ssrs.NewClient(
    "https://report-server",
    ssrs.WithNTLMAuth("username", "password", "DOMAIN"),
)
```

The domain parameter is optional and can be an empty string if not needed.

## Custom Transport

If you need to customize the HTTP transport (e.g., for proxy settings, TLS configuration, or timeouts), use `WithNTLMAuthAndTransport`:

```go
transport := &http.Transport{
    TLSClientConfig: &tls.Config{
        InsecureSkipVerify: true, // Only for testing!
    },
    Proxy: http.ProxyFromEnvironment,
    MaxIdleConns: 100,
    IdleConnTimeout: 90 * time.Second,
}

client, err := ssrs.NewClient(
    "https://report-server",
    ssrs.WithNTLMAuthAndTransport("username", "password", "DOMAIN", transport),
)
```

## Running the Example

```bash
cd examples/ntlm-auth
go run main.go
```

To test with a custom transport that skips TLS verification (for development only):

```bash
export SSRS_SKIP_TLS_VERIFY=true
go run main.go
```

## Common Scenarios

### Domain User

```go
ssrs.WithNTLMAuth("john.doe", "password123", "CONTOSO")
```

This authenticates as `CONTOSO\john.doe`.

### Local User (No Domain)

```go
ssrs.WithNTLMAuth("localuser", "password123", "")
```

This authenticates as a local user without a domain prefix.

### With Proxy

```go
transport := &http.Transport{
    Proxy: http.ProxyURL(&url.URL{
        Scheme: "http",
        Host:   "proxy.company.com:8080",
    }),
}

client, err := ssrs.NewClient(
    baseURL,
    ssrs.WithNTLMAuthAndTransport(username, password, domain, transport),
)
```

## Troubleshooting

### Authentication Fails

- Verify the username, password, and domain are correct
- Check if the SSRS server is configured to accept Windows Authentication
- Ensure the user has permissions to access the report server

### TLS Certificate Errors

If you're using self-signed certificates in development, you can skip verification:

```go
transport := &http.Transport{
    TLSClientConfig: &tls.Config{
        InsecureSkipVerify: true,
    },
}
```

**Warning:** Never use `InsecureSkipVerify: true` in production!

### Connection Timeouts

Adjust the HTTP client timeout:

```go
httpClient := &http.Client{
    Timeout: 60 * time.Second,
}

client, err := ssrs.NewClient(
    baseURL,
    ssrs.WithHTTPClient(httpClient),
    ssrs.WithNTLMAuth(username, password, domain),
)
```

## References

- [Azure/go-ntlmssp GitHub Repository](https://github.com/Azure/go-ntlmssp)
- [NTLM Protocol Documentation](https://msdn.microsoft.com/en-us/library/cc236621.aspx)
- [SQL Server Reporting Services Authentication](https://learn.microsoft.com/en-us/sql/reporting-services/security/authentication-with-the-report-server)

