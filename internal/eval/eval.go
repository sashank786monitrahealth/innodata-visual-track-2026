package eval

import (
	"context"
	"fmt"
	"sync"
	"time"

	"upbeat-visual-task-factory/internal/factory"
)

// Response is a raw model reply.
type Response struct {
	Text         string
	ModelVersion string
	InputTokens  int32
	OutputTokens int32
	// ThoughtTokens counts internal reasoning tokens, when reported.
	ThoughtTokens int32
}

// Evaluator answers a model-visible input. It never receives the answer key.
type Evaluator interface {
	Name() string
	IsMock() bool
	Answer(ctx context.Context, in factory.ModelInput) (Response, error)
}

// Mock replays a fixed reply per task. Mocks are scorer fixtures: they are
// built from the answer key on purpose and are never presented as models.
type Mock struct {
	name    string
	replies map[string]string
}

func (m *Mock) Name() string { return m.name }
func (m *Mock) IsMock() bool { return true }

// Answer returns the scripted reply.
func (m *Mock) Answer(ctx context.Context, in factory.ModelInput) (Response, error) {
	r, ok := m.replies[in.TaskID]
	if !ok {
		return Response{}, fmt.Errorf("mock has no reply for %s", in.TaskID)
	}
	return Response{Text: r, ModelVersion: "mock"}, nil
}

// Mock names.
const (
	MockOracleName = "MOCK-oracle"
	MockStickyName = "MOCK-sticky"
)

// NewMockOracle answers both images of every pair correctly.
func NewMockOracle(b *factory.Batch) *Mock {
	m := &Mock{MockOracleName, map[string]string{}}
	for _, c := range b.Cases {
		m.replies[c.TaskID] = c.Expected
	}
	return m
}

// NewMockSticky answers the first image of a pair correctly and repeats that
// choice after the image changes.
func NewMockSticky(b *factory.Batch) *Mock {
	m := &Mock{MockStickyName, map[string]string{}}
	first := map[string]string{}
	for _, c := range b.Cases {
		if c.Variant == 0 {
			first[c.PairID] = c.Expected
		}
	}
	for _, c := range b.Cases {
		m.replies[c.TaskID] = first[c.PairID]
	}
	return m
}

// Options controls a run.
type Options struct {
	Concurrency int
	Timeout     time.Duration // per request
	AnswerMode  AnswerMode    // recorded in the report for live runs
	// Progress, if set, is called after each finished request. Calls are
	// serialised.
	Progress func(done, total, providerErrors int)
}

// maxRaw bounds a stored reply; it is large enough to keep whole replies.
const maxRaw = 16000

// Run evaluates every evaluator on the identical batch and grades the replies.
func Run(ctx context.Context, b *factory.Batch, evaluators []Evaluator, opt Options) *Report {
	if opt.Concurrency < 1 {
		opt.Concurrency = 4
	}
	if opt.Timeout <= 0 {
		opt.Timeout = 90 * time.Second
	}
	records := make([][]Record, len(evaluators))
	finished := make([][]bool, len(evaluators))
	sem := make(chan struct{}, opt.Concurrency)
	var wg sync.WaitGroup
	var mu sync.Mutex
	done, failed, total := 0, 0, len(evaluators)*len(b.Cases)
	for i := range evaluators {
		records[i] = make([]Record, len(b.Cases))
		finished[i] = make([]bool, len(b.Cases))
	}
	// Cases are the outer loop so that an interrupted run has covered every
	// model about equally.
	for j, c := range b.Cases {
		for i, ev := range evaluators {
			// Acquiring before starting the goroutine keeps requests in order.
			select {
			case sem <- struct{}{}:
			case <-ctx.Done():
			}
			if ctx.Err() != nil {
				break
			}
			wg.Add(1)
			go func() {
				defer wg.Done()
				defer func() { <-sem }()
				cctx, cancel := context.WithTimeout(ctx, opt.Timeout)
				defer cancel()
				start := time.Now()
				resp, err := ev.Answer(cctx, c.Input())
				if err != nil && ctx.Err() != nil {
					return // the run was stopped: not a provider failure
				}
				choice, status := Grade(resp.Text, err, c.Expected)
				rec := Record{
					TaskID: c.TaskID, PairID: c.PairID, Family: c.Family, Variant: c.Variant,
					Expected: c.Expected, Choice: choice, Status: status, Raw: truncate(resp.Text, maxRaw),
					ModelVersion: resp.ModelVersion, InputTokens: resp.InputTokens, OutputTokens: resp.OutputTokens,
					ThoughtTokens: resp.ThoughtTokens,
					LatencyMS:     time.Since(start).Milliseconds(), ImageSHA256: c.SHA256,
				}
				if err != nil {
					rec.Error = truncate(err.Error(), 2000)
				}
				records[i][j], finished[i][j] = rec, true
				mu.Lock()
				defer mu.Unlock()
				done++
				if status == ProviderError {
					failed++
				}
				if opt.Progress != nil {
					opt.Progress(done, total, failed)
				}
			}()
		}
		if ctx.Err() != nil {
			break
		}
	}
	wg.Wait()
	rep := &Report{CreatedAt: time.Now().UTC(), Settings: b.Settings, Source: SourceLive, Requests: total, NotRun: total - done}
	mocks := 0
	for i, ev := range evaluators {
		if ev.IsMock() {
			mocks++
		}
		var kept []Record
		for j, r := range records[i] {
			if finished[i][j] {
				kept = append(kept, r)
			}
		}
		rep.Models = append(rep.Models, summarize(ev.Name(), ev.IsMock(), kept))
	}
	if mocks > 0 {
		rep.Source = SourceMock
		if mocks < len(evaluators) {
			rep.Source = SourceMixed
		}
	}
	if rep.Source != SourceMock {
		rep.AnswerMode = opt.AnswerMode.orFree()
	}
	rep.Notice = rep.Source.Notice()
	if rep.NotRun > 0 {
		rep.Notice = fmt.Sprintf("INCOMPLETE RUN: stopped with %d of %d requests finished. %s", done, total, rep.Notice)
	}
	return rep
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}
