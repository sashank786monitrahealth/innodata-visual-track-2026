package scene

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"time"
)

// GeneratorVersion is mixed into every seed so that changing generation logic
// changes task identities.
const GeneratorVersion = "1"

// Pair is two scenes that differ in exactly one reasoning-relevant factor.
type Pair struct {
	Family  Family
	Index   int
	Changed string // description of the single changed factor (private)
	Scenes  [2]*Scene
}

// NewRand returns a deterministic generator for the given key parts.
func NewRand(parts ...any) *rand.Rand {
	h := sha256.Sum256([]byte(fmt.Sprint(parts...)))
	return rand.New(rand.NewPCG(binary.LittleEndian.Uint64(h[:8]), binary.LittleEndian.Uint64(h[8:16])))
}

// GeneratePair builds the index-th pair of a family. The same arguments always
// produce the same pair. Both scenes are verified before being returned.
func GeneratePair(seed int64, family Family, index int, diff Difficulty) (*Pair, error) {
	if diff != Standard && diff != Hard {
		return nil, fmt.Errorf("unknown difficulty %q", diff)
	}
	if !slices.Contains(Families, family) {
		return nil, fmt.Errorf("unknown family %q", family)
	}
	r := NewRand("pair|", GeneratorVersion, "|", seed, "|", family, "|", index, "|", diff)
	var lastErr error
	for attempt := 0; attempt < 200; attempt++ {
		var p *Pair
		switch family {
		case FamilyWindowStrip:
			p = genWindow(r, diff)
		case FamilyDate:
			p = genDate(r, diff)
		case FamilyTrend:
			p = genTrend(r, diff)
		}
		p.Family, p.Index = family, index
		a, errA := Solve(p.Scenes[0])
		b, errB := Solve(p.Scenes[1])
		switch {
		case errA != nil:
			lastErr = errA
		case errB != nil:
			lastErr = errB
		case a == b:
			lastErr = ambiguous("pair answers do not differ")
		default:
			return p, nil
		}
	}
	return nil, fmt.Errorf("no unambiguous pair after 200 attempts: %w", lastErr)
}

func recordingID(r *rand.Rand) string { return fmt.Sprintf("SYN-%06d", r.IntN(1_000_000)) }

func randomDay(r *rand.Rand) time.Time {
	return time.Date(2031, 1, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, r.IntN(720))
}

func geometry(r *rand.Rand, tick int) Geometry {
	return Geometry{MarginLeft: 120 + r.IntN(90), MarginRight: 50 + r.IntN(90), PlotHeight: 300 + r.IntN(90), TickMinutes: tick}
}

// spacedMinutes picks n sorted offsets in [lo,hi] (multiples of 5 minutes)
// separated by at least gap.
func spacedMinutes(r *rand.Rand, n, lo, hi, gap int) []int {
	for {
		v := make([]int, n)
		for i := range v {
			v[i] = lo + 5*r.IntN((hi-lo)/5+1)
		}
		slices.Sort(v)
		ok := true
		for i := 1; i < n; i++ {
			ok = ok && v[i]-v[i-1] >= gap
		}
		if ok {
			return v
		}
	}
}

// stripsFor lays out strips in an order that differs from timeline order, and
// never places a target strip at the target's chronological rank.
func stripsFor(r *rand.Rand, events []Event, targets []int) []Strip {
	for {
		perm := r.Perm(len(events)) // perm[position] = chronological rank
		ok := !slices.IsSorted(perm)
		for _, t := range targets {
			ok = ok && perm[t] != t
		}
		if !ok {
			continue
		}
		out := make([]Strip, len(events))
		for pos, rank := range perm {
			out[pos] = Strip{Label: Letters[pos], EventID: events[rank].ID, TraceSeed: r.Uint64()}
		}
		return out
	}
}

