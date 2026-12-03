package render

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"

	"upbeat-visual-task-factory/internal/scene"
)

func each(t *testing.T, seeds int64, fn func(t *testing.T, s *scene.Scene, r *Result)) {
	t.Helper()
	for _, d := range []scene.Difficulty{scene.Standard, scene.Hard} {
		for _, f := range scene.Families {
			for seed := int64(0); seed < seeds; seed++ {
				p, err := scene.GeneratePair(seed, f, 0, d)
				if err != nil {
					t.Fatal(err)
				}
				for _, s := range p.Scenes {
					r, err := Render(s)
					if err != nil {
						t.Fatal(err)
					}
					fn(t, s, r)
				}
			}
		}
	}
}

func TestNoClippedOrOverlappingText(t *testing.T) {
	page := image.Rect(0, 0, Width, Height)
	each(t, 15, func(t *testing.T, s *scene.Scene, r *Result) {
		for i, a := range r.Texts {
			if !a.Rect.In(page) {
				t.Fatalf("%s: clipped text %q at %v", s.Family, a.Text, a.Rect)
			}
			for _, b := range r.Texts[i+1:] {
				if a.Text != "*" && b.Text != "*" && a.Rect.Inset(1).Overlaps(b.Rect.Inset(1)) {
					t.Fatalf("%s: text %q overlaps %q (%v %v)", s.Family, a.Text, b.Text, a.Rect, b.Rect)
				}
			}
		}
	})
}

func TestRenderIsDeterministic(t *testing.T) {
	p, err := scene.GeneratePair(11, scene.FamilyDate, 0, scene.Standard)
	if err != nil {
		t.Fatal(err)
	}
	a, _ := Render(p.Scenes[0])
	b, _ := Render(p.Scenes[0])
	if !bytes.Equal(a.PNG, b.PNG) {
		t.Fatal("same scene rendered differently")
	}
}

// TestPixelsAgreeWithAnswer re-derives window-family answers from the PNG: it
// locates the shaded area by colour and checks which drawn marker lies inside.
func TestPixelsAgreeWithAnswer(t *testing.T) {
	each(t, 10, func(t *testing.T, s *scene.Scene, r *Result) {
		if s.Window == nil {
			return
		}
		img, err := png.Decode(bytes.NewReader(r.PNG))
		if err != nil {
			t.Fatal(err)
		}
		same := func(x, y int, c color.RGBA) bool {
			return color.RGBAModel.Convert(img.At(x, y)).(color.RGBA) == c
		}
		var shade image.Rectangle
		// Scan downwards and stop at the first gap, so the legend swatch below
		// the timeline is not counted.
		for y := 150; y < 700; y++ {
			found := false
			for x := 0; x < Width; x++ {
				if same(x, y, ShadeColor) {
					shade = shade.Union(image.Rect(x, y, x+1, y+1))
					found = true
				}
			}
			if !found && !shade.Empty() {
				break
			}
		}
		var inside []int
		for i, m := range r.Markers {
			if !same(m.X+6, m.Y, MarkerColor) {
				t.Fatalf("marker %d not visible at %v", i, m)
			}
			if m.In(shade) {
				inside = append(inside, i)
			}
		}
		if len(r.Markers) != 4 || len(inside) != 1 {
			t.Fatalf("%s: pixels show %d markers, %d inside shade %v", s.Family, len(r.Markers), len(inside), shade)
		}
		want, err := scene.Solve(s)
		if err != nil {
			t.Fatal(err)
		}
		for _, st := range s.Strips {
			if st.EventID == s.Events[inside[0]].ID && st.Label != want {
				t.Fatalf("pixels say %s, solver says %s", st.Label, want)
			}
		}
	})
}
