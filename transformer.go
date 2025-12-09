package main

import (
	"strings"

	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
)

// Transformer defines the interface for converting endpoints to different formats
type Transformer interface {
	// Name returns the display name of the transformer
	Name() string

	// Transform converts an endpoint to a command string
	Transform(ep endpoint, doc *v3.Document) string
}

// TransformerRegistry manages available transformers
type TransformerRegistry struct {
	transformers []Transformer
	current      int
}

// NewTransformerRegistry creates a new registry with all available transformers
func NewTransformerRegistry() *TransformerRegistry {
	return &TransformerRegistry{
		transformers: []Transformer{
			&CurlTransformer{},
			&HTTPieTransformer{},
			&VSCodeRestClientTransformer{},
		},
		current: 0,
	}
}

// Current returns the currently selected transformer
func (r *TransformerRegistry) Current() Transformer {
	if len(r.transformers) == 0 {
		return nil
	}
	return r.transformers[r.current]
}

// Next cycles to the next transformer
func (r *TransformerRegistry) Next() {
	if len(r.transformers) == 0 {
		return
	}
	r.current = (r.current + 1) % len(r.transformers)
}

// Previous cycles to the previous transformer
func (r *TransformerRegistry) Previous() {
	if len(r.transformers) == 0 {
		return
	}
	r.current--
	if r.current < 0 {
		r.current = len(r.transformers) - 1
	}
}

// Count returns the total number of transformers
func (r *TransformerRegistry) Count() int {
	return len(r.transformers)
}

// CurlTransformer generates curl commands
type CurlTransformer struct{}

func (t *CurlTransformer) Name() string {
	return "curl"
}

func (t *CurlTransformer) Transform(ep endpoint, doc *v3.Document) string {
	var curl strings.Builder

	// Start with curl command
	curl.WriteString("curl -X " + ep.method)

	// Add URL - use first server if available, otherwise placeholder
	baseURL := "https://api.example.com"
	if len(doc.Servers) > 0 {
		baseURL = doc.Servers[0].URL
	}
	curl.WriteString(" '" + baseURL + ep.path + "'")

	// Add common headers
	headers := make(map[string]string)

	// Check if endpoint has request body (POST, PUT, PATCH typically)
	if ep.op.RequestBody != nil {
		headers["Content-Type"] = "application/json"
	}

	// Add security headers if defined
	if len(ep.op.Security) > 0 {
		// Check for common auth types
		for _, secReq := range ep.op.Security {
			for pair := secReq.Requirements.First(); pair != nil; pair = pair.Next() {
				secName := pair.Key()
				if doc.Components != nil && doc.Components.SecuritySchemes != nil {
					if scheme := doc.Components.SecuritySchemes.GetOrZero(secName); scheme != nil {
						switch scheme.Type {
						case "http":
							if scheme.Scheme == "bearer" {
								headers["Authorization"] = "Bearer YOUR_TOKEN"
							} else if scheme.Scheme == "basic" {
								headers["Authorization"] = "Basic YOUR_CREDENTIALS"
							}
						case "apiKey":
							if scheme.In == "header" {
								headers[scheme.Name] = "YOUR_API_KEY"
							}
						}
					}
				}
			}
		}
	}

	// Add headers to curl
	for key, value := range headers {
		curl.WriteString(" \\\n  -H '" + key + ": " + value + "'")
	}

	// Add request body example if present
	if ep.op.RequestBody != nil && ep.op.RequestBody.Content != nil {
		if jsonContent := ep.op.RequestBody.Content.GetOrZero("application/json"); jsonContent != nil {
			var bodyJSON string
			if jsonContent.Schema != nil && jsonContent.Schema.Schema() != nil {
				bodyJSON = generateExampleJSON(jsonContent.Schema.Schema(), doc, 0)
			} else {
				bodyJSON = "{}"
			}
			curl.WriteString(" \\\n  -d '" + bodyJSON + "'")
		}
	}

	return curl.String()
}

// HTTPieTransformer generates HTTPie commands
type HTTPieTransformer struct{}

func (t *HTTPieTransformer) Name() string {
	return "HTTPie"
}

