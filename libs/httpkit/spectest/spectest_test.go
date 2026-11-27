package spectest_test

import (
	"net/http/httptest"
	"testing"

	"github.com/sh4dex/microservices-calculator/libs/httpkit/spectest"
)

var spec = []byte(`
openapi: 3.0.3
info: { title: t, version: "1" }
paths:
  /things/{name}:
    get:
      parameters: [ { name: name, in: path, required: true, schema: { type: string } } ]
      responses:
        "200":
          description: ok
          content:
            application/json:
              schema: { type: object, required: [count], additionalProperties: false, properties: { count: { type: integer } } }
`)

func TestCheck(t *testing.T) {
	for name, tc := range map[string]struct {
		path    string
		status  int
		body    string
		matches bool
	}{
		"accepts a documented answer":    {"/things/a", 200, `{"count":1}`, true},
		"rejects a wrong type":           {"/things/a", 200, `{"count":"1"}`, false},
		"rejects a missing field":        {"/things/a", 200, `{}`, false},
		"rejects an undocumented field":  {"/things/a", 200, `{"count":1,"x":2}`, false},
		"rejects an undocumented status": {"/things/a", 418, `{"count":1}`, false},
		"rejects an undocumented path":   {"/other", 200, `{"count":1}`, false},
	} {
		t.Run(name, func(t *testing.T) {
			res := httptest.NewRecorder()
			res.Header().Set("Content-Type", "application/json")
			res.WriteHeader(tc.status)
			res.WriteString(tc.body)

			err := spectest.Check(spec, "GET", tc.path, res)

			if (err == nil) != tc.matches {
				t.Errorf("err = %v", err)
			}
		})
	}
}
