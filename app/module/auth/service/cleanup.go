package service

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"
)

// CleanupService periodically deletes refresh-token families beyond their retention window.
type CleanupService struct {
	service   *Service
	retention time.Duration
	batchSize int
	interval  time.Duration
	mu        sync.Mutex
	cancel    context.CancelFunc
	done      chan struct{}
	onError   func(error)
}

// NewCleanupService constructs a stoppable cleanup worker.
func NewCleanupService(service *Service, retention time.Duration, batchSize int, interval time.Duration) *CleanupService {
	if retention <= 0 {
		retention = 7 * 24 * time.Hour
	}
	if batchSize <= 0 {
		batchSize = 100
	}
	if interval <= 0 {
		interval = time.Hour
	}
	return &CleanupService{service: service, retention: retention, batchSize: batchSize, interval: interval}
}

// SetErrorHandler overrides the default cleanup error logger.
func (s *CleanupService) SetErrorHandler(handler func(error)) {
	if s == nil {
		return
	}
	s.mu.Lock()
	s.onError = handler
	s.mu.Unlock()
}

// RunOnce removes expired refresh-token families using the supplied clock value.
func (s *CleanupService) RunOnce(ctx context.Context, now time.Time) (int, error) {
	if s == nil || s.service == nil {
		return 0, nil
	}
	return s.service.CleanupExpiredSessions(ctx, now, now.Add(-s.retention), s.batchSize)
}

// Start launches the cleanup worker and performs one immediate cleanup.
func (s *CleanupService) Start(ctx context.Context) {
	if s == nil || s.service == nil {
		return
	}
	s.mu.Lock()
	if s.cancel != nil {
		s.mu.Unlock()
		return
	}
	workerCtx, cancel := context.WithCancel(ctx)
	s.cancel = cancel
	s.done = make(chan struct{})
	done := s.done
	s.mu.Unlock()
	go func() {
		defer close(done)
		if _, err := s.RunOnce(workerCtx, time.Now().UTC()); err != nil {
			s.reportError(err)
		}
		ticker := time.NewTicker(s.interval)
		defer ticker.Stop()
		for {
			select {
			case <-workerCtx.Done():
				return
			case now := <-ticker.C:
				if _, err := s.RunOnce(workerCtx, now.UTC()); err != nil {
					s.reportError(err)
				}
			}
		}
	}()
}

// Stop waits for a running cleanup worker to finish.
func (s *CleanupService) Stop() {
	if s == nil {
		return
	}
	s.mu.Lock()
	cancel := s.cancel
	done := s.done
	s.cancel = nil
	s.done = nil
	s.mu.Unlock()
	if cancel != nil {
		cancel()
		<-done
	}
}

func (s *CleanupService) reportError(err error) {
	if err == nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return
	}
	s.mu.Lock()
	handler := s.onError
	s.mu.Unlock()
	if handler != nil {
		handler(err)
		return
	}
	slog.Error("session cleanup failed", "error", err)
}
