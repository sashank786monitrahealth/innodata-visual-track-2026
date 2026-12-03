// Package web serves the REST API and the embedded browser demo.
package web

import (
	"bytes"
	"context"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"fmt"
	"io/fs"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"upbeat-visual-task-factory/internal/eval"
	"upbeat-visual-task-factory/internal/factory"
	"upbeat-visual-task-factory/internal/scene"
)

//go:embed static
var static embed.FS

// Web limits keep one request small and bounded in cost.
const (
	maxWebPairs   = 5
	maxStoredRuns = 50
	maxCached     = 6
	runTimeout    = 280 * time.Second
)

// LiveFactory builds live evaluators; tests replace it.
type LiveFactory func(ctx context.Context, cfg eval.LiveConfig) ([]eval.Evaluator, error)

// Server holds configuration and a small in-memory run store. Runs are lost on
// restart and are not shared between instances.
type Server struct {
	Live    eval.LiveConfig
	NewLive LiveFactory

	liveSlot chan struct{}
	mu       sync.Mutex
	runs     map[string]*eval.Report
	order    []string

	genMu      sync.Mutex // serialises generation and bounds memory use
	cache      map[string]*factory.Batch
	cacheOrder []string
}

// batch returns a generated batch, keeping a few recent ones so that a page of
// images does not re-render the whole batch once per image.
func (s *Server) batch(set factory.Settings) (*factory.Batch, error) {
	s.genMu.Lock()
	defer s.genMu.Unlock()
	key := fmt.Sprintf("%+v", set)
	if b := s.cache[key]; b != nil {
		return b, nil
	}
	b, err := factory.Generate(set)
	if err != nil {
		return nil, err
	}
	if s.cache == nil {
		s.cache = map[string]*factory.Batch{}
	}
	s.cache[key] = b
	s.cacheOrder = append(s.cacheOrder, key)
	if len(s.cacheOrder) > maxCached {
		delete(s.cache, s.cacheOrder[0])
		s.cacheOrder = s.cacheOrder[1:]
	}
	return b, nil
}

// New returns a server.
func New(live eval.LiveConfig) *Server {
	return &Server{Live: live, NewLive: eval.NewVertexEvaluators, runs: map[string]*eval.Report{}, liveSlot: make(chan struct{}, 1)}
}

type caseView struct {
	TaskID   string `json:"task_id"`
	Variant  int    `json:"variant"`
	ImageURL string `json:"image_url"`
	Expected string `json:"expected"`
}

type pairView struct {
	PairID   string       `json:"pair_id"`
	Family   scene.Family `json:"family"`
	Question string       `json:"question"`
	Changed  string       `json:"changed"`
	Cases    []caseView   `json:"cases"`
}

type settingsRequest struct {
	Seed       int64            `json:"seed"`
	Pairs      int              `json:"pairs"`
	Family     scene.Family     `json:"family"` // empty means all families
	Difficulty scene.Difficulty `json:"difficulty"`
	Mode       string           `json:"mode"`
	AnswerMode string           `json:"answer_mode"` // live only: free (default) or restricted
}

func (r settingsRequest) settings() (factory.Settings, error) {
	s := factory.Settings{Seed: r.Seed, PairsPerFamily: r.Pairs, Difficulty: r.Difficulty}
	if r.Family != "" {
		s.Families = []scene.Family{r.Family}
	}
	s, err := s.Normalize()
	if err == nil && s.PairsPerFamily > maxWebPairs {
		err = fmt.Errorf("the web demo allows at most %d pairs per family; use the CLI for larger batches", maxWebPairs)
	}
	return s, err
}

func query(c *gin.Context) (factory.Settings, error) {
	var r settingsRequest
	var err error
	if r.Seed, err = strconv.ParseInt(c.DefaultQuery("seed", "42"), 10, 64); err != nil {
		return factory.Settings{}, fmt.Errorf("bad seed")
	}
	if r.Pairs, err = strconv.Atoi(c.DefaultQuery("pairs", "1")); err != nil {
		return factory.Settings{}, fmt.Errorf("bad pairs")
	}
	r.Family, r.Difficulty = scene.Family(c.Query("family")), scene.Difficulty(c.Query("difficulty"))
	return r.settings()
}

