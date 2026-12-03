package scene

import (
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"
)

func TestReproducibleFromSeed(t *testing.T) {
	for _, f := range Families {
		a, err := GeneratePair(7, f, 0, Standard)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := GeneratePair(7, f, 0, Standard)
		if !reflect.DeepEqual(a, b) {
			t.Errorf("%s: same seed produced different pairs", f)
		}
		c, _ := GeneratePair(8, f, 0, Standard)
		if reflect.DeepEqual(a.Scenes, c.Scenes) {
			t.Errorf("%s: different seeds produced identical scenes", f)
		}
	}
}

func TestManySeedsHaveOneAnswerAndPairInvariants(t *testing.T) {
	for _, d := range []Difficulty{Standard, Hard} {
		for _, f := range Families {
			seen := map[string]int{}
			for seed := int64(0); seed < 300; seed++ {
				p, err := GeneratePair(seed, f, 0, d)
				if err != nil {
					t.Fatalf("%s %s seed %d: %v", f, d, seed, err)
				}
				s0, s1 := p.Scenes[0], p.Scenes[1]
				a, err0 := Solve(s0)
				b, err1 := Solve(s1)
				if err0 != nil || err1 != nil || a == b {
					t.Fatalf("%s seed %d: answers %q %q errors %v %v", f, seed, a, b, err0, err1)
				}
				seen[a]++
				seen[b]++
				if s0.Question() != s1.Question() || !slices.Equal(s0.Strips, s1.Strips) || !slices.Equal(s0.Events, s1.Events) {
					t.Fatalf("%s seed %d: pair changed more than the intended factor", f, seed)
				}
				if s0.RecordingID != s1.RecordingID || s0.Geometry != s1.Geometry {
					t.Fatalf("%s seed %d: page differs between pair images", f, seed)
				}
				if f == FamilyDate {
					x, y := windowed(s0), windowed(s1)
					if x.Time.Format("15:04") != y.Time.Format("15:04") || sameDay(x.Time, y.Time) {
						t.Fatalf("seed %d: date pair must keep the clock time and change the date", seed)
					}
				}
				if f != FamilyTrend {
					for _, sc := range p.Scenes {
						w := windowed(sc)
						rank := slices.IndexFunc(sc.Events, func(e Event) bool { return e.ID == w.ID })
						ans, _ := Solve(sc)
						if Letters[rank] == ans {
							t.Fatalf("%s seed %d: answer matches the positional shortcut", f, seed)
						}
					}
				}
			}
			for _, l := range Letters {
				if seen[l] < 90 { // uniform would be 150 of 600
					t.Errorf("%s %s: letter %s only answered %d/600 times", f, d, l, seen[l])
				}
			}
		}
	}
}

func windowed(s *Scene) Event {
	for _, e := range s.Events {
		if s.Window.Contains(e.Time) {
			return e
		}
	}
	return Event{}
}

func fresh(t *testing.T, f Family) *Scene {
	t.Helper()
	p, err := GeneratePair(3, f, 0, Standard)
	if err != nil {
		t.Fatal(err)
	}
	s := *p.Scenes[0]
	s.Events, s.Strips, s.HR = slices.Clone(s.Events), slices.Clone(s.Strips), slices.Clone(s.HR)
	if s.Window != nil {
		w := *s.Window
		s.Window = &w
	}
	return &s
}

func TestAmbiguousScenesAreRejected(t *testing.T) {
	cases := map[string]func(t *testing.T) *Scene{
		"window holds every event": func(t *testing.T) *Scene {
			s := fresh(t, FamilyWindowStrip)
			s.Window = &Window{s.AxisStart.Add(-time.Hour), s.AxisEnd.Add(time.Hour)}
			return s
		},
		"window holds no event": func(t *testing.T) *Scene {
			s := fresh(t, FamilyWindowStrip)
			s.Window = &Window{s.AxisStart, s.AxisStart.Add(time.Minute)}
			return s
		},
		"event on window edge": func(t *testing.T) *Scene {
			s := fresh(t, FamilyWindowStrip)
			s.Window.Start = windowed(s).Time.Add(-time.Minute)
			return s
		},
		"two strips show one event": func(t *testing.T) *Scene {
			s := fresh(t, FamilyWindowStrip)
			s.Strips[1].EventID = s.Strips[0].EventID
			return s
		},
		"tied events": func(t *testing.T) *Scene {
			s := fresh(t, FamilyWindowStrip)
			s.Events[1].Time = s.Events[0].Time
			return s
		},
		"date not crossed with time": func(t *testing.T) *Scene {
			s := fresh(t, FamilyDate)
			i := slices.IndexFunc(s.Events, func(e Event) bool { return !s.Window.Contains(e.Time) })
			s.Events[i].Time = s.Events[i].Time.Add(3 * time.Minute)
			return s
		},
		"no rising event": func(t *testing.T) *Scene {
			s := fresh(t, FamilyTrend)
			for i := range s.HR {
				s.HR[i] = 70
			}
			return s
		},
		"two rising events": func(t *testing.T) *Scene {
			s := fresh(t, FamilyTrend)
			for i := range s.HR {
				s.HR[i] = 70
			}
			for _, e := range s.Events[:2] {
				s.HR[int(e.Time.Sub(s.AxisStart)/time.Minute)+CompareMinutes] = 100
			}
			return s
		},
		"rise too close to threshold": func(t *testing.T) *Scene {
			s := fresh(t, FamilyTrend)
			for i := range s.HR {
				s.HR[i] = 70
			}
			at := func(k int) int { return int(s.Events[k].Time.Sub(s.AxisStart)/time.Minute) + CompareMinutes }
			s.HR[at(0)], s.HR[at(1)] = 100, 84
			return s
		},
	}
	for name, mk := range cases {
		t.Run(name, func(t *testing.T) {
			if a, err := Solve(mk(t)); !errors.Is(err, ErrAmbiguous) {
				t.Fatalf("want ErrAmbiguous, got answer %q err %v", a, err)
			}
		})
	}
}
