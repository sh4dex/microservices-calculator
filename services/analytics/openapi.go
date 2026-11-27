// Package analytics carries the API description of the Analytics service.
package analytics

import _ "embed"

// OpenAPI is the service's openapi.yaml.
//
//go:embed openapi.yaml
var OpenAPI []byte
