package eval

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"iter"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"google.golang.org/adk/v2/model"
	"google.golang.org/adk/v2/model/gemini"
	"google.golang.org/genai"

	"upbeat-visual-task-factory/internal/factory"
)

func TestParseAnswer(t *testing.T) {
	for in, want := range map[string]string{"A": "A", " B\n": "B", "C.": "C", "(D)": "D", "**A**": "A", "(B).": "B"} {
		if got, ok := ParseAnswer(in); !ok || got != want {
			t.Errorf("ParseAnswer(%q) = %q,%v want %q", in, got, ok, want)
		}
	}
	for _, in := range []string{"", "a", "E", "AB", "A or B", "A, B", "The answer is A", "Strip A", "(A", "A)", "**A", "A..", "A\nB", "I cannot tell"} {
		if got, ok := ParseAnswer(in); ok {
			t.Errorf("ParseAnswer(%q) accepted as %q", in, got)
		}
	}
}

func TestGrade(t *testing.T) {
	for _, c := range []struct {
		raw  string
		err  error
		want Status
	}{{"A", nil, Correct}, {"B", nil, Wrong}, {"maybe A", nil, Invalid}, {"A", errors.New("429"), ProviderError}} {
		if _, got := Grade(c.raw, c.err, "A"); got != c.want {
			t.Errorf("Grade(%q,%v) = %s want %s", c.raw, c.err, got, c.want)
		}
	}
}

type scripted struct {
	name string
	fn   func(factory.ModelInput) (string, error)
}

func (s scripted) Name() string { return s.name }
func (s scripted) IsMock() bool { return true }
func (s scripted) Answer(_ context.Context, in factory.ModelInput) (Response, error) {
	t, err := s.fn(in)
	return Response{Text: t}, err
}

