package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"chronicle/internal/config"
	"chronicle/internal/index"
	"chronicle/internal/processor"
	"chronicle/internal/stats"
	"chronicle/internal/worker"
)

func main() {
	source := flag.String("source", "", "Source directory containing iCloud export")
	target := flag.String("target", "", "Target directory for categorized items")
	workers := flag.Int("workers", 8, "Number of concurrent workers")
	dryRun := flag.Bool("dry-run", false, "Simulate operations without copying")
	verifyCopy := flag.Bool("verify-copy", false, "Verify SHA256 of copied files")
	flag.Parse()

	setupLogger()

	if *source == "" || *target == "" {
		slog.Error("Flags --source and --target are strictly required")
		os.Exit(1)
	}

	if _, err := exec.LookPath("exiftool"); err != nil {
		slog.Error("exiftool is not installed or not in PATH. Please install it first.")
		os.Exit(1)
	}

	cfg := config.Config{
		Source:     *source,
		Target:     *target,
		Workers:    *workers,
		DryRun:     *dryRun,
		VerifyCopy: *verifyCopy,
	}

	if err := os.MkdirAll(cfg.Target, 0755); err != nil {
		slog.Error("Failed to create target directory", slog.String("error", err.Error()))
		os.Exit(1)
	}

	indexPath := filepath.Join(cfg.Target, "index.json")
	idx, err := index.Load(indexPath)
	if err != nil {
		slog.Error("Failed to load index", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer func() {
		if err := idx.Save(); err != nil {
			slog.Error("Failed to save index", slog.String("error", err.Error()))
		}
	}()

	st := stats.New()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	st.StartTicker(ctx)

	start := time.Now()
	slog.Info("Starting Chronicle processing", slog.String("source", cfg.Source), slog.String("target", cfg.Target), slog.Int("workers", cfg.Workers))

	dirs := make(chan string, 1000)
	go func() {
		defer close(dirs)
		findMediaDirectories(cfg.Source, dirs)
	}()

	pool := worker.NewPool(cfg.Workers)
	pool.Run(dirs, func(dir string) {
		processor.ProcessDirectory(dir, cfg, idx, st)
	})

	st.StopTicker()
	duration := time.Since(start)

	fmt.Printf("\n=== Chronicle Final Report ===\n")
	fmt.Printf("Processed:  %d\n", st.Processed())
	fmt.Printf("Copied:     %d\n", st.Copied())
	fmt.Printf("Skipped:    %d\n", st.Skipped())
	fmt.Printf("Errors:     %d\n", st.Errors())
	fmt.Printf("Photos:     %d\n", st.Photos())
	fmt.Printf("Videos:     %d\n", st.Videos())
	fmt.Printf("LivePhotos: %d\n", st.LivePhotos())
	fmt.Printf("Duration:   %s\n", duration.Round(time.Second).String())
}

func setupLogger() {
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	slog.SetDefault(slog.New(handler))
}

func findMediaDirectories(root string, out chan<- string) {
	dirsWithFiles := make(map[string]bool)
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if !d.IsDir() {
			dirsWithFiles[filepath.Dir(path)] = true
		}
		return nil
	})
	if err != nil {
		slog.Error("Error walking source directory", slog.String("error", err.Error()))
	}
	for d := range dirsWithFiles {
		out <- d
	}
}
