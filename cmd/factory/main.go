// Command factory generates seeded batches and evaluates them.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"upbeat-visual-task-factory/internal/eval"
	"upbeat-visual-task-factory/internal/factory"
	"upbeat-visual-task-factory/internal/harbor"
	"upbeat-visual-task-factory/internal/scene"
)

const usage = `usage:
  factory generate -out DIR [-seed N] [-pairs N] [-families a,b] [-difficulty standard|hard]
  factory eval     -out DIR [-mode mock|live] [-in BATCH_DIR | generation flags]
  factory harbor   -out DIR [generation flags]`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	cmd := args[0]
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	seed := fs.Int64("seed", 42, "generator seed")
	pairs := fs.Int("pairs", 5, "pairs per family")
	families := fs.String("families", "", "comma-separated families (default all)")
	difficulty := fs.String("difficulty", "standard", "standard or hard")
	out := fs.String("out", "", "output directory (required)")
	in := fs.String("in", "", "eval: batch directory written by generate")
	mode := fs.String("mode", "mock", "eval: mock or live")
	concurrency := fs.Int("concurrency", 4, "eval: parallel requests")
	timeout := fs.Duration("timeout", 90*time.Second, "eval: per-request timeout")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if *out == "" {
		return errors.New("-out is required\n" + usage)
	}
	settings := factory.Settings{Seed: *seed, PairsPerFamily: *pairs, Difficulty: scene.Difficulty(*difficulty)}
	if *families != "" {
		for _, f := range strings.Split(*families, ",") {
			settings.Families = append(settings.Families, scene.Family(strings.TrimSpace(f)))
		}
	}

	switch cmd {
	case "generate":
		b, err := factory.Generate(settings)
		if err != nil {
			return err
		}
		if err := writeBatch(b, *out); err != nil {
			return err
		}
		fmt.Printf("wrote %d cases (%d pairs) to %s\n", len(b.Cases), len(b.Cases)/2, *out)
		return nil
	case "harbor":
		b, err := factory.Generate(settings)
		if err != nil {
			return err
		}
		if err := harbor.Export(b, *out); err != nil {
			return err
		}
		fmt.Printf("wrote %d Harbor task directories to %s\n", len(b.Cases), *out)
		return nil
	case "eval":
		if *in != "" {
			var err error
			if settings, err = readSettings(*in); err != nil {
				return err
			}
		}
		b, err := factory.Generate(settings)
		if err != nil {
			return err
		}
		if *in != "" {
			if err := checkImages(b, *in); err != nil {
				return err
			}
		}
		ctx := context.Background()
		var evaluators []eval.Evaluator
		switch *mode {
		case "mock":
			evaluators = []eval.Evaluator{eval.NewMockOracle(b), eval.NewMockSticky(b)}
		case "live":
			if evaluators, err = eval.NewVertexEvaluators(ctx, eval.ConfigFromEnv()); err != nil {
				return fmt.Errorf("live mode: %w", err)
			}
		default:
			return fmt.Errorf("unknown mode %q", *mode)
		}
		rep := eval.Run(ctx, b, evaluators, eval.Options{Concurrency: *concurrency, Timeout: *timeout})
		if err := writeBatch(b, filepath.Join(*out, "batch")); err != nil {
			return err
		}
		data, err := json.MarshalIndent(rep, "", "  ")
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(*out, "results_"+string(rep.Source)+".json"), data, 0o644); err != nil {
			return err
		}
		md := rep.Markdown()
		if err := os.WriteFile(filepath.Join(*out, "summary_"+string(rep.Source)+".md"), []byte(md), 0o644); err != nil {
			return err
		}
		fmt.Print(md)
		if rep.HasProviderErrors() {
			return errors.New("run finished with provider errors; see the summary")
		}
		return nil
	}
	return errors.New(usage)
}

func writeBatch(b *factory.Batch, dir string) error {
	files, err := b.Files()
	if err != nil {
		return err
	}
	for name, data := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(p, data, 0o644); err != nil {
			return err
		}
	}
	return nil
}

func readSettings(dir string) (factory.Settings, error) {
	var s factory.Settings
	data, err := os.ReadFile(filepath.Join(dir, "private", "settings.json"))
	if err != nil {
		return s, err
	}
	return s, json.Unmarshal(data, &s)
}

// checkImages ensures the regenerated batch is byte-identical to the saved one.
func checkImages(b *factory.Batch, dir string) error {
	for _, c := range b.Cases {
		data, err := os.ReadFile(filepath.Join(dir, "images", c.TaskID+".png"))
		if err != nil {
			return fmt.Errorf("saved batch does not match this generator: %w", err)
		}
		if !bytes.Equal(data, c.PNG) {
			return fmt.Errorf("saved image %s differs from regenerated image", c.TaskID)
		}
	}
	return nil
}
