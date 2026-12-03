// Package render draws a scene to a PNG page using only embedded Go fonts, so
// output does not depend on anything installed on the host.
package render

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"sync"
	"time"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"

	"upbeat-visual-task-factory/internal/scene"
)

// Page size in pixels.
const (
	Width  = 1600
	Height = 1200
)

// Colours used by the page; exported ones are used by pixel-level tests.
var (
	ShadeColor  = color.RGBA{255, 222, 120, 255}
	MarkerColor = color.RGBA{196, 30, 58, 255}
	ink         = color.RGBA{22, 28, 36, 255}
	muted       = color.RGBA{90, 100, 112, 255}
	gridMajor   = color.RGBA{188, 196, 206, 255}
	gridMinor   = color.RGBA{228, 232, 238, 255}
	paperGrid   = color.RGBA{222, 222, 222, 255}
	paperBold   = color.RGBA{165, 165, 165, 255}
	hrColor     = color.RGBA{20, 20, 20, 255}
	brandRed    = color.RGBA{200, 22, 29, 255}
	heading     = color.RGBA{0, 122, 178, 255}
	white       = color.RGBA{255, 255, 255, 255}
)

// TextBox records where a string was drawn, for clipping and overlap checks.
type TextBox struct {
	Text string
	Rect image.Rectangle
}

// Result is a rendered page plus its layout facts.
type Result struct {
	PNG     []byte
	Texts   []TextBox
	Markers []image.Point   // marker centres, in scene.Events order
	Shade   image.Rectangle // shaded window, empty if none
}

var (
	faceMu sync.Mutex // opentype faces are not safe for concurrent use
	faces  = map[string]font.Face{}
)

func face(bold bool, size float64) font.Face {
	key := fmt.Sprint(bold, size)
	if f, ok := faces[key]; ok {
		return f
	}
	data := goregular.TTF
	if bold {
		data = gobold.TTF
	}
	parsed, err := opentype.Parse(data)
	if err != nil {
		panic(err) // embedded font: cannot fail at runtime
	}
	f, err := opentype.NewFace(parsed, &opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		panic(err)
	}
	faces[key] = f
	return f
}

type canvas struct {
	img *image.RGBA
	res *Result
}

func (c *canvas) fill(x0, y0, x1, y1 int, col color.Color) {
	draw.Draw(c.img, image.Rect(x0, y0, x1, y1), image.NewUniform(col), image.Point{}, draw.Src)
}

func (c *canvas) frame(r image.Rectangle, col color.Color) {
	c.fill(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+2, col)
	c.fill(r.Min.X, r.Max.Y-2, r.Max.X, r.Max.Y, col)
	c.fill(r.Min.X, r.Min.Y, r.Min.X+2, r.Max.Y, col)
	c.fill(r.Max.X-2, r.Min.Y, r.Max.X, r.Max.Y, col)
}

// line draws an anti-aliasing-free thick segment.
func (c *canvas) line(x0, y0, x1, y1 float64, w int, col color.Color) {
	steps := int(math.Max(math.Abs(x1-x0), math.Abs(y1-y0))) + 1
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		x, y := int(math.Round(x0+(x1-x0)*t))-w/2, int(math.Round(y0+(y1-y0)*t))-w/2
		c.fill(x, y, x+w, y+w, col)
	}
}

func (c *canvas) disc(cx, cy, r int, col color.Color) {
	for y := -r; y <= r; y++ {
		for x := -r; x <= r; x++ {
			if x*x+y*y <= r*r {
				c.img.Set(cx+x, cy+y, col)
			}
		}
	}
}

type align int

const (
	left align = iota
	center
	right
)

// text draws s with its baseline at y.
func (c *canvas) text(x, y int, s string, size float64, bold bool, col color.Color, a align) {
	f := face(bold, size)
	w := font.MeasureString(f, s).Ceil()
	switch a {
	case center:
		x -= w / 2
	case right:
		x -= w
	}
	d := font.Drawer{Dst: c.img, Src: image.NewUniform(col), Face: f, Dot: fixed.P(x, y)}
	d.DrawString(s)
	m := f.Metrics()
	c.res.Texts = append(c.res.Texts, TextBox{s, image.Rect(x, y-m.Ascent.Ceil()+2, x+w, y+m.Descent.Ceil()-1)})
}

func fmtDate(t time.Time) string { return t.Format("02 Jan 2006") }

