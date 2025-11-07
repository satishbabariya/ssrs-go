# SSRS Go SDK Examples

This directory contains examples demonstrating various features of the SSRS Go SDK.

## Prerequisites

Set the following environment variables before running the examples:

```bash
export SSRS_BASE_URL="https://your-report-server"
export SSRS_USERNAME="your-username"
export SSRS_PASSWORD="your-password"
```

For some examples, additional variables may be required:

```bash
export SSRS_REPORT_ID="report-guid-or-path"
export SSRS_DOMAIN="your-domain"  # For NTLM authentication
```

## Examples

### Basic Catalog Operations
```bash
cd basic
go run main.go
```
Demonstrates listing catalog items.

### Data Source Management
```bash
cd datasources
go run main.go
```
Shows how to create, update, list, and delete data sources.

### Subscription Management
```bash
cd subscriptions
go run main.go
```
Demonstrates creating and managing report subscriptions.

### Report Operations
```bash
cd reports
go run main.go
```
Shows how to get report metadata, list parameters, update parameters, and download report definitions.

### NTLM Authentication
```bash
cd ntlm-auth
go run main.go
```
Demonstrates using NTLM authentication for Windows-integrated scenarios. Uses the [Azure/go-ntlmssp](https://github.com/Azure/go-ntlmssp) package to handle the NTLM handshake automatically. Includes examples of both basic NTLM auth and custom transport configuration.

### Forms Authentication
```bash
cd forms-auth
go run main.go
```
Shows Forms-based authentication with automatic session management.

## Authentication Methods

The SDK supports multiple authentication methods:

1. **Basic Authentication** - Simple username/password
   ```go
   client, err := ssrs.NewClient(baseURL, ssrs.WithBasicAuth(username, password))
   ```

2. **Bearer Token** - OAuth or other token-based auth
   ```go
   client, err := ssrs.NewClient(baseURL, ssrs.WithBearerToken(token))
   ```

3. **NTLM** - Windows-integrated authentication (uses [Azure/go-ntlmssp](https://github.com/Azure/go-ntlmssp))
   ```go
   // Basic NTLM
   client, err := ssrs.NewClient(baseURL, ssrs.WithNTLMAuth(username, password, domain))
   
   // With custom transport
   transport := &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}
   client, err := ssrs.NewClient(baseURL, ssrs.WithNTLMAuthAndTransport(username, password, domain, transport))
   ```

4. **Forms** - Forms-based authentication with session management
   ```go
   client, err := ssrs.NewClient(baseURL, ssrs.WithFormsAuth(username, password))
   ```

## Error Handling

All examples include basic error handling. In production code, you should:

- Check for specific error types
- Implement retry logic for transient failures
- Log errors appropriately
- Handle authentication failures gracefully