func batch(t *testing.T, pairs int) *factory.Batch {
	t.Helper()
	b, err := factory.Generate(factory.Settings{Seed: 5, PairsPerFamily: pairs})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestMocksAndDenominators(t *testing.T) {
	b := batch(t, 2)
	broken := scripted{"broken", func(in factory.ModelInput) (string, error) {
		if in.TaskID == b.Cases[0].TaskID {
			return "", errors.New("quota exceeded")
		}
		if in.TaskID == b.Cases[2].TaskID {
			return "not sure", nil
		}
		return b.Find(in.TaskID).Expected, nil
	}}
	r := Run(context.Background(), b, []Evaluator{NewMockOracle(b), NewMockSticky(b), broken}, Options{})
	o, s, x := r.Models[0], r.Models[1], r.Models[2]
	if o.Cases != (Tally{Total: 12, Correct: 12}) || o.Pairs.Passed != 6 || o.Pairs.Total != 6 {
		t.Errorf("oracle: %+v %+v", o.Cases, o.Pairs)
	}
	if s.Cases.Correct != 6 || s.Pairs.Passed != 0 || s.Pairs.Repeated != 6 {
		t.Errorf("sticky: %+v %+v", s.Cases, s.Pairs)
	}
	if x.Cases != (Tally{Total: 12, Correct: 10, Invalid: 1, ProviderErrors: 1}) || x.Pairs.Passed != 4 || x.Pairs.WithErrors != 1 {
		t.Errorf("broken: %+v %+v", x.Cases, x.Pairs)
	}
	if len(o.Families) != 3 || o.Families[0].Cases.Total != 4 || o.Families[0].Pairs.Total != 2 {
		t.Errorf("per-family denominators: %+v", o.Families)
	}
	for i := range b.Cases {
		if o.Records[i].TaskID != s.Records[i].TaskID || o.Records[i].ImageSHA256 != s.Records[i].ImageSHA256 {
			t.Fatal("models did not see identical cases")
		}
	}
	if r.Source != SourceMock || !strings.Contains(r.Markdown(), "NOT model results") {
		t.Error("mock run is not labelled")
	}
}

type capture struct {
	mu   sync.Mutex
	reqs []*model.LLMRequest
}

func (c *capture) Name() string                     { return "capture" }
func (c *capture) Capabilities() model.Capabilities { return model.Capabilities{} }
func (c *capture) GenerateContent(_ context.Context, r *model.LLMRequest, _ bool) iter.Seq2[*model.LLMResponse, error] {
	c.mu.Lock()
	c.reqs = append(c.reqs, r)
	c.mu.Unlock()
	return func(yield func(*model.LLMResponse, error) bool) {
		yield(&model.LLMResponse{Content: genai.NewContentFromText("B", genai.RoleModel), TurnComplete: true}, nil)
	}
}

func TestADKRequestHoldsOnlyImageAndQuestion(t *testing.T) {
	b := batch(t, 1)
	c := &capture{}
	ev, err := NewADKEvaluator("capture", c, ModeFree)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range b.Cases[:2] {
		resp, err := ev.Answer(context.Background(), k.Input())
		if err != nil || resp.Text != "B" {
			t.Fatalf("resp %q err %v", resp.Text, err)
		}
	}
	for i, r := range c.reqs {
		k := b.Cases[i]
		if len(r.Contents) != 1 || len(r.Contents[0].Parts) != 2 {
			t.Fatalf("request %d carries history or extra parts: %d contents", i, len(r.Contents))
		}
		p := r.Contents[0].Parts
		if p[0].InlineData == nil || !bytes.Equal(p[0].InlineData.Data, k.PNG) || p[0].InlineData.DisplayName != "" || p[1].Text != k.Question {
			t.Fatal("unexpected request parts")
		}
		if r.Config != nil && (r.Config.SystemInstruction != nil || len(r.Config.Tools) > 0) {
			t.Fatalf("ADK added instructions or tools: %+v", r.Config.SystemInstruction)
		}
	}
}

// TestVertexWireFormat drives the real ADK Gemini client against a local fake
// endpoint. It checks the HTTP request, not the live service.
func TestVertexWireFormat(t *testing.T) {
	var path string
	var body []byte
	status := http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		body, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		if status != http.StatusOK {
			w.WriteHeader(status)
			_, _ = w.Write([]byte(`{"error":{"code":403,"message":"denied","status":"PERMISSION_DENIED"}}`))
			return
		}
		_, _ = w.Write([]byte(`{"candidates":[{"content":{"role":"model","parts":[{"text":"C"}]},"finishReason":"STOP"}],"modelVersion":"fake-1"}`))
	}))
	defer srv.Close()
	llm, err := gemini.NewModel(context.Background(), "model-under-test", &genai.ClientConfig{
		Backend: genai.BackendVertexAI, Project: "p", Location: "global",
		HTTPClient: srv.Client(), HTTPOptions: genai.HTTPOptions{BaseURL: srv.URL},
	})
	if err != nil {
		t.Fatal(err)
	}
	ev, err := NewADKEvaluator("model-under-test", llm, ModeFree)
	if err != nil {
		t.Fatal(err)
	}
	k := batch(t, 1).Cases[0]
	resp, err := ev.Answer(context.Background(), k.Input())
	if err != nil || resp.Text != "C" {
		t.Fatalf("resp %+v err %v", resp, err)
	}
	if !strings.Contains(path, "projects/p/locations/global/publishers/google/models/model-under-test:generateContent") {
		t.Errorf("unexpected path %s", path)
	}
	var wire map[string]any
	if err := json.Unmarshal(body, &wire); err != nil {
		t.Fatal(err)
	}
	if _, ok := wire["systemInstruction"]; ok {
		t.Error("wire request has a system instruction")
	}
	rest := strings.ReplaceAll(string(body), base64.StdEncoding.EncodeToString(k.PNG), "")
	rest = strings.ReplaceAll(rest, base64.URLEncoding.EncodeToString(k.PNG), "")
	if len(rest) > 1500 {
		t.Errorf("wire request has unexpected extra content (%d bytes)", len(rest))
	}
	for _, bad := range []string{k.TaskID, k.PairID, "expected", "SYN-", "event_id"} {
		if strings.Contains(rest, bad) {
			t.Errorf("wire request leaks %q", bad)
		}
	}
	t.Logf("wire body without image: %s", rest)

	status = http.StatusForbidden
	_, err = ev.Answer(context.Background(), k.Input())
	if _, st := Grade("", err, k.Expected); err == nil || st != ProviderError {
		t.Fatalf("HTTP 403 must be a provider error, got %v", err)
	}
}

