package scene

import (
	"errors"
	"fmt"
	"time"
)

// ErrAmbiguous is returned whenever a scene does not have exactly one answer
// with a safe visual margin.
var ErrAmbiguous = errors.New("ambiguous scene")

func ambiguous(format string, a ...any) error {
	return fmt.Errorf("%w: %s", ErrAmbiguous, fmt.Sprintf(format, a...))
}

// margins returns the minimum visual separations for a difficulty.
func margins(d Difficulty) (minGap, windowClear time.Duration, riseMin, otherMax float64) {
	if d == Hard {
		return 40 * time.Minute, 12 * time.Minute, 19, 9
	}
	return 60 * time.Minute, 18 * time.Minute, 22, 7
}

// Solve derives the reference answer from scene data only. It never consults a
// model and does not trust any value recorded by the generator.
func Solve(s *Scene) (string, error) {
	if len(s.Events) != 4 {
		return "", ambiguous("want 4 events, have %d", len(s.Events))
	}
	ids := map[string]bool{}
	for _, e := range s.Events {
		if ids[e.ID] {
			return "", ambiguous("duplicate event id %s", e.ID)
		}
		ids[e.ID] = true
		if s.Family != FamilyDate && (e.Time.Before(s.AxisStart) || e.Time.After(s.AxisEnd)) {
			return "", ambiguous("event %s is off the axis", e.ID)
		}
	}
	switch s.Family {
	case FamilyWindowStrip, FamilyDate:
		return solveWindow(s)
	case FamilyTrend:
		return solveTrend(s)
	}
	return "", fmt.Errorf("unknown family %q", s.Family)
}

func solveWindow(s *Scene) (string, error) {
	if s.Window == nil || !s.Window.End.After(s.Window.Start) {
		return "", ambiguous("missing or empty window")
	}
	minGap, clear, _, _ := margins(s.Difficulty)
	if err := checkSeparation(s, minGap); err != nil {
		return "", err
	}
	var inside []Event
	for _, e := range s.Events {
		in := s.Window.Contains(e.Time)
		// Every event must sit clearly inside or clearly outside.
		for _, edge := range []time.Time{s.Window.Start, s.Window.End} {
			if sameDay(e.Time, edge) && absDur(e.Time.Sub(edge)) < clear {
				return "", ambiguous("event %s is %v from a window edge", e.ID, absDur(e.Time.Sub(edge)))
			}
		}
		if in {
			inside = append(inside, e)
		}
	}
	if len(inside) != 1 {
		return "", ambiguous("window contains %d events", len(inside))
	}
	if len(s.Strips) != 4 {
		return "", ambiguous("want 4 strips, have %d", len(s.Strips))
	}
	// Each strip must show a distinct event, and displayed timestamps must be unique.
	shown := map[string]bool{}
	stamps := map[string]bool{}
	answer := ""
	for i, st := range s.Strips {
		if st.Label != Letters[i] {
			return "", ambiguous("strip %d labelled %q", i, st.Label)
		}
		e, ok := s.EventByID(st.EventID)
		if !ok || shown[st.EventID] {
			return "", ambiguous("strip %s has a missing or repeated event", st.Label)
		}
		shown[st.EventID] = true
		key := e.Time.Format("2006-01-02 15:04")
		if stamps[key] {
			return "", ambiguous("two strips show timestamp %s", key)
		}
		stamps[key] = true
		if st.EventID == inside[0].ID {
			answer = st.Label
		}
	}
	if s.Family == FamilyDate {
		if err := checkDateCrossing(s); err != nil {
			return "", err
		}
	}
	return answer, nil
}

func checkSeparation(s *Scene, minGap time.Duration) error {
	for i, a := range s.Events {
		for _, b := range s.Events[i+1:] {
			// In the date family each date has its own lane, so equal clock
			// times on different dates are intended and unambiguous.
			if s.Family == FamilyDate && !sameDay(a.Time, b.Time) {
				continue
			}
			if absDur(a.Time.Sub(b.Time)) < minGap {
				return ambiguous("events %s and %s are closer than %v", a.ID, b.ID, minGap)
			}
		}
	}
	return nil
}

// checkDateCrossing requires that neither the date alone nor the clock time
// alone identifies any event.
func checkDateCrossing(s *Scene) error {
	byDate, byClock := map[string]int{}, map[string]int{}
	lanes := map[string]bool{}
	for _, d := range s.Days {
		lanes[d.Format("2006-01-02")] = true
	}
	for _, e := range s.Events {
		d := e.Time.Format("2006-01-02")
		if !lanes[d] {
			return ambiguous("event %s has no date lane", e.ID)
		}
		byDate[d]++
		byClock[e.Time.Format("15:04")]++
	}
	for _, m := range []map[string]int{byDate, byClock} {
		if len(m) != 2 {
			return ambiguous("date family needs 2 dates crossed with 2 clock times")
		}
		for k, n := range m {
			if n != 2 {
				return ambiguous("%s appears %d times, want 2", k, n)
			}
		}
	}
	return nil
}

// Rise returns HR(event+20min) - HR(event).
func Rise(s *Scene, e Event) (float64, error) {
	i := int(e.Time.Sub(s.AxisStart) / time.Minute)
	j := i + CompareMinutes
	if i < 0 || j >= len(s.HR) {
		return 0, ambiguous("comparison interval for %s leaves the chart", e.ID)
	}
	return s.HR[j] - s.HR[i], nil
}

func solveTrend(s *Scene) (string, error) {
	minGap, _, riseMin, otherMax := margins(s.Difficulty)
	if err := checkSeparation(s, minGap); err != nil {
		return "", err
	}
	labels := map[string]bool{}
	var winners []string
	for _, e := range s.Events {
		if !isLetter(e.Label) || labels[e.Label] {
			return "", ambiguous("bad or repeated event label %q", e.Label)
		}
		labels[e.Label] = true
		d, err := Rise(s, e)
		if err != nil {
			return "", err
		}
		switch {
		case d >= riseMin:
			winners = append(winners, e.Label)
		case d > otherMax:
			return "", ambiguous("event %s rises %.1f bpm, too close to the %.0f bpm threshold", e.Label, d, RiseThreshold)
		}
	}
	if len(winners) != 1 {
		return "", ambiguous("%d events qualify", len(winners))
	}
	return winners[0], nil
}

func isLetter(s string) bool { return s == "A" || s == "B" || s == "C" || s == "D" }

func sameDay(a, b time.Time) bool { return a.Format("2006-01-02") == b.Format("2006-01-02") }

func absDur(d time.Duration) time.Duration {
	if d < 0 {
		return -d
	}
	return d
}
