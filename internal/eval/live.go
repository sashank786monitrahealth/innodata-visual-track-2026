package eval

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/agent/llmagent"
	"google.golang.org/adk/v2/model"
	"google.golang.org/adk/v2/model/gemini"
	"google.golang.org/adk/v2/runner"
	"google.golang.org/adk/v2/session"
	"google.golang.org/genai"

	"upbeat-visual-task-factory/internal/factory"
)

// LiveConfig configures Vertex AI. Location is the model endpoint location and
// is independent of the Cloud Run region.
type LiveConfig struct {
	Project  string
	Location string
	Models   []string
	Mode     AnswerMode // empty means free
}

// Default model IDs; override with MODEL_A and MODEL_B.
const (
	DefaultModelA = "gemini-3.8-flash"
	DefaultModelB = "gemini-3.5-flash-lite"
)

// ConfigFromEnv reads the live configuration.
func ConfigFromEnv() LiveConfig {
	get := func(k, d string) string {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			return v
		}
		return d
	}
	return LiveConfig{
		Project:  get("GOOGLE_CLOUD_PROJECT", ""),
		Location: get("VERTEX_LOCATION", "global"),
		Models:   []string{get("MODEL_A", DefaultModelA), get("MODEL_B", DefaultModelB)},
	}
}

// Validate reports why live mode cannot be used.
func (c LiveConfig) Validate() error {
	switch {
	case c.Project == "":
		return errors.New("GOOGLE_CLOUD_PROJECT is not set")
	case c.Location == "":
		return errors.New("VERTEX_LOCATION is empty")
	case len(c.Models) != 2 || c.Models[0] == "" || c.Models[1] == "":
		return errors.New("two model IDs are required (MODEL_A, MODEL_B)")
	case c.Models[0] == c.Models[1]:
		return errors.New("MODEL_A and MODEL_B must differ")
	}
	return nil
}

// ADKEvaluator runs one single-turn ADK agent per request.
type ADKEvaluator struct {
	name  string
	agent agent.Agent
}

// NewADKEvaluator wraps any ADK model. The agent has no instruction, tools or
// history, so the request holds only the image and the question.
func NewADKEvaluator(name string, llm model.LLM, mode AnswerMode) (*ADKEvaluator, error) {
	a, err := llmagent.New(llmagent.Config{
		Name:                     "visual_eval",
		Model:                    llm,
		IncludeContents:          llmagent.IncludeContentsNone,
		DisallowTransferToParent: true,
		DisallowTransferToPeers:  true,
		BeforeModelCallbacks: []llmagent.BeforeModelCallback{
			// ADK adds an "You are an agent" identity instruction to every root
			// agent. Strip it, and any tools, so nothing is added to the request.
			func(_ agent.Context, req *model.LLMRequest) (*model.LLMResponse, error) {
				if req.Config == nil {
					req.Config = &genai.GenerateContentConfig{}
				}
				req.Config.SystemInstruction = nil
				req.Config.Tools = nil
				if mode == ModeRestricted {
					restrict(req.Config)
				}
				return nil, nil
			},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("create ADK agent: %w", err)
	}
	return &ADKEvaluator{name: name, agent: a}, nil
}

// NewVertexEvaluators builds one evaluator per configured model using
// Application Default Credentials.
func NewVertexEvaluators(ctx context.Context, cfg LiveConfig) ([]Evaluator, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	var out []Evaluator
	for _, id := range cfg.Models {
		llm, err := gemini.NewModel(ctx, id, &genai.ClientConfig{
			Backend: genai.BackendVertexAI, Project: cfg.Project, Location: cfg.Location,
			HTTPOptions: genai.HTTPOptions{RetryOptions: &genai.HTTPRetryOptions{Attempts: genai.Ptr[int32](4)}},
		})
		if err != nil {
			return nil, fmt.Errorf("model %s: %w", id, err)
		}
		ev, err := NewADKEvaluator(id, llm, cfg.Mode)
		if err != nil {
			return nil, err
		}
		out = append(out, ev)
	}
	return out, nil
}

func (e *ADKEvaluator) Name() string { return e.name }
func (e *ADKEvaluator) IsMock() bool { return false }

// Answer sends the image and question in a fresh in-memory session.
func (e *ADKEvaluator) Answer(ctx context.Context, in factory.ModelInput) (Response, error) {
	r, err := runner.New(runner.Config{
		AppName: "upbeat_visual_benchmark", Agent: e.agent,
		SessionService: session.InMemoryService(), AutoCreateSession: true,
	})
	if err != nil {
		return Response{}, err
	}
	// Inline bytes only: no filename, display name or URI reaches the model.
	msg := &genai.Content{Role: genai.RoleUser, Parts: []*genai.Part{
		{InlineData: &genai.Blob{MIMEType: "image/png", Data: in.PNG}},
		{Text: in.Prompt},
	}}
	var out Response
	var text strings.Builder
	got := false
	for ev, err := range r.Run(ctx, "benchmark", "", msg, agent.RunConfig{}) {
		if err != nil {
			return Response{}, err
		}
		if ev == nil || ev.Partial {
			continue
		}
		if ev.ErrorCode != "" && (ev.Content == nil || len(ev.Content.Parts) == 0) {
			// A safety block or empty candidate is a provider-side failure.
			return Response{}, fmt.Errorf("model returned %s: %s", ev.ErrorCode, ev.ErrorMessage)
		}
		if ev.Content == nil || ev.Author == "user" {
			continue
		}
		got = true
		for _, p := range ev.Content.Parts {
			if p != nil && !p.Thought {
				text.WriteString(p.Text)
			}
		}
		out.ModelVersion = ev.ModelVersion
		if u := ev.UsageMetadata; u != nil {
			out.InputTokens, out.OutputTokens = u.PromptTokenCount, u.CandidatesTokenCount
			out.ThoughtTokens = u.ThoughtsTokenCount
		}
	}
	if !got {
		return Response{}, errors.New("model returned no response")
	}
	out.Text = text.String()
	return out, nil
}