// Render draws the page for a scene. It reads only what is meant to be visible:
// it never marks which strip or event is correct.
func Render(s *scene.Scene) (*Result, error) {
	faceMu.Lock()
	defer faceMu.Unlock()
	c := &canvas{img: image.NewRGBA(image.Rect(0, 0, Width, Height)), res: &Result{}}
	c.fill(0, 0, Width, Height, white)
	c.fill(40, 20, Width-40, 22, ink)
	c.text(40, 64, "upBeat®", 36, true, brandRed, left)
	c.text(200, 64, "Summary Report — SYNTHETIC", 32, true, ink, left)
	c.text(Width-40, 62, "Recording "+s.RecordingID, 24, false, ink, right)
	c.fill(40, 84, Width-40, 86, ink)

	switch s.Family {
	case scene.FamilyWindowStrip:
		c.text(40, 128, "Date: "+fmtDate(s.AxisStart)+"   ·   Event timeline (time of day)", 26, true, heading, left)
		g := s.Geometry
		plot := image.Rect(g.MarginLeft, 160, Width-g.MarginRight, 160+g.PlotHeight)
		c.timeline(s, plot)
		c.strips(s, plot.Max.Y+104)
	case scene.FamilyDate:
		c.text(40, 128, "Event timeline — one row per date (time of day)", 26, true, heading, left)
		g := s.Geometry
		plot := image.Rect(g.MarginLeft+90, 160, Width-g.MarginRight, 160+g.PlotHeight)
		c.dayLanes(s, plot)
		c.strips(s, plot.Max.Y+104)
	case scene.FamilyTrend:
		if len(s.HR) < 2 {
			return nil, fmt.Errorf("trend scene without heart-rate samples")
		}
		c.text(40, 128, "Date: "+fmtDate(s.AxisStart)+"   ·   Event timeline and heart-rate trend share one time axis", 26, true, heading, left)
		c.trend(s)
	default:
		return nil, fmt.Errorf("unknown family %q", s.Family)
	}
	c.text(Width/2, Height-14, "Fabricated data for a visual-reasoning benchmark. Not a medical record. Not for clinical use.", 19, false, muted, center)

	var buf bytes.Buffer
	if err := png.Encode(&buf, c.img); err != nil {
		return nil, err
	}
	c.res.PNG = buf.Bytes()
	return c.res, nil
}

func xAt(plot image.Rectangle, from, to, t time.Time) int {
	return plot.Min.X + int(math.Round(float64(t.Sub(from))/float64(to.Sub(from))*float64(plot.Dx())))
}

// ticks draws vertical grid lines and HH:MM labels below the plot.
func (c *canvas) ticks(from, to time.Time, plot image.Rectangle, major, minor int, top, bottom, labelY int) {
	for t := from; !t.After(to); t = t.Add(time.Duration(minor) * time.Minute) {
		x := xAt(plot, from, to, t)
		if int(t.Sub(from)/time.Minute)%major == 0 {
			c.fill(x-1, top, x+1, bottom+8, gridMajor)
			if labelY > 0 {
				c.text(x, labelY, t.Format("15:04"), 21, false, ink, center)
			}
		} else {
			c.fill(x, top, x+1, bottom, gridMinor)
		}
	}
}

func (c *canvas) marker(x, y int) {
	c.fill(x-2, y-34, x+2, y, MarkerColor)
	c.disc(x, y-40, 11, MarkerColor)
	c.res.Markers = append(c.res.Markers, image.Pt(x, y-40))
}

func (c *canvas) timeline(s *scene.Scene, plot image.Rectangle) {
	if w := s.Window; w != nil {
		c.res.Shade = image.Rect(xAt(plot, s.AxisStart, s.AxisEnd, w.Start), plot.Min.Y, xAt(plot, s.AxisStart, s.AxisEnd, w.End), plot.Max.Y)
		c.fill(c.res.Shade.Min.X, plot.Min.Y, c.res.Shade.Max.X, plot.Max.Y, ShadeColor)
	}
	minor := s.Geometry.TickMinutes / 4
	c.ticks(s.AxisStart, s.AxisEnd, plot, s.Geometry.TickMinutes, minor, plot.Min.Y, plot.Max.Y, plot.Max.Y+34)
	base := plot.Min.Y + plot.Dy()*2/3
	c.fill(plot.Min.X, base, plot.Max.X, base+3, ink)
	for _, e := range s.Events {
		c.marker(xAt(plot, s.AxisStart, s.AxisEnd, e.Time), base)
	}
	c.frame(plot, ink)
	c.legend(plot.Max.Y + 66)
}

