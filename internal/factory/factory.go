// Package factory turns seeded settings into verified benchmark cases and
// keeps the model-visible request strictly separate from the answer key.
package factory

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"

	"upbeat-visual-task-factory/internal/render"
	"upbeat-visual-task-factory/internal/scene"
)

// MaxPairs bounds a batch.
const MaxPairs = 100

// Settings fully determine a batch.
type Settings struct {
	Seed           int64            `json:"seed"`
	PairsPerFamily int              `json:"pairs_per_family"`
	Families       []scene.Family   `json:"families"`
	Difficulty     scene.Difficulty `json:"difficulty"`
}

// Normalize applies defaults and validates.
func (s Settings) Normalize() (Settings, error) {
	if s.PairsPerFamily == 0 {
		s.PairsPerFamily = 1
	}
	if s.Difficulty == "" {
		s.Difficulty = scene.Standard
	}
	if len(s.Families) == 0 {
		s.Families = slices.Clone(scene.Families)
	}
	if s.PairsPerFamily < 1 || s.PairsPerFamily > MaxPairs {
		return s, fmt.Errorf("pairs_per_family must be 1..%d", MaxPairs)
	}
	if s.Difficulty != scene.Standard && s.Difficulty != scene.Hard {
		return s, fmt.Errorf("unknown difficulty %q", s.Difficulty)
	}
	seen := map[scene.Family]bool{}
	for _, f := range s.Families {
		if !slices.Contains(scene.Families, f) || seen[f] {
			return s, fmt.Errorf("unknown or repeated family %q", f)
		}
		seen[f] = true
	}
	return s, nil
}

// ModelInput is everything a model under test may see. It deliberately has no
// scene, answer, family, pair or variant information.
type ModelInput struct {
	TaskID string
	PNG    []byte
	Prompt string
}

// Case is one image with its private reference data.
type Case struct {
	TaskID   string
	PairID   string
	Family   scene.Family
	Variant  int // 0 or 1 within the pair
	Question string
	Expected string
	Changed  string
	Scene    *scene.Scene
	PNG      []byte
	SHA256   string
}

// Input strips a case down to the model-visible request.
func (c *Case) Input() ModelInput {
	return ModelInput{TaskID: c.TaskID, PNG: c.PNG, Prompt: c.Question}
}

// Batch is a generated set of paired cases.
type Batch struct {
	Settings Settings
	Cases    []*Case // pairs are adjacent: [p0v0, p0v1, p1v0, p1v1, ...]
}

func opaqueID(prefix string, parts ...any) string {
	h := sha256.Sum256([]byte(fmt.Sprint(parts...)))
	return prefix + hex.EncodeToString(h[:6])
}

// Generate builds, renders and verifies a batch.
func Generate(settings Settings) (*Batch, error) {
	s, err := settings.Normalize()
	if err != nil {
		return nil, err
	}
	b := &Batch{Settings: s}
	for _, fam := range s.Families {
		for i := 0; i < s.PairsPerFamily; i++ {
			p, err := scene.GeneratePair(s.Seed, fam, i, s.Difficulty)
			if err != nil {
				return nil, fmt.Errorf("%s pair %d: %w", fam, i, err)
			}
			pairID := opaqueID("p-", scene.GeneratorVersion, s.Seed, "|", fam, "|", i, "|", s.Difficulty)
			for v, sc := range p.Scenes {
				ans, err := scene.Solve(sc)
				if err != nil {
					return nil, err
				}
				img, err := render.Render(sc)
				if err != nil {
					return nil, err
				}
				sum := sha256.Sum256(img.PNG)
				b.Cases = append(b.Cases, &Case{
					TaskID: opaqueID("t-", pairID, "|", v), PairID: pairID, Family: fam, Variant: v,
					Question: sc.Question(), Expected: ans, Changed: p.Changed, Scene: sc,
					PNG: img.PNG, SHA256: hex.EncodeToString(sum[:]),
				})
			}
		}
	}
	return b, b.Validate()
}

// Validate checks the pair invariants.
func (b *Batch) Validate() error {
	if len(b.Cases)%2 != 0 {
		return errors.New("unpaired case")
	}
	ids := map[string]bool{}
	for i := 0; i < len(b.Cases); i += 2 {
		x, y := b.Cases[i], b.Cases[i+1]
		switch {
		case x.PairID != y.PairID:
			return fmt.Errorf("cases %s and %s are not a pair", x.TaskID, y.TaskID)
		case x.Question != y.Question:
			return fmt.Errorf("pair %s: questions differ", x.PairID)
		case !slices.Equal(x.Scene.Strips, y.Scene.Strips):
			return fmt.Errorf("pair %s: strip order differs", x.PairID)
		case x.Expected == y.Expected:
			return fmt.Errorf("pair %s: expected choice did not change", x.PairID)
		case x.SHA256 == y.SHA256:
			return fmt.Errorf("pair %s: identical images", x.PairID)
		}
		for _, c := range []*Case{x, y} {
			if ids[c.TaskID] {
				return fmt.Errorf("duplicate task id %s", c.TaskID)
			}
			ids[c.TaskID] = true
		}
	}
	return nil
}

// Find returns the case with the given task ID.
func (b *Batch) Find(id string) *Case {
	for _, c := range b.Cases {
		if c.TaskID == id {
			return c
		}
	}
	return nil
}

// KeyEntry is a private answer-key row.
type KeyEntry struct {
	TaskID   string       `json:"task_id"`
	PairID   string       `json:"pair_id"`
	Family   scene.Family `json:"family"`
	Variant  int          `json:"variant"`
	Expected string       `json:"expected"`
	Changed  string       `json:"changed_in_pair"`
	SHA256   string       `json:"image_sha256"`
	Scene    *scene.Scene `json:"scene"`
}

// PublicEntry is a model-visible task row.
type PublicEntry struct {
	TaskID string `json:"task_id"`
	Image  string `json:"image"`
	Prompt string `json:"prompt"`
}

// Files returns the on-disk layout of a batch: public inputs at the top level
// and everything answer-bearing under private/.
func (b *Batch) Files() (map[string][]byte, error) {
	files := map[string][]byte{}
	var public []PublicEntry
	var key []KeyEntry
	for _, c := range b.Cases {
		name := "images/" + c.TaskID + ".png"
		files[name] = c.PNG
		public = append(public, PublicEntry{c.TaskID, name, c.Question})
		key = append(key, KeyEntry{c.TaskID, c.PairID, c.Family, c.Variant, c.Expected, c.Changed, c.SHA256, c.Scene})
	}
	// Sorted by opaque ID so that file order does not reveal pairing.
	slices.SortFunc(public, func(a, z PublicEntry) int {
		if a.TaskID < z.TaskID {
			return -1
		}
		return 1
	})
	for name, v := range map[string]any{
		"model_inputs.json":       public,
		"private/answer_key.json": key,
		"private/settings.json":   b.Settings,
	} {
		data, err := json.MarshalIndent(v, "", "  ")
		if err != nil {
			return nil, err
		}
		files[name] = append(data, '\n')
	}
	return files, nil
}

// WriteZip writes the batch layout as a ZIP stream.
func (b *Batch) WriteZip(w io.Writer) error {
	files, err := b.Files()
	if err != nil {
		return err
	}
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	slices.Sort(names)
	zw := zip.NewWriter(w)
	for _, n := range names {
		f, err := zw.Create(n)
		if err != nil {
			return err
		}
		if _, err := f.Write(files[n]); err != nil {
			return err
		}
	}
	return zw.Close()
}
