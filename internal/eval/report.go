package eval

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"upbeat-visual-task-factory/internal/factory"
	"upbeat-visual-task-factory/internal/scene"
)

// Source says how the replies in a report were produced.
type Source string

const (
	SourceMock  Source = "mock"
	SourceLive  Source = "live"
	SourceMixed Source = "mixed"
)

// Notice is the human-readable provenance label.
func (s Source) Notice() string {
	switch s {
	case SourceMock:
		return "MOCK RESULTS: scripted scorer fixtures built from the answer key. These are NOT model results."
	case SourceMixed:
		return "MIXED RESULTS: rows marked MOCK are scripted fixtures, not model results."
	}
	return "Live model results from Vertex AI."
}

// Record is one graded response.
type Record struct {
	TaskID        string       `json:"task_id"`
	PairID        string       `json:"pair_id"`
	Family        scene.Family `json:"family"`
	Variant       int          `json:"variant"`
	Expected      string       `json:"expected"`
	Choice        string       `json:"choice"`
	Status        Status       `json:"status"`
	Raw           string       `json:"raw_response"`
	Error         string       `json:"error,omitempty"`
	ModelVersion  string       `json:"model_version,omitempty"`
	InputTokens   int32        `json:"input_tokens,omitempty"`
	OutputTokens  int32        `json:"output_tokens,omitempty"`
	ThoughtTokens int32        `json:"thought_tokens,omitempty"`
	LatencyMS     int64        `json:"latency_ms"`
	ImageSHA256   string       `json:"image_sha256"`
}

// Tally counts outcomes. Accuracy is Correct/Total: invalid replies and
// provider errors stay in the denominator and are also reported separately.
type Tally struct {
	Total          int `json:"total"`
	Correct        int `json:"correct"`
	Wrong          int `json:"wrong"`
	Invalid        int `json:"invalid"`
	ProviderErrors int `json:"provider_errors"`
}

func (t *Tally) add(s Status) {
	t.Total++
	switch s {
	case Correct:
		t.Correct++
	case Wrong:
		t.Wrong++
	case Invalid:
		t.Invalid++
	default:
		t.ProviderErrors++
	}
}

// Fraction formats a count with its explicit denominator.
func Fraction(n, d int) string {
	if d == 0 {
		return "0/0 (n/a)"
	}
	return fmt.Sprintf("%d/%d (%.1f%%)", n, d, 100*float64(n)/float64(d))
}

// PairTally counts pairs. A pair passes only if both images are correct.
type PairTally struct {
	Total      int `json:"total"`
	Passed     int `json:"passed"`
	WithErrors int `json:"with_provider_errors"`
	// Repeated counts failed pairs in which the same letter was given twice.
	Repeated int `json:"failed_repeating_same_choice"`
}

// FamilySummary is per-family accuracy.
type FamilySummary struct {
	Family scene.Family `json:"family"`
	Cases  Tally        `json:"cases"`
	Pairs  PairTally    `json:"pairs"`
}

// PairResult is the verdict for one pair.
type PairResult struct {
	PairID  string       `json:"pair_id"`
	Family  scene.Family `json:"family"`
	Passed  bool         `json:"passed"`
	Choices [2]string    `json:"choices"`
}

// ModelSummary aggregates one evaluator.
type ModelSummary struct {
	Model       string          `json:"model"`
	Mock        bool            `json:"mock"`
	Cases       Tally           `json:"cases"`
	Pairs       PairTally       `json:"pairs"`
	Families    []FamilySummary `json:"families"`
	PairResults []PairResult    `json:"pair_results"`
	Records     []Record        `json:"records"`
}

// Report is a complete run.
type Report struct {
	CreatedAt time.Time `json:"created_at"`
	Source    Source    `json:"source"`
	Notice    string    `json:"notice"`
	// AnswerMode is set for live runs only.
	AnswerMode AnswerMode       `json:"answer_mode,omitempty"`
	Requests   int              `json:"requests"`
	NotRun     int              `json:"not_run"`
	Settings   factory.Settings `json:"settings"`
	Models     []ModelSummary   `json:"models"`
}

