package openapi

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"

	"gopkg.in/yaml.v3"
)

// OpenAPI v3 specification structures
type OpenAPISpec struct {
	OpenAPI      string                `json:"openapi"`
	Info         Info                  `json:"info"`
	Servers      []Server              `json:"servers,omitempty"`
	Paths        map[string]PathItem   `json:"paths"`
	Components   *Components           `json:"components,omitempty"`
	Security     []SecurityRequirement `json:"security,omitempty"`
	Tags         []Tag                 `json:"tags,omitempty"`
	ExternalDocs *ExternalDocs         `json:"externalDocs,omitempty"`
}

type Info struct {
	Title          string   `json:"title"`
	Description    string   `json:"description,omitempty"`
	TermsOfService string   `json:"termsOfService,omitempty"`
	Contact        *Contact `json:"contact,omitempty"`
	License        *License `json:"license,omitempty"`
	Version        string   `json:"version"`
}

type Contact struct {
	Name  string `json:"name,omitempty"`
	URL   string `json:"url,omitempty"`
	Email string `json:"email,omitempty"`
}

type License struct {
	Name string `json:"name"`
	URL  string `json:"url,omitempty"`
}

type Server struct {
	URL         string                    `json:"url"`
	Description string                    `json:"description,omitempty"`
	Variables   map[string]ServerVariable `json:"variables,omitempty"`
}

type ServerVariable struct {
	Enum        []string `json:"enum,omitempty"`
	Default     string   `json:"default"`
	Description string   `json:"description,omitempty"`
}

type PathItem struct {
	Summary     string      `json:"summary,omitempty"`
	Description string      `json:"description,omitempty"`
	Get         *Operation  `json:"get,omitempty"`
	Put         *Operation  `json:"put,omitempty"`
	Post        *Operation  `json:"post,omitempty"`
	Delete      *Operation  `json:"delete,omitempty"`
	Options     *Operation  `json:"options,omitempty"`
	Head        *Operation  `json:"head,omitempty"`
	Patch       *Operation  `json:"patch,omitempty"`
	Trace       *Operation  `json:"trace,omitempty"`
	Parameters  []Parameter `json:"parameters,omitempty"`
}

type Operation struct {
	Tags         []string              `json:"tags,omitempty"`
	Summary      string                `json:"summary,omitempty"`
	Description  string                `json:"description,omitempty"`
	ExternalDocs *ExternalDocs         `json:"externalDocs,omitempty"`
	OperationID  string                `json:"operationId,omitempty"`
	Parameters   []Parameter           `json:"parameters,omitempty"`
	RequestBody  *RequestBody          `json:"requestBody,omitempty"`
	Responses    map[string]Response   `json:"responses"`
	Callbacks    map[string]Callback   `json:"callbacks,omitempty"`
	Deprecated   bool                  `json:"deprecated,omitempty"`
	Security     []SecurityRequirement `json:"security,omitempty"`
	Servers      []Server              `json:"servers,omitempty"`
}

type Parameter struct {
	Name            string               `json:"name"`
	In              string               `json:"in"`
	Description     string               `json:"description,omitempty"`
	Required        bool                 `json:"required,omitempty"`
	Deprecated      bool                 `json:"deprecated,omitempty"`
	AllowEmptyValue bool                 `json:"allowEmptyValue,omitempty"`
	Style           string               `json:"style,omitempty"`
	Explode         bool                 `json:"explode,omitempty"`
	AllowReserved   bool                 `json:"allowReserved,omitempty"`
	Schema          *Schema              `json:"schema,omitempty"`
	Example         interface{}          `json:"example,omitempty"`
	Examples        map[string]Example   `json:"examples,omitempty"`
	Content         map[string]MediaType `json:"content,omitempty"`
}

type RequestBody struct {
	Description string               `json:"description,omitempty"`
	Content     map[string]MediaType `json:"content"`
	Required    bool                 `json:"required,omitempty"`
}

type Response struct {
	Description string               `json:"description"`
	Headers     map[string]Header    `json:"headers,omitempty"`
	Content     map[string]MediaType `json:"content,omitempty"`
	Links       map[string]Link      `json:"links,omitempty"`
}

type MediaType struct {
	Schema   *Schema             `json:"schema,omitempty"`
	Example  interface{}         `json:"example,omitempty"`
	Examples map[string]Example  `json:"examples,omitempty"`
	Encoding map[string]Encoding `json:"encoding,omitempty"`
}

