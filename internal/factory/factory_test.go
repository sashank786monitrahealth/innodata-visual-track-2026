package factory

import (
	"archive/zip"
	"bytes"
	"io"
	"strings"
	"testing"

	"upbeat-visual-task-factory/internal/scene"
)

func TestBatchReproducibleAndPaired(t *testing.T) {
	a, err := Generate(Settings{Seed: 99, PairsPerFamily: 2})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := Generate(Settings{Seed: 99, PairsPerFamily: 2})
	if len(a.Cases) != 12 {
		t.Fatalf("want 12 cases, got %d", len(a.Cases))
	}
	for i, c := range a.Cases {
		d := b.Cases[i]
		if c.TaskID != d.TaskID || c.Expected != d.Expected || !bytes.Equal(c.PNG, d.PNG) {
			t.Fatalf("case %d not reproducible", i)
		}
	}
	if err := a.Validate(); err != nil {
		t.Fatal(err)
	}
	a.Cases[1].Expected = a.Cases[0].Expected
	if a.Validate() == nil {
		t.Fatal("a pair with an unchanged answer must be rejected")
	}
}

func TestPublicFilesCarryNoAnswers(t *testing.T) {
	b, err := Generate(Settings{Seed: 1})
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := b.WriteZip(&buf); err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range zr.File {
		if f.Name != "model_inputs.json" {
			continue
		}
		rc, _ := f.Open()
		data, _ := io.ReadAll(rc)
		for _, bad := range []string{"expected", "pair", "variant", "window_strip", "event_id", "scene"} {
			if strings.Contains(string(data), bad) {
				t.Errorf("model_inputs.json leaks %q", bad)
			}
		}
		return
	}
	t.Fatal("model_inputs.json missing")
}

func TestSettingsValidation(t *testing.T) {
	for _, s := range []Settings{{PairsPerFamily: MaxPairs + 1}, {Difficulty: "x"}, {Families: []scene.Family{"nope"}}} {
		if _, err := s.Normalize(); err == nil {
			t.Errorf("settings %+v accepted", s)
		}
	}
}