func fail(c *gin.Context, code int, err error) { c.JSON(code, gin.H{"error": err.Error()}) }

func imageURL(s factory.Settings, family scene.Family, taskID string) string {
	return fmt.Sprintf("/api/images/%s.png?seed=%d&pairs=%d&family=%s&difficulty=%s", taskID, s.Seed, s.PairsPerFamily, family, s.Difficulty)
}

func views(b *factory.Batch) []pairView {
	var out []pairView
	for i := 0; i < len(b.Cases); i += 2 {
		x := b.Cases[i]
		p := pairView{PairID: x.PairID, Family: x.Family, Question: x.Question, Changed: x.Changed}
		for _, k := range b.Cases[i : i+2] {
			p.Cases = append(p.Cases, caseView{k.TaskID, k.Variant, imageURL(b.Settings, k.Family, k.TaskID), k.Expected})
		}
		out = append(out, p)
	}
	return out
}

// Router builds the Gin engine.
func (s *Server) Router() *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery(), gin.LoggerWithConfig(gin.LoggerConfig{SkipPaths: []string{"/health"}}))
	_ = r.SetTrustedProxies(nil)
	r.Use(func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16<<10)
	})
	sub, err := fs.Sub(static, "static")
	if err != nil {
		panic(err)
	}
	files := http.FS(sub)
	r.GET("/", func(c *gin.Context) { c.FileFromFS("/", files) })
	r.StaticFileFS("/app.js", "app.js", files)
	r.StaticFileFS("/style.css", "style.css", files)
	// Note: Cloud Run reserves some paths ending in "z", so this is /health.
	r.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })

	api := r.Group("/api")
	api.GET("/config", func(c *gin.Context) {
		err := s.Live.Validate()
		reason := ""
		if err != nil {
			reason = err.Error()
		}
		c.JSON(200, gin.H{"live_configured": err == nil, "live_reason": reason, "models": s.Live.Models, "location": s.Live.Location, "max_pairs": maxWebPairs})
	})
	api.POST("/cases", s.postCases)
	api.GET("/cases/download", s.downloadCases)
	api.GET("/images/:name", s.getImage)
	api.POST("/runs", s.postRun)
	api.GET("/runs/:id", s.getRun)
	return r
}

func bind(c *gin.Context) (settingsRequest, factory.Settings, bool) {
	var req settingsRequest
	// Requiring JSON also blocks cross-site HTML form posts.
	if c.ContentType() != "application/json" {
		fail(c, http.StatusUnsupportedMediaType, fmt.Errorf("send application/json"))
		return req, factory.Settings{}, false
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, fmt.Errorf("invalid JSON: %w", err))
		return req, factory.Settings{}, false
	}
	set, err := req.settings()
	if err != nil {
		fail(c, 400, err)
		return req, set, false
	}
	return req, set, true
}

func (s *Server) postCases(c *gin.Context) {
	_, set, ok := bind(c)
	if !ok {
		return
	}
	b, err := s.batch(set)
	if err != nil {
		fail(c, 500, err)
		return
	}
	q := fmt.Sprintf("seed=%d&pairs=%d&difficulty=%s", b.Settings.Seed, b.Settings.PairsPerFamily, b.Settings.Difficulty)
	if len(b.Settings.Families) == 1 {
		q += "&family=" + string(b.Settings.Families[0])
	}
	c.JSON(200, gin.H{"settings": b.Settings, "pairs": views(b), "download_url": "/api/cases/download?" + q})
}