type Schema struct {
	Type                 string             `json:"type,omitempty"`
	AllOf                []*Schema          `json:"allOf,omitempty"`
	OneOf                []*Schema          `json:"oneOf,omitempty"`
	AnyOf                []*Schema          `json:"anyOf,omitempty"`
	Not                  *Schema            `json:"not,omitempty"`
	Items                *Schema            `json:"items,omitempty"`
	Properties           map[string]*Schema `json:"properties,omitempty"`
	AdditionalProperties interface{}        `json:"additionalProperties,omitempty"`
	Description          string             `json:"description,omitempty"`
	Format               string             `json:"format,omitempty"`
	Default              interface{}        `json:"default,omitempty"`
	Title                string             `json:"title,omitempty"`
	MultipleOf           float64            `json:"multipleOf,omitempty"`
	Maximum              float64            `json:"maximum,omitempty"`
	ExclusiveMaximum     bool               `json:"exclusiveMaximum,omitempty"`
	Minimum              float64            `json:"minimum,omitempty"`
	ExclusiveMinimum     bool               `json:"exclusiveMinimum,omitempty"`
	MaxLength            int                `json:"maxLength,omitempty"`
	MinLength            int                `json:"minLength,omitempty"`
	Pattern              string             `json:"pattern,omitempty"`
	MaxItems             int                `json:"maxItems,omitempty"`
	MinItems             int                `json:"minItems,omitempty"`
	UniqueItems          bool               `json:"uniqueItems,omitempty"`
	MaxProperties        int                `json:"maxProperties,omitempty"`
	MinProperties        int                `json:"minProperties,omitempty"`
	Required             []string           `json:"required,omitempty"`
	Enum                 []interface{}      `json:"enum,omitempty"`
	Example              interface{}        `json:"example,omitempty"`
	Nullable             bool               `json:"nullable,omitempty"`
	ReadOnly             bool               `json:"readOnly,omitempty"`
	WriteOnly            bool               `json:"writeOnly,omitempty"`
	XML                  *XML               `json:"xml,omitempty"`
	ExternalDocs         *ExternalDocs      `json:"externalDocs,omitempty"`
	Deprecated           bool               `json:"deprecated,omitempty"`
	Discriminator        *Discriminator     `json:"discriminator,omitempty"`
	Ref                  string             `json:"$ref,omitempty"`
}

type Components struct {
	Schemas         map[string]*Schema        `json:"schemas,omitempty"`
	Responses       map[string]Response       `json:"responses,omitempty"`
	Parameters      map[string]Parameter      `json:"parameters,omitempty"`
	Examples        map[string]Example        `json:"examples,omitempty"`
	RequestBodies   map[string]RequestBody    `json:"requestBodies,omitempty"`
	Headers         map[string]Header         `json:"headers,omitempty"`
	SecuritySchemes map[string]SecurityScheme `json:"securitySchemes,omitempty"`
	Links           map[string]Link           `json:"links,omitempty"`
	Callbacks       map[string]Callback       `json:"callbacks,omitempty"`
}

type SecurityScheme struct {
	Type             string      `json:"type"`
	Description      string      `json:"description,omitempty"`
	Name             string      `json:"name,omitempty"`
	In               string      `json:"in,omitempty"`
	Scheme           string      `json:"scheme,omitempty"`
	BearerFormat     string      `json:"bearerFormat,omitempty"`
	Flows            *OAuthFlows `json:"flows,omitempty"`
	OpenIDConnectURL string      `json:"openIdConnectUrl,omitempty"`
}

type OAuthFlows struct {
	Implicit          *OAuthFlow `json:"implicit,omitempty"`
	Password          *OAuthFlow `json:"password,omitempty"`
	ClientCredentials *OAuthFlow `json:"clientCredentials,omitempty"`
	AuthorizationCode *OAuthFlow `json:"authorizationCode,omitempty"`
}

type OAuthFlow struct {
	AuthorizationURL string            `json:"authorizationUrl,omitempty"`
	TokenURL         string            `json:"tokenUrl,omitempty"`
	RefreshURL       string            `json:"refreshUrl,omitempty"`
	Scopes           map[string]string `json:"scopes"`
}

type SecurityRequirement map[string][]string

