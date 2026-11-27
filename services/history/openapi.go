// Package history carries the API description of the History service.
package history

import _ "embed"

// OpenAPI is the service's openapi.yaml.
//
//go:embed openapi.yaml
var OpenAPI []byte
