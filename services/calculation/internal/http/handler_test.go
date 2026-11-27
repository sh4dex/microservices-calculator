package http_test

import (
	"context"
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
	"github.com/sh4dex/microservices-calculator/services/calculation/internal/service"
)

func init() { gin.SetMode(gin.TestMode) }

// recorder keeps the session id of the events published during a test.
type recorder struct{ sessions []string }

func (r *recorder) Publish(_ context.Context, event service.Event) error {
	r.sessions = append(r.sessions, event.SessionID)
	return nil
}

var published = &recorder{}

func send(contentType, body string, session ...string) *httptest.ResponseRecorder {
	router := httpkit.NewRouter(slog.New(slog.NewJSONHandler(io.Discard, nil)))
	api.Register(router, service.New(published, slog.New(slog.NewJSONHandler(io.Discard, nil))))
	req := httptest.NewRequest("POST", "/api/calculations", strings.NewReader(body))
	req.Header.Set("Content-Type", contentType)
	for _, id := range session {
		req.Header.Set("X-Session-ID", id)
	}
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)
	return res
}

func post(body string) *httptest.ResponseRecorder { return send("application/json", body) }

func assertRejected(t *testing.T, res *httptest.ResponseRecorder, status int, code string, position int) {
	t.Helper()
	var got struct {
		Error struct {
			Code     string `json:"code"`
			Position *int   `json:"position"`
		} `json:"error"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &got); err != nil || res.Code != status || got.Error.Code != code {
		t.Fatalf("got %d %s, want %d %s", res.Code, res.Body, status, code)
	}
	switch p := got.Error.Position; {
	case position < 0 && p != nil:
		t.Errorf("position = %d, want none", *p)
	case position >= 0 && (p == nil || *p != position):
		t.Errorf("position missing or wrong in %s, want %d", res.Body, position)
	}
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

	t.Run("publishes it for the session named by the gateway", func(t *testing.T) {
		published.sessions = nil

		send("application/json", `{"expression":"1+1"}`, "session-42")

		if len(published.sessions) != 1 || published.sessions[0] != "session-42" {
			t.Errorf("published for %v", published.sessions)
		}
	})

	t.Run("rejects", func(t *testing.T) {
		for name, tc := range map[string]struct {
			body     string
			status   int
			code     string
			position int // -1 for none
		}{
			"invalid JSON":                      {`{"expression":`, 400, "INVALID_JSON", -1},
			"an array":                          {`["1+1"]`, 400, "INVALID_JSON", -1},
			"an empty body":                     {``, 400, "INVALID_JSON", -1},
			"a missing expression":              {`{}`, 400, "INVALID_FIELD", -1},
			"a null expression":                 {`{"expression":null}`, 400, "INVALID_FIELD", -1},
			"a number":                          {`{"expression":5}`, 400, "INVALID_FIELD", -1},
			"an unknown field":                  {`{"expression":"1+1","precision":2}`, 400, "INVALID_FIELD", -1},
			"operands instead of an expression": {`{"operator":"*","a":"cheese"}`, 400, "INVALID_FIELD", -1},
			"an empty expression":               {`{"expression":""}`, 400, "INCOMPLETE_EXPRESSION", -1},
			"a trailing operator":               {`{"expression":"5 +"}`, 400, "INCOMPLETE_EXPRESSION", -1},
			"a word":                            {`{"expression":"cheese"}`, 400, "UNEXPECTED_TOKEN", 0},
			"a lone point":                      {`{"expression":"."}`, 400, "UNEXPECTED_TOKEN", 0},
			"a doubled operator":                {`{"expression":"5**3"}`, 400, "UNEXPECTED_TOKEN", 2},
			"a display symbol":                  {`{"expression":"5×3"}`, 400, "UNEXPECTED_TOKEN", 1},
			"a stray parenthesis":               {`{"expression":"1+2)"}`, 400, "UNBALANCED_PARENS", 3},
			"33 nested parentheses":             {`{"expression":"` + strings.Repeat("(", 33) + `1"}`, 400, "NESTING_TOO_DEEP", 32},
			"division by zero":                  {`{"expression":"5/0"}`, 422, "DIVISION_BY_ZERO", -1},
			"zero by zero":                      {`{"expression":"0/0"}`, 422, "DIVISION_BY_ZERO", -1},
			"a zero subexpression":              {`{"expression":"1/(2-2)"}`, 422, "DIVISION_BY_ZERO", -1},
			"1101 characters":                   {`{"expression":"` + strings.Repeat("1", 1101) + `"}`, 400, "INVALID_FIELD", -1},
			"a body over 1 MB":                  {`{"expression":"` + strings.Repeat("1", 1<<20) + `"}`, 413, "PAYLOAD_TOO_LARGE", -1},
		} {
			t.Run(name, func(t *testing.T) {
				res := post(tc.body)

				assertRejected(t, res, tc.status, tc.code, tc.position)
			})
		}
	})

	t.Run("rejects another content type", func(t *testing.T) {
		res := send("text/plain", `{"expression":"1+1"}`)

		assertRejected(t, res, 415, "UNSUPPORTED_MEDIA_TYPE", -1)
	})

	t.Run("counts characters, not bytes", func(t *testing.T) {
		calculate(t, `{"expression":"`+strings.Repeat("√", 1099)+`1"}`)
	})

	t.Run("accepts 1100 characters", func(t *testing.T) {
		calculate(t, `{"expression":"0*`+strings.Repeat("1", 1098)+`"}`)
	})

	t.Run("continues from the longest result", func(t *testing.T) {
		longest := calculate(t, `{"expression":"-10^999"}`).Result

		calculate(t, `{"expression":"(`+longest+`)+1"}`)
	})
}