type Tag struct {
	Name         string        `json:"name"`
	Description  string        `json:"description,omitempty"`
	ExternalDocs *ExternalDocs `json:"externalDocs,omitempty"`
}

type ExternalDocs struct {
	Description string `json:"description,omitempty"`
	URL         string `json:"url"`
}

type Header struct {
	Description     string               `json:"description,omitempty"`
	Required        bool                 `json:"required,omitempty"`
	Deprecated      bool                 `json:"deprecated,omitempty"`
	AllowEmptyValue bool                 `json:"allowEmptyValue,omitempty"`
	Style           string               `json:"style,omitempty"`
	Explode         bool                 `json:"explode,omitempty"`
	AllowReserved   bool                 `json:"allowReserved,omitempty"`
	Schema          *Schema              `json:"schema,omitempty"`
	Example         interface{}          `json:"example,omitempty"`
	Examples        map[string]Example   `json:"examples,omitempty"`
	Content         map[string]MediaType `json:"content,omitempty"`
}

type Example struct {
	Summary       string      `json:"summary,omitempty"`
	Description   string      `json:"description,omitempty"`
	Value         interface{} `json:"value,omitempty"`
	ExternalValue string      `json:"externalValue,omitempty"`
}

type Link struct {
	OperationRef string                 `json:"operationRef,omitempty"`
	OperationID  string                 `json:"operationId,omitempty"`
	Parameters   map[string]interface{} `json:"parameters,omitempty"`
	RequestBody  interface{}            `json:"requestBody,omitempty"`
	Description  string                 `json:"description,omitempty"`
	Server       *Server                `json:"server,omitempty"`
}

type Callback map[string]PathItem

type Encoding struct {
	ContentType   string            `json:"contentType,omitempty"`
	Headers       map[string]Header `json:"headers,omitempty"`
	Style         string            `json:"style,omitempty"`
	Explode       bool              `json:"explode,omitempty"`
	AllowReserved bool              `json:"allowReserved,omitempty"`
}

type XML struct {
	Name      string `json:"name,omitempty"`
	Namespace string `json:"namespace,omitempty"`
	Prefix    string `json:"prefix,omitempty"`
	Attribute bool   `json:"attribute,omitempty"`
	Wrapped   bool   `json:"wrapped,omitempty"`
}

type Discriminator struct {
	PropertyName string            `json:"propertyName"`
	Mapping      map[string]string `json:"mapping,omitempty"`
}

// Generator holds the OpenAPI generator configuration
type Generator struct {
	spec    *OpenAPISpec
	options *GeneratorOptions
}

// GeneratorOptions holds configuration options for the generator
type GeneratorOptions struct {
	Title       string
	Description string
	Version     string
	BasePath    string
	Host        string
	Schemes     []string
	Tags        []Tag
	Security    []SecurityRequirement
}