func (s *Server) downloadCases(c *gin.Context) {
	set, err := query(c)
	if err != nil {
		fail(c, 400, err)
		return
	}
	b, err := s.batch(set)
	if err != nil {
		fail(c, 500, err)
		return
	}
	var buf bytes.Buffer
	if err := b.WriteZip(&buf); err != nil {
		fail(c, 500, err)
		return
	}
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="upbeat-cases-seed%d.zip"`, set.Seed))
	c.Data(200, "application/zip", buf.Bytes())
}

// getImage regenerates the image from its settings, so it works on any instance.
func (s *Server) getImage(c *gin.Context) {
	set, err := query(c)
	if err != nil {
		fail(c, 400, err)
		return
	}
	b, err := s.batch(set)
	if err != nil {
		fail(c, 500, err)
		return
	}
	for _, k := range b.Cases {
		if k.TaskID+".png" == c.Param("name") {
			c.Header("Cache-Control", "public, max-age=3600")
			c.Data(200, "image/png", k.PNG)
			return
		}
	}
	fail(c, 404, fmt.Errorf("no such image"))
}

func (s *Server) postRun(c *gin.Context) {
	req, set, ok := bind(c)
	if !ok {
		return
	}
	if req.Mode != "mock" && req.Mode != "live" {
		fail(c, 400, fmt.Errorf(`mode must be "mock" or "live"`))
		return
	}
	am, err := eval.ParseAnswerMode(req.AnswerMode)
	if err != nil {
		fail(c, 400, err)
		return
	}
	b, err := s.batch(set)
	if err != nil {
		fail(c, 500, err)
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), runTimeout)
	defer cancel()
	var evaluators []eval.Evaluator
	if req.Mode == "mock" {
		evaluators = []eval.Evaluator{eval.NewMockOracle(b), eval.NewMockSticky(b)}
	} else {
		if err := s.Live.Validate(); err != nil {
			fail(c, 503, fmt.Errorf("live evaluation is not configured: %w", err))
			return
		}
		select {
		case s.liveSlot <- struct{}{}:
			defer func() { <-s.liveSlot }()
		default:
			fail(c, 429, fmt.Errorf("another live run is in progress"))
			return
		}
		cfg := s.Live
		cfg.Mode = am
		if evaluators, err = s.NewLive(ctx, cfg); err != nil {
			fail(c, 502, fmt.Errorf("could not initialise Vertex AI: %w", err))
			return
		}
	}
	rep := eval.Run(ctx, b, evaluators, eval.Options{Concurrency: 4, AnswerMode: am})
	id := s.store(rep)
	c.JSON(200, gin.H{"run_id": id, "report": rep, "pairs": views(b),
		"download_json": "/api/runs/" + id + "?download=json", "download_markdown": "/api/runs/" + id + "?download=md"})
}

func (s *Server) store(rep *eval.Report) string {
	var raw [8]byte
	_, _ = rand.Read(raw[:])
	id := "run-" + hex.EncodeToString(raw[:])
	s.mu.Lock()
	defer s.mu.Unlock()
	s.runs[id] = rep
	s.order = append(s.order, id)
	if len(s.order) > maxStoredRuns {
		delete(s.runs, s.order[0])
		s.order = s.order[1:]
	}
	return id
}

func (s *Server) getRun(c *gin.Context) {
	id := c.Param("id")
	s.mu.Lock()
	rep := s.runs[id]
	s.mu.Unlock()
	if rep == nil {
		fail(c, 404, fmt.Errorf("run not found (runs are held in memory and lost on restart)"))
		return
	}
	name := fmt.Sprintf("%s-%s", id, rep.FileTag())
	switch c.Query("download") {
	case "md":
		c.Header("Content-Disposition", `attachment; filename="`+name+`.md"`)
		c.Data(200, "text/markdown; charset=utf-8", []byte(rep.Markdown()))
	case "json":
		c.Header("Content-Disposition", `attachment; filename="`+name+`.json"`)
		c.IndentedJSON(200, rep)
	default:
		c.JSON(200, rep)
	}
}
