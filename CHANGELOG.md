# Changelog

All notable changes to this project will be documented in this file.

## [1.2.1] - 2025-11-07

### Added
- **Properties Service** - Custom properties management for catalog items
  - List all properties for a catalog item
  - Get specific property value
  - Set/update individual properties
  - Set multiple properties at once
  - Delete properties

### Changed
- Updated README with Properties service documentation
- Added quick examples for Properties and Report rendering
- Updated API coverage count from 23 to 24 service implementations
- Updated go.mod to use Go 1.23

## [1.2.0] - 2025-11-07

### 🎉 Complete API Coverage - 100% Implementation

This release achieves **~100% coverage** of the SQL Server Reporting Services REST API with **23 service implementations**.

**Note:** Despite the comprehensive additions, this is a minor version bump (1.2.0) to maintain backward compatibility. All existing v1.x code continues to work without changes.

### Added - Complete API Coverage

#### User & Collaboration Services (3)
- **Me Service** - Current user operations
  - Get user info
  - List user subscriptions
  - List user favorites
- **Comments Service** - Report collaboration
  - List, Get, Create, Update, Delete comments
  - Thread support
- **FavoriteItems Service** - User favorites
  - List, Add, Remove favorite items
  - Check if item is favorite

#### Versioning & History (1)
- **HistorySnapshots Service** - Report versioning
  - List, Get, Create, Update, Delete snapshots
  - Delete all snapshots
  - Point-in-time report data

#### Power BI & Modern Reports (3)
- **PowerBIReports Service** - Power BI integration
  - Full CRUD operations
  - Content upload/download
- **MobileReports Service** - Mobile reports (legacy)
  - Full CRUD operations
  - Content management
- **ExcelWorkbooks Service** - Excel workbooks
  - Full CRUD operations
  - Content management

#### Advanced Features (1)
- **DataModel Service** - Data model operations
  - Data model parameters
  - Data model roles (row-level security)

#### System & Administration (2)
- **System Service** - System administration
  - Get system info
  - Manage system properties
- **Session Service** - Session management
  - Create, Get, Delete sessions

#### Enhanced Report Operations
- **Report Execution** - Render reports to formats
  - Render to PDF, Excel, Word, HTML, CSV, XML
  - Parameter support
  - Device info customization
- **Report Thumbnail** - Get report thumbnails
- **Report DataSources** - List and update report data sources
- **Report Datasets** - List report datasets
- **Report Resources** - List report resources

### Summary
- **Total Services:** 23 (up from 13)
- **API Coverage:** ~100% (up from 52%)
- **New Services:** 10
- **Enhanced Services:** 3 (Reports, DataSources, Subscriptions)

## [1.1.0] - 2025-11-07

### Added - Enterprise Features 🏢

#### Security & Permissions Management
- **Policies Service** - Complete RBAC implementation
  - Get/Set item policies
  - Inherit parent policies
  - Grant/Revoke access convenience methods
  - Get effective policies
- **AllowedActions Service** - Permission checking
  - Get all allowed actions for current user
  - Convenience methods: CanRead, CanUpdate, CanDelete, CanManageSecurity
  - Permission validation helpers

#### Format Discovery
- **Extensions Service** - Discover available formats
  - List rendering extensions (PDF, Excel, Word, etc.)
  - List delivery extensions (Email, FileShare, etc.)
  - List data processing extensions
  - Check format/method availability

#### Enhanced Operations
- **DataSources** - Connection testing and credential management
  - TestConnection method for validation
  - SetCredentials for secure credential management
- **Subscriptions** - Advanced management
  - Update existing subscriptions
  - Execute subscription immediately
  - Enable/Disable subscriptions

#### Documentation & Examples
- ENTERPRISE_FEATURES.md - Comprehensive enterprise guide
- Enterprise example demonstrating all new features
- Updated API coverage analysis (52% coverage)

### Changed
- Enhanced error handling for enterprise scenarios
- Improved documentation with enterprise use cases
- Updated roadmap to reflect completed features

## [1.0.0] - 2025-11-07

### Added
- Initial release of SSRS Go SDK
- Core client with configurable options
- Support for multiple authentication methods:
  - Basic authentication
  - Bearer token authentication
  - NTLM authentication (Windows-integrated) using [Azure/go-ntlmssp](https://github.com/Azure/go-ntlmssp)
    - `WithNTLMAuth` for standard NTLM authentication
    - `WithNTLMAuthAndTransport` for custom transport configuration (proxy, TLS, etc.)
  - Forms authentication with automatic session management
- Comprehensive service implementations:
  - CatalogItems - Browse and manage catalog hierarchy
  - Reports - Get metadata, manage parameters, download definitions
  - Folders - Folder-specific operations
  - Subscriptions - Create and manage report subscriptions
  - DataSources - Manage data source connections
  - Datasets - Dataset operations
  - CacheRefreshPlans - Cache refresh plan management
  - KPIs - Key Performance Indicator operations
  - LinkedReports - Linked report management
  - Resources - Resource file management
- OData-compliant API interactions
- Comprehensive examples for all major features
- Unit tests with HTTP mocking
- Full documentation and README

### API Coverage
- Implements 10 core SSRS REST API resources (~40% of full API)
- See [API_COVERAGE_ANALYSIS.md](./API_COVERAGE_ANALYSIS.md) for detailed comparison
- See [ROADMAP.md](./ROADMAP.md) for planned features

### Dependencies
- github.com/Azure/go-ntlmssp v0.0.0-20221128193559-754e69321358
- golang.org/x/crypto v0.43.0

### Documentation
- README.md - Main documentation
- API_COVERAGE_ANALYSIS.md - Comparison with official SSRS REST API
- ROADMAP.md - Development roadmap and planned features
- NTLM_IMPLEMENTATION.md - Detailed NTLM authentication guide
- QUICK_REFERENCE.md - Quick reference for common operations
- Examples with README files