// summarize aggregates finished records. Case figures cover every record; pair
// figures cover only pairs whose two images both finished.
func summarize(name string, mock bool, records []Record) ModelSummary {
	m := ModelSummary{Model: name, Mock: mock, Records: records}
	fam := map[scene.Family]*FamilySummary{}
	get := func(f scene.Family) *FamilySummary {
		if fam[f] == nil {
			fam[f] = &FamilySummary{Family: f}
		}
		return fam[f]
	}
	pairs := map[string][]Record{}
	var order []string
	for _, r := range records {
		m.Cases.add(r.Status)
		get(r.Family).Cases.add(r.Status)
		if pairs[r.PairID] == nil {
			order = append(order, r.PairID)
		}
		pairs[r.PairID] = append(pairs[r.PairID], r)
	}
	for _, id := range order {
		p := pairs[id]
		if len(p) != 2 {
			continue // interrupted run
		}
		res := PairResult{PairID: id, Family: p[0].Family}
		passed := true
		errored := false
		for i, r := range p {
			passed = passed && r.Status == Correct
			errored = errored || r.Status == ProviderError
			if i < 2 {
				res.Choices[i] = r.Choice
			}
		}
		res.Passed = passed
		for _, t := range []*PairTally{&m.Pairs, &get(p[0].Family).Pairs} {
			t.Total++
			if passed {
				t.Passed++
			} else if res.Choices[0] != "" && res.Choices[0] == res.Choices[1] {
				t.Repeated++
			}
			if errored {
				t.WithErrors++
			}
		}
		m.PairResults = append(m.PairResults, res)
	}
	for _, f := range scene.Families {
		if s := fam[f]; s != nil {
			m.Families = append(m.Families, *s)
		}
	}
	return m
}

// Markdown renders a compact run summary.
func (r *Report) Markdown() string {
	var b strings.Builder
	fmt.Fprintf(&b, "# upBeat® Visual Report Benchmark — run summary\n\n**%s**\n\n", r.Notice)
	fams := make([]string, len(r.Settings.Families))
	for i, f := range r.Settings.Families {
		fams[i] = string(f)
	}
	fmt.Fprintf(&b, "- Created: %s\n- Seed %d, %d pair(s) per family, difficulty %s, families %s\n\n",
		r.CreatedAt.Format(time.RFC3339), r.Settings.Seed, r.Settings.PairsPerFamily, r.Settings.Difficulty, strings.Join(fams, ", "))
	if r.AnswerMode != "" {
		fmt.Fprintf(&b, "- Answer mode: **%s**%s\n\n", r.AnswerMode, map[AnswerMode]string{
			ModeFree: " (unconstrained reply)", ModeRestricted: " (reply constrained to A-D by structured output)"}[r.AnswerMode])
	}
	b.WriteString("| Model | Scope | Case accuracy | Paired accuracy | Wrong | Invalid | Provider errors | Failed pairs repeating a choice |\n|---|---|---|---|---|---|---|---|\n")
	row := func(name, scope string, c Tally, p PairTally) {
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %d | %d | %d | %d |\n", name, scope,
			Fraction(c.Correct, c.Total), Fraction(p.Passed, p.Total), c.Wrong, c.Invalid, c.ProviderErrors, p.Repeated)
	}
	for _, m := range r.Models {
		row(m.Model, "all", m.Cases, m.Pairs)
		for _, f := range m.Families {
			row(m.Model, string(f.Family), f.Cases, f.Pairs)
		}
	}
	b.WriteString("\nAccuracy denominators include invalid replies and provider errors.\n\n## Failures\n\n")
	n := 0
	for _, m := range r.Models {
		for _, rec := range m.Records {
			if rec.Status != Correct {
				n++
				detail := rec.Raw
				if rec.Error != "" {
					detail = rec.Error
				}
				detail = strings.NewReplacer("\n", " ", "|", "\\|", "`", "'").Replace(detail)
				fmt.Fprintf(&b, "- %s · %s · %s · expected %s · %s · `%s`\n", m.Model, rec.Family, rec.TaskID, rec.Expected, rec.Status, truncate(detail, 120))
			}
		}
	}
	if n == 0 {
		b.WriteString("None.\n")
	}
	return b.String()
}

// FileTag names result files so that different kinds of run never collide.
func (r *Report) FileTag() string {
	tag := string(r.Source)
	if r.AnswerMode == ModeRestricted {
		tag += "_restricted"
	}
	if r.NotRun > 0 {
		tag += "_incomplete"
	}
	return tag
}

// HasProviderErrors reports whether any request failed at the provider.
func (r *Report) HasProviderErrors() bool {
	return slices.ContainsFunc(r.Models, func(m ModelSummary) bool { return m.Cases.ProviderErrors > 0 })
}
