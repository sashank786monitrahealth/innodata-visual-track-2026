// Package scene holds the typed scene that is the single source of truth for
// both rendering and reference answers, plus its seeded generator and verifier.
package scene

import "time"

// Family identifies a visual task family.
type Family string

const (
	FamilyWindowStrip Family = "window_strip"
	FamilyTrend       Family = "trend_alignment"
	FamilyDate        Family = "date_disambiguation"
)

// Families lists every family in a stable order.
var Families = []Family{FamilyWindowStrip, FamilyTrend, FamilyDate}

// Difficulty controls spacing and signal-to-noise settings.
type Difficulty string

const (
	Standard Difficulty = "standard"
	Hard     Difficulty = "hard"
)

// Letters are the only accepted answer choices.
var Letters = []string{"A", "B", "C", "D"}

// Trend comparison rule, stated verbatim in the question.
const (
	CompareMinutes = 20
	RiseThreshold  = 15.0
)

// Questions. Both variants of a pair always carry the identical string.
const (
	QuestionWindow = "Which ECG strip corresponds to the event inside the shaded window? Reply with A, B, C, or D."
	QuestionDate   = "Which ECG strip corresponds to the event inside the shaded window? Use both the date and the time. Reply with A, B, C, or D."
	QuestionTrend  = "Which labeled event is immediately followed by a rising heart-rate trend? Compare the heart rate at the event time with the heart rate 20 minutes later; the qualifying event shows a rise of at least 15 bpm. Reply with A, B, C, or D."
)

// Event is one marker on the timeline. Label is only set for the trend family,
// where the event letters themselves are the answer choices.
type Event struct {
	ID    string    `json:"id"`
	Time  time.Time `json:"time"`
	Label string    `json:"label,omitempty"`
}

// Strip is a displayed ECG preview. EventID is private ground truth.
type Strip struct {
	Label     string `json:"label"`
	EventID   string `json:"event_id"`
	TraceSeed uint64 `json:"trace_seed"`
}

// Window is the shaded interval. Day is the lane date (date family) and is
// implied by Start otherwise.
type Window struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

// Contains reports whether t lies strictly inside the window.
func (w Window) Contains(t time.Time) bool { return t.After(w.Start) && t.Before(w.End) }

// Geometry holds layout choices that change where evidence sits on the page.
type Geometry struct {
	MarginLeft  int `json:"margin_left"`
	MarginRight int `json:"margin_right"`
	PlotHeight  int `json:"plot_height"`
	TickMinutes int `json:"tick_minutes"`
}

// Scene is everything needed to draw one image and derive its answer.
type Scene struct {
	Family      Family     `json:"family"`
	Difficulty  Difficulty `json:"difficulty"`
	RecordingID string     `json:"recording_id"`

	// AxisStart/AxisEnd bound the shared time axis. For the date family only
	// the clock time of day is meaningful and Days lists the lane dates.
	AxisStart time.Time   `json:"axis_start"`
	AxisEnd   time.Time   `json:"axis_end"`
	Days      []time.Time `json:"days,omitempty"`

	Events []Event `json:"events"`
	Strips []Strip `json:"strips,omitempty"`
	Window *Window `json:"window,omitempty"`
	// HR holds one heart-rate sample per minute starting at AxisStart.
	HR       []float64 `json:"hr,omitempty"`
	Geometry Geometry  `json:"geometry"`
}

// EventByID returns the event with the given ID.
func (s *Scene) EventByID(id string) (Event, bool) {
	for _, e := range s.Events {
		if e.ID == id {
			return e, true
		}
	}
	return Event{}, false
}

// Question returns the fixed question for the scene family.
func (s *Scene) Question() string {
	switch s.Family {
	case FamilyTrend:
		return QuestionTrend
	case FamilyDate:
		return QuestionDate
	default:
		return QuestionWindow
	}
}
