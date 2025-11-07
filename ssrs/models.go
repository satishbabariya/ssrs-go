package ssrs

import (
	"encoding/base64"
	"time"
)

// CatalogItem represents a single item in the SSRS catalog.
type CatalogItem struct {
	ID           string    `json:"Id"`
	Name         string    `json:"Name"`
	Path         string    `json:"Path"`
	Type         string    `json:"Type"`
	Description  string    `json:"Description"`
	Hidden       bool      `json:"Hidden"`
	ModifiedBy   string    `json:"ModifiedBy"`
	ModifiedDate time.Time `json:"ModifiedDate"`
	Size         int64     `json:"Size"`
	ContentType  string    `json:"ContentType"`
}

// CatalogItemCreateRequest describes the payload for creating new catalog items (folders, reports, resources).
type CatalogItemCreateRequest struct {
	Name        string `json:"Name"`
	Path        string `json:"Path"`
	ItemType    string `json:"ItemType"`
	Description string `json:"Description,omitempty"`
	ParentPath  string `json:"ParentPath"`
	Content     []byte `json:"Content,omitempty"`
	Overwrite   bool   `json:"Overwrite,omitempty"`
	ContentType string `json:"ContentType,omitempty"`
}

// CatalogItemUpdateRequest describes update operations on catalog metadata.
type CatalogItemUpdateRequest struct {
	Description string `json:"Description,omitempty"`
	Hidden      *bool  `json:"Hidden,omitempty"`
}

// ReportParameter describes a parameter exposed by a report definition.
type ReportParameter struct {
	Name          string   `json:"Name"`
	Type          string   `json:"Type"`
	Nullable      bool     `json:"Nullable"`
	AllowBlank    bool     `json:"AllowBlank"`
	MultiValue    bool     `json:"MultiValue"`
	Prompt        string   `json:"Prompt"`
	PromptUser    bool     `json:"PromptUser"`
	DefaultValues []string `json:"DefaultValues"`
	ValidValues   []string `json:"ValidValues"`
	Dependency    []string `json:"Dependency"`
	State         string   `json:"State"`
	Visible       bool     `json:"Visible"`
}

// ReportParameterValue represents a report parameter value payload when updating parameters.
type ReportParameterValue struct {
	Name            string   `json:"Name"`
	Value           string   `json:"Value,omitempty"`
	Values          []string `json:"Values,omitempty"`
	UseDefaultValue bool     `json:"UseDefaultValue,omitempty"`
}

// Subscription represents a report subscription definition.
type Subscription struct {
	ID                  string    `json:"Id"`
	ReportID            string    `json:"ReportId"`
	Report              string    `json:"Report"`
	Path                string    `json:"Path"`
	Description         string    `json:"Description"`
	IsDataDriven        bool      `json:"IsDataDriven"`
	EventType           string    `json:"EventType"`
	ScheduleDescription string    `json:"ScheduleDescription"`
	LastStatus          string    `json:"LastStatus"`
	LastRun             time.Time `json:"LastRun"`
	Owner               string    `json:"Owner"`
}

// SubscriptionCreateRequest captures parameters for creating a new subscription.
type SubscriptionCreateRequest struct {
	ReportID          string              `json:"ReportId"`
	Description       string              `json:"Description"`
	EventType         string              `json:"EventType"`
	ScheduleID        string              `json:"ScheduleId,omitempty"`
	ExtensionSettings map[string]any      `json:"ExtensionSettings"`
	Parameters        map[string][]string `json:"Parameters,omitempty"`
}

// ODataList represents a generic OData paged collection.
type ODataList[T any] struct {
	Value    []T    `json:"value"`
	Count    *int   `json:"@odata.count,omitempty"`
	NextLink string `json:"@odata.nextLink,omitempty"`
}

func (r CatalogItemCreateRequest) toAPI() map[string]any {
	body := map[string]any{
		"Name":       r.Name,
		"ItemType":   r.ItemType,
		"ParentPath": r.ParentPath,
	}

	if r.Path != "" {
		body["Path"] = r.Path
	}

	if r.Description != "" {
		body["Description"] = r.Description
	}
	if r.ContentType != "" {
		body["ContentType"] = r.ContentType
	}
	if r.Overwrite {
		body["Overwrite"] = r.Overwrite
	}
	if len(r.Content) > 0 {
		body["Content"] = base64.StdEncoding.EncodeToString(r.Content)
	}

	return body
}
