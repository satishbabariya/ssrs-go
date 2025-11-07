package ssrs

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"
)

const defaultAPIVersion = "v2.0"

// ClientOption configures a Client during construction.
type ClientOption func(*Client) error

// Client provides programmatic access to the SQL Server Reporting Services REST API.
type Client struct {
	baseURL    *url.URL
	apiVersion string
	httpClient *http.Client
	auth       authenticator

	// Core Services
	CatalogItems      *CatalogItemsService
	Reports           *ReportsService
	Folders           *FoldersService
	Subscriptions     *SubscriptionsService
	DataSources       *DataSourcesService
	Datasets          *DatasetsService
	CacheRefreshPlans *CacheRefreshPlansService
	KPIs              *KPIsService
	LinkedReports     *LinkedReportsService
	Resources         *ResourcesService

	// Enterprise Services
	Policies       *PoliciesService
	AllowedActions *AllowedActionsService
	Extensions     *ExtensionsService

	// User & Collaboration Services
	Me            *MeService
	Comments      *CommentsService
	FavoriteItems *FavoriteItemsService

	// Versioning & History
	HistorySnapshots *HistorySnapshotsService

	// Power BI & Modern Reports
	PowerBIReports *PowerBIReportsService
	MobileReports  *MobileReportsService
	ExcelWorkbooks *ExcelWorkbooksService

	// Advanced Features
	DataModel  *DataModelService
	Properties *PropertiesService

	// System & Administration
	System  *SystemService
	Session *SessionService
}

// NewClient constructs a Client with the given Report Server base URL and options.
func NewClient(baseURL string, opts ...ClientOption) (*Client, error) {
	if baseURL == "" {
		return nil, fmt.Errorf("baseURL is required")
	}

	parsed, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("parse baseURL: %w", err)
	}
	if parsed.Scheme == "" {
		parsed.Scheme = "https"
	}

	c := &Client{
		baseURL:    parsed,
		apiVersion: defaultAPIVersion,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}

	for _, opt := range opts {
		if err := opt(c); err != nil {
			return nil, err
		}
	}

	// Initialize core services
	c.CatalogItems = &CatalogItemsService{client: c}
	c.Reports = &ReportsService{client: c}
	c.Folders = &FoldersService{client: c}
	c.Subscriptions = &SubscriptionsService{client: c}
	c.DataSources = &DataSourcesService{client: c}
	c.Datasets = &DatasetsService{client: c}
	c.CacheRefreshPlans = &CacheRefreshPlansService{client: c}
	c.KPIs = &KPIsService{client: c}
	c.LinkedReports = &LinkedReportsService{client: c}
	c.Resources = &ResourcesService{client: c}

	// Initialize enterprise services
	c.Policies = &PoliciesService{client: c}
	c.AllowedActions = &AllowedActionsService{client: c}
	c.Extensions = &ExtensionsService{client: c}

	// Initialize user & collaboration services
	c.Me = &MeService{client: c}
	c.Comments = &CommentsService{client: c}
	c.FavoriteItems = &FavoriteItemsService{client: c}

	// Initialize versioning & history
	c.HistorySnapshots = &HistorySnapshotsService{client: c}

	// Initialize Power BI & modern reports
	c.PowerBIReports = &PowerBIReportsService{client: c}
	c.MobileReports = &MobileReportsService{client: c}
	c.ExcelWorkbooks = &ExcelWorkbooksService{client: c}

	// Initialize advanced features
	c.DataModel = &DataModelService{client: c}
	c.Properties = &PropertiesService{client: c}

	// Initialize system & administration
	c.System = &SystemService{client: c}
	c.Session = &SessionService{client: c}

	return c, nil
}

// WithHTTPClient overrides the default HTTP client used for API requests.
func WithHTTPClient(httpClient *http.Client) ClientOption {
	return func(c *Client) error {
		if httpClient == nil {
			return fmt.Errorf("httpClient cannot be nil")
		}
		c.httpClient = httpClient
		return nil
	}
}

// WithAPIVersion overrides the default API version.
func WithAPIVersion(version string) ClientOption {
	return func(c *Client) error {
		if strings.TrimSpace(version) == "" {
			return fmt.Errorf("version cannot be empty")
		}
		c.apiVersion = version
		return nil
	}
}

// WithAuthenticator configures a custom authenticator implementation.
func WithAuthenticator(auth authenticator) ClientOption {
	return func(c *Client) error {
		if auth == nil {
			return fmt.Errorf("authenticator cannot be nil")
		}
		c.auth = auth
		return nil
	}
}

func (c *Client) ensureAuthenticator() error {
	if c.auth == nil {
		return fmt.Errorf("no authenticator configured")
	}
	return nil
}

func (c *Client) buildAPIPath(segments ...string) (string, error) {
	combined := []string{"", "reports", "api", c.apiVersion}
	for _, segment := range segments {
		clean := strings.Trim(segment, "/")
		if clean != "" {
			combined = append(combined, clean)
		}
	}
	return path.Join(combined...), nil
}

func (c *Client) newRequest(ctx context.Context, method string, segments []string, query url.Values, body any) (*http.Request, error) {
	if err := c.ensureAuthenticator(); err != nil {
		return nil, err
	}

	apiPath, err := c.buildAPIPath(segments...)
	if err != nil {
		return nil, err
	}

	u := *c.baseURL
	u.Path = apiPath
	if len(query) > 0 {
		u.RawQuery = query.Encode()
	}

	var reader io.ReadCloser

	switch v := body.(type) {
	case nil:
	case io.ReadCloser:
		reader = v
	default:
		buf := &bytes.Buffer{}
		if err := json.NewEncoder(buf).Encode(v); err != nil {
			return nil, fmt.Errorf("encode request body: %w", err)
		}
		reader = io.NopCloser(buf)
	}

	req, err := http.NewRequestWithContext(ctx, method, u.String(), reader)
	if err != nil {
		return nil, err
	}

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")

	if err := c.auth.authenticate(req); err != nil {
		return nil, err
	}

	return req, nil
}

func (c *Client) do(req *http.Request, v any) error {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if err := checkResponse(resp); err != nil {
		return err
	}

	if v == nil {
		io.Copy(io.Discard, resp.Body)
		return nil
	}

	if w, ok := v.(io.Writer); ok {
		_, err = io.Copy(w, resp.Body)
		return err
	}

	return json.NewDecoder(resp.Body).Decode(v)
}

func checkResponse(resp *http.Response) error {
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}

	apiErr := &APIError{StatusCode: resp.StatusCode}
	data, err := io.ReadAll(resp.Body)
	if err == nil && len(data) > 0 {
		if json.Unmarshal(data, apiErr) != nil {
			apiErr.Message = strings.TrimSpace(string(data))
		}
	}
	if apiErr.Message == "" {
		apiErr.Message = resp.Status
	}
	return apiErr
}

// APIError represents an error returned by the SSRS REST API.
type APIError struct {
	StatusCode int    `json:"statusCode"`
	Message    string `json:"message"`
}

func (e *APIError) Error() string {
	return fmt.Sprintf("ssrs api error: status=%d message=%s", e.StatusCode, e.Message)
}
