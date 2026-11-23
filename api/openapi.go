package api

import (
	_ "embed"
)

// OpenAPIYAML contains the raw OpenAPI 3.1 specification.
//
//go:embed openapi.yaml
var OpenAPIYAML []byte
