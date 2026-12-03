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
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"upbeat-visual-task-factory/internal/eval"
	"upbeat-visual-task-factory/internal/factory"
	"upbeat-visual-task-factory/internal/harbor"
	"upbeat-visual-task-factory/internal/scene"
)

const usage = `usage:
  factory generate -out DIR [-seed N] [-pairs N] [-families a,b] [-difficulty standard|hard]
  factory eval     -out DIR [-mode mock|live] [-answer-mode free|restricted] [-in BATCH_DIR | generation flags]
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
	answerMode := fs.String("answer-mode", "free", "eval -mode live: free or restricted (reply constrained to A-D)")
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
		am, err := eval.ParseAnswerMode(*answerMode)
		if err != nil {
			return err
		}
		if am == eval.ModeRestricted && *mode != "live" {
			return errors.New("-answer-mode restricted applies to -mode live only")
		}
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
			cfg := eval.ConfigFromEnv()
			cfg.Mode = am
			if evaluators, err = eval.NewVertexEvaluators(ctx, cfg); err != nil {
				return fmt.Errorf("live mode: %w", err)
			}
		default:
			return fmt.Errorf("unknown mode %q", *mode)
		}
		runCtx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
		defer stop()
		// After the first Ctrl+C restore the default, so a second one kills.
		context.AfterFunc(runCtx, stop)
		fmt.Fprintf(os.Stderr, "running %d requests; Ctrl+C stops and saves what has finished\n", len(b.Cases)*len(evaluators))
		rep := eval.Run(runCtx, b, evaluators, eval.Options{Concurrency: *concurrency, Timeout: *timeout, AnswerMode: am,
			Progress: func(done, total, failed int) {
				fmt.Fprintf(os.Stderr, "\r%d/%d done, %d provider error(s) ", done, total, failed)
				if done == total {
					fmt.Fprintln(os.Stderr)
				}
			}})
		if err := writeBatch(b, filepath.Join(*out, "batch")); err != nil {
			return err
		}
		data, err := json.MarshalIndent(rep, "", "  ")
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(*out, "results_"+rep.FileTag()+".json"), data, 0o644); err != nil {
			return err
		}
		md := rep.Markdown()
		if err := os.WriteFile(filepath.Join(*out, "summary_"+rep.FileTag()+".md"), []byte(md), 0o644); err != nil {
			return err
		}
		fmt.Print(md)
		if rep.NotRun > 0 {
			return fmt.Errorf("run stopped early: %d of %d requests not run; partial results saved in %s", rep.NotRun, rep.Requests, *out)
		}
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
