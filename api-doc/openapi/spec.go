package openapi

import "github.com/aarioai/aago-tool/api-doc/scan"

// Meta is OpenAPI info / server metadata.
type Meta struct {
	Title     string
	Version   string
	ServerURL string
}

// Document is OpenAPI 3.0.
type Document struct {
	OpenAPI    string              `json:"openapi" yaml:"openapi"`
	Info       Info                `json:"info" yaml:"info"`
	Servers    []Server            `json:"servers,omitempty" yaml:"servers,omitempty"`
	Tags       []Tag               `json:"tags,omitempty" yaml:"tags,omitempty"`
	Paths      map[string]PathItem `json:"paths" yaml:"paths"`
	Components *Components         `json:"components,omitempty" yaml:"components,omitempty"`
}

type Info struct {
	Title       string `json:"title" yaml:"title"`
	Description string `json:"description,omitempty" yaml:"description,omitempty"`
	Version     string `json:"version" yaml:"version"`
}

type Server struct {
	URL         string `json:"url" yaml:"url"`
	Description string `json:"description,omitempty" yaml:"description,omitempty"`
}

type Tag struct {
	Name        string `json:"name" yaml:"name"`
	Description string `json:"description,omitempty" yaml:"description,omitempty"`
}

type PathItem struct {
	Get     *Operation `json:"get,omitempty" yaml:"get,omitempty"`
	Post    *Operation `json:"post,omitempty" yaml:"post,omitempty"`
	Put     *Operation `json:"put,omitempty" yaml:"put,omitempty"`
	Patch   *Operation `json:"patch,omitempty" yaml:"patch,omitempty"`
	Delete  *Operation `json:"delete,omitempty" yaml:"delete,omitempty"`
	Head    *Operation `json:"head,omitempty" yaml:"head,omitempty"`
	Options *Operation `json:"options,omitempty" yaml:"options,omitempty"`
	Trace   *Operation `json:"trace,omitempty" yaml:"trace,omitempty"`
}

type Operation struct {
	Tags        []string              `json:"tags,omitempty" yaml:"tags,omitempty"`
	Summary     string                `json:"summary,omitempty" yaml:"summary,omitempty"`
	Description string                `json:"description,omitempty" yaml:"description,omitempty"`
	OperationID string                `json:"operationId,omitempty" yaml:"operationId,omitempty"`
	Parameters  []Parameter           `json:"parameters,omitempty" yaml:"parameters,omitempty"`
	RequestBody *RequestBody          `json:"requestBody,omitempty" yaml:"requestBody,omitempty"`
	Responses   map[string]Response   `json:"responses" yaml:"responses"`
	Security    []map[string][]string `json:"security,omitempty" yaml:"security,omitempty"`
}

type Parameter struct {
	Name        string  `json:"name" yaml:"name"`
	In          string  `json:"in" yaml:"in"`
	Description string  `json:"description,omitempty" yaml:"description,omitempty"`
	Required    bool    `json:"required,omitempty" yaml:"required,omitempty"`
	Schema      *Schema `json:"schema,omitempty" yaml:"schema,omitempty"`
}

type RequestBody struct {
	Description string               `json:"description,omitempty" yaml:"description,omitempty"`
	Required    bool                 `json:"required,omitempty" yaml:"required,omitempty"`
	Content     map[string]MediaType `json:"content" yaml:"content"`
}

type MediaType struct {
	Schema *Schema `json:"schema,omitempty" yaml:"schema,omitempty"`
}

type Response struct {
	Description string               `json:"description" yaml:"description"`
	Content     map[string]MediaType `json:"content,omitempty" yaml:"content,omitempty"`
}

type Schema struct {
	Type       string             `json:"type,omitempty" yaml:"type,omitempty"`
	Format     string             `json:"format,omitempty" yaml:"format,omitempty"`
	Pattern    string             `json:"pattern,omitempty" yaml:"pattern,omitempty"`
	Properties map[string]*Schema `json:"properties,omitempty" yaml:"properties,omitempty"`
	Required   []string           `json:"required,omitempty" yaml:"required,omitempty"`
	Items      *Schema            `json:"items,omitempty" yaml:"items,omitempty"`
}

type Components struct {
	Schemas         map[string]*Schema         `json:"schemas,omitempty" yaml:"schemas,omitempty"`
	SecuritySchemes map[string]*SecurityScheme `json:"securitySchemes,omitempty" yaml:"securitySchemes,omitempty"`
}