// NewGenerator creates a new OpenAPI generator instance
func NewGenerator(options *GeneratorOptions) *Generator {
	if options == nil {
		options = &GeneratorOptions{
			Title:       "GoLaravel API",
			Description: "API documentation for GoLaravel framework",
			Version:     "1.0.0",
			BasePath:    "/api/v1",
			Host:        "localhost:8080",
			Schemes:     []string{"http"},
		}
	}

	spec := &OpenAPISpec{
		OpenAPI: "3.0.3",
		Info: Info{
			Title:       options.Title,
			Description: options.Description,
			Version:     options.Version,
		},
		Paths: make(map[string]PathItem),
		Components: &Components{
			Schemas:         make(map[string]*Schema),
			Responses:       make(map[string]Response),
			Parameters:      make(map[string]Parameter),
			SecuritySchemes: make(map[string]SecurityScheme),
		},
		Tags:     options.Tags,
		Security: options.Security,
	}

	// Add default servers
	if options.Host != "" {
		servers := []Server{}
		for _, scheme := range options.Schemes {
			servers = append(servers, Server{
				URL:         fmt.Sprintf("%s://%s%s", scheme, options.Host, options.BasePath),
				Description: fmt.Sprintf("%s server", strings.Title(scheme)),
			})
		}
		spec.Servers = servers
	}

	// Add default security schemes
	if spec.Components.SecuritySchemes == nil {
		spec.Components.SecuritySchemes = make(map[string]SecurityScheme)
	}

	// Bearer token authentication
	spec.Components.SecuritySchemes["BearerAuth"] = SecurityScheme{
		Type:         "http",
		Scheme:       "bearer",
		BearerFormat: "JWT",
		Description:  "JWT Bearer token authentication",
	}

	// OAuth2 authentication
	spec.Components.SecuritySchemes["OAuth2"] = SecurityScheme{
		Type:        "oauth2",
		Description: "OAuth2 authentication",
		Flows: &OAuthFlows{
			AuthorizationCode: &OAuthFlow{
				AuthorizationURL: "/oauth/authorize",
				TokenURL:         "/oauth/token",
				Scopes: map[string]string{
					"read":  "Read access",
					"write": "Write access",
				},
			},
		},
	}

	// Add default responses
	spec.Components.Responses["BadRequest"] = Response{
		Description: "Bad Request",
		Content: map[string]MediaType{
			"application/json": {
				Schema: &Schema{
					Ref: "#/components/schemas/ErrorResponse",
				},
			},
		},
	}

	spec.Components.Responses["Unauthorized"] = Response{
		Description: "Unauthorized",
		Content: map[string]MediaType{
			"application/json": {
				Schema: &Schema{
					Ref: "#/components/schemas/ErrorResponse",
				},
			},
		},
	}

	spec.Components.Responses["Forbidden"] = Response{
		Description: "Forbidden",
		Content: map[string]MediaType{
			"application/json": {
				Schema: &Schema{
					Ref: "#/components/schemas/ErrorResponse",
				},
			},
		},
	}

	spec.Components.Responses["NotFound"] = Response{
		Description: "Not Found",
		Content: map[string]MediaType{
			"application/json": {
				Schema: &Schema{
					Ref: "#/components/schemas/ErrorResponse",
				},
			},
		},
	}

	spec.Components.Responses["InternalServerError"] = Response{
		Description: "Internal Server Error",
		Content: map[string]MediaType{
			"application/json": {
				Schema: &Schema{
					Ref: "#/components/schemas/ErrorResponse",
				},
			},
		},
	}

	// Add default schemas
	spec.Components.Schemas["ErrorResponse"] = &Schema{
		Type: "object",
		Properties: map[string]*Schema{
			"error": {
				Type:        "boolean",
				Example:     true,
				Description: "Indicates if an error occurred",
			},
			"message": {
				Type:        "string",
				Example:     "An error occurred",
				Description: "Error message",
			},
			"code": {
				Type:        "integer",
				Example:     400,
				Description: "HTTP status code",
			},
			"details": {
				Type:        "string",
				Example:     "Additional error details",
				Description: "Additional error details",
			},
		},
		Required: []string{"error", "message", "code"},
	}

	spec.Components.Schemas["SuccessResponse"] = &Schema{
		Type: "object",
		Properties: map[string]*Schema{
			"success": {
				Type:        "boolean",
				Example:     true,
				Description: "Indicates if the operation was successful",
			},
			"data": {
				Type:        "object",
				Description: "Response data",
			},
			"message": {
				Type:        "string",
				Example:     "Operation successful",
				Description: "Success message",
			},
		},
		Required: []string{"success", "data"},
	}

	spec.Components.Schemas["PaginatedResponse"] = &Schema{
		Type: "object",
		Properties: map[string]*Schema{
			"data": {
				Type:        "array",
				Items:       &Schema{Type: "object"},
				Description: "Array of items",
			},
			"pagination": {
				Ref: "#/components/schemas/Pagination",
			},
		},
		Required: []string{"data", "pagination"},
	}

	spec.Components.Schemas["Pagination"] = &Schema{
		Type: "object",
		Properties: map[string]*Schema{
			"current_page": {
				Type:        "integer",
				Example:     1,
				Description: "Current page number",
			},
			"last_page": {
				Type:        "integer",
				Example:     10,
				Description: "Last page number",
			},
			"per_page": {
				Type:        "integer",
				Example:     15,
				Description: "Items per page",
			},
			"total": {
				Type:        "integer",
				Example:     150,
				Description: "Total number of items",
			},
			"from": {
				Type:        "integer",
				Example:     1,
				Description: "Starting item number",
			},
			"to": {
				Type:        "integer",
				Example:     15,
				Description: "Ending item number",
			},
		},
		Required: []string{"current_page", "last_page", "per_page", "total", "from", "to"},
	}

	return &Generator{
		spec:    spec,
		options: options,
	}
}