func (c *canvas) legend(y int) {
	c.fill(40, y-16, 70, y+2, ShadeColor)
	c.text(80, y, "shaded window", 19, false, muted, left)
	c.disc(252, y-7, 8, MarkerColor)
	c.text(268, y, "recorded event", 19, false, muted, left)
}

func (c *canvas) dayLanes(s *scene.Scene, plot image.Rectangle) {
	n := len(s.Days)
	lane := plot.Dy() / n
	plot.Max.Y = plot.Min.Y + lane*n
	dayStart := func(d time.Time) (time.Time, time.Time) {
		base := time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.UTC)
		return base.Add(s.AxisStart.Sub(s.Days[0])), base.Add(s.AxisEnd.Sub(s.Days[0]))
	}
	if w := s.Window; w != nil {
		for i, d := range s.Days {
			if fmtDate(d) == fmtDate(w.Start) {
				from, to := dayStart(d)
				c.res.Shade = image.Rect(xAt(plot, from, to, w.Start), plot.Min.Y+i*lane+4, xAt(plot, from, to, w.End), plot.Min.Y+(i+1)*lane-4)
				c.fill(c.res.Shade.Min.X, c.res.Shade.Min.Y, c.res.Shade.Max.X, c.res.Shade.Max.Y, ShadeColor)
			}
		}
	}
	c.ticks(s.AxisStart, s.AxisEnd, plot, s.Geometry.TickMinutes, 30, plot.Min.Y, plot.Max.Y, plot.Max.Y+34)
	for i, d := range s.Days {
		y := plot.Min.Y + i*lane
		c.fill(40, y, plot.Max.X, y+2, ink)
		c.text(plot.Min.X-14, y+lane/2+8, fmtDate(d), 23, true, ink, right)
		c.fill(plot.Min.X, y+lane*3/4, plot.Max.X, y+lane*3/4+2, muted)
	}
	// Markers are drawn in scene.Events order so Markers[i] matches Events[i].
	for _, e := range s.Events {
		for i, d := range s.Days {
			if fmtDate(d) == fmtDate(e.Time) {
				from, to := dayStart(d)
				c.marker(xAt(plot, from, to, e.Time), plot.Min.Y+i*lane+lane*3/4)
			}
		}
	}
	c.fill(40, plot.Max.Y-2, plot.Max.X, plot.Max.Y, ink)
	c.fill(plot.Min.X, plot.Min.Y, plot.Min.X+2, plot.Max.Y, ink)
	c.fill(plot.Max.X-2, plot.Min.Y, plot.Max.X, plot.Max.Y, ink)
	c.legend(plot.Max.Y + 66)
}

// strips draws the four ECG previews in a 2x2 grid in label order.
func (c *canvas) strips(s *scene.Scene, top int) {
	c.text(40, top, "ECG strip previews (8 s, single lead, synthetic)", 26, true, heading, left)
	top += 18
	const gapX, gapY = 30, 20
	w := (Width - 80 - gapX) / 2
	h := (Height - 50 - top - gapY) / 2
	for i, st := range s.Strips {
		x, y := 40+(i%2)*(w+gapX), top+(i/2)*(h+gapY)
		r := image.Rect(x, y, x+w, y+h)
		e, _ := s.EventByID(st.EventID)
		c.fill(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+46, gridMinor)
		c.text(x+16, y+34, "Strip "+st.Label, 29, true, ink, left)
		c.text(r.Max.X-16, y+33, fmtDate(e.Time)+"   "+e.Time.Format("15:04"), 26, true, ink, right)
		c.trace(image.Rect(x, y+46, r.Max.X, r.Max.Y), st.TraceSeed)
		c.text(x+14, r.Max.Y-10, "25 mm/s · synthetic", 17, false, ink, left)
		c.frame(r, ink)
	}
}