func (t *HTTPieTransformer) Transform(ep endpoint, doc *v3.Document) string {
	var httpie strings.Builder

	// Start with http/https command
	httpie.WriteString("http " + ep.method)

	// Add URL - use first server if available, otherwise placeholder
	baseURL := "https://api.example.com"
	if len(doc.Servers) > 0 {
		baseURL = doc.Servers[0].URL
	}

	// HTTPie format: http METHOD URL
	httpie.WriteString(" " + baseURL + ep.path)

	// Add security headers if defined
	if len(ep.op.Security) > 0 {
		// Check for common auth types
		for _, secReq := range ep.op.Security {
			for pair := secReq.Requirements.First(); pair != nil; pair = pair.Next() {
				secName := pair.Key()
				if doc.Components != nil && doc.Components.SecuritySchemes != nil {
					if scheme := doc.Components.SecuritySchemes.GetOrZero(secName); scheme != nil {
						switch scheme.Type {
						case "http":
							if scheme.Scheme == "bearer" {
								httpie.WriteString(" \\\n  'Authorization:Bearer YOUR_TOKEN'")
							} else if scheme.Scheme == "basic" {
								httpie.WriteString(" \\\n  --auth 'username:password'")
							}
						case "apiKey":
							if scheme.In == "header" {
								httpie.WriteString(" \\\n  '" + scheme.Name + ":YOUR_API_KEY'")
							}
						}
					}
				}
			}
		}
	}

	// Check if endpoint has request body
	if ep.op.RequestBody != nil && ep.op.RequestBody.Content != nil {
		if jsonContent := ep.op.RequestBody.Content.GetOrZero("application/json"); jsonContent != nil {
			// HTTPie automatically sets Content-Type for JSON
			var bodyJSON string
			if jsonContent.Schema != nil && jsonContent.Schema.Schema() != nil {
				bodyJSON = generateExampleJSON(jsonContent.Schema.Schema(), doc, 0)
			} else {
				bodyJSON = "{}"
			}
			// In HTTPie, you can pipe JSON or use key=value syntax
			// For complex JSON, we'll use echo and pipe
			httpie.WriteString(" \\\n  --raw '" + bodyJSON + "'")
		}
	}

	return httpie.String()
}

// VSCodeRestClientTransformer generates VS Code REST Client format
type VSCodeRestClientTransformer struct{}

func (t *VSCodeRestClientTransformer) Name() string {
	return "VS Code REST Client"
}

func (t *VSCodeRestClientTransformer) Transform(ep endpoint, doc *v3.Document) string {
	var rest strings.Builder

	// Add comment with operation description if available
	if ep.op.Summary != "" {
		rest.WriteString("### " + ep.op.Summary + "\n")
	} else if ep.op.OperationId != "" {
		rest.WriteString("### " + ep.op.OperationId + "\n")
	} else {
		rest.WriteString("### " + ep.method + " " + ep.path + "\n")
	}

	// Add URL - use first server if available, otherwise placeholder
	baseURL := "https://api.example.com"
	if len(doc.Servers) > 0 {
		baseURL = doc.Servers[0].URL
	}

	// Request line: METHOD URL
	rest.WriteString(ep.method + " " + baseURL + ep.path + "\n")

	// Add security headers if defined
	if len(ep.op.Security) > 0 {
		// Check for common auth types
		for _, secReq := range ep.op.Security {
			for pair := secReq.Requirements.First(); pair != nil; pair = pair.Next() {
				secName := pair.Key()
				if doc.Components != nil && doc.Components.SecuritySchemes != nil {
					if scheme := doc.Components.SecuritySchemes.GetOrZero(secName); scheme != nil {
						switch scheme.Type {
						case "http":
							if scheme.Scheme == "bearer" {
								rest.WriteString("Authorization: Bearer YOUR_TOKEN\n")
							} else if scheme.Scheme == "basic" {
								rest.WriteString("Authorization: Basic YOUR_CREDENTIALS\n")
							}
						case "apiKey":
							if scheme.In == "header" {
								rest.WriteString(scheme.Name + ": YOUR_API_KEY\n")
							}
						}
					}
				}
			}
		}
	}

	// Add Content-Type if there's a request body
	if ep.op.RequestBody != nil && ep.op.RequestBody.Content != nil {
		if ep.op.RequestBody.Content.GetOrZero("application/json") != nil {
			rest.WriteString("Content-Type: application/json\n")
		}
	}

	// Add request body if present
	if ep.op.RequestBody != nil && ep.op.RequestBody.Content != nil {
		if jsonContent := ep.op.RequestBody.Content.GetOrZero("application/json"); jsonContent != nil {
			rest.WriteString("\n")
			var bodyJSON string
			if jsonContent.Schema != nil && jsonContent.Schema.Schema() != nil {
				bodyJSON = generateExampleJSON(jsonContent.Schema.Schema(), doc, 0)
			} else {
				bodyJSON = "{}"
			}
			rest.WriteString(bodyJSON)
		}
	}

	return rest.String()
}