// GetSpec returns the OpenAPI specification
func (g *Generator) GetSpec() *OpenAPISpec {
	return g.spec
}

// ToJSON converts the specification to JSON
func (g *Generator) ToJSON() ([]byte, error) {
	return json.MarshalIndent(g.spec, "", "  ")
}

// ToYAML converts the specification to YAML
func (g *Generator) ToYAML() ([]byte, error) {
	return yaml.Marshal(g.spec)
}

// AddPath adds a new path to the specification
func (g *Generator) AddPath(path string, pathItem PathItem) {
	if g.spec.Paths == nil {
		g.spec.Paths = make(map[string]PathItem)
	}
	g.spec.Paths[path] = pathItem
}

// AddSchema adds a new schema to the components
func (g *Generator) AddSchema(name string, schema *Schema) {
	if g.spec.Components == nil {
		g.spec.Components = &Components{}
	}
	if g.spec.Components.Schemas == nil {
		g.spec.Components.Schemas = make(map[string]*Schema)
	}
	g.spec.Components.Schemas[name] = schema
}

// AddSecurityScheme adds a new security scheme to the components
func (g *Generator) AddSecurityScheme(name string, scheme SecurityScheme) {
	if g.spec.Components == nil {
		g.spec.Components = &Components{}
	}
	if g.spec.Components.SecuritySchemes == nil {
		g.spec.Components.SecuritySchemes = make(map[string]SecurityScheme)
	}
	g.spec.Components.SecuritySchemes[name] = scheme
}

// AddResponse adds a new response to the components
func (g *Generator) AddResponse(name string, response Response) {
	if g.spec.Components == nil {
		g.spec.Components = &Components{}
	}
	if g.spec.Components.Responses == nil {
		g.spec.Components.Responses = make(map[string]Response)
	}
	g.spec.Components.Responses[name] = response
}

// AddParameter adds a new parameter to the components
func (g *Generator) AddParameter(name string, parameter Parameter) {
	if g.spec.Components == nil {
		g.spec.Components = &Components{}
	}
	if g.spec.Components.Parameters == nil {
		g.spec.Components.Parameters = make(map[string]Parameter)
	}
	g.spec.Components.Parameters[name] = parameter
}

// AddTag adds a new tag to the specification
func (g *Generator) AddTag(tag Tag) {
	g.spec.Tags = append(g.spec.Tags, tag)
}

// AddServer adds a new server to the specification
func (g *Generator) AddServer(server Server) {
	g.spec.Servers = append(g.spec.Servers, server)
}

// SetInfo sets the info section of the specification
func (g *Generator) SetInfo(info Info) {
	g.spec.Info = info
}

// SetGlobalSecurity sets the global security requirements
func (g *Generator) SetGlobalSecurity(security []SecurityRequirement) {
	g.spec.Security = security
}

// GenerateSchemaFromType generates a schema from a Go type
func (g *Generator) GenerateSchemaFromType(t reflect.Type, name string) *Schema {
	schemaGen := NewSchemaGenerator(g)
	return schemaGen.GenerateSchemaWithName(t, name)
}

// Validate validates the OpenAPI specification
func (g *Generator) Validate() []string {
	var errors []string

	// Check required fields
	if g.spec.Info.Title == "" {
		errors = append(errors, "Info.Title is required")
	}
	if g.spec.Info.Version == "" {
		errors = append(errors, "Info.Version is required")
	}

	// Validate paths
	if len(g.spec.Paths) == 0 {
		errors = append(errors, "At least one path is required")
	}

	for path, pathItem := range g.spec.Paths {
		if !strings.HasPrefix(path, "/") {
			errors = append(errors, fmt.Sprintf("Path '%s' must start with '/'", path))
		}

		// Validate operations
		operations := []*Operation{
			pathItem.Get, pathItem.Post, pathItem.Put, pathItem.Delete,
			pathItem.Options, pathItem.Head, pathItem.Patch, pathItem.Trace,
		}

		hasOperation := false
		for _, op := range operations {
			if op != nil {
				hasOperation = true
				if len(op.Responses) == 0 {
					errors = append(errors, fmt.Sprintf("Operation in path '%s' must have at least one response", path))
				}
			}
		}

		if !hasOperation {
			errors = append(errors, fmt.Sprintf("Path '%s' must have at least one operation", path))
		}
	}

	// Validate components
	if g.spec.Components != nil {
		// Validate schema references
		for schemaName, schema := range g.spec.Components.Schemas {
			if schema.Ref != "" {
				refName := strings.TrimPrefix(schema.Ref, "#/components/schemas/")
				if _, exists := g.spec.Components.Schemas[refName]; !exists {
					errors = append(errors, fmt.Sprintf("Schema '%s' references non-existent schema '%s'", schemaName, refName))
				}
			}
		}
	}

	return errors
}