// trace draws a fabricated ECG-like waveform. Its shape depends only on the
// strip's random seed, never on whether the strip is the answer.
func (c *canvas) trace(r image.Rectangle, seed uint64) {
	for i, x := 0, r.Min.X; x < r.Max.X; i, x = i+1, x+15 {
		col := paperGrid
		if i%5 == 0 {
			col = paperBold
		}
		c.fill(x, r.Min.Y, x+1, r.Max.Y, col)
	}
	for i, y := 0, r.Min.Y; y < r.Max.Y; i, y = i+1, y+15 {
		col := paperGrid
		if i%5 == 0 {
			col = paperBold
		}
		c.fill(r.Min.X, y, r.Max.X, y+1, col)
	}
	const seconds = 8.0
	rng := scene.NewRand("trace|", seed)
	rr := 0.68 + rng.Float64()*0.3
	amp := float64(r.Dy()) * (0.38 + rng.Float64()*0.08)
	base := float64(r.Min.Y) + float64(r.Dy())*0.70
	beats := []float64{}
	for t := 0.15 + rng.Float64()*rr; t < 9; t += rr * (0.96 + rng.Float64()*0.08) {
		beats = append(beats, t)
	}
	gauss := func(t, mu, sd float64) float64 { return math.Exp(-(t - mu) * (t - mu) / (2 * sd * sd)) }
	value := func(t float64) float64 {
		v := 0.015 * math.Sin(t*2.1)
		for _, b := range beats {
			if math.Abs(t-b) < 0.6 {
				v += 0.11*gauss(t, b-0.17, 0.025) - 0.12*gauss(t, b-0.03, 0.009) + gauss(t, b, 0.011) -
					0.22*gauss(t, b+0.03, 0.01) + 0.22*gauss(t, b+0.23, 0.045)
			}
		}
		return v
	}
	span := float64(r.Dx() - 8)
	px, py := float64(r.Min.X+4), base-amp*value(0)
	for i := 1; i <= int(span)*3; i++ {
		t := float64(i) / (span * 3) * seconds
		x, y := float64(r.Min.X+4)+t/seconds*span, base-amp*value(t)+(rng.Float64()-0.5)*0.8
		c.line(px, py, x, y, 2, ink)
		px, py = x, y
	}
	xOf := func(t float64) int { return r.Min.X + 4 + int(t/seconds*span) }
	c.text(r.Min.X+10, r.Min.Y+20, "msec", 15, false, ink, left)
	for i, b := range beats {
		if b < 0.1 || b > seconds-0.1 {
			continue
		}
		c.text(xOf(b), r.Min.Y+40, "*", 20, false, ink, center)
		if i > 0 && beats[i-1] > 0.6 {
			c.text((xOf(b)+xOf(beats[i-1]))/2, r.Min.Y+20, fmt.Sprintf("%d", 5*int(math.Round((b-beats[i-1])*200))), 17, false, ink, center)
		}
	}
}

func (c *canvas) trend(s *scene.Scene) {
	g := s.Geometry
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, v := range s.HR {
		lo, hi = math.Min(lo, v), math.Max(hi, v)
	}
	lo, hi = math.Floor((lo-5)/10)*10, math.Ceil((hi+5)/10)*10

	events := image.Rect(g.MarginLeft, 160, Width-g.MarginRight, 340)
	chart := image.Rect(g.MarginLeft, 480, Width-g.MarginRight, 480+g.PlotHeight+220)
	c.ticks(s.AxisStart, s.AxisEnd, events, g.TickMinutes, 10, events.Min.Y, events.Max.Y, events.Max.Y+34)
	base := events.Max.Y - 40
	c.fill(events.Min.X, base, events.Max.X, base+3, ink)
	for _, e := range s.Events {
		x := xAt(events, s.AxisStart, s.AxisEnd, e.Time)
		c.marker(x, base)
		c.text(x, base-62, "Event "+e.Label, 25, true, ink, center)
		c.text(x, base+30, e.Time.Format("15:04"), 20, false, ink, center)
	}
	c.frame(events, ink)

	c.text(40, 438, "Instantaneous heart rate (bpm)", 26, true, heading, left)
	c.ticks(s.AxisStart, s.AxisEnd, chart, g.TickMinutes, 10, chart.Min.Y, chart.Max.Y, chart.Max.Y+34)
	yAt := func(v float64) float64 { return float64(chart.Max.Y) - (v-lo)/(hi-lo)*float64(chart.Dy()) }
	for v := lo; v <= hi; v += 5 {
		y := int(math.Round(yAt(v)))
		if math.Mod(v, 10) == 0 {
			c.fill(chart.Min.X-8, y, chart.Max.X, y+2, gridMajor)
			c.text(chart.Min.X-16, y+7, fmt.Sprintf("%.0f", v), 21, false, ink, right)
		} else {
			c.fill(chart.Min.X, y, chart.Max.X, y+1, gridMinor)
		}
	}
	for m, v := range s.HR {
		x := xAt(chart, s.AxisStart, s.AxisEnd, s.AxisStart.Add(time.Duration(m)*time.Minute))
		x = min(max(x, chart.Min.X+3), chart.Max.X-4)
		c.disc(x, int(math.Round(yAt(v))), 2, hrColor)
	}
	c.frame(chart, ink)
	c.text(Width/2, chart.Max.Y+70, "Time of day (same axis as the event timeline; minor grid lines every 10 minutes; one dot per minute)", 21, false, muted, center)
}
