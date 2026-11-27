package http_test

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/sh4dex/microservices-calculator/libs/httpkit"
	api "github.com/sh4dex/microservices-calculator/services/calculation/internal/http"
)

func init() { gin.SetMode(gin.TestMode) }

func post(body string) *httptest.ResponseRecorder {
	router := httpkit.NewRouter(slog.New(slog.NewJSONHandler(io.Discard, nil)))
	api.Register(router)
	req := httptest.NewRequest("POST", "/api/calculations", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)
	return res
}

func TestCreateCalculation(t *testing.T) {
	type answer struct {
		ID         string `json:"id"`
		Expression string `json:"expression"`
		Result     string `json:"result"`
	}
	calculate := func(t *testing.T, body string) answer {
		t.Helper()
		res := post(body)
		var got answer
		if err := json.Unmarshal(res.Body.Bytes(), &got); err != nil || res.Code != 200 {
			t.Fatalf("got %d %s", res.Code, res.Body)
		}
		return got
	}

	t.Run("answers the expression and its result as a string", func(t *testing.T) {
		got := calculate(t, `{"expression":"(5-8)*10"}`)

		if got.Expression != "(5-8)*10" || got.Result != "-30" {
			t.Errorf("got %+v", got)
		}
	})

	t.Run("gives each calculation its own UUID", func(t *testing.T) {
		uuid := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

		first, second := calculate(t, `{"expression":"1+1"}`), calculate(t, `{"expression":"1+1"}`)

		if !uuid.MatchString(first.ID) || first.ID == second.ID {
			t.Errorf("ids = %q, %q", first.ID, second.ID)
		}
	})

	t.Run("rejects", func(t *testing.T) {
		for name, tc := range map[string]struct {
			body, code string
			status     int
		}{
			"a missing expression":   {`{}`, "INVALID_FIELD", 400},
			"a null expression":      {`{"expression":null}`, "INVALID_FIELD", 400},
			"a number":               {`{"expression":5}`, "INVALID_FIELD", 400},
			"257 characters":         {`{"expression":"` + strings.Repeat("1", 257) + `"}`, "INVALID_FIELD", 400},
			"a malformed expression": {`{"expression":"5+"}`, "INCOMPLETE_EXPRESSION", 400},
			"division by zero":       {`{"expression":"5/0"}`, "DIVISION_BY_ZERO", 422},
		} {
			t.Run(name, func(t *testing.T) {
				res := post(tc.body)

				if res.Code != tc.status || !strings.Contains(res.Body.String(), `"code":"`+tc.code+`"`) {
					t.Errorf("got %d %s", res.Code, res.Body)
				}
			})
		}
	})

	t.Run("accepts 256 characters", func(t *testing.T) {
		calculate(t, `{"expression":"1+`+strings.Repeat("1", 254)+`"}`)
	})
}