func TestRestrictedModeChangesOnlyTheOutputConstraint(t *testing.T) {
	k := batch(t, 1).Cases[0]
	wire := map[AnswerMode]map[string]any{}
	for _, mode := range []AnswerMode{ModeFree, ModeRestricted} {
		var body []byte
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			body, _ = io.ReadAll(r.Body)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"candidates":[{"content":{"role":"model","parts":[{"text":"C"}]},"finishReason":"STOP"}]}`))
		}))
		llm, err := gemini.NewModel(context.Background(), "m", &genai.ClientConfig{
			Backend: genai.BackendVertexAI, Project: "p", Location: "global",
			HTTPClient: srv.Client(), HTTPOptions: genai.HTTPOptions{BaseURL: srv.URL},
		})
		if err != nil {
			t.Fatal(err)
		}
		ev, err := NewADKEvaluator("m", llm, mode)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := ev.Answer(context.Background(), k.Input()); err != nil {
			t.Fatal(err)
		}
		srv.Close()
		var v map[string]any
		if err := json.Unmarshal(body, &v); err != nil {
			t.Fatal(err)
		}
		wire[mode] = v
	}
	same := func(key string) string { b, _ := json.Marshal(wire[ModeFree][key]); return string(b) }
	other, _ := json.Marshal(wire[ModeRestricted]["contents"])
	if same("contents") != string(other) {
		t.Fatal("restricted mode changed the image or question")
	}
	free, _ := json.Marshal(wire[ModeFree]["generationConfig"])
	got, _ := json.Marshal(wire[ModeRestricted]["generationConfig"])
	if string(free) != "{}" {
		t.Errorf("free mode must not constrain output: %s", free)
	}
	if want := `{"responseMimeType":"text/x.enum","responseSchema":{"enum":["A","B","C","D"],"type":"STRING"}}`; string(got) != want {
		t.Errorf("generationConfig = %s", got)
	}
	if _, ok := wire[ModeRestricted]["systemInstruction"]; ok {
		t.Error("restricted mode added a system instruction")
	}
}

type blocking struct {
	b      *factory.Batch
	cancel context.CancelFunc
	n      int
}

func (x *blocking) Name() string { return "blocking" }
func (x *blocking) IsMock() bool { return false }
func (x *blocking) Answer(ctx context.Context, in factory.ModelInput) (Response, error) {
	x.n++
	if x.n > 3 {
		x.cancel()
		<-ctx.Done()
		return Response{}, ctx.Err()
	}
	return Response{Text: x.b.Find(in.TaskID).Expected}, nil
}

func TestStoppedRunKeepsFinishedResults(t *testing.T) {
	b := batch(t, 1)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var last, total int
	r := Run(ctx, b, []Evaluator{&blocking{b: b, cancel: cancel}}, Options{Concurrency: 1,
		Progress: func(d, n, _ int) { last, total = d, n }})
	m := r.Models[0]
	if r.Requests != 6 || r.NotRun != 3 || last != 3 || total != 6 {
		t.Fatalf("requests %d not run %d progress %d/%d", r.Requests, r.NotRun, last, total)
	}
	if m.Cases != (Tally{Total: 3, Correct: 3}) || m.Pairs.Total != 1 || m.Pairs.Passed != 1 {
		t.Fatalf("unfinished work was counted: %+v %+v", m.Cases, m.Pairs)
	}
	if !strings.HasPrefix(r.Notice, "INCOMPLETE") || r.FileTag() != "live_incomplete" {
		t.Fatalf("not labelled incomplete: %q %s", r.Notice, r.FileTag())
	}
}

func TestLongRepliesAreKept(t *testing.T) {
	b := batch(t, 1)
	long := strings.Repeat("reasoning ", 400) + "A"
	r := Run(context.Background(), b, []Evaluator{scripted{"long", func(factory.ModelInput) (string, error) { return long, nil }}}, Options{})
	if rec := r.Models[0].Records[0]; rec.Raw != long || rec.Status != Invalid {
		t.Fatalf("reply truncated to %d or misgraded %s", len(rec.Raw), rec.Status)
	}
}