type SecurityScheme struct {
	Type         string `json:"type" yaml:"type"`
	Scheme       string `json:"scheme,omitempty" yaml:"scheme,omitempty"`
	BearerFormat string `json:"bearerFormat,omitempty" yaml:"bearerFormat,omitempty"`
	Description  string `json:"description,omitempty" yaml:"description,omitempty"`
}

// FromRoutes builds an OpenAPI 3 document from scanned routes.
func FromRoutes(routes []scan.Route, meta Meta) *Document {
	doc := &Document{
		OpenAPI: "3.0.3",
		Info: Info{
			Title:       meta.Title,
			Version:     meta.Version,
			Description: "Generated from aago httpsvr router + controller sources.",
		},
		Servers: []Server{{URL: meta.ServerURL}},
		Paths:   map[string]PathItem{},
		Components: &Components{
			Schemas: map[string]*Schema{
				"AaGoResponse": {
					Type: "object",
					Properties: map[string]*Schema{
						"code": {Type: "integer", Format: "int32"},
						"msg":  {Type: "string"},
						"data": {Type: "object"},
					},
					Required: []string{"code", "msg"},
				},
			},
			SecuritySchemes: map[string]*SecurityScheme{
				"bearerAuth": {
					Type:         "http",
					Scheme:       "bearer",
					BearerFormat: "JWT",
					Description:  "Authorization: Bearer <token>",
				},
			},
		},
	}

	tagSet := map[string]struct{}{}
	needAuth := false

	for _, r := range routes {
		for _, t := range r.Tags {
			tagSet[t] = struct{}{}
		}
		op := operationFromRoute(r)
		if r.Auth {
			needAuth = true
			op.Security = []map[string][]string{{"bearerAuth": {}}}
		}
		item := doc.Paths[r.Path]
		setOperation(&item, r.Method, op)
		doc.Paths[r.Path] = item
	}

	for t := range tagSet {
		doc.Tags = append(doc.Tags, Tag{Name: t})
	}
	if !needAuth {
		doc.Components.SecuritySchemes = nil
	}
	return doc
}

func operationFromRoute(r scan.Route) *Operation {
	op := &Operation{
		Tags:        r.Tags,
		Summary:     r.Summary,
		Description: r.Description, // only controller "description:" line; empty → omitted
		OperationID: r.OperationID,
		Responses: map[string]Response{
			"200": {
				Description: "OK",
				Content: map[string]MediaType{
					"application/json": {Schema: &Schema{Type: "object"}},
				},
			},
		},
	}

	var bodyProps map[string]*Schema
	var bodyRequired []string
	bodyAnyRequired := false

	for _, p := range r.Params {
		switch p.In {
		case "path", "query":
			op.Parameters = append(op.Parameters, Parameter{
				Name:        p.Name,
				In:          p.In,
				Description: p.Description,
				Required:    p.Required || p.In == "path",
				Schema:      schemaFromParam(p),
			})
		case "body":
			if bodyProps == nil {
				bodyProps = map[string]*Schema{}
			}
			bodyProps[p.Name] = schemaFromParam(p)
			if p.Required {
				bodyRequired = append(bodyRequired, p.Name)
				bodyAnyRequired = true
			}
		}
	}

	if len(bodyProps) > 0 {
		op.RequestBody = &RequestBody{
			Required: bodyAnyRequired,
			Content: map[string]MediaType{
				"application/json": {
					Schema: &Schema{
						Type:       "object",
						Properties: bodyProps,
						Required:   bodyRequired,
					},
				},
			},
		}
	}
	return op
}

func schemaFromParam(p scan.Param) *Schema {
	s := &Schema{Type: p.Type, Format: p.Format, Pattern: p.Pattern}
	if p.Type == "array" {
		item := p.ItemType
		if item == "" {
			item = "string"
		}
		s.Items = &Schema{Type: item}
	}
	return s
}

func setOperation(item *PathItem, method string, op *Operation) {
	switch method {
	case "GET":
		item.Get = op
	case "POST":
		item.Post = op
	case "PUT":
		item.Put = op
	case "PATCH":
		item.Patch = op
	case "DELETE":
		item.Delete = op
	case "HEAD":
		item.Head = op
	case "OPTIONS":
		item.Options = op
	case "TRACE":
		item.Trace = op
	case "ANY":
		// represent as get+post for visibility
		if item.Get == nil {
			item.Get = op
		}
	}
}