// eventIDs returns opaque identifiers that carry no ordering information.
func eventIDs(r *rand.Rand, n int) []string {
	seen := map[string]bool{}
	var out []string
	for len(out) < n {
		id := fmt.Sprintf("ev-%05d", r.IntN(100000))
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

func twoDistinct(r *rand.Rand, n int) (int, int) {
	p := r.Perm(n)
	return p[0], p[1]
}

func genWindow(r *rand.Rand, diff Difficulty) *Pair {
	hours, gap, half, tick := 8+r.IntN(3), 65, 25, 60
	if diff == Hard {
		hours, gap, half, tick = 11+r.IntN(3), 40, 17, 120
	}
	start := randomDay(r).Add(time.Duration(6+r.IntN(24-6-hours)) * time.Hour)
	offs := spacedMinutes(r, 4, 40, hours*60-40, gap)
	ids := eventIDs(r, 4)
	events := make([]Event, 4)
	for i, m := range offs {
		events[i] = Event{ID: ids[i], Time: start.Add(time.Duration(m) * time.Minute)}
	}
	a, b := twoDistinct(r, 4)
	base := Scene{
		Family: FamilyWindowStrip, Difficulty: diff, RecordingID: recordingID(r),
		AxisStart: start, AxisEnd: start.Add(time.Duration(hours) * time.Hour),
		Events: events, Strips: stripsFor(r, events, []int{a, b}), Geometry: geometry(r, tick),
	}
	// Equal window widths; the target is off-centre by a random amount so the
	// window midpoint is not itself the answer.
	jitter := func() time.Duration {
		lim := half - 20
		if diff == Hard {
			lim = half - 13
		}
		return time.Duration(r.IntN(2*lim+1)-lim) * time.Minute
	}
	win := func(i int) *Window {
		c := events[i].Time.Add(jitter())
		h := time.Duration(half) * time.Minute
		return &Window{Start: c.Add(-h), End: c.Add(h)}
	}
	s0, s1 := base, base
	s0.Window, s1.Window = win(a), win(b)
	return &Pair{Changed: "shaded window moved to a different event", Scenes: [2]*Scene{&s0, &s1}}
}

func genDate(r *rand.Rand, diff Difficulty) *Pair {
	gapLo, half, tick := 180, 30, 120
	if diff == Hard {
		gapLo, half, tick = 45, 17, 180
	}
	first := randomDay(r)
	var days []time.Time
	cur := first
	for i := 0; i < 3; i++ {
		days = append(days, cur)
		cur = cur.AddDate(0, 0, 1+r.IntN(3))
	}
	empty := r.IntN(3)
	var used []time.Time
	for i, d := range days {
		if i != empty {
			used = append(used, d)
		}
	}
	t1 := 7*60 + 5*r.IntN(60)
	span := 60
	if diff == Hard {
		span = 20
	}
	t2 := t1 + gapLo + 5*r.IntN(span/5+1)
	ids := eventIDs(r, 4)
	var events []Event
	for _, d := range used {
		for _, m := range []int{t1, t2} {
			events = append(events, Event{ID: ids[len(events)], Time: d.Add(time.Duration(m) * time.Minute)})
		}
	}
	// events: [d0t1, d0t2, d1t1, d1t2], already chronological. The pair keeps
	// the clock time and switches only the date.
	a := r.IntN(2)
	b := a + 2
	if r.IntN(2) == 1 {
		a, b = b, a
	}
	base := Scene{
		Family: FamilyDate, Difficulty: diff, RecordingID: recordingID(r),
		AxisStart: first.Add(6 * time.Hour), AxisEnd: first.Add(22 * time.Hour),
		Days: days, Events: events, Strips: stripsFor(r, events, []int{a, b}), Geometry: geometry(r, tick),
	}
	h := time.Duration(half) * time.Minute
	lim := 10
	if diff == Hard {
		lim = 4
	}
	offset := time.Duration(r.IntN(2*lim+1)-lim) * time.Minute
	win := func(i int) *Window {
		c := events[i].Time.Add(offset)
		return &Window{Start: c.Add(-h), End: c.Add(h)}
	}
	s0, s1 := base, base
	s0.Window, s1.Window = win(a), win(b)
	return &Pair{Changed: "shaded window moved to the same clock time on a different date", Scenes: [2]*Scene{&s0, &s1}}
}

type shape int

const (
	flat       shape = iota
	riseAfter        // rises during [t, t+20]: the only qualifying shape
	riseBefore       // rises during [t-20, t], then settles back
	fallAfter        // drops during [t, t+20]
)

func ramp(x, from, to float64) float64 { return math.Max(0, math.Min(1, (x-from)/(to-from))) }

func (k shape) offset(m, amp float64) float64 {
	switch k {
	case riseAfter:
		return amp * (ramp(m, 1, 18) - ramp(m, 28, 44))
	case riseBefore:
		return amp * (ramp(m, -19, -2) - ramp(m, 4, 19))
	case fallAfter:
		return -amp * (ramp(m, 1, 18) - ramp(m, 28, 44))
	}
	return 0
}

func genTrend(r *rand.Rand, diff Difficulty) *Pair {
	hours, gap, tick, noise := 7+r.IntN(2), 80, 60, 1.2
	ampLo := 27.0
	if diff == Hard {
		hours, gap, tick, noise = 9+r.IntN(2), 75, 60, 2.2
		ampLo = 25.0
	}
	start := randomDay(r).Add(time.Duration(6+r.IntN(8)) * time.Hour)
	offs := spacedMinutes(r, 4, 40, hours*60-60, gap)
	ids := eventIDs(r, 4)
	labels := r.Perm(4) // letters are shuffled across timeline order
	events := make([]Event, 4)
	for i, m := range offs {
		events[i] = Event{ID: ids[i], Time: start.Add(time.Duration(m) * time.Minute), Label: Letters[labels[i]]}
	}
	a, b := twoDistinct(r, 4)
	// Non-target events carry distractors; the pair swaps the shapes of a and b.
	shapes := make([]shape, 4)
	distractors := []shape{riseBefore, fallAfter, flat}
	r.Shuffle(len(distractors), func(i, j int) { distractors[i], distractors[j] = distractors[j], distractors[i] })
	if distractors[0] == flat { // the swapped partner should look eventful
		distractors[0], distractors[1] = distractors[1], distractors[0]
	}
	k := 0
	for i := range shapes {
		switch i {
		case a:
			shapes[i] = riseAfter
		case b:
			shapes[i] = distractors[0]
		default:
			k++
			shapes[i] = distractors[k]
		}
	}
	amp := ampLo + float64(r.IntN(7))
	baseHR := 66 + float64(r.IntN(16))
	phase := r.Float64() * 2 * math.Pi
	n := hours*60 + 1
	background := make([]float64, n)
	for m := range background {
		background[m] = baseHR + 1.5*math.Sin(2*math.Pi*float64(m)/300+phase) + noise*(r.Float64()*2-1)
	}
	build := func(sh []shape) *Scene {
		hr := make([]float64, n)
		for m := range hr {
			v := background[m]
			for i := range events {
				v += sh[i].offset(float64(m-offs[i]), amp)
			}
			hr[m] = math.Round(v*10) / 10
		}
		return &Scene{
			Family: FamilyTrend, Difficulty: diff, AxisStart: start, AxisEnd: start.Add(time.Duration(hours) * time.Hour),
			Events: events, HR: hr,
		}
	}
	swapped := slices.Clone(shapes)
	swapped[a], swapped[b] = swapped[b], swapped[a]
	s0, s1 := build(shapes), build(swapped)
	g, rid := geometry(r, tick), recordingID(r)
	for _, s := range []*Scene{s0, s1} {
		s.Geometry, s.RecordingID = g, rid
	}
	return &Pair{Changed: "heart-rate shapes swapped between two events", Scenes: [2]*Scene{s0, s1}}
}
