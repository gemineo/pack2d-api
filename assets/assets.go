// Package assets embeds static API assets for serving at runtime.
package assets

import _ "embed"

// OpenAPISpec holds the OpenAPI 3.1 specification YAML.
//
//go:embed openapi.yaml
var OpenAPISpec []byte
