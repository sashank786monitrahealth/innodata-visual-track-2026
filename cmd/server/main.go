// Command server runs the Gin API and browser demo.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"upbeat-visual-task-factory/internal/eval"
	"upbeat-visual-task-factory/internal/web"
)

func main() {
	gin.SetMode(gin.ReleaseMode)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	cfg := eval.ConfigFromEnv()
	srv := &http.Server{
		Addr:              "0.0.0.0:" + port,
		Handler:           web.New(cfg).Router(),
		ReadHeaderTimeout: 10 * time.Second,
		WriteTimeout:      300 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shut, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		_ = srv.Shutdown(shut)
	}()
	live := "configured"
	if err := cfg.Validate(); err != nil {
		live = "disabled: " + err.Error()
	}
	log.Printf("listening on %s (live evaluation %s)", srv.Addr, live)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
