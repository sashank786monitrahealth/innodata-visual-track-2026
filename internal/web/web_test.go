package web

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"upbeat-visual-task-factory/internal/eval"
	"upbeat-visual-task-factory/internal/factory"
)

func do(h http.Handler, method, url, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, url, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

func decode[T any](t *testing.T, w *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if w.Code != 200 {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func TestMockRequestFlow(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := New(eval.LiveConfig{}).Router()
	for _, u := range []string{"/", "/app.js", "/style.css", "/health", "/api/config"} {
		if w := do(h, "GET", u, ""); w.Code != 200 {
			t.Fatalf("%s: %d", u, w.Code)
		}
	}
	cases := decode[struct {
		Pairs    []pairView `json:"pairs"`
		Download string     `json:"download_url"`
	}](t, do(h, "POST", "/api/cases", `{"seed":42,"pairs":1,"family":"window_strip"}`))
	if len(cases.Pairs) != 1 || cases.Pairs[0].Cases[0].Expected == cases.Pairs[0].Cases[1].Expected {
		t.Fatalf("bad pair: %+v", cases.Pairs)
	}
	for _, c := range cases.Pairs[0].Cases {
		w := do(h, "GET", c.ImageURL, "")
		if _, err := png.Decode(w.Body); w.Code != 200 || err != nil {
			t.Fatalf("image %s: %d %v", c.ImageURL, w.Code, err)
		}
	}
	dl := do(h, "GET", cases.Download, "")
	if _, err := zip.NewReader(bytes.NewReader(dl.Body.Bytes()), int64(dl.Body.Len())); dl.Code != 200 || err != nil {
		t.Fatalf("zip: %d %v", dl.Code, err)
	}
	run := decode[struct {
		Report eval.Report `json:"report"`
		JSON   string      `json:"download_json"`
		MD     string      `json:"download_markdown"`
	}](t, do(h, "POST", "/api/runs", `{"seed":42,"pairs":1,"family":"window_strip","mode":"mock"}`))
	r := run.Report
	if r.Source != eval.SourceMock || r.Models[0].Pairs.Passed != 1 || r.Models[1].Pairs.Passed != 0 || r.Models[1].Cases.Correct != 1 {
		t.Fatalf("unexpected report: %+v", r.Models)
	}
	if w := do(h, "GET", run.JSON, ""); w.Code != 200 || !strings.Contains(w.Body.String(), "NOT model results") || !strings.Contains(w.Header().Get("Content-Disposition"), "-mock.json") {
		t.Fatalf("json download: %d", w.Code)
	}
	if w := do(h, "GET", run.MD, ""); w.Code != 200 || !strings.Contains(w.Body.String(), "MOCK RESULTS") {
		t.Fatalf("markdown download: %d", w.Code)
	}
}

func TestRequestErrors(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := New(eval.LiveConfig{}).Router()
	for body, want := range map[string]int{
		`{"mode":"live"}`:                   503,
		`{"mode":"mock","answer_mode":"x"}`: 400,
		`{"mode":"other"}`:                  400,
		`{"mode":"mock","pairs":50}`:        400,
		`{"mode":"mock","family":"x"}`:      400,
		`not json`:                          400,
	} {
		if w := do(h, "POST", "/api/runs", body); w.Code != want {
			t.Errorf("%s: got %d want %d (%s)", body, w.Code, want, w.Body)
		}
	}
	if w := do(h, "GET", "/api/runs/none", ""); w.Code != 404 {
		t.Errorf("unknown run: %d", w.Code)
	}
}

type fixed struct{ name string }

func (f fixed) Name() string { return f.name }
func (f fixed) IsMock() bool { return false }
func (f fixed) Answer(context.Context, factory.ModelInput) (eval.Response, error) {
	return eval.Response{Text: "A"}, nil
}

func TestLiveRouteComparesTwoModels(t *testing.T) {
	gin.SetMode(gin.TestMode)
	s := New(eval.LiveConfig{Project: "p", Location: "global", Models: []string{"m1", "m2"}})
	var asked eval.AnswerMode
	s.NewLive = func(_ context.Context, cfg eval.LiveConfig) ([]eval.Evaluator, error) {
		asked = cfg.Mode
		return []eval.Evaluator{fixed{"m1"}, fixed{"m2"}}, nil
	}
	run := decode[struct {
		Report eval.Report `json:"report"`
	}](t, do(s.Router(), "POST", "/api/runs", `{"seed":1,"mode":"live","answer_mode":"restricted"}`))
	if asked != eval.ModeRestricted || run.Report.AnswerMode != eval.ModeRestricted {
		t.Fatalf("answer mode not passed through: %q %q", asked, run.Report.AnswerMode)
	}
	if run.Report.Source != eval.SourceLive || len(run.Report.Models) != 2 || run.Report.Models[0].Pairs.Total != 3 || run.Report.Models[0].Pairs.Passed != 0 {
		t.Fatalf("unexpected report %+v", run.Report)
	}
}
