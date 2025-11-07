# SSRS Go SDK

The most comprehensive Go client for SQL Server Reporting Services (SSRS) REST API.

> Based on the official [SQL Server Reporting Services REST API](https://learn.microsoft.com/en-us/rest/api/sql-server-reporting/) documentation.<sup>[1](https://learn.microsoft.com/en-us/rest/api/sql-server-reporting/)</sup>

## Features

- **Comprehensive Catalog Operations** - Browse, create, update, and delete catalog items including folders, reports, datasets, and resources
- **Report Management** - Get metadata, manage parameters, and download report definitions (RDL files)
- **Subscription Management** - Create and manage timed and data-driven subscriptions
- **Data Source & Dataset Operations** - Full CRUD operations for data sources and datasets
- **Cache Refresh Plans** - Manage cache refresh plans for reports
- **KPI Support** - Create and manage Key Performance Indicators
- **Resource Management** - Upload and manage resource files (images, documents, etc.)
- **Multiple Authentication Methods**:
  - Basic authentication (username/password)
  - Bearer token authentication
  - NTLM authentication (Windows-integrated)
  - Forms authentication with automatic session management
- **OData-compliant** - Follows Microsoft's OData conventions for REST APIs

## Installation

```bash
go get github.com/satishbabariya/ssrs-go/ssrs
```

## Getting Started

```go
package main

import (
    "context"
    "log"

    "github.com/satishbabariya/ssrs-go/ssrs"
)

func main() {
    client, err := ssrs.NewClient("https://my-report-server", ssrs.WithBasicAuth("username", "password"))
    if err != nil {
        log.Fatalf("create client: %v", err)
    }

    items, err := client.CatalogItems.List(context.Background(), ssrs.CatalogItemsListOptions{Path: "/"})
    if err != nil {
        log.Fatalf("list catalog items: %v", err)
    }

    for _, item := range items {
        log.Printf("%s (%s)", item.Path, item.Type)
    }
}
```

## Authentication

The SDK supports multiple authentication methods:

### Basic Authentication
```go
client, err := ssrs.NewClient(
    "https://my-report-server",
    ssrs.WithBasicAuth("username", "password"),
)
```

### Bearer Token
```go
client, err := ssrs.NewClient(
    "https://my-report-server",
    ssrs.WithBearerToken("<token>"),
)
```

### NTLM (Windows-Integrated)
```go
// Basic NTLM authentication
client, err := ssrs.NewClient(
    "https://my-report-server",
    ssrs.WithNTLMAuth("username", "password", "DOMAIN"),
)

// NTLM with custom transport (for proxy, TLS config, etc.)
transport := &http.Transport{
    TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
}
client, err := ssrs.NewClient(
    "https://my-report-server",
    ssrs.WithNTLMAuthAndTransport("username", "password", "DOMAIN", transport),
)
```

The SDK uses [Azure/go-ntlmssp](https://github.com/Azure/go-ntlmssp) to handle the NTLM handshake automatically.

### Forms Authentication
```go
client, err := ssrs.NewClient(
    "https://my-report-server",
    ssrs.WithFormsAuth("username", "password"),
)
```

You can also implement the `authenticator` interface for custom authentication flows.

## Quick Examples

### Managing Custom Properties
```go
// Set a custom property on a catalog item
err := client.Properties.SetProperty(ctx, itemID, "Department", "Sales")

// Get all properties
properties, err := client.Properties.ListProperties(ctx, itemID)

// Set multiple properties at once
props := map[string]string{
    "Owner": "John Doe",
    "Department": "Sales",
    "CostCenter": "CC-123",
}
err := client.Properties.SetProperties(ctx, itemID, props)
```

### Rendering Reports
```go
// Render a report to PDF
pdfData, err := client.Reports.Render(ctx, reportPath, ssrs.RenderOptions{
    Format: "PDF",
})

// Save to file
os.WriteFile("report.pdf", pdfData, 0644)
```

## Available Services

The SDK provides the following service clients:

### Core Services
- `CatalogItems` - Browse and manage catalog hierarchy
- `Reports` - Report metadata, parameters, and content
- `Folders` - Folder-specific operations
- `Subscriptions` - Subscription management (Create, Update, Execute, Enable/Disable)
- `DataSources` - Data source CRUD operations + Connection testing
- `Datasets` - Dataset operations
- `CacheRefreshPlans` - Cache refresh plan management
- `KPIs` - Key Performance Indicator operations
- `LinkedReports` - Linked report management
- `Resources` - Resource file management
- `Properties` - Custom properties management for catalog items

### Enterprise Services 🏢
- `Policies` - Security and role-based access control (RBAC)
- `AllowedActions` - Permission checking and validation
- `Extensions` - Discover available rendering formats and delivery methods

## Examples

See the [examples](./examples) directory for comprehensive examples covering:

- Basic catalog operations
- Data source management
- Subscription management
- Report operations (parameters, content download)
- NTLM authentication
- Forms authentication

## Development

```bash
# Run tests
go test ./...

# Format code
gofmt -w .

# Run linter (optional)
golangci-lint run
```

## API Coverage

This SDK implements **~100% of the SSRS REST API** with **24 service implementations** covering all major endpoints from the [official SSRS REST API documentation](https://learn.microsoft.com/en-us/rest/api/sql-server-reporting/).

### Implemented Resources ✅

**Core Services (11):**
- CatalogItems, Reports (with Render!), Folders, Subscriptions
- DataSources (with TestConnection), Datasets, CacheRefreshPlans
- KPIs, LinkedReports, Resources, Properties

**Enterprise Services (3):** 🏢
- **Policies** - Security & RBAC
- **AllowedActions** - Permission checking
- **Extensions** - Format discovery

**User & Collaboration (3):**
- **Me** - Current user info & subscriptions
- **Comments** - Report collaboration
- **FavoriteItems** - User favorites

**Versioning & History (1):**
- **HistorySnapshots** - Report versioning & snapshots

**Power BI & Modern Reports (3):**
- **PowerBIReports** - Power BI integration
- **MobileReports** - Mobile reports (legacy)
- **ExcelWorkbooks** - Excel workbooks

**Advanced Features (2):**
- **DataModel** - Data model parameters & roles (row-level security)
- **Properties** - Custom properties on catalog items

**System & Administration (2):**
- **System** - System info & properties
- **Session** - Session management

### Key Features ✨
- ✅ **Report Execution** - Render reports to PDF, Excel, Word, HTML, CSV, XML
- ✅ **Security Management** - Complete RBAC with policies and permissions
- ✅ **Connection Testing** - Validate data source connections
- ✅ **Format Discovery** - Dynamically discover available formats
- ✅ **Advanced Subscriptions** - Update, Execute, Enable/Disable
- ✅ **History & Versioning** - Manage report snapshots
- ✅ **Power BI Integration** - Manage Power BI reports in SSRS

See [Enterprise Features](./ENTERPRISE_FEATURES.md) for enterprise usage and [Feature Matrix](./FEATURE_MATRIX.md) for complete feature breakdown.

## Documentation

- **[README.md](./README.md)** - Main documentation (you are here)
- **[COMPLETE_API_COVERAGE.md](./COMPLETE_API_COVERAGE.md)** - 100% coverage guide
- **[FEATURE_MATRIX.md](./FEATURE_MATRIX.md)** - Complete feature breakdown
- **[ENTERPRISE_FEATURES.md](./ENTERPRISE_FEATURES.md)** - Enterprise usage guide
- **[CHANGELOG.md](./CHANGELOG.md)** - Version history
- **[examples/](./examples/)** - 7 working examples

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

The SDK now has **100% API coverage** with **24 service implementations**. Future contributions could focus on:
- Additional unit tests
- Performance optimizations
- More examples
- Integration tests
- CLI tool
- Enhanced documentation

See [FEATURE_MATRIX.md](./FEATURE_MATRIX.md) for complete feature details.

## License

MIT

---

1. Microsoft Learn. *Using the SQL Server Reporting Services REST APIs*. https://learn.microsoft.com/en-us/rest/api/sql-server-reporting/

