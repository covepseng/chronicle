package stats

import (
	"context"
	"log/slog"
	"sync/atomic"
	"time"
)

// Stats tracks application metrics safely across goroutines.
type Stats struct {
	processed  int64
	copied     int64
	skipped    int64
	errors     int64
	photos     int64
	videos     int64
	livePhotos int64
	cancelLog  context.CancelFunc
}

func New() *Stats {
	return &Stats{}
}

func (s *Stats) AddProcessed(n int64) { atomic.AddInt64(&s.processed, n) }
func (s *Stats) AddCopied(n int64)    { atomic.AddInt64(&s.copied, n) }
func (s *Stats) AddSkipped(n int64)   { atomic.AddInt64(&s.skipped, n) }
func (s *Stats) AddError(n int64)     { atomic.AddInt64(&s.errors, n) }
func (s *Stats) AddPhoto(n int64)     { atomic.AddInt64(&s.photos, n) }
func (s *Stats) AddVideo(n int64)     { atomic.AddInt64(&s.videos, n) }
func (s *Stats) AddLivePhoto(n int64) { atomic.AddInt64(&s.livePhotos, n) }

func (s *Stats) Processed() int64  { return atomic.LoadInt64(&s.processed) }
func (s *Stats) Copied() int64     { return atomic.LoadInt64(&s.copied) }
func (s *Stats) Skipped() int64    { return atomic.LoadInt64(&s.skipped) }
func (s *Stats) Errors() int64     { return atomic.LoadInt64(&s.errors) }
func (s *Stats) Photos() int64     { return atomic.LoadInt64(&s.photos) }
func (s *Stats) Videos() int64     { return atomic.LoadInt64(&s.videos) }
func (s *Stats) LivePhotos() int64 { return atomic.LoadInt64(&s.livePhotos) }

func (s *Stats) StartTicker(ctx context.Context) {
	ctx, cancel := context.WithCancel(ctx)
	s.cancelLog = cancel
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				slog.Info("Progress",
					slog.Int64("processed", s.Processed()),
					slog.Int64("copied", s.Copied()),
					slog.Int64("skipped", s.Skipped()),
					slog.Int64("errors", s.Errors()),
				)
			case <-ctx.Done():
				return
			}
		}
	}()
}

func (s *Stats) StopTicker() {
	if s.cancelLog != nil {
		s.cancelLog()
	}
}