// GetStatistics returns statistics about the OpenAPI specification
func (g *Generator) GetStatistics() map[string]interface{} {
	stats := make(map[string]interface{})

	stats["openapi_version"] = g.spec.OpenAPI
	stats["title"] = g.spec.Info.Title
	stats["version"] = g.spec.Info.Version

	// Count paths and operations
	pathCount := len(g.spec.Paths)
	operationCount := 0
	for _, pathItem := range g.spec.Paths {
		if pathItem.Get != nil {
			operationCount++
		}
		if pathItem.Post != nil {
			operationCount++
		}
		if pathItem.Put != nil {
			operationCount++
		}
		if pathItem.Delete != nil {
			operationCount++
		}
		if pathItem.Options != nil {
			operationCount++
		}
		if pathItem.Head != nil {
			operationCount++
		}
		if pathItem.Patch != nil {
			operationCount++
		}
		if pathItem.Trace != nil {
			operationCount++
		}
	}

	stats["paths"] = pathCount
	stats["operations"] = operationCount

	// Count components
	if g.spec.Components != nil {
		stats["schemas"] = len(g.spec.Components.Schemas)
		stats["responses"] = len(g.spec.Components.Responses)
		stats["parameters"] = len(g.spec.Components.Parameters)
		stats["security_schemes"] = len(g.spec.Components.SecuritySchemes)
	}

	stats["tags"] = len(g.spec.Tags)
	stats["servers"] = len(g.spec.Servers)

	return stats
}

// AddRoutesToSpec adds analyzed routes to the OpenAPI specification
func (g *Generator) AddRoutesToSpec(routes []RouteInfo) {
	// Initialize paths if needed
	if g.spec.Paths == nil {
		g.spec.Paths = make(map[string]PathItem)
	}

	// Process each route
	for _, route := range routes {
		// Skip non-API routes
		if !strings.Contains(route.Path, "/api/") {
			continue
		}

		// Get or create path item
		pathItem, exists := g.spec.Paths[route.Path]
		if !exists {
			pathItem = PathItem{}
		}

		// Create operation
		operation := &Operation{
			Tags:        route.Tags,
			Summary:     route.Summary,
			Description: route.Description,
			OperationID: route.HandlerName,
			Parameters:  []Parameter{},
			Responses:   make(map[string]Response),
			Security:    route.Security,
		}

		// Add parameters
		for _, param := range route.Parameters {
			operation.Parameters = append(operation.Parameters, Parameter{
				Name:        param.Name,
				In:          param.In,
				Description: param.Description,
				Required:    param.Required,
				Schema: &Schema{
					Type: param.Type,
				},
				Example: param.Example,
			})
		}

		// Add request body if present
		if route.RequestBody != nil {
			operation.RequestBody = &RequestBody{
				Description: route.RequestBody.Description,
				Required:    route.RequestBody.Required,
				Content: map[string]MediaType{
					route.RequestBody.ContentType: {
						Schema: &Schema{
							Type: "object",
						},
						Example: route.RequestBody.Example,
					},
				},
			}
		}

		// Add responses
		for code, resp := range route.Responses {
			operation.Responses[code] = Response{
				Description: resp.Description,
				Content: map[string]MediaType{
					resp.ContentType: {
						Schema:  resp.Schema,
						Example: resp.Example,
					},
				},
				Headers: resp.Headers,
			}
		}

		// Add operation to path item based on HTTP method
		switch route.Method {
		case "GET":
			pathItem.Get = operation
		case "POST":
			pathItem.Post = operation
		case "PUT":
			pathItem.Put = operation
		case "DELETE":
			pathItem.Delete = operation
		case "PATCH":
			pathItem.Patch = operation
		case "OPTIONS":
			pathItem.Options = operation
		case "HEAD":
			pathItem.Head = operation
		}

		// Update path in spec
		g.spec.Paths[route.Path] = pathItem
	}
}
