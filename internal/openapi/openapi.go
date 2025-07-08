package openapi

import (
	"encoding/json"
	"fmt"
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
