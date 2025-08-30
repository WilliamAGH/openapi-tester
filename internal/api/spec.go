package api

import (
	"encoding/json"
	"fmt"
)

// OpenAPISpec represents a parsed OpenAPI specification
type OpenAPISpec struct {
	OpenAPI    string              `json:"openapi"`
	Info       Info                `json:"info"`
	Paths      map[string]PathItem `json:"paths"`
	Components Components          `json:"components,omitempty"`
	Tags       []Tag               `json:"tags,omitempty"`
}

// Info represents the info section of an OpenAPI spec
type Info struct {
	Title   string `json:"title"`
	Version string `json:"version"`
}

// PathItem represents a path item in the OpenAPI spec
type PathItem struct {
	Get    *Operation `json:"get,omitempty"`
	Post   *Operation `json:"post,omitempty"`
	Put    *Operation `json:"put,omitempty"`
	Delete *Operation `json:"delete,omitempty"`
	Patch  *Operation `json:"patch,omitempty"`
}

// Operation represents an operation in the OpenAPI spec
type Operation struct {
	OperationID string              `json:"operationId,omitempty"`
	Summary     string              `json:"summary,omitempty"`
	Description string              `json:"description,omitempty"`
	Tags        []string            `json:"tags,omitempty"`
	Parameters  []Parameter         `json:"parameters,omitempty"`
	RequestBody *RequestBody        `json:"requestBody,omitempty"`
	Responses   map[string]Response `json:"responses,omitempty"`
}

// Parameter represents a parameter in the OpenAPI spec
type Parameter struct {
	Name        string      `json:"name"`
	In          string      `json:"in"`
	Description string      `json:"description,omitempty"`
	Required    bool        `json:"required,omitempty"`
	Schema      Schema      `json:"schema,omitempty"`
	Example     interface{} `json:"example,omitempty"`
}

// RequestBody represents a request body in the OpenAPI spec
type RequestBody struct {
	Description string               `json:"description,omitempty"`
	Required    bool                 `json:"required,omitempty"`
	Content     map[string]MediaType `json:"content,omitempty"`
}

// MediaType represents a media type in the OpenAPI spec
type MediaType struct {
	Schema Schema `json:"schema,omitempty"`
}

// Response represents a response in the OpenAPI spec
type Response struct {
	Description string               `json:"description,omitempty"`
	Content     map[string]MediaType `json:"content,omitempty"`
}

// Schema represents a schema in the OpenAPI spec
type Schema struct {
	Type       string            `json:"type,omitempty"`
	Format     string            `json:"format,omitempty"`
	Example    interface{}       `json:"example,omitempty"`
	Default    interface{}       `json:"default,omitempty"`
	Properties map[string]Schema `json:"properties,omitempty"`
	Items      *Schema           `json:"items,omitempty"`
	Ref        string            `json:"$ref,omitempty"`
}

// Components represents the components section of an OpenAPI spec
type Components struct {
	Schemas map[string]Schema `json:"schemas,omitempty"`
}

// Tag represents a tag in the OpenAPI spec
type Tag struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

// Endpoint represents a parsed endpoint
type Endpoint struct {
	Path        string
	Method      string
	OperationID string
	Summary     string
	Description string
	Tags        []string
	Parameters  []Parameter
}

// ParseOpenAPISpec parses the OpenAPI specification from JSON bytes
func ParseOpenAPISpec(data []byte) (*OpenAPISpec, error) {
	var spec OpenAPISpec
	if err := json.Unmarshal(data, &spec); err != nil {
		return nil, fmt.Errorf("failed to parse OpenAPI spec: %w", err)
	}

	return &spec, nil
}

// ExtractEndpoints extracts all endpoints from the OpenAPI specification
func (spec *OpenAPISpec) ExtractEndpoints() []Endpoint {
	var endpoints []Endpoint

	for path, pathItem := range spec.Paths {
		if pathItem.Get != nil {
			endpoints = append(endpoints, Endpoint{
				Path:        path,
				Method:      "GET",
				OperationID: pathItem.Get.OperationID,
				Summary:     pathItem.Get.Summary,
				Description: pathItem.Get.Description,
				Tags:        pathItem.Get.Tags,
				Parameters:  pathItem.Get.Parameters,
			})
		}
		if pathItem.Post != nil {
			endpoints = append(endpoints, Endpoint{
				Path:        path,
				Method:      "POST",
				OperationID: pathItem.Post.OperationID,
				Summary:     pathItem.Post.Summary,
				Description: pathItem.Post.Description,
				Tags:        pathItem.Post.Tags,
				Parameters:  pathItem.Post.Parameters,
			})
		}
		if pathItem.Put != nil {
			endpoints = append(endpoints, Endpoint{
				Path:        path,
				Method:      "PUT",
				OperationID: pathItem.Put.OperationID,
				Summary:     pathItem.Put.Summary,
				Description: pathItem.Put.Description,
				Tags:        pathItem.Put.Tags,
				Parameters:  pathItem.Put.Parameters,
			})
		}
		if pathItem.Delete != nil {
			endpoints = append(endpoints, Endpoint{
				Path:        path,
				Method:      "DELETE",
				OperationID: pathItem.Delete.OperationID,
				Summary:     pathItem.Delete.Summary,
				Description: pathItem.Delete.Description,
				Tags:        pathItem.Delete.Tags,
				Parameters:  pathItem.Delete.Parameters,
			})
		}
		if pathItem.Patch != nil {
			endpoints = append(endpoints, Endpoint{
				Path:        path,
				Method:      "PATCH",
				OperationID: pathItem.Patch.OperationID,
				Summary:     pathItem.Patch.Summary,
				Description: pathItem.Patch.Description,
				Tags:        pathItem.Patch.Tags,
				Parameters:  pathItem.Patch.Parameters,
			})
		}
	}

	return endpoints
}

// GroupEndpointsByTags groups endpoints by their tags
func (spec *OpenAPISpec) GroupEndpointsByTags() map[string][]Endpoint {
	endpoints := spec.ExtractEndpoints()
	groups := make(map[string][]Endpoint)

	for _, endpoint := range endpoints {
		if len(endpoint.Tags) == 0 {
			// If no tags, put in "untagged" group
			groups["untagged"] = append(groups["untagged"], endpoint)
		} else {
			// Use first tag as group name
			tag := endpoint.Tags[0]
			groups[tag] = append(groups[tag], endpoint)
		}
	}

	return groups
}
