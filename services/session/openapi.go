// Package session carries the API description of the Session service.
package session

import _ "embed"

// OpenAPI is the service's openapi.yaml.
//
//go:embed openapi.yaml
var OpenAPI []byte
